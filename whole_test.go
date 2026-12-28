package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

const wholeStructures = `algorithm
	a: array = [1, _]
	m: matrix = [[1, 2]]
	s: stack = [3]
	none: stack = []
	l: list = {x: "x", y: "y"}
	h: hash[2] = [1: {k}]
	g: graph = {A-B, B->C}
	p: pointer at a[0]
`

// A name alone is only a shorter way to list everything in a structure.
func TestWholeStructures(t *testing.T) {
	for short, long := range map[string]string{
		"highlight a, l":                     "highlight a[0], a[1], l{x}, l{y}",
		"mark m red":                         "mark m[0][0], m[0][1] red",
		"mark h":                             "mark h[0], h[1], h{k}",
		"mark g blue":                        "mark g{A}, g{B}, g{C}, g{from A to B}, g{from B to C} blue",
		"remove g{from A to B}; highlight g": "remove g{from A to B}; highlight g{A}, g{B}, g{C}, g{from B to C}",
		"push s 4; mark s":                   "push s 4; mark s[0], s[1]",
		"mark g, a[0]; unmark g":             "mark a[0]",
		"mark g, a, h; unmark":               "",
		"unmark":                             "",
		"unmark none":                        "",
	} {
		a := mustParse(t, wholeStructures+`step "x" { `+short+" }")
		b := mustParse(t, wholeStructures+`step "x" { `+long+" }")
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s is not the same as %s", short, long)
		}
	}
	a := mustParse(t, wholeStructures+"mark a red\nstep \"x\" {}")
	b := mustParse(t, wholeStructures+"mark a[0], a[1] red\nstep \"x\" {}")
	if !reflect.DeepEqual(a, b) {
		t.Error("a whole structure cannot be marked before the first step")
	}
}

func TestUnmarkEverythingInEveryMode(t *testing.T) {
	for _, start := range []string{
		"system\nA: service { k: 1 }\nB: service\nA -> B\nmark A.k\n",
		"flowchart\nA: process\nB: process\nA -> B\n",
	} {
		s := mustParse(t, start+"mark A, from A to B red\nstep \"x\" {}\nstep \"y\" { unmark }")
		if f := s.Frames[1]; len(f.Marked) == 0 || f.Edges[0][0].Marked != Red {
			t.Errorf("clearing the marks changed an earlier step: %+v", f)
		}
		if f := s.Frames[2]; len(f.Marked) > 0 || f.Edges[0][0].Marked != "" {
			t.Errorf("marks are left: %+v", f)
		}
	}
}

func TestWholeStructureErrors(t *testing.T) {
	for src, want := range map[string]string{
		"highlight z":    `nothing named "z" has been declared`,
		"mark p":         "p is a pointer",
		"highlight none": "none is empty",
		"highlight":      "expected a cell like a[0]",
		"unmark a red":   "only mark takes a color",
		"remove a":       `expected "["`,
		"mark a.next":    "found",
	} {
		_, err := Parse(wholeStructures + `step "x" { ` + src + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}
