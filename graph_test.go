package koreograf

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestGraphParse(t *testing.T) {
	s := mustParse(t, `algorithm
		g: graph = {n1-n2: 4, n2->n3: "x y", n3->n2, D, n1: "start"}
		step "s" {
			set g{from n2 to n1} = 5
			new g{E}; new g{E->D} = -3
			remove g{from n3 to n2}
			highlight g{from n1 to n2}, g{n3}
		}
		step "t" {}`)
	st := s.Structures[0]
	if !reflect.DeepEqual(st.Nodes, []string{"n1", "n2", "n3", "D", "E"}) {
		t.Errorf("nodes %v", st.Nodes)
	}
	if want := []Edge{{From: 0, To: 1}, {From: 1, To: 2, Directed: true}, {From: 2, To: 1, Directed: true}, {From: 4, To: 3, Directed: true}}; !reflect.DeepEqual(st.Edges, want) {
		t.Errorf("edges %v, want %v", st.Edges, want)
	}
	if want := []EdgeState{{Exists: true, Label: "5", Highlight: true}, {Exists: true, Label: "x y"}, {}, {Exists: true, Label: "-3"}}; !reflect.DeepEqual(s.Frames[1].Edges[0], want) {
		t.Errorf("edge states %v, want %v", s.Frames[1].Edges[0], want)
	}
	if s.Frames[2].Edges[0][0].Highlight {
		t.Error("an edge highlight should last one step")
	}
	if got := contents(s, 0, 0); got != "start n2 n3 D" {
		t.Errorf("values %q", got)
	}
	checkSVG(t, render(s))
}

func TestMinusSigns(t *testing.T) {
	s := mustParse(t, "algorithm\na: array = [-1, 2]\ns: stack = []\nstep \"x\" { push s -5; set a[0] = -2 }")
	if contents(s, 1, 0) != "-2 2" || contents(s, 1, 1) != "-5" {
		t.Error("negative numbers should still parse")
	}
}

func TestGraphErrors(t *testing.T) {
	const head = "algorithm\ng: graph = {A-B, B->C}\na: array = [1]\np: pointer at g{C}\n"
	for body, want := range map[string]string{
		"highlight g{A-B}":                   `name one with "from" and "to", as in g{from A to B}; found "-"`,
		"highlight g{A to B}":                `expected "from", as in g{from A to B}, found "A"`,
		"highlight g{from A B}":              `expected "to", as in g{from A to B}, found "B"`,
		"highlight g{from A-B}":              `name one with "from" and "to"`,
		"new g{from A to C}":                 "a new edge needs a line",
		"new g{A to C}":                      "a new edge needs a line",
		"highlight g{from C to B}":           "no edge from C to B, only one from B to C",
		"highlight g{from A to Z}":           "no node called",
		"highlight a{from A to B}":           "no graph named",
		"new g{B-A}":                         "already joined",
		"new g{B-C}":                         "already joined",
		"remove g{A}":                        "still has an edge to B",
		"remove g{from B to C}; remove g{C}": "still points at it",
		"set g{A}.next = _":                  "no link named",
		"tidy g":                             "only lists",
		"layout a circle":                    "no graph named",
		"layout g spiral":                    "unknown layout",
		"layout g layers from Z":             "no node called Z",
		"layout g map { A B }":               "C has no position",
		"layout g map { A B C Z }":           "no node called \"Z\"",
		"layout g map { A B C A }":           "already on the map",
		"layout g at {A: 0 0, B: 1 1}":       "C has no position",
		"layout g map { A B C }; new g{D}":   "D has no position",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		var e *Error
		if !errors.As(err, &e) || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		} else if e.Line != 5 {
			t.Errorf("%s: error is on line %d, want 5", body, e.Line)
		}
	}
	for src, want := range map[string]string{
		"algorithm\ng: graph = {A-B, B-A}":                          "already joined",
		"algorithm\ng: graph = {A, A}":                              "already a node",
		"algorithm\ng: graph = {A}\nlayout g map {\nA":              "at the end of the map",
		"algorithm\ng: graph = {A}\nstep \"s\" {}\nlayout g circle": "inside a step",
	} {
		if _, err := Parse(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

func TestLayoutsKeepNodesApart(t *testing.T) {
	edges := []Edge{{From: 0, To: 1}, {From: 1, To: 2, Directed: true}, {From: 2, To: 3}, {From: 3, To: 0}, {From: 4, To: 5}, {From: 0, To: 2}, {From: 6, To: 6, Directed: true}}
	s := Shape{Nodes: strings.Split("A B C D E F G H", " "), Edges: edges}
	for name, l := range map[string]Layout{"circle": Circle, "layers": Layers("A"), "force": Force} {
		for n := range len(s.Nodes) + 1 {
			part := Shape{Nodes: s.Nodes[:n]}
			for _, e := range edges {
				if e.From < n && e.To < n {
					part.Edges = append(part.Edges, e)
				}
			}
			if n == 0 && name == "layers" {
				continue
			}
			got, err := l(part)
			if err != nil || len(got) != n {
				t.Fatalf("%s of %d nodes: %v, %v", name, n, got, err)
			}
			for i, p := range got {
				for j, q := range got[:i] {
					if d := math.Hypot(p.X-q.X, p.Y-q.Y); !(d > 0.99) {
						t.Errorf("%s of %d nodes: %d and %d are %v apart", name, n, i, j, d)
					}
				}
			}
			if again, _ := l(part); !reflect.DeepEqual(got, again) {
				t.Errorf("%s is not repeatable", name)
			}
		}
	}
}

func TestLayersFollowDistance(t *testing.T) {
	s := mustParse(t, "algorithm\ng: graph = {A-B, B->C, D->A, E}\nlayout g layers from A")
	p := s.Frames[0].Places[0]
	// D cannot be reached along its arrow, so it joins E at the end.
	if !(p[0].X < p[1].X && p[1].X < p[2].X && p[2].X < p[3].X && p[3].X == p[4].X) {
		t.Errorf("places %v", p)
	}
}

func TestNodesStayPutUnlessLaidOutAgain(t *testing.T) {
	s := mustParse(t, `algorithm
		g: graph = {A-B, C}
		layout g map { A B
			. C
			. D }
		step "edges" { new g{B-C}; remove g{from A to B} }
		step "node" { new g{D} }
		step "again" { layout g circle }`)
	at := func(k int) []Point { return s.Frames[k].Places[0][:3] }
	if !reflect.DeepEqual(at(0), at(1)) || !reflect.DeepEqual(at(0), at(2)) {
		t.Errorf("nodes moved: %v %v %v", at(0), at(1), at(2))
	}
	if reflect.DeepEqual(at(2), at(3)) || len(s.Frames[2].Places[0]) != 4 {
		t.Error("the new layout or new node was not placed")
	}
	checkSVG(t, render(s))
}

func TestOutlineMeetsThePill(t *testing.T) {
	l := &layout{cellW: 100}
	for deg, want := range map[float64]float64{0: 50, 90: 28, 180: 50} {
		sin, cos := math.Sincos(deg * math.Pi / 180)
		if got := outline(l.cellW, cellH/2, cos, sin); math.Abs(got-want) > 0.01 {
			t.Errorf("at %v degrees: %v, want %v", deg, got, want)
		}
	}
}

func TestRecordedGraphMatchesNotation(t *testing.T) {
	r := NewAlgorithm("")
	g := NewGraph(r, "g", "A-B: 4, B->C")
	q := NewQueue[*GraphNode](r, "q", nil)
	a, b, c := g.Node("A"), g.Node("B"), g.Node("C")
	a.Show(0)
	p := g.Pointer("p", a)
	if len(b.Edges()) != 2 || len(c.Edges()) != 0 || b.Edges()[0].Other(b) != a || a.Edges()[0].Weight() != 4 || b.Edges()[1].Weight() != 1 {
		t.Error("wrong neighbours or weights")
	}
	r.Step("s")
	d := g.AddNode("D")
	g.AddArrow(d, a, "7").Highlight()
	a.Edges()[0].SetLabel("5")
	b.Show(5)
	b.Highlight()
	p.PointAt(b)
	q.Push(b)
	g.RemoveEdge(b.Edges()[1])
	g.RemoveNode(c)
	g.Layout(Layers("A"))
	want := mustParse(t, `algorithm
		g: graph = {A-B: 4, B->C, A: 0}
		q: queue = []
		p: pointer at g{A}
		step "s" {
			new g{D}
			new g{D->A} = 7
			highlight g{from D to A}
			set g{from A to B} = 5
			set g{B} = 5
			highlight g{B}
			point p at g{B}
			push q "B"
			remove g{from B to C}
			remove g{C}
			layout g layers from A
		}`)
	got := r.Scene()
	// A pushed node shows its name, not its value.
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	defer func() {
		if recover() == nil {
			t.Error("using a removed node should panic")
		}
	}()
	c.Highlight()
}

func TestCheckGraphs(t *testing.T) {
	recorded := mustParse(t, `algorithm
		g: graph = {A-B: 4, B->C, C: 9}
		step "look" { highlight g{from A to B}; layout g force }
		step "one" { set g{A} = 0; set g{from A to B} = 3 }
		step "two" { new g{C->A} = 2; remove g{from B to C} }`)
	const head = "algorithm\ng: graph = {C: 9, B->C, B-A: 4}\n" // another order
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "x" { set g{A} = 0; set g{from B to A} = 3 }
			step "y" { new g{C->A} = 2; remove g{from B to C} }`, ""},
		{"weight", head + `step "x" { set g{A} = 0; set g{from A to B} = 2 }`,
			"set g{A} = 0; set g{from A to B} = 2\n  algorithm, step 2 \"one\": set g{A} = 0; set g{from A to B} = 3"},
		{"direction", head + `step "x" { set g{A} = 0; set g{from B to A} = 3 }
			step "y" { new g{A->C} = 2; remove g{from B to C} }`, "remove g{from B to C}; new g{A->C} = 2\n"},
		{"new node", head + `step "x" { new g{D} }`, "new g{D}"},
		{"other nodes", "algorithm\ng: graph = {A-B: 4, B->D}", "you have nodes [A, B, D]"},
		{"other edges", "algorithm\ng: graph = {A-B: 4, C->B, C: 9}", "you have edges [A-B: 4, C->B]"},
		{"other values", "algorithm\ng: graph = {A-B: 4, B->C}", `you show ["A", "B", "C"]`},
	} {
		err := Check(mustParse(t, c.src), recorded)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestReadmeGraphExample(t *testing.T) {
	checkSVG(t, render(mustParse(t, `algorithm
		g: graph = {A-B: 4, B->C, D, A: 0}   # comment
		layout g map {
		  A . C
		  . B D
		}
		step "Follow" { highlight g{from A to B}, g{B}; set g{B} = 4 }
		step "Change" { set g{from A to B} = 3; remove g{from B to C}; new g{C-D} = 1 }
		step "Same graph, new shape" { layout g layers from A }`)))
}

func TestMarksLast(t *testing.T) {
	s := mustParse(t, `algorithm
		a: array = [1, 2]
		g: graph = {A-B}
		step "mark" { mark a[0], g{from A to B}, g{A} }
		step "swap" { swap a[0], a[1] }
		step "write" { set a[1] = 9; set g{from A to B} = 5; layout g force }
		step "unmark" { unmark a[1], g{from A to B} }`)
	for k, want := range []string{"", "1", "1", "9", ""} {
		got := ""
		for _, id := range s.Frames[k].Order[0] {
			if s.Frames[k].Marked[id] != "" {
				got += s.Values[id]
			}
		}
		if got != want {
			t.Errorf("frame %d: marked %q, want %q", k, got, want)
		}
		if edge := s.Frames[k].Edges[1][0].Marked == Teal; edge != (k >= 1 && k <= 3) {
			t.Errorf("frame %d: edge marked is %v", k, edge)
		}
	}
	checkSVG(t, render(s))
}

func TestRecordedMarksMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2})
	q := NewQueue(r, "q", []int{3})
	l := NewList(r, "l", []int{4})
	g := NewGraph(r, "g", "A-B")
	r.Step("x")
	a.Mark(0, 1)
	a.Unmark(1)
	q.MarkAt(0)
	l.Head().Mark()
	g.Node("A").Mark()
	g.Node("A").Edges()[0].Mark()
	r.Step("y")
	q.UnmarkAt(0)
	l.Head().Unmark()
	g.Node("A").Unmark()
	g.Node("A").Edges()[0].Unmark()
	want := mustParse(t, `algorithm
		a: array = [1, 2]
		q: queue = [3]
		l: list = {n1: 4}
		g: graph = {A-B}
		step "x" { mark a[0], a[1]; unmark a[1]; mark q[front], l{n1}, g{A}, g{from A to B} }
		step "y" { unmark q[front], l{n1}, g{A}, g{from A to B} }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got  %+v\nwant %+v", r.Scene(), want)
	}
	if err := Check(mustParse(t, "algorithm\na: array = [1, 2]\nstep \"z\" { mark a[1] }"), r.Scene()); err != nil {
		t.Errorf("the checker should ignore marks: %v", err)
	}
}

func TestWeightsKeepClearOfOtherEdges(t *testing.T) {
	s := mustParse(t, `algorithm
		g: graph = {A-B: 1, B-C: 2, C-D: 3, D-A: 4, A-C: 55, B-D: 66}
		layout g map { A B
			D C }
		step "x" { highlight g{from A to C} }`)
	l := newLayout(s)
	at := l.placeWeights(0)
	line := func(i int) curve {
		e, p := s.Structures[0].Edges[i], l.pos[0][0]
		c, _ := l.edgePath(p[e.From], p[e.To], e, 0)
		return c
	}
	for i := range 4 { // nothing crosses the sides, so their weights stay halfway
		if want := line(i).at(0.5); math.Hypot(at[0][i].x-want.x, at[0][i].y-want.y) > 0.01 {
			t.Errorf("weight %d moved from %v to %v for no reason", i, want, at[0][i])
		}
	}
	for i, other := range map[int]int{4: 5, 5: 4} {
		own, near := math.Inf(1), math.Inf(1)
		for n := range 1001 {
			p, q := line(i).at(float64(n)/1000), line(other).at(float64(n)/1000)
			own = min(own, math.Hypot(p.x-at[0][i].x, p.y-at[0][i].y))
			near = min(near, math.Hypot(q.x-at[0][i].x, q.y-at[0][i].y))
		}
		if own > 0.5 || near < 11 {
			t.Errorf("weight %d is %v from its own edge and %v from the one it crosses", i, own, near)
		}
	}
	if !slices.Equal(at[0], at[1]) {
		t.Error("weights moved though the nodes did not")
	}
	checkSVG(t, render(s))
}

// A node may be called from, and have a label.
func TestNewNodeCalledFrom(t *testing.T) {
	s := mustParse(t, "algorithm\ng: graph = {A}\nstep \"x\" { new g{from \"The start\"} }")
	if st := s.Structures[0]; st.Nodes[1] != "from" || len(st.Edges) != 0 {
		t.Errorf("nodes %v, edges %v", st.Nodes, st.Edges)
	}
}
