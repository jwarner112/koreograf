package koreograf

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestWrites(t *testing.T) {
	s := mustParse(t, `algorithm
		a: array = [1, 2, 3]
		step "in place" { highlight a[0]; set a[0] = "x y" }
		step "twice" { set a[1] = a[0]; set a[2] = a[0] }
		step "copy, then overwrite the source" { set a[1] = a[2]; set a[2] = "word" }`)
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
	// Both copies start from a[0].
	src := s.Frames[1].Order[0][0]
	for _, i := range []int{1, 2} {
		if id := s.Frames[2].Order[0][i]; s.Origins[id] != src {
			t.Errorf("a[%d] comes from element %d, want %d", i, s.Origins[id], src)
		}
	}
	checkSVG(t, render(s))
}

// What an earlier action in the step put somewhere cannot be copied from there, since the
// viewer sees both happen at once.
func TestCopyingWhatTheStepWrote(t *testing.T) {
	const head = `algorithm
		a: array = [1, 2]
		s: stack = [1]
		q: queue = [1, 2]
		h: heap = [1, 2]
		m: matrix = [[1, 2]]
		l: list = {n3: 3, n7: 7}
		g: graph = {A-B: 4}
		step "x" { `
	for _, body := range []string{
		"set a[0] = a[1]; set a[1] = a[0]", "set a[0] = 5; push s a[0]", "push s 2; push q s[top]", "push h 0; set a[0] = h[last]",
		"insert q[1] 5; push s q[1]", "swap a[0], a[1]; set m[0][0] = a[1]", "set m[0][1] = 5; insert q[0] m[0][1]",
		"new l{n5} = 5; set a[0] = l{n5}", "set l{n3} = 4; set g{from A to B} = l{n3}",
	} {
		if _, err := Parse(head + body + " }"); err == nil || !strings.Contains(err.Error(), "copy this in a later step") {
			t.Errorf("%s: got %v", body, err)
		}
	}
	for _, body := range []string{
		"set a[0] = a[1]; set a[1] = 5", "set a[0] = a[1]; push s a[1]", "swap a[0], a[1]; highlight a[0]; mark a[1]",
		"pop q; push s q[front]", "insert q[0] 5; push s q[1]", "set a[0] = 5 }\nstep \"y\" { set a[1] = a[0]",
	} {
		if _, err := Parse(head + body + " }"); err != nil {
			t.Errorf("%s: %v", body, err)
		}
	}
}

// Real code may copy what it has just written. The value then slides from where it was
// before the step.
func TestRecordedChainOfCopies(t *testing.T) {
	r := NewAlgorithm("")
	a := NewArray(r, "a", []int{1, 2, 3})
	r.Step("chained")
	a.Copy(1, a, 0)
	a.Copy(2, a, 1)
	s := r.Scene()
	for _, i := range []int{1, 2} {
		if id := s.Frames[1].Order[0][i]; s.Values[id] != "1" || s.Origins[id] != s.Frames[0].Order[0][0] {
			t.Errorf("a[%d] is %s from element %d, want the 1 that was in a[0]", i, s.Values[id], s.Origins[id])
		}
	}
	checkSVG(t, render(s))
}

func TestOverwrittenWithinAStepIsNotDrawn(t *testing.T) {
	svg := render(mustParse(t, `algorithm
		a: array = [1]
		step "x" { set a[0] = "hidden"; set a[0] = "shown" }`))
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
		a: array = [1, 2]
		b: array = [0]
		step "s" { set b[0] = a[1]; set a[1] = 7 }`)
	if !reflect.DeepEqual(r.Scene(), want) {
		t.Errorf("got %+v\nwant %+v", r.Scene(), want)
	}
	if b.At(0) != 2 || a.At(1) != 7 {
		t.Error("writes should change the real values")
	}
}

func TestCheckWrites(t *testing.T) {
	const head = "algorithm\na: array = [1, 2]\n"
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
	const head = "algorithm\na: array = [1, 2]\n"
	recorded := mustParse(t, head+`step "s" { set a[1] = 1 }`)
	err := Check(mustParse(t, head+`step "wrong" { set a[0] = 1 }
		step "later" { set a[1] = 1 }`), recorded)
	if err == nil || !strings.Contains(err.Error(), `you, step 1 "wrong": set a[0] = 1`) {
		t.Errorf("got %v", err)
	}
}

func TestSetErrors(t *testing.T) {
	for _, body := range []string{"set a[0]", "set a[0] = ", "set a[0] = b[0]", "set a[0] = a[5]", "set a[9] = 1"} {
		if _, err := Parse("algorithm\na: array = [1]\nstep \"s\" { " + body + " }"); err == nil {
			t.Errorf("%s: expected an error", body)
		}
	}
}
