package koreograf

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

const inspected = `system
A: service
B "Rows": database { rows: 41 }
C: service
M "INSERT": message { "Content-Type": "json"; status: "new" }
P: message
L: inspector
K: inspector
A -> B
B -> C
`

func TestInspectorSteps(t *testing.T) {
	s := mustParse(t, inspected+`mark B.rows blue
		step "1" { inspect M via L; send M from A to B }
		step "2" { highlight M.status; set M.status = "saved" }
		step "3" { inspect B via L; inspect M via K; set B.rows = 42; send M from B to C }
		step "4" { close L; send P from B to C }`)
	b, m := s.structure("B"), s.structure("M")
	if !reflect.DeepEqual(s.Structures[m].Nodes, []string{"Content-Type", "status"}) || s.Structures[m].Kind != KindProperties {
		t.Errorf("properties %+v", s.Structures[m])
	}
	for k, want := range [][]int{{none, none}, {m, none}, {m, none}, {b, m}, {none, m}} {
		if got := s.Frames[k].Inspects; !reflect.DeepEqual(got, want) {
			t.Errorf("step %d: the inspectors show %v, want %v", k, got, want)
		}
	}
	value := func(k, a, i int) string { return s.Values[s.Frames[k].Order[a][i]] }
	if value(1, m, 1) != "new" || value(2, m, 1) != "saved" || value(2, b, 0) != "41" || value(4, b, 0) != "42" {
		t.Error("a property should change in its own step, and stay changed")
	}
	if f := s.Frames[2]; !f.Highlight[f.Order[m][1]] {
		t.Error("the highlight should pass to the new value")
	}
	if f := s.Frames[4]; f.Marked[f.Order[b][0]] != Blue {
		t.Error("the mark should pass to the new value")
	}
	if one, three := s.Frames[1].Sends[0].Message, s.Frames[3].Sends[0].Message; one != three || s.Messages[one] != (Message{"M", "INSERT"}) {
		t.Error("a declared message should be the same one each time")
	}
	if p := s.Messages[s.Frames[4].Sends[0].Message]; p.Text != "P" {
		t.Errorf("a message without a label shows %q, want its name", p.Text)
	}
	svg := Render(s)
	checkSVG(t, svg)
	// One line for each trip of M that is watched, and one for B.
	if n := bytes.Count(svg, []byte(`class="tether"`)); n != 3 {
		t.Errorf("%d lines from inspectors, want 3", n)
	}
	if n := bytes.Count(svg, []byte(`class="inspector"`)); n != 2 {
		t.Errorf("%d windows, want 2", n)
	}
}

// Space is kept only for inspectors that open.
func TestUnusedInspector(t *testing.T) {
	const step = `step "x" { send M from A to B }`
	with, without := mustParse(t, inspected+step), mustParse(t, strings.Replace(inspected, "L: inspector\nK: inspector\n", "", 1)+step)
	if a, b := newLayout(with), newLayout(without); a.width != b.width || a.height != b.height || len(a.windows) > 0 {
		t.Error("an inspector that never opens should take no space")
	}
}

// What was already on screen needs no time to read.
func TestInspectorsAreHeldForReading(t *testing.T) {
	s := mustParse(t, `system
		A: service { one: "aaaaaaaaaaaaaaaaaaaa"; two: "bbbbbbbbbbbbbbbbbbbb" }
		L: inspector
		step "" { inspect A via L }
		step "" {}
		step "" { set A.one = "cccccccccccccccccccccccccccccc" }`)
	if a, b, c := s.holdOf(1), s.holdOf(2), s.holdOf(3); math.Abs(a-2.3) > 1e-9 || b != hold || c != 1.5 {
		t.Errorf("held for %v, %v and %v seconds, want 2.3, %v and 1.5", a, b, c, hold)
	}
}

func TestInspectorErrors(t *testing.T) {
	lines := strings.Count(inspected, "\n")
	for _, c := range []struct {
		src, msg string
		col      int
	}{
		{`A: message`, "already declared", 1},
		{`M: service`, "already declared", 1},
		{`L: service`, "already declared", 1},
		{`D: service {}`, "no properties here", 12},
		{`D: service { a: b }`, "text goes in quotes", 17},
		{`D: service { a: 1, b: 2 }`, "separate properties", 18},
		{`D: service { a: 1; a: 2 }`, "already has a property", 20},
		{`D: service { a "b" }`, `expected ":"`, 16},
		{`D: service { a: "` + strings.Repeat("x", 40) + `" }`, "41 letters, and 40 fit", 17},
		{`A -> M`, "M is a message, not a component", 6},
		{`mark M`, "M is a message: name one of its properties", 6},
		{`mark L`, "L is an inspector, not a component", 6},
		{`mark M.x`, "no property called x: it has Content-Type, status", 8},
		{`mark A.x`, "A has no properties", 6},
		{`step "x" { send N from A to B }`, "no message called N", 17},
		{`step "x" { send L from A to B }`, "no message called L", 17},
		{`step "x" { set M.status "a" }`, `expected "="`, 25},
		{`step "x" { set M = "a" }`, `expected "."`, 18},
		{`step "x" { inspect Q via L }`, "name of a component or message", 20},
		{`step "x" { inspect L via K }`, "nothing inside it", 20},
		{`step "x" { inspect A via L }`, "A has no properties", 20},
		{`step "x" { inspect B }`, "expected via", 22},
		{`step "x" { inspect B via A }`, "name of an inspector", 26},
		{`step "x" { inspect M via L }`, "not been sent yet", 20},
		{`step "x" { close L }`, "L is not open", 18},
	} {
		_, err := Parse(inspected + c.src)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: got error %v", c.src, err)
		} else if !strings.Contains(e.Msg, c.msg) || e.Line != lines+1 || e.Col != c.col {
			t.Errorf("%q: got %v, want column %d ... %s", c.src, e, c.col, c.msg)
		}
	}
	if _, err := Parse(inspected + "step \"x\" {}\nN: message"); err == nil || !strings.Contains(err.Error(), "before the first step") {
		t.Errorf("a late message: got %v", err)
	}
}

func TestInspectorEscapesText(t *testing.T) {
	svg := Render(mustParse(t, `system
		A "<i>": service { "<b>": "</text>" }
		L: inspector
		step "x" { inspect A via L }`))
	checkSVG(t, svg)
	if bytes.Contains(svg, []byte("<b>")) || bytes.Contains(svg, []byte("<i>")) {
		t.Error("text is not escaped")
	}
}
