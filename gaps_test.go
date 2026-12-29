package koreograf

import (
	"bytes"
	"strings"
	"testing"
)

func TestLinesBreakUnderBoxes(t *testing.T) {
	const row = "algorithm\ng: graph = {A->C: 5, B}\nlayout g map { A B C }\n"
	for _, c := range []struct {
		name, src string
		masks     int
	}{
		{"straight under a node", row, 1},
		{"undirected", "algorithm\ng: graph = {A-C, B}\nlayout g map { A B C }", 1},
		{"only its own nodes", "algorithm\ng: graph = {A->B, B->C}\nlayout g map { A B C }", 0},
		{"past, not under", "algorithm\ng: graph = {A->C, B}\nlayout g map {\nA . C\n. B .\n}", 0},
		{"grazing", "algorithm\ng: graph = {A-C, B}\nlayout g at {A: 0 0, B: 1 0.27, C: 2 0}", 1},
		{"only later", "algorithm\ng: graph = {A->C, B}\nlayout g map {\nA . C\n. B .\n}\nstep \"s\" { layout g map { A B C } }", 1},
		{"a hidden line", "algorithm\ng: graph = {A->C, B}\nlayout g map {\nA . C\n. B .\n}\nstep \"s\" { remove g{from A to C}; layout g map { A B C } }", 0},
		{"a hidden node", row + "step \"s\" { remove g{B} }", 1},
		{"in a hash table", "algorithm\nh: hash[2] = [0: {a}, 1: {b}]\nstep \"s\" { new h{c}; set h{c}.next = h{a} }", 1},
		{"a tidy list", "algorithm\nl: list = {n1: 1, n2: 2, n3: 3}", 0},
		{"a tree", "algorithm\nt: tree = {n4: 4, n2: 2, n6: 6, n1: 1, n3: 3, n5: 5, n7: 7}", 0},
	} {
		svg := render(mustParse(t, c.src))
		checkSVG(t, svg)
		masks, uses := bytes.Count(svg, []byte("<mask ")), bytes.Count(svg, []byte("mask=\"url("))
		if masks != c.masks || uses != c.masks {
			t.Errorf("%s: got %d masks used %d times, want %d", c.name, masks, uses, c.masks)
		}
	}
	// B gets the only gap, the size of its box plus a margin.
	svg := string(render(mustParse(t, row)))
	if n := strings.Count(svg, `fill="#000"`); n != 1 {
		t.Errorf("got %d gaps, want 1", n)
	}
}

func TestUnderFollowsRoundedCorners(t *testing.T) {
	s := mustParse(t, "algorithm\ng: graph = {A}\nl: list = {n1: 1}")
	l := newLayout(s)
	for a, want := range []bool{false, true} { // a pill, then a box
		p := l.pos[a][0][0]
		// A point near the very corner of the box.
		q := point{p.x + 4, p.y + 4}
		if got := l.under(curve{q, q, q, q}, 0, Cell{a, 0}); got != want {
			t.Errorf("structure %d: got %v, want %v", a, got, want)
		}
	}
}
