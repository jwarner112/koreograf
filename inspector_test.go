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
R: message { a: 1; h { a: 2; b: 3 }; "i j" { c: 4 } }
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
	svg := render(s)
	checkSVG(t, svg)
	// One line for each trip of M that is watched, and one for B.
	if n := bytes.Count(svg, []byte(`class="tether"`)); n != 3 {
		t.Errorf("%d lines from inspectors, want 3", n)
	}
	if n := bytes.Count(svg, []byte(`class="inspector"`)); n != 2 {
		t.Errorf("%d windows, want 2", n)
	}
}

func TestSections(t *testing.T) {
	s := mustParse(t, inspected+`mark R.h blue
		step "1" { send R from A to B; inspect R via L; highlight R."i j" }
		step "2" { set R.h.a = 5; unmark R.h.b }`)
	r := s.structure("R")
	st := s.Structures[r]
	if !reflect.DeepEqual(st.Nodes, []string{"a", "a", "b", "c"}) || !reflect.DeepEqual(st.Sections, []string{"", "h", "h", "i j"}) {
		t.Errorf("properties %q in sections %q", st.Nodes, st.Sections)
	}
	if s.Structures[s.structure("M")].Sections != nil {
		t.Error("a message without sections should have none")
	}
	look := func(k int) (values []string, marked, lit []bool) {
		f := s.Frames[k]
		for _, id := range f.Order[r] {
			values, marked, lit = append(values, s.Values[id]), append(marked, f.Marked[id] == Blue), append(lit, f.Highlight[id])
		}
		return values, marked, lit
	}
	if v, marked, lit := look(1); !reflect.DeepEqual(v, []string{"1", "2", "3", "4"}) ||
		!reflect.DeepEqual(marked, []bool{false, true, true, false}) || !reflect.DeepEqual(lit, []bool{false, false, false, true}) {
		t.Errorf("a whole section: %v, marked %v, highlighted %v", v, marked, lit)
	}
	if v, marked, _ := look(2); !reflect.DeepEqual(v, []string{"1", "5", "3", "4"}) || !reflect.DeepEqual(marked, []bool{false, true, false, false}) {
		t.Errorf("one property in a section: %v, marked %v", v, marked)
	}
	for i, want := range []int{0, 2, 3, 5} {
		if got := st.rowOf(i); got != want {
			t.Errorf("property %d is in row %d, want %d", i, got, want)
		}
	}
	svg := render(s)
	checkSVG(t, svg)
	if n := bytes.Count(svg, []byte(`class="section"`)); n != 2 {
		t.Errorf("%d names of sections, want 2", n)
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
		{`D: service { a: 1; a { b: 1 } }`, `already has a property called "a"`, 20},
		{`D: service { a { b: 1 }; a { c: 1 } }`, `already has a section called "a"`, 26},
		{`D: service { a { b: 1; b: 2 } }`, `a already has a property called "b"`, 24},
		{`D: service { a { b: 1 }; c: 1 }`, "put c before the section a", 26},
		{`D: service { a { b: 1 }; c }`, `expected ":"`, 28},
		{`D: service { a { b { c: 1 } } }`, "a section cannot be inside another", 18},
		{`D: service { a { b: { c: 1 } } }`, "only one level deep", 21},
		{`D: service { a: { b: 1 } }`, "a section has no colon: write a { ... }", 17},
		{`D: service { a {} }`, "a has no properties here", 16},
		{`D: service { "" { b: 1 } }`, "a section needs a name", 14},
		{`D: service { a { b: "` + strings.Repeat("x", 40) + `" } }`, "41 letters, and 40 fit", 21},
		{`mark R.b`, "b is in a section: write R.h.b", 8},
		{`mark R.x`, "no property called x: it has a, h, i j", 8},
		{`mark R.x.b`, "no section called x", 8},
		{`mark R.a.b`, "a is a property, not a section", 8},
		{`mark R.h.x`, "h has no property called x: it has a, b", 10},
		{`mark R.h.`, "expected the name of a property in h", 10},
		{`mark R.h.a.b`, "only one level deep", 11},
		{`step "x" { set R.h = 1 }`, "h is a section: name one of its properties, as in R.h.a", 18},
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
	svg := render(mustParse(t, `system
		A "<i>": service { "<b>": "</text>" }
		L: inspector
		step "x" { inspect A via L }`))
	checkSVG(t, svg)
	if bytes.Contains(svg, []byte("<b>")) || bytes.Contains(svg, []byte("<i>")) {
		t.Error("text is not escaped")
	}
}

// Several windows go above or below a wide system, whichever is nearer to what they show, and their
// lines then pass behind nothing.
func TestWindowsNearWhatTheyShow(t *testing.T) {
	const system = `system
		A: service
		B: service { x: 1 }
		C: service
		D: service
		E: service { x: 1 }
		F: service
		M "hi": message { x: 1 }
		High: inspector
		Low: inspector
		A <-> B
		B <-> C
		B <-> E
		layout map {
			A B C
			D E F
		}
		`
	s := mustParse(t, system+`step "x" { send M from A to B; inspect M via High; inspect E via Low }
		step "y" { inspect B via High }`)
	checkSVG(t, render(s))
	l := newLayout(s)
	high, low := l.windows[0], l.windows[1]
	if !high.above || low.above {
		t.Fatalf("above: %v and %v, want the first only", high.above, low.above)
	}
	cells := l.pos[0][0]
	if high.at.y < margin || high.at.y+high.h > cells[1].y || low.at.y < cells[4].y+cellH || low.at.y+low.h > l.height {
		t.Error("a window is cut off, or covers the system")
	}
	for _, c := range []struct {
		w    window
		node int
	}{{high, 1}, {low, 4}} {
		line := l.tether(c.w, cells[c.node].plus(point{l.widths[c.node] / 2, cellH / 2}), l.widths[c.node], cellH)
		for i := range cells {
			if l.under(line, 0, Cell{0, i}) {
				t.Errorf("the line to %s passes behind %s", s.Structures[0].Nodes[c.node], s.Structures[0].Nodes[i])
			}
		}
	}
	if one := newLayout(mustParse(t, system+`step "x" { inspect B via High }`)); one.windows[0].above {
		t.Error("a single window should stay below")
	}
}
