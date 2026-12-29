package koreograf

import (
	"bytes"
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestFlowchartVisits(t *testing.T) {
	s := mustParse(t, `flowchart "T"
		A "The A": terminal
		visit: decision
		A -> visit: "go"
		visit -> A
		step "one" { visit A }
		step "two" { visit visit; mark from A to visit red; highlight visit }
		step "three" {}
		step "four" { visit A }`)
	if s.Mode != ModeFlowchart || s.Title != "T" || !reflect.DeepEqual(s.Values, []string{"The A", "visit"}) {
		t.Errorf("mode %q, title %q, labels %q", s.Mode, s.Title, s.Values)
	}
	if got := s.Structures[0].Shapes; !reflect.DeepEqual(got, []ComponentShape{ShapeTerminal, ShapeDecision}) {
		t.Errorf("shapes %v", got)
	}
	for k, want := range [][2]int{{none, none}, {0, none}, {1, 0}, {1, none}, {0, 1}} {
		if f := s.Frames[k]; f.At != want[0] || f.Via != want[1] {
			t.Errorf("step %d: at %d by way of %d, want %v", k, f.At, f.Via, want)
		}
	}
	svg := render(s)
	checkSVG(t, svg)
	for class, want := range map[string]int{"current": 2, "visited": 2, "walked": 2, "trail": 2} {
		if n := bytes.Count(svg, []byte(`class="`+class+`"`)); n != want {
			t.Errorf("%d elements have the class %s, want %d", n, class, want)
		}
	}
}

func TestFlowchartErrors(t *testing.T) {
	const start = "flowchart\nA: terminal\nB: decision\nC: process\nD: process\nA -> B\nB -> C\nB -> D\n"
	for _, c := range []struct{ src, want string }{
		{"flowchart", "1:10: nothing to draw: declare a box first, as in Start: terminal"},
		{"flowchart\nA: service", `2:4: expected terminal, process, decision, input or output, found "service"`},
		{"flowchart\nA: process\nA -> B", "3:6: there is no box called B: declare it first, as in B: process"},
		{start + "A -> B", "9:1: a line already leads from A to B: label both, to tell them apart"},
		{start + "A -> B: \"x\"", "9:1: a line already leads from A to B: label both, to tell them apart"},
		{start + "C -> D: \"x\"\nC -> D: \"x\"", `10:1: a line labelled "x" already leads from C to D`},
		{start + "C -> D: \"x\"\nC -> D: \"y\"\nstep \"x\" { visit C }\nstep \"y\" { visit D }", `12:18: more than one line leads from C to D: say which, as in visit D: "x" (it can be "x" or "y")`},
		{start + "C -> D: \"x\"\nC -> D: \"y\"\nstep \"x\" { visit C }\nstep \"y\" { visit D: \"z\" }", `12:21: no line labelled "z" leads from C to D: the one there is labelled "x" or "y"`},
		{start + "step \"x\" { visit A }\nstep \"y\" { visit B: \"z\" }", `10:21: no line labelled "z" leads from A to B: the one there has no label`},
		{start + `step "x" { visit A: "z" }`, "9:21: no line leads to the first box that is visited, so leave out the label"},
		{start + `step "x" { visit A: }`, `9:21: expected a number, or text in quotes, found "}"`},
		{start + "A <-> C", `9:3: a flowchart's lines go one way, so use ->, with a second line for a way back; found "<->"`},
		{start + "mark A - B", `9:8: arrows only draw lines: name one with "from" and "to", as in highlight from A to B; found "-"`},
		{start + "A --> B: \"x\"", "9:1: lines from A to B are drawn as one, so give them all the same arrow"},
		{start + `step "x" { visit from A to B }`, "9:18: name only the box to visit, since the way there starts from the last one"},
		{start + "mark A to B", `9:6: expected "from", as in highlight from A to B, found "A"`},
		{start + "layout map { A B C }", "9:1: cannot lay out the flowchart: D has no position"},
		{start + `step "x" { visit A->B }`, "9:19: name only the box to visit, since the way there starts from the last one"},
		{start + `step "x" { visit E }`, "9:18: there is no box called E: declare it first, as in E: process"},
		{start + `step "x" { send "hi" from A to B }`, `9:12: unknown action "send" (want visit, highlight, mark or unmark)`},
		{start + `step "x" { visit A; visit B }`, "9:27: a step can visit only one box: visit B in a step of its own"},
		{start + "step \"x\" { visit A }\nstep \"y\" { visit A }", "10:18: A is already being visited, and no line leads from it to itself"},
		{start + "step \"x\" { visit A }\nstep \"y\" { visit C }", "10:18: no line leads from A to C: from there you can visit B"},
		{start + "step \"x\" { visit B }\nstep \"y\" { visit A }", "10:18: no line leads from B to A: from there you can visit C or D"},
		{start + "step \"x\" { visit C }\nstep \"y\" { visit A }", "10:18: no line leads from C to A: no line leads anywhere from C"},
		// A mistake does not cause others, but does not hide them either.
		{start + "step \"x\" { visit A }\nstep \"y\" { visit C }\nstep \"z\" { visit D }",
			"10:18: no line leads from A to C: from there you can visit B\n11:18: no line leads from C to D: no line leads anywhere from C"},
		{start + "step \"x\" { visit A }\nstep \"y\" { visit E }\nstep \"z\" { visit C }\nstep \"w\" { visit A }",
			"10:18: there is no box called E: declare it first, as in E: process\n12:18: no line leads from C to A: no line leads anywhere from C"},
		{"flowchart\nA: process\nB: process\nA -> B C\nB -> ,\nstep \"x\" { visit B }\nstep \"y\" { visit A }",
			"4:8: expected end of line, found \"C\"\n5:6: expected the name of a box, found \",\""},
	} {
		_, err := Parse(c.src)
		var e Errors
		if !errors.As(err, &e) {
			t.Errorf("%q: got error %v", c.src, err)
			continue
		}
		if !strings.HasPrefix(e.Error(), c.want) || len(e) != 1+strings.Count(c.want, "\n") {
			t.Errorf("%q: got\n%v\nwant\n%s", c.src, e, c.want)
		}
	}
}

// Lines must be easy to follow: clear of every box but the two they join, and
// with labels that touch neither boxes nor each other.
func TestFlowchartLinesAreClear(t *testing.T) {
	example, err := os.ReadFile("examples/logging-in/logging-in.kgf")
	if err != nil {
		t.Fatal(err)
	}
	guide, err := os.ReadFile("docs/guide/cheat-sheet/flowchart-answers.kgf")
	if err != nil {
		t.Fatal(err)
	}
	const boxes = "flowchart\nA: terminal\nB \"Is it so?\": decision\nC: process\nD: input\nE: terminal\n"
	for name, c := range map[string]struct {
		src   string
		round int // how many lines are not straight
	}{
		"the example":     {string(example), 1},
		"the cheat sheet": {string(guide), 2},
		"a straight":      {boxes + "A -> B\nB -> C\nC -> D\nD -> E", 0},
		"skips two":       {boxes + "A -> B\nB -> C: \"no\"\nB -> E: \"yes\"\nC -> D\nD -> E", 1},
		"back by one":     {boxes + "A -> B\nB -> C: \"yes\"\nC -> B: \"again\"\nB -> D: \"no\"\nD -> E", 1},
		"nested loops":    {boxes + "A -> B\nB -> C: \"yes\"\nB -> E: \"no\"\nC -> D: \"yes\"\nD -> C: \"next\"\nC -> B: \"no\"", 2},
		"two loops":       {boxes + "A -> B\nB -> C\nC -> D\nD -> E\nD -> B: \"inner\"\nE -> A: \"outer\"", 2},
		"in a row":        {boxes + "A -> B\nB -> C\nC -> D\nD -> E\nE -> A: \"again\"\nlayout map { A B C D E }", 1},
		"to itself":       {boxes + "A -> B\nB -> B: \"not yet\"\nB -> B: \"busy\"\nB -> C: \"yes\"\nC -> D\nD -> E", 1},
		"itself in a row": {boxes + "A -> B\nB -> C\nB -> D\nB -> E\nD -> D: \"wait\"\nD -> D: \"again\"", 1},
		"shared labels":   {boxes + "A -> B\nB -> C: \"yes\"\nB -> D: \"no\"\nB -> D: \"maybe\"\nB -> A: \"unclear\"\nB -> A: \"unread\"\nC -> E", 1},
		"three branches":  {boxes + "A -> B\nB -> C: \"left\"\nB -> D: \"middle\"\nB -> E: \"right\"\nC -> A\nE -> A", 2},
	} {
		s := mustParse(t, c.src)
		l := newLayout(s)
		if len(l.detours) != c.round {
			t.Errorf("%s: %d lines go round, want %d", name, len(l.detours), c.round)
		}
		var labels []point
		var widths []float64
		for i, e := range s.Structures[0].Edges {
			line, _ := l.edgeLine(0, 0, i)
			for j := range l.pos[0][0] {
				if j != e.From && j != e.To && l.under(line, 0, Cell{0, j}) {
					t.Errorf("%s: line %d passes under box %d", name, i, j)
				}
			}
			for step := range 51 {
				if p := line.at(float64(step) / 50); p.x < 0 || p.y < 0 || p.x > l.width || p.y > l.height {
					t.Errorf("%s: line %d leaves the drawing at %v", name, i, p)
					break
				}
			}
			if text := s.Frames[0].Edges[0][i].Label; text != "" {
				for j := range s.Structures[0].Edges {
					other, _ := l.edgeLine(0, 0, j)
					for step := range 201 {
						p, q := other.at(float64(step)/200), l.weights[0][i]
						if j != i && math.Abs(p.x-q.x) < textWidth(text, 8.5)/2 && math.Abs(p.y-q.y) < 7 {
							t.Errorf("%s: line %d runs through the label %q", name, j, text)
							break
						}
					}
				}
				labels, widths = append(labels, l.weights[0][i]), append(widths, textWidth(text, labelRune))
			}
		}
		for i, p := range labels {
			for j, box := range l.pos[0][0] {
				if math.Abs(p.x-box.x-l.boxW(j)/2) < (widths[i]+l.boxW(j))/2 && math.Abs(p.y-box.y-cellH/2) < (14+cellH)/2 {
					t.Errorf("%s: label %d touches box %d", name, i, j)
				}
			}
			for j, q := range labels[:i] {
				if math.Abs(p.x-q.x) < (widths[i]+widths[j])/2 && math.Abs(p.y-q.y) < 14 {
					t.Errorf("%s: labels %d and %d touch", name, i, j)
				}
			}
		}
		checkSVG(t, render(s))
	}
}

// Lines end at the outline of each shape, not at the box around it.
func TestReach(t *testing.T) {
	l := newLayout(mustParse(t, "flowchart\nA: decision\nB: input"))
	d := math.Sqrt2 / 2
	for i, want := range [][3]float64{
		{l.boxW(0) / 2, cellH / 2, 1 / (d/(l.boxW(0)/2) + d/(cellH/2))},
		{l.boxW(1)/2 - slant/2, cellH / 2, (l.boxW(1)/2 - slant/2) / (1 + slant/cellH) / d}, // through its slanted side
	} {
		got := [3]float64{l.reach(i, 1, 0), l.reach(i, 0, -1), l.reach(i, d, d)}
		for k := range got {
			if math.Abs(got[k]-want[k]) > 0.001 {
				t.Errorf("box %d: got %v, want %v", i, got, want)
				break
			}
		}
	}
}

// Lines between the same two boxes are drawn as one, and a visit says which it takes.
func TestFlowchartAnswers(t *testing.T) {
	s := mustParse(t, `flowchart
		A: decision
		B: process
		A -> B: "no"
		A -> B: "maybe"
		B -> A
		A -> A: "<wait>"
		step "1" { visit A }
		step "2" { visit A }
		step "3" { visit B: "maybe" }
		step "4" { visit A }
		step "5" { visit B: "no"; mark from A to B red }`)
	st := s.Structures[0]
	if want := [][]string{{"no", "maybe"}, {""}, {"<wait>"}}; !reflect.DeepEqual(st.Answers, want) || len(st.Edges) != 3 {
		t.Errorf("answers %q on %d edges, want %q", st.Answers, len(st.Edges), want)
	}
	if got := s.Frames[0].Edges[0][0].Label; got != "no | maybe" {
		t.Errorf("label %q", got)
	}
	for k, want := range [][3]int{{none, none, none}, {0, none, none}, {0, 2, 0}, {1, 0, 1}, {0, 1, 0}, {1, 0, 0}} {
		if f := s.Frames[k]; f.At != want[0] || f.Via != want[1] || f.Answer != want[2] {
			t.Errorf("step %d: at %d by way of %d, answer %d, want %v", k, f.At, f.Via, f.Answer, want)
		}
	}
	svg := render(s)
	checkSVG(t, svg)
	for text, want := range map[string]int{
		`<text class="weight">no | maybe</text>`:                                          1,
		`<tspan class="unseen">no</tspan><tspan class="unseen"> | </tspan>maybe<animate`:  2, // on the way, and after
		`>no<tspan class="unseen"> | </tspan><tspan class="unseen">maybe</tspan><animate`: 2,
		`>&lt;wait&gt;<animate`: 2,
	} {
		if n := bytes.Count(svg, []byte(text)); n != want {
			t.Errorf("found %d of %s, want %d", n, text, want)
		}
	}
	if err := func() error {
		_, err := Parse("flowchart\nA: process\nA -> A\nstep \"\" { visit A }\nstep \"\" { visit A; visit A }")
		return err
	}(); err == nil || !strings.HasPrefix(err.Error(), "5:26: a step can visit only one box") {
		t.Errorf("two loops in a step: got %v", err)
	}
}

// A small loop needs space for its label, or both look crowded.
func TestLoopsHaveRoom(t *testing.T) {
	for _, label := range []string{"", "no", "no reply", "a much longer answer"} {
		for _, shape := range boxShapes {
			l := newLayout(mustParse(t, "flowchart\nA: "+string(shape)+"\nA -> A: \""+label+"\""))
			line, middle := l.edgeLine(0, 0, 0)
			high, low := math.Inf(1), math.Inf(-1)
			for i := range 101 {
				y := line.at(float64(i) / 100).y
				high, low = min(high, y), max(low, y)
			}
			if low-high < 48 || low-high > cellH+8 {
				t.Errorf("%s, %q: the loop is %v high", shape, label, low-high)
			}
			centre := l.pos[0][0][0].x + l.boxW(0)/2
			if gap := math.Abs(middle.x-centre) - l.boxW(0)/2 - textWidth(label, labelRune)/2; gap < besideBox {
				t.Errorf("%s, %q: the label is %v from its box", shape, label, gap)
			}
		}
	}
}
