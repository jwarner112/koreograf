package koreograf

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

const grouped = `system
	A: service
	B: service
	C: service
	Way "A rather long name for a way in": service
	Way <-> A
	Way <-> B
	Way <-> C
	Pods "The pods": group { A,
		B, C }
	layout map {
		.  Way .
		A  B   C
	}
	step "x" { send "hi" from Way to B }`

func TestGroups(t *testing.T) {
	s := mustParse(t, grouped)
	if want := []Group{{"Pods", "The pods", []int{0, 1, 2}}}; !reflect.DeepEqual(s.Groups, want) {
		t.Errorf("groups %v, want %v", s.Groups, want)
	}
	svg := render(s)
	checkSVG(t, svg)
	if !bytes.Contains(svg, []byte(">The pods</text>")) || bytes.Contains(svg, []byte(">Pods<")) {
		t.Error("the label should show instead of the name")
	}
	if group, line := bytes.Index(svg, []byte(`<g class="group"`)), bytes.Index(svg, []byte(`class="link"`)); group < 0 || line < group {
		t.Error("a group should be drawn behind the lines")
	}

	without := strings.Replace(grouped, "Pods \"The pods\": group { A,\n\t\tB, C }\n", "", 1)
	near, far := newSystemLayout(s), newSystemLayout(mustParse(t, without))
	gap := func(l *layout) float64 { return l.pos[0][0][1].x - l.pos[0][0][0].x - l.widths[0] }
	if gap(near) != groupGap || gap(far) <= systemGap {
		t.Errorf("the gap is %v in the group and %v without it", gap(near), gap(far))
	}
}

// Lines and their messages need as much room in a group as elsewhere.
func TestGroupsLeaveRoomForMessages(t *testing.T) {
	const src = "system\nA: service\nB: service\nA -> B\nlayout map { A B }\nstep \"x\" { send \"a long message\" from A to B }"
	want := newSystemLayout(mustParse(t, src))
	got := newSystemLayout(mustParse(t, strings.Replace(src, "layout", "G: group { A, B }\nlayout", 1)))
	apart := func(l *layout) float64 { return l.pos[0][0][1].x - l.pos[0][0][0].x }
	if apart(got) != apart(want) {
		t.Errorf("the components are %v apart, want %v", apart(got), apart(want))
	}
}

// Every box is inside the drawing and clear of everything outside its group, and its label is in it.
func TestGroupBoxes(t *testing.T) {
	const parts = "system\nA: service\nB: service\nC: service\nD: service\n"
	for name, src := range map[string]string{
		"a row":        parts + "G: group { A, B }\nH: group { C, D }\nlayout map { A B C D }",
		"rows":         parts + "G: group { A, B }\nH: group { C, D }\nlayout map {\nA B\nC D\n}",
		"a square":     parts + "G: group { A, B, C, D }\nlayout map {\nA B\nC D\n}",
		"long label":   parts + "G \"A very long label for one small component\": group { B }\nlayout map { A B C D }",
		"long over 2":  parts + "G \"A very long label for only two small components in one row\": group { B, C }\nlayout map { A B C D }",
		"uneven":       parts + "G: group { A, C, D }\nlayout map {\nB A .\n. C D\n}",
		"automatic":    parts + "A -> B\nA -> C\nA -> D\nG: group { B, D }",
		"not the grid": parts + "G: group { A, B }\nlayout at {A: 0 0, B: 1.5 0, C: 3 0.5, D: 0.5 2}",
	} {
		s := mustParse(t, src+"\nstep \"x\" { }")
		l := newSystemLayout(s)
		checkSVG(t, render(s))
		for g, b := range l.groups {
			if b.at.x < margin-0.01 || b.at.y < margin-0.01 || b.at.x+b.w > l.width-margin+0.01 || b.at.y+b.h > l.height {
				t.Errorf("%s: box %d is cut off", name, g)
			}
			if i := l.stranger(g); i != none {
				t.Errorf("%s: %s is in box %d", name, s.Structures[0].Nodes[i], g)
			}
			label := b.labelBox(s.Groups[g])
			if label.at.x < b.at.x || label.at.x+label.w > b.at.x+b.w || label.at.y < b.at.y || label.at.y+label.h > b.at.y+b.h {
				t.Errorf("%s: the label of box %d sticks out", name, g)
			}
			for i, p := range l.pos[0][0] {
				if label.overlaps(groupBox{at: p, w: l.widths[i], h: cellH}) {
					t.Errorf("%s: the label of box %d covers %s", name, g, s.Structures[0].Nodes[i])
				}
			}
		}
	}
}

func TestGroupErrors(t *testing.T) {
	const start = "system\nA: service\nB: service\nC: service\nA -> B\n"
	const box = "6:1: G is a group, which is only a box round its components: name one of those instead"
	for src, want := range map[string]string{
		"G: group":                       "6:9: a group lists its components in braces, as in G: group { A, B }; found end of file",
		"G: group {}":                    "6:10: G has nothing in it: name its components, as in { A, B }",
		"G: group { A B }":               `6:14: separate the components of a group with ",", and end them with "}"; found "B"`,
		"G: group { A; B }":              `6:13: separate the items of a list with ",", not ";"`,
		`G: group { "A" }`:               `6:12: expected the name of a component, found "A"`,
		`G: group "Pods" { A }`:          `6:10: a label comes before the colon, as in G "Pods": group`,
		`G "": group { A }`:              "6:3: a label needs some text: without one, leave it out",
		"G: group { A, Z }":              "6:15: there is no component called Z: declare it first, as in Z: service",
		"G: group { A, A }":              "6:15: A is already in this group",
		"A: group { B }":                 `6:1: "A" is already declared`,
		"G: group { A }\nG: service":     `7:1: "G" is already declared`,
		"G: group { A }\nH: group { A }": "7:12: A is already in the group G, and can only be in one",
		"G: group { A }\nH: group { G }": "7:12: G is a group, and a group cannot be inside another",
		"G: group { A }\nG -> C":         strings.Replace(box, "6:1", "7:1", 1),
		"G: group { A }\nmark G":         strings.Replace(box, "6:1", "7:6", 1),
		"G: group { A }\nL: inspector\nstep \"x\" { inspect G via L }":                           strings.Replace(box, "6:1", "8:20", 1),
		"G: group { A }\nstep \"x\" { set G.a = 1 }":                                             strings.Replace(box, "6:1", "7:16", 1),
		"step \"x\" { }\nG: group { A }":                                                         "7:1: declare every component, message, inspector and group before the first step",
		"G: group { A, C }\nlayout map { A B C }":                                                "6:1: B would be inside the box of G, but is not in that group: move it with layout map, or add it to the group",
		"D: service\nG: group { A, B }\nH: group { C, D }\nlayout map {\n. D .\nA . C\n. B .\n}": "8:1: the boxes of G and H would overlap: keep them apart with layout map",
		// One mistake is reported once.
		"G: group { A, Z }\nstep \"x\" { mark G }": "6:15: there is no component called Z: declare it first, as in Z: service",
	} {
		_, err := Parse(start + src)
		if err == nil || err.Error() != want {
			t.Errorf("%s\ngot  %v\nwant %s", src, err, want)
		}
	}
}

// The automatic layout keeps a group's components side by side.
func TestGroupsStayTogether(t *testing.T) {
	s := mustParse(t, "system\nTop: service\nA: service\nB: service\nC: service\nTop -> A\nTop -> B\nTop -> C\nG: group { A, C }\nstep \"x\" { }")
	p := s.Frames[0].Places[0]
	if d := p[1].X - p[3].X; d != 1 && d != -1 {
		t.Errorf("A is at %v and C at %v", p[1], p[3])
	}
}
