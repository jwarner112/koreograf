package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

const rangeStructures = `algorithm
	a: array = [1, 2, 3, 4]
	m: matrix = [[1, 2, 3], [4, 5, 6]]
	s: stack = [1, 2, 3]
	q: queue = [1, 2, 3]
	h: heap = [1, 2, 3]
	l: list = {n1: 1, n2: 2}
	g: graph = {A-B}
	t: hash[2]
	layout g map { A..B }
`

// A range is only a shorter way to list its cells.
func TestRangesEqualLists(t *testing.T) {
	for short, long := range map[string]string{
		"highlight a[0..2]":               "highlight a[0], a[1], a[2]",
		"highlight a[1..1], a[3]":         "highlight a[1], a[3]",
		"mark a[2 .. 3] red":              "mark a[2], a[3] red",
		"highlight m[1][0..2]":            "highlight m[1][0], m[1][1], m[1][2]",
		"highlight m[0..1][1]":            "highlight m[0][1], m[1][1]",
		"mark m[0..1][1..2]":              "mark m[0][1], m[0][2], m[1][1], m[1][2]",
		"mark s[1..top]":                  "mark s[1], s[2]",
		"highlight q[front..back]":        "highlight q[0], q[1], q[2]",
		"mark h[0..last]; unmark h[1..2]": "mark h[0]",
		"mark a[1..last]":                 "mark a[1], a[2], a[3]",
		"highlight s[last], q[last]":      "highlight s[top], q[back]",
		"highlight m[last][0..last]":      "highlight m[1][0], m[1][1], m[1][2]",
		"set a[last] = m[0][last]":        "set a[3] = m[0][2]",
		"swap a[0], a[last]":              "swap a[0], a[3]",
		"push s 4; highlight s[last]":     "push s 4; highlight s[3]",
	} {
		a := mustParse(t, rangeStructures+`step "x" { `+short+" }")
		b := mustParse(t, rangeStructures+`step "x" { `+long+" }")
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s is not the same as %s", short, long)
		}
	}
}

func TestRangeErrors(t *testing.T) {
	for src, want := range map[string]string{
		"highlight a[3..1]":    "this range runs backwards, from 3 to 1",
		"highlight a[2..4]":    "index 4 is out of range: a has cells 0 to 3",
		"highlight a[-1..2]":   "index -1 is out of range",
		"highlight a[0..]":     "expected an index",
		"highlight a[0..1.5]":  "index must be a whole number",
		"highlight m[0..2][0]": "row 2 is out of range",
		"highlight m[0][2..0]": "this range runs backwards",
		"highlight m[0..1]":    "expected a row and a column",
		"highlight a[top]":     `expected an index, found "top"`,
		"highlight m[back][0]": "expected a row number",
		"highlight t[last]":    "expected a bucket number",
		"highlight a[last..0]": "this range runs backwards, from 3 to 0",
		"highlight l{n1..n2}":  "nodes and buckets have no ranges",
		"highlight g{A..B}":    "nodes and buckets have no ranges",
		"highlight t[0..1]":    "nodes and buckets have no ranges",
		"swap a[0..1], a[2]":   "ranges work only in highlight, mark and unmark",
		"set m[0..1][0] = 1":   "ranges work only in highlight, mark and unmark",
	} {
		_, err := Parse(rangeStructures + `step "x" { ` + src + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

func TestRecordedRangesMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2, 3, 4})
	m := NewMatrix(r, "m", [][]int{{1, 2, 3}, {4, 5, 6}})
	q := NewQueue(r, "q", []int{1, 2, 3})
	h := NewHeap(r, "h", []int{1, 2, 3})
	a.MarkRangeAs(Blue, 0, 1)
	r.Step("x")
	a.HighlightRange(1, 3)
	a.UnmarkRange(0, 0)
	m.HighlightRange(0, 1, 1, 2)
	m.MarkRange(0, 0, 0, 2)
	m.MarkRangeAs(Red, 1, 0, 1, 1)
	m.UnmarkRange(0, 0, 1, 0)
	q.HighlightRange(0, 1)
	q.MarkRange(0, 2)
	q.MarkRangeAs(Black, 1, 2)
	q.UnmarkRange(0, 0)
	h.MarkRange(1, 2)
	want := mustParse(t, `algorithm
		a: array = [1, 2, 3, 4]
		m: matrix = [[1, 2, 3], [4, 5, 6]]
		q: queue = [1, 2, 3]
		h: heap = [1, 2, 3]
		mark a[0..1] blue
		step "x" {
			highlight a[1..3]
			unmark a[0]
			highlight m[0..1][1..2]
			mark m[0][0..2]
			mark m[1][0..1] red
			unmark m[0..1][0]
			highlight q[front..1]
			mark q[front..back]
			mark q[1..back] black
			unmark q[front]
			mark h[1..last]
		}`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("recorded %+v\nwant %+v", r.Scene(), want)
	}
	defer func() {
		if recover() == nil {
			t.Error("a backwards range should panic")
		}
	}()
	a.HighlightRange(3, 1)
}
