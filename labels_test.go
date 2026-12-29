package koreograf

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const labelled = `algorithm
l "Orders": list = {a "oldest": 3, b: 7}
t: tree = {r "root": 8, s "smaller than the root": 3, u "larger than the root": 10}
people: hash[2] = [1: {5: 6, 7 "collides with 5": 8}]
g "Services": graph = {api "Order API", db "Postgres": 0, api->db}
q "Waiting": queue = [1]
m "Costs": matrix[1][2] = 0
p "up next": pointer at l{a}
i "front": pointer at q[0]
step "Add" { new l{c "just added"} = 5; new people{9 "alone"} = 1; new g{log "Audit log"} }
step "Link" { set l{c}.next = l{a}; set g{api} = 4; set t{u}.left = t{s}; set t{r}.left = _; swap l{a}, l{b} }
`

func TestLabels(t *testing.T) {
	s := mustParse(t, labelled)
	if want := []string{"oldest", "", "just added"}; !reflect.DeepEqual(s.Structures[0].Labels, want) {
		t.Errorf("a label should stay with its node: got %q, want %q", s.Structures[0].Labels, want)
	}
	if want := []string{"", "", "", "collides with 5", "alone"}; !reflect.DeepEqual(s.Structures[2].Labels, want) {
		t.Errorf("hash table: got %q, want %q", s.Structures[2].Labels, want)
	}
	if want := []string{"up next", "front"}; !reflect.DeepEqual(s.PointerLabels, want) {
		t.Errorf("pointers: got %q, want %q", s.PointerLabels, want)
	}
	svg := render(s)
	checkSVG(t, svg)
	for text, want := range map[string]int{
		"Orders": 1, "Services": 1, "Waiting": 1, "Costs": 1, "up next": 1, "just added": 1, "alone": 1,
		"Order API": 2, "Postgres": 1, // inside and then above; and always above
		">api<": 0, ">l<": 0, ">p<": 0,
	} {
		if !strings.HasPrefix(text, ">") {
			text = ">" + text + "<"
		}
		if n := strings.Count(string(svg), text); n != want {
			t.Errorf("%s is drawn %d times, want %d", text, n, want)
		}
	}
}

// Text above a node must be clear of other nodes and of their text, and inside the drawing.
func TestLabelsHaveRoom(t *testing.T) {
	for _, src := range []string{labelled,
		"algorithm\nt: tree = {a \"alpha beta gamma\": 8, b \"bravo charlie delta\": 3, c \"charlie delta echo\": 10, d \"delta\": 1, e \"echo foxtrot\": 6, f \"foxtrot golf hotel\": 9}\nstep \"\" { set t{a}.left = t{e}; set t{b}.right = t{a} }",
		"algorithm\nl: list = {a \"a very long label for a node\": 1, b \"and another one\": 2, c \"last\": 3}\nstep \"\" { set l{c}.next = l{a} }",
		"algorithm\nh: hash[2] = [0: {1 \"one of many\": 2, 3 \"three of many\": 4}, 1: {5 \"five of many\": 6}]\np: pointer at h{1}\nstep \"\" { set h{1}.next = h{5} }",
		"algorithm\ng: graph = {a \"A long label on the left\": 1, b \"Another long one\": 2, c \"C\", a-b, b-c}\nlayout g map { a b c }\nstep \"\" { set g{c} = 3 }",
	} {
		s := mustParse(t, src)
		checkSVG(t, render(s))
		l := newLayout(s)
		for a := range s.Structures {
			for k, f := range s.Frames {
				for i := range s.Structures[a].Nodes {
					if !l.notes(a, k, i) {
						continue
					}
					text := l.labelBox(a, k, i).plus(l.pos[a][k][i])
					if text.left < 0 || text.right > l.width || text.top < 0 {
						t.Errorf("%q leaves the drawing in frame %d: %+v", l.above(a, i), k, text)
					}
					for j, p := range l.pos[a][k] {
						if i == j || !f.alive(a, j) {
							continue
						}
						if text.near(box{p.x, p.y, p.x + l.cellWidth(Cell{a, j}), p.y + cellH}, 0) || l.notes(a, k, j) && text.near(l.labelBox(a, k, j).plus(p), 0) {
							t.Errorf("%q touches node %s in frame %d", l.above(a, i), s.Structures[a].Nodes[j], k)
						}
					}
				}
			}
		}
	}
}

// The text above a graph's node must not hide the arrowheads that end there.
func TestGraphLabelsAvoidArrowheads(t *testing.T) {
	s := mustParse(t, "algorithm\ng: graph = {top \"The top\": 1, low \"Postgres\": 2, left: 3, top->low, left->low}\n"+
		"layout g map {\n top . .\n . . low\n left . .\n}\nstep \"\" { layout g map {\n . . top\n low . .\n . . left\n} }")
	l := newLayout(s)
	for k := range s.Frames {
		line, _ := l.edgeLine(0, k, 0)
		text := l.labelBox(0, k, 1).plus(l.pos[0][k][1])
		if end := line[3]; end.x > text.left && end.x < text.right && end.y > text.top && end.y < text.bottom {
			t.Errorf("frame %d: the arrowhead at %v is under %+v", k, end, text)
		}
	}
	if a, b := l.sides[0][0][1], l.sides[0][1][1]; a != 1 || b != -1 {
		t.Errorf("the text should be away from where the edge comes from: got sides %v and %v", a, b)
	}
}

func TestLabelErrors(t *testing.T) {
	const start = "algorithm\na: array = [1]\nl: list = {x: 1}\ng: graph = {A, B}\n"
	for src, want := range map[string]string{
		`b: array "B" = [1]`:             `5:10: a label comes before the colon, as in b "B": array`,
		`b "B" array = [1]`:              `5:7: expected ":" and a type, as in b "B": array; found "array"`,
		`b "": array = [1]`:              "5:3: a label needs some text: without one, leave it out",
		`m: list = {c " ": 1}`:           "5:14: a label needs some text: without one, leave it out",
		`h: graph = {A "x"-B}`:           `5:15: an edge does not label its nodes: list this one by itself too, as in {A "x", A-B}`,
		`step "" { highlight l{x "X"} }`: "5:25: a label is given only once, where the node is declared: steps use the name alone",
		`step "" { new g{C "C"-A} }`:     `5:22: expected "}", found "-"`,
		`m: list = {c "one", d: 2}`:      "5:12: a node in a list needs a value, as in c: 9",
	} {
		if _, err := Parse(start + src); err == nil || err.Error() != want {
			t.Errorf("%s\ngot  %v\nwant %s", src, err, want)
		}
	}
}

// A label that shows nothing is a mistake in every mode.
func TestBlankLabels(t *testing.T) {
	for _, src := range []string{
		"algorithm\nA \"\": array = [1]", "system\nA \"\": service", "system\nA \" \": message { a: 1 }", "flowchart\nA \"\": process",
		"algorithm\nA \"\": graph = {b}", "algorithm\nA \"\": pointer at _",
	} {
		const want = "2:3: a label needs some text: without one, leave it out"
		if _, err := Parse(src + "\nstep \"x\" { mark A }"); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: got %v", src, err)
		}
	}
	for _, src := range []string{`g: graph = {A ""}`, `t: tree = {a "": 1}`, `h: hash[1] = [0: {a ""}]`} {
		col := strings.Index(src, `""`) + 1
		want := fmt.Sprintf("2:%d: a label needs some text", col)
		if _, err := Parse("algorithm\n" + src); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", src, err, want)
		}
	}
	for _, node := range []string{`g{B ""}`, `l{b ""} = 1`} {
		src := "algorithm\ng: graph = {A}\nl: list = {a: 1}\nstep \"x\" { new " + node + " }"
		if _, err := Parse(src); err == nil || !strings.HasPrefix(err.Error(), "4:20: a label needs some text") {
			t.Errorf("new %s: got %v", node, err)
		}
	}
}

func TestRecordedLabelsMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2})
	a.SetLabel("Numbers")
	l := NewList(r, "l", []int{3})
	l.SetLabel("Orders")
	l.Head().SetLabel("oldest")
	h := NewHash[int, int](r, "h", 1)
	h.SetLabel("Table")
	g := NewGraph(r, "g", `api "Order API", db, api->db`)
	g.SetLabel("Services")
	g.Node("db").SetLabel("Postgres")
	a.Pointer("i", 0).SetLabel("here")
	l.Pointer("p", l.Head()).SetLabel("next")
	r.Step("Add")
	n := l.New(4)
	n.SetLabel("newest")
	h.New(5, 6).SetLabel("five")
	g.AddNode("log").SetLabel("Log")
	want := mustParse(t, `algorithm
		a "Numbers": array = [1, 2]
		l "Orders": list = {n1 "oldest": 3}
		h "Table": hash[1]
		g "Services": graph = {api "Order API", db "Postgres", api->db}
		i "here": pointer at a[0]
		p "next": pointer at l{n1}
		step "Add" { new l{n2 "newest"} = 4; new h{5 "five"} = 6; new g{log "Log"} }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("recorded %+v\nwant     %+v", r.Scene(), want)
	}
	plain := mustParse(t, `algorithm
		a: array = [1, 2]
		l: list = {x: 3}
		g "Other": graph = {api "Something else", db, api->db}
		step "Add" { new l{y} = 4; new g{log "Logbook"} }`)
	if err := Check(plain, r.Scene()); err != nil {
		t.Errorf("the checker should ignore labels: %v", err)
	}
	for name, late := range map[string]func(){
		"a structure": func() { a.SetLabel("late") },
		"a node":      func() { l.Head().SetLabel("late") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: a label should not change in a step", name)
				}
			}()
			late()
		}()
	}
}

// A graph's node that stands in another structure shows its label there too.
func TestCopiedNodesShowTheirLabel(t *testing.T) {
	r := NewAlgorithm("")
	g := NewGraph(r, "g", `api "Order API"`)
	q := NewQueue[*GraphNode](r, "q", nil)
	g.Node("api").Show(3)
	r.Step("x")
	q.Push(g.Node("api"))
	if n := strings.Count(string(render(r.Scene())), ">Order API<"); n != 2 {
		t.Errorf("drawn %d times, want above the node and in the queue", n)
	}
	s := mustParse(t, "algorithm\ng: graph = {api \"Order API\"}\nq: queue = []\nstep \"x\" { push q g{api} }")
	if n := strings.Count(string(render(s)), ">Order API<"); n != 2 {
		t.Errorf("copied in the notation: drawn %d times, want 2", n)
	}
}
