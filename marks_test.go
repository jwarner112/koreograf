package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestMarkColors(t *testing.T) {
	s := mustParse(t, `algorithm
		a: array = [1, 2, 3]
		g: graph = {A-B, red}
		mark a[0], a[1], g{from A to B} red
		step "recolor" { mark a[1] black; mark a[2], g{red} }
		step "swap and write" { swap a[0], a[2]; set a[1] = 9 }
		step "clear" { unmark a[1], a[2], g{from A to B} }`)
	for k, want := range [][]Color{{Red, Red, ""}, {Red, Black, Teal}, {Teal, Black, Red}, {Teal, "", ""}} {
		f := s.Frames[k]
		var got []Color
		for _, id := range f.Order[0] {
			got = append(got, f.Marked[id])
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("frame %d: marks are %q, want %q", k, got, want)
		}
		if edge := f.Edges[1][0].Marked; edge != Red && k < 3 || edge != "" && k == 3 {
			t.Errorf("frame %d: edge mark is %q", k, edge)
		}
	}
	svg := Render(s)
	checkSVG(t, svg)
	for _, class := range []string{`class="mark"`, `class="mark red"`, `class="mark black"`, `class="link-mark red"`} {
		if !strings.Contains(string(svg), class) {
			t.Errorf("nothing drawn with %s", class)
		}
	}
	if strings.Contains(string(svg), `class="mark blue"`) {
		t.Error("an unused color is drawn")
	}
}

func TestMarkColorErrors(t *testing.T) {
	for src, want := range map[string]string{
		`step "x" { mark a[0] green }`:     `unknown color "green"`,
		`step "x" { highlight a[0] red }`:  "only mark takes a color, not highlight",
		`step "x" { unmark a[0] red }`:     "only mark takes a color, not unmark",
		`step "x" { mark a[0] red, a[1] }`: "expected end of line",
		"step \"x\" { }\nmark a[0]":        "put a later mark inside a step",
		`mark a[2]`:                        "index 2 is out of range",
	} {
		_, err := Parse("algorithm\na: array = [1, 2]\n" + src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

func TestRecordedMarkColorsMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2})
	q := NewQueue(r, "q", []int{3})
	m := NewMatrix(r, "m", [][]int{{5, 6}})
	l := NewList(r, "l", []int{4})
	g := NewGraph(r, "g", "A-B")
	h := NewHash[int, int](r, "h", 2)
	a.MarkAs(Red, 0)
	l.Head().Mark()
	g.Node("A").Edges()[0].MarkAs(Blue)
	r.Step("x")
	a.MarkAs(Black, 0, 1)
	q.MarkAs(Purple, 0)
	m.MarkAs(Blue, 0, 1)
	l.Head().MarkAs(Red)
	g.Node("A").MarkAs(Teal)
	h.MarkBucketAs(Red, 1)
	want := mustParse(t, `algorithm
		a: array = [1, 2]
		q: queue = [3]
		m: matrix = [[5, 6]]
		l: list = {n1: 4}
		g: graph = {A-B}
		h: hash[2]
		mark a[0] red
		mark l{n1}
		mark g{from A to B} blue
		step "x" {
			mark a[0], a[1] black
			mark q[front] purple
			mark m[0][1] blue
			mark l{n1} red
			mark g{A} teal
			mark h[1] red
		}`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("recorded %+v\nwant %+v", r.Scene(), want)
	}
}

func TestMarkPanics(t *testing.T) {
	for name, misuse := range map[string]func(a *Array[int]){
		"unknown color":              func(a *Array[int]) { a.MarkAs("green", 0) },
		"highlight before the steps": func(a *Array[int]) { a.Highlight(0) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			misuse(NewArray(NewAlgorithm(""), "a", []int{1}))
		}()
	}
}
