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

func TestSystemSteps(t *testing.T) {
	s := mustParse(t, `system "T"
		A "The A": service
		step: queue
		A - step: "TLS"
		step "one" { send "hi" from A to step; send "ok" from step to A; mark A red; highlight from A to step }
		step "two" {}`)
	if s.Mode != ModeSystem || s.Title != "T" {
		t.Errorf("mode %q, title %q", s.Mode, s.Title)
	}
	if got := s.Structures[0].Shapes; !reflect.DeepEqual(got, []ComponentShape{ShapeService, ShapeQueue}) {
		t.Errorf("shapes %v", got)
	}
	if !reflect.DeepEqual(s.Values, []string{"The A", "step"}) || !reflect.DeepEqual(s.Messages, []Message{{"", "hi"}, {"", "ok"}}) {
		t.Errorf("labels %q, messages %q", s.Values, s.Messages)
	}
	one, two := s.Frames[1], s.Frames[2]
	if want := []Send{{0, 0, false}, {1, 0, true}}; !reflect.DeepEqual(one.Sends, want) {
		t.Errorf("sends %v, want %v", one.Sends, want)
	}
	if len(two.Sends) != 0 {
		t.Error("messages should last one step")
	}
	if !one.Edges[0][0].Highlight || two.Edges[0][0].Highlight || two.Marked[0] != Red {
		t.Error("highlights should last one step, and marks longer")
	}
	checkSVG(t, Render(s))
}

func TestTwoWayLines(t *testing.T) {
	s := mustParse(t, `system
		A: service
		B: service
		C: service
		A <-> B: "TLS"
		B -> C
		step "x" { send "one" from A to B; send "two" from B to A; mark from B to A; highlight from A to B }`)
	if want := []Edge{{From: 0, To: 1, Both: true}, {From: 1, To: 2, Directed: true}}; !reflect.DeepEqual(s.Structures[0].Edges, want) {
		t.Errorf("edges %v", s.Structures[0].Edges)
	}
	f := s.Frames[1]
	if want := []Send{{0, 0, false}, {1, 0, true}}; !reflect.DeepEqual(f.Sends, want) || f.Edges[0][0].Marked != Teal || !f.Edges[0][0].Highlight {
		t.Errorf("sends %v, line %v", f.Sends, f.Edges[0][0])
	}
	svg := Render(s)
	checkSVG(t, svg)
	if starts, ends := bytes.Count(svg, []byte("marker-start=")), bytes.Count(svg, []byte("marker-end=")); starts != 1 || ends != 2 {
		t.Errorf("%d lines start with an arrowhead and %d end with one, want 1 and 2", starts, ends)
	}
	for src, col := range map[string]int{"algorithm\ng: graph = {A<->B}": 14, "algorithm\ng: graph = {A-B}; step \"x\" { mark g{A<->B} }": 38} {
		var e *Error
		if _, err := Parse(src); !errors.As(err, &e) || !strings.Contains(e.Msg, "only for a system") || e.Line != 2 || e.Col != col {
			t.Errorf("%q: got %v", src, err)
		}
	}
}

func TestSystemErrors(t *testing.T) {
	const start = "system\nA: service\nB: queue\nC: person\nA -> B\n"
	for _, c := range []struct {
		src, msg  string
		line, col int
	}{
		{"system", "nothing to draw", 1, 7},
		{"system\nA: servce", "expected service, database, queue, person, message, inspector or group", 2, 4},
		{"system\nA: service\nA: queue", "already declared", 3, 1},
		{"system\narray a = [1]", "expected a component", 2, 1},
		{"system\nA: service\nA -> B", "no component called B", 3, 6},
		{"system\nA: service\nA -> A", "two different", 3, 1},
		{start + "B -> C -> A", "expected end of line", 6, 8},
		{start + "A - B", "already joined", 6, 1},
		{start + "A <-> B", "already joined", 6, 1},
		{start + "B <-> C\nmark B-C", `name one with "from" and "to"`, 7, 7},
		{start + `mark A<->B`, `name one with "from" and "to"`, 6, 7},
		{start + `step "x" { send A<->B "hi" }`, `name one with "from" and "to", as in send "hi" from A to B`, 6, 18},
		{start + "layout map { A B C X }", "no component called X", 6, 20},
		{start + "layout map { A B }", "C has no position", 6, 1},
		{start + `step "x" { send "hi" from A to C }`, "no line joins A and C", 6, 27},
		{start + `step "x" { send "hi" from A to D }`, "no component called D", 6, 32},
		{start + `step "x" { send "hi" from A->B }`, `expected "to"`, 6, 28},
		{start + `step "x" { send Order from A to B }`, "message in quotes", 6, 17},
		{start + `step "x" { send from A to B Order }`, "message in quotes", 6, 29},
		{start + `step "x" { send Order from A to D }`, "no message called Order", 6, 17},
		{start + `step "x" { send from A to D Order }`, "no component called D", 6, 27},
		{start + `step "x" { send from A to B }`, "expected the message", 6, 29},
		{start + `step "x" { highlight from B to A }`, "no line from B to A, only one from A to B", 6, 27},
		{start + `step "x" { highlight A to B }`, `expected "from", as in highlight from A to B, found "A"`, 6, 22},
		{start + `step "x" { highlight from A B }`, `expected "to", as in highlight from A to B, found "B"`, 6, 29},
		{start + `step "x" { highlight from A->B }`, `expected "to"`, 6, 28},
		{start + `step "x" { swap A, B }`, "unknown action", 6, 12},
		{start + "step \"x\" {}\nD: service", "before the first step", 7, 1},
		{start + "step \"x\" {}\nB -> C", "before the first step", 7, 1},
	} {
		_, err := Parse(c.src)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: got error %v", c.src, err)
			continue
		}
		if !strings.Contains(e.Msg, c.msg) || e.Line != c.line || e.Col != c.col {
			t.Errorf("%q: got %v, want %d:%d ... %s", c.src, e, c.line, c.col, c.msg)
		}
	}
}

func TestTopToBottom(t *testing.T) {
	for _, c := range []struct {
		name  string
		shape Shape
		want  []Point
	}{
		{"a branch that rejoins comes after its longest side",
			Shape{Nodes: []string{"A", "B", "C", "D"}, Edges: []Edge{{From: 0, To: 1, Directed: true}, {From: 1, To: 2, Directed: true}, {From: 0, To: 3, Directed: true}, {From: 2, To: 3, Directed: true}}},
			[]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}},
		{"a loop back is ignored",
			Shape{Nodes: []string{"A", "B", "C"}, Edges: []Edge{{From: 0, To: 1, Directed: true}, {From: 1, To: 2, Directed: true}, {From: 2, To: 0, Directed: true}}},
			[]Point{{0, 0}, {0, 1}, {0, 2}}},
		{"siblings spread out evenly, and what follows is straight under",
			Shape{Nodes: []string{"A", "B", "C", "D"}, Edges: []Edge{{From: 0, To: 1, Directed: true}, {From: 0, To: 2, Directed: true}, {From: 2, To: 3, Directed: true}}},
			[]Point{{0, 0}, {-0.5, 1}, {0.5, 1}, {0.5, 2}}},
		{"separate parts do not overlap",
			Shape{Nodes: []string{"A", "B", "C"}},
			[]Point{{-1, 0}, {0, 0}, {1, 0}}},
	} {
		got, err := topToBottom(c.shape)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, %v, want %v", c.name, got, err, c.want)
		}
	}
}

// Messages must rest where they can be read: inside the drawing, and clear of
// components and of each other.
func TestMessagesRestInTheOpen(t *testing.T) {
	order, err := os.ReadFile("examples/placing-an-order/placing-an-order.kgf")
	if err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"the example":    string(order),
		"both ways":      "system\nA: service\nB: service\nA -> B\nB -> A\nstep \"\" { send \"a long request\" from A to B; send \"a long reply\" from B to A }",
		"one line":       "system\nA: service\nB: service\nA - B\nstep \"\" { send \"a long request\" from A to B; send \"a long reply\" from B to A }",
		"wide":           "system\nA: service\nB: service\nC: database\nA -> B: \"TLS\"\nB -> C\nlayout map { A B C }\nstep \"\" { send \"a long request\" from A to B; send \"INSERT\" from B to C }",
		"vertical":       "system\nA: service\nB: service\nA <-> B: \"TLS\"\nlayout map {\nA\nB\n}\nstep \"\" { send from A to B \"a message wider than its component\"; send \"ok\" from B to A }",
		"windows beside": inspected + "step \"\" { send M from A to B; inspect M via L; inspect B via K }",
		"windows below":  inspected + "layout map { A B C }\nstep \"\" { send M from A to B; inspect M via L; inspect B via K }",
		"fan in":         "system\nA: person\nB: person\nC: person\nD: database\nA -> D\nB -> D\nC -> D\nstep \"\" { send \"write one\" from A to D; send \"write two\" from B to D; send \"write three\" from C to D }",
	} {
		s := mustParse(t, src)
		l := newLayout(s)
		type box struct{ x, y, w, h float64 } // a centre and a size
		apart := func(a, b box) bool {
			return math.Abs(a.x-b.x) >= (a.w+b.w)/2 || math.Abs(a.y-b.y) >= (a.h+b.h)/2
		}
		for k, f := range s.Frames {
			var boxes []box
			for i, p := range l.pos[0][k] {
				boxes = append(boxes, box{p.x + l.widths[i]/2, p.y + cellH/2, l.widths[i], cellH})
			}
			for i, m := range f.Sends {
				at := l.routes[k][i].to
				boxes = append(boxes, box{at.x, at.y, messageW(s.Messages[m.Message].Text), messageH})
			}
			for i, m := range f.Sends {
				at, e := l.routes[k][i], l.s.Structures[0].Edges[m.Edge]
				start := box{at.from.x, at.from.y, messageW(s.Messages[m.Message].Text), messageH}
				if from := boxes[e.From+e.To-m.arrives(e)]; !apart(start, from) {
					t.Errorf("%s, step %d: %v starts behind its sender %v", name, k, start, from)
				}
				if far := math.Hypot(at.after[3].x-at.to.x, at.after[3].y-at.to.y); far > 0.01 {
					t.Errorf("%s, step %d: the trail ends %v from the message", name, k, far)
				}
				if trip := math.Hypot(at.to.x-at.from.x, at.to.y-at.from.y); len(f.Sends) == 1 && trip < 40 {
					t.Errorf("%s, step %d: a trip of %v is too short to follow", name, k, trip)
				}
			}
			for _, w := range l.windows {
				boxes = append(boxes, box{w.at.x + w.w/2, w.at.y + w.h/2, w.w, w.h})
			}
			for i, b := range boxes {
				if b.x < b.w/2 || b.y < b.h/2 || b.x+b.w/2 > l.width || b.y+b.h/2 > l.height {
					t.Errorf("%s, step %d: %v is outside the %v by %v drawing", name, k, b, l.width, l.height)
				}
				for _, other := range boxes[:i] {
					if !apart(b, other) {
						t.Errorf("%s, step %d: %v covers %v", name, k, b, other)
					}
				}
			}
		}
		checkSVG(t, Render(s))
	}
}

func TestSystemStepsAreHeldForReading(t *testing.T) {
	long := strings.Repeat("long ", 12)
	s := mustParse(t, "system\nA: service\nstep \"short\" {}\nstep \""+long+"\" {}\nstep \""+strings.Repeat(long, 9)+"\" {}")
	if a, b, c := s.holdOf(1), s.holdOf(2), s.holdOf(3); a != hold || b != 3 || c != 4 {
		t.Errorf("held for %v, %v and %v seconds, want %v, 3 and 4", a, b, c, hold)
	}
}

func TestSystemsHaveNoCheck(t *testing.T) {
	s := mustParse(t, "system\nA: service")
	if err := Check(s, s); err == nil || !strings.Contains(err.Error(), "only an algorithm") {
		t.Errorf("got %v", err)
	}
}

func TestSystemEscapesText(t *testing.T) {
	svg := Render(mustParse(t, `system
		A "<b>": service
		B: service
		A -> B: "</text>"
		step "x" { send "]]><script>" from A to B }`))
	checkSVG(t, svg)
	if n := bytes.Count(svg, []byte("<script>")); n != 1 {
		t.Errorf("got %d script tags, want only the player", n)
	}
}

// A line with an arrow is only used in its direction, and any other from either end.
func TestMessagesFollowTheArrow(t *testing.T) {
	const parts = "system\nA: service\nB: service\n"
	for joint, back := range map[string]bool{
		"-": true, "==": true, "--": true, "..": true, "<->": true, "<=>": true, "<-->": true, "<..>": true,
		"->": false, "=>": false, "-->": false, "..>": false, "-->>": false, "..>>": false,
	} {
		for _, action := range []string{`send "m"`, "mark"} {
			if _, err := Parse(parts + "A " + joint + " B\nstep \"x\" { " + action + " from A to B }"); err != nil {
				t.Errorf("%s along A %s B: %v", action, joint, err)
			}
			if _, err := Parse(parts + "A " + joint + " B\nstep \"x\" { " + action + " from B to A }"); (err == nil) != back {
				t.Errorf("%s back along A %s B: got %v, want it allowed: %v", action, joint, err, back)
			}
		}
	}
	for src, want := range map[string]string{
		"A -> B\nstep \"x\" { send \"m\" from B to A }":                                               "5:26: the line from A to B goes one way: use A <-> B if B replies",
		"A - B\nstep \"x\" { send \"1\" from A to B; send \"2\" from A to B }":                        "5:48: a message already goes from A to B in this step: send this one in a later step",
		"M: message\nA -> B\nstep \"x\" { send M from A to B; send from A to B M }":                   "6:42: a message already goes from A to B",
		"A - B\nstep \"x\" { send \"1\" from A to B; send \"2\" from B to A }":                        "",
		"A -> B\nB -> A\nstep \"x\" { send \"1\" from A to B; send \"2\" from B to A }":               "",
		"A -> B\nstep \"x\" { send \"1\" from A to B }\nstep \"y\" { send \"2\" from A to B }":        "",
		"C: queue\nM: message\nA -> B\nA -> C\nstep \"x\" { send M from A to B; send M from A to C }": "",
	} {
		_, err := Parse(parts + src)
		if want == "" && err != nil || want != "" && (err == nil || !strings.HasPrefix(err.Error(), want)) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}
