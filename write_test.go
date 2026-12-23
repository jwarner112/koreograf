package koreograf

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestWrites(t *testing.T) {
	s := mustParse(t, `algorithm
		array a = [1, 2, 3]
		step "in place" { highlight a[0]; set a[0] = "x y" }
		step "chained" { set a[1] = a[0]; set a[2] = a[1] }
		step "copy, then overwrite the source" { set a[1] = a[2]; set a[2] = word }`)
	var got []string
	for _, id := range s.Frames[3].Order[0] {
		got = append(got, s.Values[id])
	}
	if want := []string{"x y", "x y", "word"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	f := s.Frames[1]
	if id := f.Order[0][0]; !f.Highlight[id] || len(f.Highlight) != 1 || s.Origins[id] != -1 {
		t.Errorf("a highlight should carry over to the written value: %+v", f)
	}
	// Both chained copies must start from a[0], which existed before the step.
	src := s.Frames[1].Order[0][0]
	for _, i := range []int{1, 2} {
		if id := s.Frames[2].Order[0][i]; s.Origins[id] != src {
			t.Errorf("a[%d] comes from element %d, want %d", i, s.Origins[id], src)
		}
	}
	checkSVG(t, Render(s))
}

func TestOverwrittenWithinAStepIsNotDrawn(t *testing.T) {
	svg := Render(mustParse(t, `algorithm
		array a = [1]
		step "x" { set a[0] = hidden; set a[0] = shown }`))
	checkSVG(t, svg)
	if bytes.Contains(svg, []byte(">hidden<")) || !bytes.Contains(svg, []byte(">shown<")) {
		t.Error("want only the final value")
	}
}

func TestRecorderWritesMatchNotation(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2})
	b := NewArray(r, "b", []int{0})
	r.Step("s")
	b.Copy(0, a, 1)
	a.Set(1, 7)
	want := mustParse(t, `algorithm
		array a = [1, 2]
		array b = [0]
		step "s" { set b[0] = a[1]; set a[1] = 7 }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if b.At(0) != 2 || a.At(1) != 7 {
		t.Error("writes should change the real values")
	}
}

func TestCheckWrites(t *testing.T) {
	const head = "algorithm\narray a = [1, 2]\n"
	recorded := mustParse(t, head+`step "s" { set a[1] = a[0] }`)
	if err := Check(mustParse(t, head+`step "h" { set a[1] = 1 }`), recorded); err != nil {
		t.Errorf("a copy and a literal of the same value should match: %v", err)
	}
	err := Check(mustParse(t, head+`step "h" { set a[0] = "x y" }`), recorded)
	if err == nil || !strings.Contains(err.Error(), `set a[0] = "x y"`) || !strings.Contains(err.Error(), "set a[1] = 1") {
		t.Errorf("got %v", err)
	}
	err = Check(mustParse(t, head+`step "h" { swap a[0], a[1] }`), recorded)
	if err == nil || !strings.Contains(err.Error(), "swap a[0], a[1]") {
		t.Errorf("got %v", err)
	}
}

func TestCheckNoticesRewritingTheSameValue(t *testing.T) {
	const head = "algorithm\narray a = [1, 2]\n"
	recorded := mustParse(t, head+`step "s" { set a[1] = 1 }`)
	err := Check(mustParse(t, head+`step "wrong" { set a[0] = 1 }
		step "later" { set a[1] = 1 }`), recorded)
	if err == nil || !strings.Contains(err.Error(), `you, step 1 "wrong": set a[0] = 1`) {
		t.Errorf("got %v", err)
	}
}

func TestSetErrors(t *testing.T) {
	for _, body := range []string{"set a[0]", "set a[0] = ", "set a[0] = b[0]", "set a[0] = a[5]", "set a[9] = 1"} {
		if _, err := Parse("algorithm\narray a = [1]\nstep \"s\" { " + body + " }"); err == nil {
			t.Errorf("%s: expected an error", body)
		}
	}
}
