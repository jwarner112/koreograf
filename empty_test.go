package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestEmptyCells(t *testing.T) {
	s := mustParse(t, `algorithm
		t: array = [_, 6, "_", _]
		b: array[3]
		step "s" { highlight t[3]; mark t[0]; set t[3] = 16; set t[1] = _; swap t[0], t[2]; set b[1] = 16 }`)
	empties := func(k, a int) string {
		out := ""
		for _, id := range s.Frames[k].Order[a] {
			if s.Empty[id] {
				out += "_"
			} else {
				out += "x"
			}
		}
		return out
	}
	for _, c := range []struct {
		frame, array int
		want         string
	}{{0, 0, "_xx_"}, {0, 1, "___"}, {1, 0, "x__x"}, {1, 1, "_x_"}} {
		if got := empties(c.frame, c.array); got != c.want {
			t.Errorf("frame %d, array %d: got %s, want %s", c.frame, c.array, got, c.want)
		}
	}
	f := s.Frames[1]
	if !f.Highlight[f.Order[0][3]] || f.Marked[f.Order[0][2]] != Teal {
		t.Error("emphasis should stay on a filled cell, and follow an empty one through a swap")
	}
	checkSVG(t, render(s))
}

func TestEmptyCellErrors(t *testing.T) {
	const head = "algorithm\nt: array = [_, 6]\ns: stack = []\nh: heap = [1]\nm: matrix = [[1]]\nl: list = {a: \"a\"}\n"
	for body, want := range map[string]string{
		"set t[1] = t[0]": "t[0] is empty, so there is nothing to copy",
		"push s t[0]":     "t[0] is empty",
		"push s _":        "only arrays have empty cells",
		"set h[0] = _":    "only arrays have empty cells",
		"set m[0][0] = _": "only arrays have empty cells",
		"set l{a} = _":    "only arrays have empty cells",
		"new l{b} = _":    "only arrays have empty cells",
		"new l{_} = 1":    "cannot be a name",
	} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", body, err, want)
		}
	}
	for src, want := range map[string]string{
		"s: stack = [_]":        "2:13: only arrays have empty cells",
		"m: matrix = [[1, _]]":  "only arrays have empty cells",
		"m: matrix[2][2] = _":   "only arrays have empty cells",
		"l: list = {n1: 1, _}":  "2:19: _ means that nothing is there",
		"l: list = {a: _}":      "only arrays have empty cells",
		"h: hash[1] = [0: {_}]": "cannot be a name",
		"g: graph = {_-A}":      "cannot be a name",
		"g: graph = {A->_}":     "cannot be a name",
		"t: array[0]":           "at least one cell",
		"t: array[x]":           "the number of cells",
		"t: array[2] = 5":       "expected end of line",
	} {
		if _, err := Parse("algorithm\n" + src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", src, err, want)
		}
	}
}

// An empty cell is the slot that is always there, unless something picks it out.
func TestEmptyCellsAreNotDrawn(t *testing.T) {
	count := func(actions, class string) int {
		svg := render(mustParse(t, "algorithm\nt: array = [_, 6]\nstep \"s\" { "+actions+" }"))
		checkSVG(t, svg)
		return strings.Count(string(svg), `<rect class="`+class+`"`)
	}
	if cells, glows := count("", "cell"), count("", "glow"); cells != 1 || glows != 1 {
		t.Errorf("got %d cells and %d highlights, want only those of the 6", cells, glows)
	}
	if cells, glows := count("highlight t[0]", "cell"), count("highlight t[0]", "glow"); cells != 1 || glows != 2 {
		t.Errorf("highlighted: got %d cells and %d highlights, want 1 and 2", cells, glows)
	}
}

// Nothing covers a value when its cell is emptied, so it has to fade out itself.
func TestClearedValuesFadeOut(t *testing.T) {
	opacity := func(action string) string {
		svg := string(render(mustParse(t, "algorithm\nt: array = [6]\nstep \"s\" { "+action+" }")))
		_, after, _ := strings.Cut(svg, `attributeName="opacity"`)
		_, after, _ = strings.Cut(after, `keyTimes="`)
		times, _, _ := strings.Cut(after, `"`)
		return times
	}
	if cleared, replaced := opacity("set t[0] = _"), opacity("set t[0] = 7"); cleared == replaced {
		t.Errorf("a cleared value should start to fade sooner than a replaced one: both use %s", cleared)
	}
}

func TestRecordedEmptyCellsMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewEmptyArray[int](r, "t", 4)
	a.Set(1, 6)
	a.Set(2, 11)
	b := NewArray(r, "b", []int{1, 2})
	b.Clear(0)
	r.Step("s")
	a.Highlight(3)
	a.Set(3, 16)
	a.Clear(1)
	r.Step("u")
	a.Swap(1, 2)
	b.Copy(0, a, 3)
	want := mustParse(t, `algorithm
		t: array = [_, 6, 11, _]
		b: array = [_, 2]
		step "s" { highlight t[3]; set t[3] = 16; set t[1] = _ }
		step "u" { swap t[1], t[2]; set b[0] = t[3] }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if a.At(1) != 11 || a.At(2) != 0 || !a.IsEmpty(0) || a.IsEmpty(1) || !a.IsEmpty(2) || a.IsEmpty(3) || b.At(0) != 16 || b.IsEmpty(0) {
		t.Error("changes should apply to the real array")
	}
}

func TestEmptyCellPanics(t *testing.T) {
	for name, f := range map[string]func(*Recorder, *Array[int]){
		"copy":          func(r *Recorder, a *Array[int]) { r.Step("s"); a.Copy(1, a, 0) },
		"push":          func(r *Recorder, a *Array[int]) { s := NewStack[int](r, "s", nil); r.Step("s"); s.PushFrom(a, 0) },
		"clear a heap":  func(r *Recorder, a *Array[int]) { NewHeap(r, "h", []int{1}).Clear(0) },
		"out of range":  func(r *Recorder, a *Array[int]) { a.Clear(2) },
		"negative size": func(r *Recorder, a *Array[int]) { NewEmptyArray[int](r, "b", -1) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			r := NewAlgorithm("")
			f(r, NewEmptyArray[int](r, "t", 2))
		})
	}
}

func TestCheckEmptyCells(t *testing.T) {
	const head = "algorithm\nt: array = [_, 6]\n"
	recorded := mustParse(t, head+`step "r" { set t[1] = _ }`)
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "x" { set t[1] = _ }`, ""},
		{"an underscore is a value", head + `step "x" { set t[1] = "_" }`,
			"you, step 1 \"x\": set t[1] = \"_\"\n  algorithm, step 1 \"r\": set t[1] = _"},
		{"a blank is a value", head + `step "x" { set t[1] = "" }`, `set t[1] = ""`},
		{"swap", head + `step "x" { swap t[0], t[1] }`, "swap t[0], t[1]"},
		{"other start", "algorithm\nt: array = [\"_\", 6]", `you have ["_", 6], the algorithm has [_, 6]`},
	} {
		err := Check(mustParse(t, c.src), recorded)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}

func TestNothingIsAnUnderscore(t *testing.T) {
	const head = "algorithm\na: array = [1]\nl: list = {x: \"x\", y: \"y\"}\nh: hash[1] = [0: {z}]\np: pointer at l{x}\n"
	s := mustParse(t, head+`step "s" { set l{x}.next = _; set h[0] = _; point p at _; set a[0] = "nil" }`)
	f := s.Frames[1]
	if f.Links[1][0][next] != none || f.Links[2][0][next] != none || f.Targets[0] != (Cell{1, none}) {
		t.Errorf("both links and the pointer should lead nowhere: %+v", f)
	}
	if got := contents(s, 1, 0); got != "nil" {
		t.Errorf("nil is still an ordinary word for a value: got %q", got)
	}
	if n := strings.Count(string(render(s)), ">null</text>"); n != 1 {
		t.Errorf("got %d places labelled null, want one, for the list whose pointer uses it", n)
	}
	for _, body := range []string{"set l{x}.next = nil", "set h[0] = nil", "point p at nil"} {
		_, err := Parse(head + "step \"s\" { " + body + " }")
		if err == nil || !strings.Contains(err.Error(), "write _ for nothing, not nil") {
			t.Errorf("%s: got %v", body, err)
		}
	}
}
