package koreograf

import (
	"reflect"
	"strings"
	"testing"
)

func TestRecorderMatchesNotation(t *testing.T) {
	r := NewAlgorithm("T")
	a := NewArray(r, "a", []int{3, 1, 2})
	p := a.Pointer("p", 0)
	r.Stepf("swap %d", 1)
	a.Highlight(0)
	a.Swap(0, 2)
	p.PointAt(2)
	r.Step("done")
	want := mustParse(t, `algorithm "T"
		a: array = [3, 1, 2]
		p: pointer at a[0]
		step "swap 1" { highlight a[0]; swap a[0], a[2]; point p at a[2] }
		step "done" {}`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if a.At(0) != 2 || a.At(2) != 3 {
		t.Error("Swap should change the real values")
	}
	checkSVG(t, render(r.Scene()))
}

func TestOnlyStepfFormats(t *testing.T) {
	r := NewAlgorithm("")
	NewArray(r, "a", []int{1})
	r.Step("75% full: 16 % 5 = %d")
	r.Stepf("%d%% full", 75)
	for k, want := range []string{"", "75% full: 16 % 5 = %d", "75% full"} {
		if got := r.Scene().Frames[k].Caption; got != want {
			t.Errorf("frame %d: got %q, want %q", k, got, want)
		}
	}
}

func TestRecorderPanicsOnMisuse(t *testing.T) {
	for name, f := range map[string]func(*Recorder, *Array[int]){
		"change before Step": func(r *Recorder, a *Array[int]) { a.Swap(0, 1) },
		"late declaration":   func(r *Recorder, a *Array[int]) { r.Step("x"); a.Pointer("p", 0) },
		"duplicate name":     func(r *Recorder, a *Array[int]) { a.Pointer("a", 0) },
		"pointer range":      func(r *Recorder, a *Array[int]) { a.Pointer("p", 3) },
		"swap range":         func(r *Recorder, a *Array[int]) { r.Step("x"); a.Swap(0, 2) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected a panic")
				}
			}()
			r := NewAlgorithm("")
			f(r, NewArray(r, "a", []int{1, 2}))
		})
	}
}

func TestCheck(t *testing.T) {
	// The recorded b comes first, so IDs differ between the two scenes.
	recorded := mustParse(t, `algorithm
		b: array = [9]
		a: array = [7, 7, 1]
		i: pointer at a[0]
		step "look" { highlight a[0] }
		step "first" { swap a[0], a[1]; point i at a[1] }
		step "second" { swap a[1], a[2] }`)
	const head = "algorithm\na: array = [7, 7, 1]\ni: pointer at a[0]\n"
	for _, c := range []struct{ name, src, want string }{
		{"same", head + `step "x" { point i at a[1]; swap a[1], a[0] }
			step "note" {}
			step "y" { swap a[1], a[2] }`, ""},
		{"undeclared pointer is ignored", `algorithm
			a: array = [7, 7, 1]
			step "x" { swap a[0], a[1] }
			step "y" { swap a[1], a[2] }`, ""},
		{"wrong swap", head + `step "x" { swap a[0], a[1]; point i at a[1] }
			step "y" { swap a[0], a[2] }`,
			"you, step 2 \"y\": swap a[0], a[2]\n  algorithm, step 3 \"second\": swap a[1], a[2]"},
		{"missed swap of equal values", head + `step "x" { point i at a[1] }`,
			"algorithm, step 2 \"first\": swap a[0], a[1]; point i at a[1]"},
		{"too short", head + `step "x" { swap a[0], a[1]; point i at a[1] }`, "end too early"},
		{"too long", head + `step "x" { swap a[0], a[1]; point i at a[1] }
			step "y" { swap a[1], a[2] }
			step "z" { point i at a[2] }`, "already finished"},
		{"other input", "algorithm\na: array = [1, 2]", "you have [1, 2], the algorithm has [7, 7, 1]"},
		{"other pointer start", "algorithm\na: array = [7, 7, 1]\ni: pointer at a[2]", "you have a[2], the algorithm has a[0]"},
		{"unknown array", "algorithm\nz: array = [1]", "no array named"},
	} {
		err := Check(mustParse(t, c.src), recorded)
		if c.want == "" && err != nil {
			t.Errorf("%s: %v", c.name, err)
		} else if c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: got %v, want %q", c.name, err, c.want)
		}
	}
}
