package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestPointersMayStepJustOutsideArrays(t *testing.T) {
	s := mustParse(t, `algorithm
		array a = [1, 2]
		pointer i -> a[-1]
		step "s" { move i -> a[2] }`)
	checkSVG(t, Render(s))
	l := newLayout(s)
	if x := l.target(0, Cell{0, -1}).x; x < margin {
		t.Errorf("pointer before the array is off the canvas: x = %v", x)
	}
	if x := l.target(1, Cell{0, 2}).x; x+l.cellW > l.width {
		t.Errorf("pointer after the array is off the canvas: x = %v, width %v", x, l.width)
	}
	for _, bad := range []string{"move i -> a[3]", "move i -> a[-2]", "highlight a[2]", "set a[-1] = 1", "move i -> nil"} {
		if _, err := Parse("algorithm\narray a = [1, 2]\npointer i -> a[0]\nstep \"s\" { " + bad + " }"); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
}

func TestListsAndTreesParse(t *testing.T) {
	s := mustParse(t, `algorithm
		list l = [a: 7, b: 7]
		tree t = [4, _, 6, _, _, 5]
		list none = []
		step "s" {
			new l[c] = 9
			set l[b].next = l[c]
			set l[a].next = nil
			remove l[a]
			tidy l
			set t[4].left = t[5]
			set t[6].left = nil
		}`)
	f0, f1 := s.Frames[0], s.Frames[1]
	if want := []Links{{none, 1}, {none, none}}; !reflect.DeepEqual(f0.Links[0], want) {
		t.Errorf("list links %v, want %v", f0.Links[0], want)
	}
	if want := []Links{{none, 1}, {2, none}, {none, none}}; !reflect.DeepEqual(f0.Links[1], want) {
		t.Errorf("tree links %v, want %v", f0.Links[1], want)
	}
	if want := []int{none, 0, 1}; !reflect.DeepEqual(f1.Slots[0], want) {
		t.Errorf("slots after tidy %v, want %v", f1.Slots[0], want)
	}
	if f1.alive(0, 0) || !f1.alive(0, 2) || f1.Links[1][0] != (Links{2, 1}) {
		t.Errorf("unexpected state %+v", f1)
	}
	checkSVG(t, Render(s))
}

func TestNodeErrors(t *testing.T) {
	const head = "algorithm\narray a = [1]\nlist l = [x, y]\ntree t = [1]\npointer p -> l[x]\n"
	for body, want := range map[string]string{
		"set l[z].next = nil":  "no node called",
		"set l[x].left = nil":  "no link named",
		"set l[x].next = t[1]": "within one structure",
		"remove l[y]":          "still links to it",
		"remove l[x]":          "still points at it",
		"remove a[0]":          "only nodes, edges and queue elements",
		"new l[x]":             "already a node",
		"new a[1]":             "no list, tree, graph or hash table",
		"tidy t":               "only lists need tidying",
		"move p -> nil; remove l[x]; highlight l[x]": "no node called",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
	for src, want := range map[string]string{
		"algorithm\nlist l = [1, 1]":                 "already a node",
		"algorithm\ntree t = [1, _, 2, 3]":           "no parent",
		"algorithm\narray a = [1]\npointer p -> nil": "can be nil",
	} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

// Algorithms pass through broken shapes while relinking; drawing must cope.
func TestCyclesAndSharedNodesRender(t *testing.T) {
	s := mustParse(t, `algorithm
		list l = [1, 2, 3]
		tree t = [1, 2, 3]
		step "cycle" { set l[3].next = l[1]; set t[2].left = t[1] }
		step "self" { set l[2].next = l[2]; set t[3].right = t[3] }
		step "shared" { set l[1].next = l[3]; set t[2].left = t[3] }`)
	checkSVG(t, Render(s))
	for k := range s.Frames {
		for a := range s.Structures {
			n := 0
			for _, tree := range s.Frames[k].walk(a) {
				n += len(tree)
			}
			if n != 3 {
				t.Errorf("frame %d, structure %d: visited %d nodes, want 3", k, a, n)
			}
		}
	}
}

func TestTreeLayoutKeepsOrderAndAvoidsOverlap(t *testing.T) {
	s := mustParse(t, `algorithm
		tree t = [4, 2, 6, 1, 3, 5, 7]
		step "detach" { set t[4].left = nil; new t[9] }`)
	l := newLayout(s)
	for k := range s.Frames {
		for i, p := range l.pos[0][k] {
			for j, q := range l.pos[0][k][:i] {
				if s.Frames[k].alive(0, i) && s.Frames[k].alive(0, j) && p.y == q.y && max(p.x-q.x, q.x-p.x) < l.cellW {
					t.Errorf("frame %d: nodes %d and %d overlap", k, i, j)
				}
			}
		}
	}
	if p := l.pos[0][0]; !(p[3].x < p[1].x && p[1].x < p[4].x && p[4].x < p[0].x && p[0].x < p[2].x) {
		t.Errorf("not in order: %v", p)
	}
}

func TestRecordedNodesMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	l := NewList(r, "l", []int{1, 2})
	p := l.Pointer("p", l.Head())
	r.Step("s")
	n := l.New(3)
	second := l.Head().Next()
	second.SetNext(n)
	n.Highlight()
	n.CopyValue(l.Head())
	second.SetValue(9)
	p.Move(nil)
	l.Head().SetNext(nil)
	l.Remove(l.Head())
	l.Tidy()
	want := mustParse(t, `algorithm
		list l = [1, 2]
		pointer p -> l[1]
		step "s" {
			new l[3]
			set l[2].next = l[3]
			highlight l[3]
			set l[3] = l[1]
			set l[2] = 9
			move p -> nil
			set l[1].next = nil
			remove l[1]
			tidy l
		}`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got  %+v\nwant %+v", r.Scene(), want)
	}
	if second.Next() != n || n.Value() != 1 || second.Value() != 9 {
		t.Error("the real nodes should change too")
	}
	defer func() {
		if recover() == nil {
			t.Error("using a removed node should panic")
		}
	}()
	l.Head().SetValue(1)
}

func TestCheckNodes(t *testing.T) {
	// Built in another order than the notation's level order.
	r := NewAlgorithm("")
	tr := NewTree[int](r, "t", nil)
	one, two, three := tr.New(1), tr.New(2), tr.New(3)
	two.SetRight(three)
	two.SetLeft(one)
	tr.Pointer("cur", two)
	r.Step("add")
	three.SetRight(tr.New(4))
	r.Step("drop")
	two.SetLeft(nil)
	tr.Remove(one)

	const head = "algorithm\ntree t = [2, 1, 3]\npointer cur -> t[2]\n"
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "a" { new t[x] = 4; set t[3].right = t[x] }
			step "b" { set t[2].left = nil; remove t[1] }`, ""},
		{"wrong side", head + `step "a" { new t[4]; set t[3].left = t[4] }`,
			"you, step 1 \"a\": new t[4]; set t[3].left = t[4]\n  algorithm, step 1 \"add\": new t[4]; set t[3].right = t[4]"},
		{"forgot to remove", head + `step "a" { new t[4]; set t[3].right = t[4] }
			step "b" { set t[2].left = nil }`, "remove t[1]"},
		{"pointer", head + `step "a" { move cur -> nil }`, "move cur -> nil"},
		{"other shape", "algorithm\ntree t = [1, _, 2, _, _, _, 3]", "linked in another way"},
		{"other kind", "algorithm\nlist t = [1]", "no list named"},
	} {
		err := Check(mustParse(t, c.src), r.Scene())
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestReadmeNodeExample(t *testing.T) {
	checkSVG(t, Render(mustParse(t, `algorithm
		list l = [3, 7, 9]
		list m = [a: 1, b: 1]
		tree t = [8, 3, 10, _, 6]
		pointer cur -> t[8]
		pointer prev -> nil
		step "Insert 4" { new t[4]; set t[6].left = t[4] }
		step "Unlink 7" { set l[3].next = l[9]; remove l[7] }
		step "Close the gap" { tidy l }`)))
}
