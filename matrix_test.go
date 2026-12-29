package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestMatrixParse(t *testing.T) {
	s := mustParse(t, `algorithm
		m: matrix = [[1, 2, 3],
		            [4, 5, 6]]
		zero: matrix[2][3] = 0
		blank: matrix[3][1]
		p: pointer at m[0][2]
		step "s" { highlight m[1][0]; swap m[0][0], m[1][2]; set blank[2][0] = m[0][1]; point p at zero[1][1] }`)
	if got := contents(s, 1, 0); got != "6 2 3 4 5 1" {
		t.Errorf("m: got %s", got)
	}
	if got := contents(s, 1, 1); got != "0 0 0 0 0 0" {
		t.Errorf("zero: got %s", got)
	}
	if got := contents(s, 1, 2); got != "  2" {
		t.Errorf("blank: got %q", got)
	}
	if s.Frames[0].Targets[0] != (Cell{0, 2}) || s.Frames[1].Targets[0] != (Cell{1, 4}) {
		t.Errorf("pointer: %v, then %v", s.Frames[0].Targets, s.Frames[1].Targets)
	}
	checkSVG(t, render(s))
}

func TestMatrixErrors(t *testing.T) {
	const head = "algorithm\nm: matrix = [[1, 2, 3], [4, 5, 6]]\na: array = [1]\np: pointer at m[0][0]\n"
	for body, want := range map[string]string{
		"highlight m[2][0]":     "row 2 is out of range: m has rows 0 to 1",
		"highlight m[0][3]":     "column 3 is out of range: m has columns 0 to 2",
		"highlight m[-1][0]":    "row -1 is out of range",
		"highlight m[0]":        "expected a row and a column",
		"highlight m[0, 1]":     "expected a row and a column",
		"highlight m[x][0]":     "a row number",
		"point p at m[0][3]":    "column 3 is out of range",
		"point p at _":          "can point at nothing",
		"swap m[0][0], a[0]":    "same structure",
		"push m 1":              "no stack",
		"remove m[0][0]":        "can be removed",
		"new m[0]":              "no list",
		"set m[0][0].next = _":  "have links",
		"set m[0][0] = m[5][0]": "row 5 is out of range",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
	for src, want := range map[string]string{
		"m: matrix = [[1, 2], [3]]": "3:22: every row needs the same number of cells: this one has 1, not 2",
		"m: matrix = []":            "expected",
		"m: matrix = [[]]":          "expected a number",
		"m: matrix = [1, 2]":        "expected \"[\"",
		"m: matrix[0][2]":           "at least one row",
		"m: matrix[2]":              "expected \"[\"",
		"m: matrix[2][1.5]":         "whole number",
		"m: matrix":                 "expected \"=\"",
	} {
		if _, err := Parse("algorithm\n\n" + src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

func TestMatrixLayout(t *testing.T) {
	for _, pointer := range []string{"", "\np: pointer at m[0][0]\nq: pointer at m[0][0]"} {
		l := newLayout(mustParse(t, "algorithm\nm: matrix = [[1, 2, 3], [4, 5, 6]]"+pointer))
		at := l.pos[0][0]
		for i := range at {
			if row, column := i/3, i%3; at[i].x != at[column].x || at[i].y != at[row*3].y {
				t.Errorf("cell %d is out of line: %v", i, at[i])
			}
		}
		room := cellH
		if pointer != "" {
			room += 2 * pointerH // both are drawn between the rows
		}
		if at[1].x-at[0].x < l.cellW || at[3].y-at[0].y < room {
			t.Errorf("cells or pointers overlap: %v", at)
		}
	}
}

// Elements that swap within a column must pass beside each other.
func TestSwapsWithinAColumn(t *testing.T) {
	s := mustParse(t, "algorithm\nm: matrix = [[1], [2]]\nstep \"s\" { swap m[0][0], m[1][0] }")
	l := newLayout(s)
	if 2*l.aside() < l.cellW {
		t.Error("the elements would touch")
	}
	svg := string(render(s))
	checkSVG(t, []byte(svg))
	x := l.pos[0][0][0].x
	for _, middle := range []float64{x + l.aside(), x - l.aside()} {
		if want := ";" + num(middle) + " 0;"; !strings.Contains(svg, want) {
			t.Errorf("no element passes through x = %s", num(middle))
		}
	}
	if x+l.aside()+l.cellW > l.width {
		t.Error("an element would leave the drawing")
	}
}

func TestRecordedMatrixMatchesNotation(t *testing.T) {
	r := NewAlgorithm("")
	rows := [][]int{{1, 2}, {3, 4}, {5, 6}}
	m := NewMatrix(r, "m", rows)
	b := NewBlankMatrix[int](r, "b", 1, 2)
	a := NewArray(r, "a", []int{9})
	p := m.Pointer("p", 0, 1)
	r.Step("s")
	m.Highlight(2, 0)
	m.Mark(1, 1)
	m.Swap(0, 0, 2, 1)
	b.Copy(0, 1, m, 1, 0)
	b.CopyFrom(0, 0, a, 0)
	p.PointAt(2, 1)
	r.Step("t")
	m.Unmark(1, 1)
	m.Set(1, 0, 7)
	want := mustParse(t, `algorithm
		m: matrix = [[1, 2], [3, 4], [5, 6]]
		b: matrix[1][2]
		a: array = [9]
		p: pointer at m[0][1]
		step "s" { highlight m[2][0]; mark m[1][1]; swap m[0][0], m[2][1]; set b[0][1] = m[1][0]; set b[0][0] = a[0]; point p at m[2][1] }
		step "t" { unmark m[1][1]; set m[1][0] = 7 }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if m.At(0, 0) != 6 || m.At(1, 0) != 7 || b.At(0, 1) != 3 || b.At(0, 0) != 9 || p.Row() != 2 || p.Column() != 1 {
		t.Error("changes should apply to the real matrix")
	}
	if rows[0][0] != 1 {
		t.Error("the matrix should hold a copy")
	}
}

func TestMatrixPanicsOnMisuse(t *testing.T) {
	for name, f := range map[string]func(*Recorder, *Matrix[int]){
		"column":        func(r *Recorder, m *Matrix[int]) { m.At(0, 2) }, // not the next row
		"row":           func(r *Recorder, m *Matrix[int]) { m.At(2, 0) },
		"pointer":       func(r *Recorder, m *Matrix[int]) { m.Pointer("p", 0, -1) },
		"uneven rows":   func(r *Recorder, m *Matrix[int]) { NewMatrix(r, "n", [][]int{{1}, {1, 2}}) },
		"no rows":       func(r *Recorder, m *Matrix[int]) { NewMatrix[int](r, "n", nil) },
		"no columns":    func(r *Recorder, m *Matrix[int]) { NewBlankMatrix[int](r, "n", 2, 0) },
		"negative size": func(r *Recorder, m *Matrix[int]) { NewBlankMatrix[int](r, "n", -1, -1) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			r := NewAlgorithm("")
			f(r, NewMatrix(r, "m", [][]int{{1, 2}, {3, 4}}))
		})
	}
}

func TestCheckMatrix(t *testing.T) {
	const head = "algorithm\nm: matrix = [[1, 2, 3], [4, 5, 6]]\np: pointer at m[0][0]\n"
	recorded := mustParse(t, head+`step "r" { set m[1][2] = 9; point p at m[1][0] }`)
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "x" { point p at m[1][0]; set m[1][2] = 9 }`, ""},
		{"other cell", head + `step "x" { set m[0][2] = 9; point p at m[0][1] }`,
			"you, step 1 \"x\": set m[0][2] = 9; point p at m[0][1]\n  algorithm, step 1 \"r\": set m[1][2] = 9; point p at m[1][0]"},
		{"swap", head + `step "x" { swap m[0][1], m[1][1] }`, "swap m[0][1], m[1][1]"},
		{"same cells, other shape", "algorithm\nm: matrix = [[1, 2], [3, 4], [5, 6]]",
			"you have [[1, 2], [3, 4], [5, 6]], the algorithm has [[1, 2, 3], [4, 5, 6]]"},
		{"other kind", "algorithm\nm: array = [1, 2, 3, 4, 5, 6]", "no array named"},
	} {
		err := Check(mustParse(t, c.src), recorded)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}
