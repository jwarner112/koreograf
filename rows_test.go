package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

// contents returns the text in each cell of a structure in one frame.
func contents(s *Scene, k, a int) string {
	var out []string
	for _, id := range s.Frames[k].Order[a] {
		out = append(out, s.Values[id])
	}
	return strings.Join(out, " ")
}

func TestPushAndPop(t *testing.T) {
	s := mustParse(t, `algorithm
		s: stack = [1, 2]
		q: queue = [1, 2]
		h: heap = [1, 2]
		step "a" { push s 3; push q 3; push h q[front]; set h[2] = 3 }
		step "b" { pop s; pop s; pop q; pop h }
		step "c" { push s q[front]; pop q; pop q }`)
	for _, c := range []struct {
		k, a int
		want string
	}{
		{0, 0, "1 2"}, {0, 1, "1 2"}, {0, 2, "1 2"},
		{1, 0, "1 2 3"}, {1, 1, "1 2 3"}, {1, 2, "1 2 3"},
		{2, 0, "1"}, {2, 1, "2 3"}, {2, 2, "1 2"},
		{3, 0, "1 2"}, {3, 1, ""},
	} {
		if got := contents(s, c.k, c.a); got != c.want {
			t.Errorf("frame %d, structure %d: got %q, want %q", c.k, c.a, got, c.want)
		}
	}
	checkSVG(t, Render(s))
	checkSVG(t, Render(mustParse(t, "algorithm\ns: stack = []\nq: queue = []\nh: heap = []")))
}

func TestRowErrors(t *testing.T) {
	const head = "algorithm\na: array = [1]\ns: stack = [1]\nq: queue = []\nh: heap = [1]\np: pointer at h[0]\n"
	for body, want := range map[string]string{
		"pop q":                                  "q is empty",
		"highlight q[front]":                     "q is empty",
		"highlight s[front]":                     "expected an index",
		"push a 1":                               "no stack, queue or heap",
		"set s[0] = 1":                           "cannot be changed in place",
		"swap s[0], s[0]":                        "cannot be changed in place",
		"point p at s[top]; pop s":               "pointer p still points at it",
		"push q 1; point p at q[0]; remove q[0]": "pointer p still points at it",
		"insert s[0] 1":                          "only on queues",
		"insert q[1] 1":                          "out of range",
		"insert q[-1] 1":                         "before the front",
		"point p at _":                           "can point at nothing",
		"set h[0].left = _":                      "only nodes of lists",
		"remove h[0]":                            "only nodes, edges and queue elements",
		"pop h; highlight h[0]":                  "h is empty",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
}

func TestHeapPlaces(t *testing.T) {
	p := heapPlaces(6)
	for i := 1; i < len(p); i++ {
		parent := p[(i-1)/2]
		if p[i].y != parent.y+1 || (p[i].x < parent.x) != (i%2 == 1) {
			t.Errorf("cell %d is misplaced: %v under %v", i, p[i], parent)
		}
	}
}

func TestRecordedRowsMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	tr := NewTree(r, "t", []int{5})
	s := NewStack[*TreeNode[int]](r, "s", nil)
	q := NewQueue(r, "q", []int{1, 2})
	h := NewHeap(r, "h", []int{3})
	r.Step("a")
	s.Push(tr.Root())
	h.PushFrom(h.Array, 0)
	q.Push(4)
	r.Step("b")
	s.Highlight()
	if got := s.Pop(); got != tr.Root() {
		t.Errorf("stack popped %v", got)
	}
	if got := q.Pop(); got != 1 || q.Peek() != 2 || q.Len() != 2 {
		t.Errorf("queue popped %v, leaving %v", got, q.Len())
	}
	if got := h.Pop(); got != 3 || h.Len() != 1 {
		t.Errorf("heap popped %v", got)
	}
	want := mustParse(t, `algorithm
		t: tree = {n5: 5}
		s: stack = []
		q: queue = [1, 2]
		h: heap = [3]
		step "a" { push s t{n5}; push h h[0]; push q 4 }
		step "b" { highlight s[top]; pop s; pop q; pop h }`)
	if err := Check(want, r.Scene()); err != nil {
		t.Error(err)
	}
	if !reflect.DeepEqual(r.Scene().Origins, want.Origins) {
		t.Errorf("origins %v, want %v", r.Scene().Origins, want.Origins)
	}
	defer func() {
		if recover() == nil {
			t.Error("popping an empty stack should panic")
		}
	}()
	s.Pop()
}

func TestCheckRows(t *testing.T) {
	const head = "algorithm\ns: stack = [1, 2]\nq: queue = [1, 2]\nh: heap = [1, 2]\n"
	for _, c := range []struct{ hand, recorded, want string }{
		{"push s 5", "push s 5", ""},
		{"push s 5", "push s 6", "you, step 1 \"x\": push s 5\n  algorithm, step 1 \"x\": push s 6"},
		{"pop s; pop s; push s 1", "pop s", "you, step 1 \"x\": pop s (2 times); push s 1\n  algorithm, step 1 \"x\": pop s"},
		{"pop q; push q 3", "push q 3", "you, step 1 \"x\": pop q; push q 3\n  algorithm, step 1 \"x\": push q 3"},
		{"pop h", "push h 9", "you, step 1 \"x\": pop h\n  algorithm, step 1 \"x\": push h 9"},
		{"swap h[0], h[1]; pop h", "pop h", "h[0] becomes 2"},
		{"pop q; pop q", "pop q", "pop q (2 times)"},
	} {
		wrap := func(body string) *Scene { return mustParse(t, head+`step "x" { `+body+` }`) }
		err := Check(wrap(c.hand), wrap(c.recorded))
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.hand, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.hand, err, c.want)
		}
	}
	// Replacing a value with an equal one is still a pop and a push.
	a := mustParse(t, "algorithm\nq: queue = []\nstep \"1\" { push q 5 }\nstep \"2\" { pop q; push q 5 }")
	b := mustParse(t, "algorithm\nq: queue = []\nstep \"1\" { push q 5 }")
	if err := Check(a, b); err == nil || !strings.Contains(err.Error(), "pop q; push q 5") {
		t.Errorf("got %v", err)
	}
}

func TestPointersFollowQueueElements(t *testing.T) {
	s := mustParse(t, `algorithm
		q: queue = [1, 2, 3]
		s: stack = [1]
		i: pointer at q[1]
		end: pointer at q[3]
		top: pointer at s[top]
		step "pop" { pop q }
		step "insert before" { insert q[0] 9; insert q[1] 8 }
		step "insert after" { insert q[3] 7 }
		step "remove before" { remove q[1]; push s 5 }
		step "across" { point i at s[top] }`)
	want := [][3]int{{1, 3, 0}, {0, 2, 0}, {2, 4, 0}, {2, 5, 0}, {1, 4, 0}, {1, 4, 0}}
	for k, w := range want {
		f := s.Frames[k]
		if got := [3]int{f.Targets[0].Index, f.Targets[1].Index, f.Targets[2].Index}; got != w {
			t.Errorf("frame %d: pointers at %v, want %v", k, got, w)
		}
	}
	if got := contents(s, 4, 0); got != "9 2 7 3" {
		t.Errorf("queue is %q", got)
	}
	if s.Frames[5].Targets[0].Structure != 1 {
		t.Error("the pointer should have moved to the stack")
	}
	checkSVG(t, Render(s))
}

func TestRecordedQueueEditsMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	q := NewQueue(r, "q", []int{1, 3})
	s := NewStack(r, "s", []int{0})
	p := q.Pointer("p", 1)
	r.Step("a")
	q.Insert(1, 2)
	if p.Index() != 2 || q.At(1) != 2 {
		t.Errorf("pointer at %d, q[1] = %d", p.Index(), q.At(1))
	}
	r.Step("b")
	if got := q.Remove(0); got != 1 {
		t.Errorf("removed %d", got)
	}
	r.Step("c")
	p.MoveTo(s, 0)
	want := mustParse(t, `algorithm
		q: queue = [1, 3]
		s: stack = [0]
		p: pointer at q[1]
		step "a" { insert q[1] 2 }
		step "b" { remove q[0] }
		step "c" { point p at s[0] }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got  %+v\nwant %+v", r.Scene(), want)
	}
	defer func() {
		if recover() == nil {
			t.Error("removing an element that is pointed at should panic")
		}
	}()
	s.Pop()
}

func TestCheckDescribesQueueEdits(t *testing.T) {
	const head = "algorithm\nq: queue = [1, 2, 3]\ni: pointer at q[2]\n"
	for _, c := range []struct{ hand, want string }{
		{"insert q[1] 9", "insert q[1] 9"},
		{"remove q[1]", "remove q[1]"},
		{"pop q; pop q", "pop q (2 times)"},
		{"pop q; remove q[0]; push q 4", "pop q (2 times); push q 4"},
		{"pop q; insert q[1] 8; point i at q[0]", "pop q; insert q[1] 8; point i at q[0]"},
		{"insert q[3] 4", "push q 4"},
	} {
		err := Check(mustParse(t, head+`step "x" { `+c.hand+` }`), mustParse(t, head+`step "y" { push q 0 }`))
		if err == nil || !strings.Contains(err.Error(), "you, step 1 \"x\": "+c.want+"\n") {
			t.Errorf("%s: got %v", c.hand, err)
		}
	}
}
