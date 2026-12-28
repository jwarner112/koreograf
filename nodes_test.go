package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestPointersMayStepJustOutsideArrays(t *testing.T) {
	s := mustParse(t, `algorithm
		a: array = [1, 2]
		i: pointer at a[-1]
		step "s" { point i at a[2] }`)
	checkSVG(t, Render(s))
	l := newLayout(s)
	if x := l.target(0, Cell{0, -1}).x; x < margin {
		t.Errorf("pointer before the array is off the canvas: x = %v", x)
	}
	if x := l.target(1, Cell{0, 2}).x; x+l.cellW > l.width {
		t.Errorf("pointer after the array is off the canvas: x = %v, width %v", x, l.width)
	}
	for _, bad := range []string{"point i at a[3]", "point i at a[-2]", "highlight a[2]", "set a[-1] = 1", "point i at _"} {
		if _, err := Parse("algorithm\na: array = [1, 2]\ni: pointer at a[0]\nstep \"s\" { " + bad + " }"); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
}

func TestListsAndTreesParse(t *testing.T) {
	s := mustParse(t, `algorithm
		l: list = {a: 7, b: 7}
		t: tree = {n4: 4, _, n6: 6, _, _, n5: 5}
		none: list = {}
		step "s" {
			new l{c} = 9
			set l{b}.next = l{c}
			set l{a}.next = _
			remove l{a}
			tidy l
			set t{n4}.left = t{n5}
			set t{n6}.left = _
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
	const head = "algorithm\na: array = [1]\nl: list = {x: \"x\", y: \"y\"}\nt: tree = {n1: 1}\np: pointer at l{x}\n"
	for body, want := range map[string]string{
		"set l{z}.next = _":     "no node called",
		"set l{x}.left = _":     "no link named",
		"set l{x}.next = t{n1}": "within one structure",
		"remove l{y}":           "still links to it",
		"remove l{x}":           "still points at it",
		"remove a[0]":           "only nodes, edges and queue elements",
		"new l{x} = \"x\"":      "already a node",
		"new a[1]":              "no list, tree, graph or hash table",
		"tidy t":                "only lists need tidying",
		"point p at _; remove l{x}; highlight l{x}": "no node called",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
	for src, want := range map[string]string{
		"algorithm\nl: list = {n1: 1, n1: 1}":           "already a node",
		"algorithm\nt: tree = {n1: 1, _, n2: 2, n3: 3}": "no parent",
		"algorithm\na: array = [1]\np: pointer at _":    "can point at nothing",
	} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

// Algorithms pass through broken shapes while relinking; drawing must cope.
func TestCyclesAndSharedNodesRender(t *testing.T) {
	s := mustParse(t, `algorithm
		l: list = {n1: 1, n2: 2, n3: 3}
		t: tree = {n1: 1, n2: 2, n3: 3}
		step "cycle" { set l{n3}.next = l{n1}; set t{n2}.left = t{n1} }
		step "self" { set l{n2}.next = l{n2}; set t{n3}.right = t{n3} }
		step "shared" { set l{n1}.next = l{n3}; set t{n2}.left = t{n3} }`)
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
		t: tree = {n4: 4, n2: 2, n6: 6, n1: 1, n3: 3, n5: 5, n7: 7}
		step "detach" { set t{n4}.left = _; new t{n9} = 9 }`)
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
	p.PointAt(nil)
	l.Head().SetNext(nil)
	l.Remove(l.Head())
	l.Tidy()
	want := mustParse(t, `algorithm
		l: list = {n1: 1, n2: 2}
		p: pointer at l{n1}
		step "s" {
			new l{n3} = 3
			set l{n2}.next = l{n3}
			highlight l{n3}
			set l{n3} = l{n1}
			set l{n2} = 9
			point p at _
			set l{n1}.next = _
			remove l{n1}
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

	const head = "algorithm\nt: tree = {n2: 2, n1: 1, n3: 3}\ncur: pointer at t{n2}\n"
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "a" { new t{x} = 4; set t{n3}.right = t{x} }
			step "b" { set t{n2}.left = _; remove t{n1} }`, ""},
		{"wrong side", head + `step "a" { new t{n4} = 4; set t{n3}.left = t{n4} }`,
			"you, step 1 \"a\": new t{n4} = 4; set t{n3}.left = t{n4}\n  algorithm, step 1 \"add\": new t{n4} = 4; set t{n3}.right = t{n4}"},
		{"forgot to remove", head + `step "a" { new t{n4} = 4; set t{n3}.right = t{n4} }
			step "b" { set t{n2}.left = _ }`, "remove t{n1}"},
		{"pointer", head + `step "a" { point cur at _ }`, "point cur at _"},
		{"other shape", "algorithm\nt: tree = {n1: 1, _, n2: 2, _, _, _, n3: 3}", "linked in another way"},
		{"other kind", "algorithm\nt: list = {n1: 1}", "no list named"},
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
		l: list = {n3: 3, n7: 7, n9: 9}
		m: list = {a: 1, b: 1}
		t: tree = {n8: 8, n3: 3, n10: 10, _, n6: 6}
		cur: pointer at t{n8}
		prev: pointer at _
		step "Insert 4" { new t{n4} = 4; set t{n6}.left = t{n4} }
		step "Unlink 7" { set l{n3}.next = l{n9}; remove l{n7} }
		step "Close the gap" { tidy l }`)))
}
