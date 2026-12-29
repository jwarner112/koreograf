package koreograf

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// mustParse returns the only document in a source.
func mustParse(t *testing.T, src string) *Scene {
	t.Helper()
	d := mustParseAll(t, src)
	if len(d.Documents) != 1 {
		t.Fatalf("got %d documents, want 1", len(d.Documents))
	}
	return d.Documents[0]
}

func mustParseAll(t *testing.T, src string) *Drawing {
	t.Helper()
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func render(s *Scene) []byte { return (&Drawing{Documents: []*Scene{s}}).Render() }

func TestStepsBuildSnapshots(t *testing.T) {
	s := mustParse(t, `algorithm
		
		a: array = [7, 7, -1.5]  # equal values stay distinct
		i: pointer at a[0]
		step "one" { highlight a[0]; swap a[0], a[2]; point i at a[2] }
		step "two" {}`)
	if len(s.Frames) != 3 {
		t.Fatalf("got %d frames, want 3", len(s.Frames))
	}
	if got := s.Frames[0].Order[0]; !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("initial order changed: %v", got)
	}
	one, two := s.Frames[1], s.Frames[2]
	if !slices.Equal(one.Order[0], []int{2, 1, 0}) || !slices.Equal(two.Order[0], []int{2, 1, 0}) {
		t.Errorf("orders after swap: %v, %v", one.Order[0], two.Order[0])
	}
	if !one.Highlight[0] || one.Highlight[2] {
		t.Errorf("highlight should follow the element: %v", one.Highlight)
	}
	if len(two.Highlight) != 0 {
		t.Errorf("highlight should last one step: %v", two.Highlight)
	}
	if two.Targets[0] != (Cell{0, 2}) {
		t.Errorf("pointer target: %v", two.Targets[0])
	}
}

func TestErrorsHavePositions(t *testing.T) {
	for _, c := range []struct {
		src, msg  string
		line, col int
	}{
		{"", "start with the type of drawing", 1, 1},
		{"\na: array = [1]", "start with the type of drawing", 2, 1},
		{"title \"T\"\narray a = [1]", "start with the type of drawing", 1, 1},
		{"algorithm T", "expected end of line", 1, 11},
		{"algorithm", "nothing to draw", 1, 10},
		{"algorithm\na: array = [1]\nalgorithm", "expected a structure", 3, 1},
		{"algorithm\na: array = []", "expected a number", 2, 13},
		{"algorithm\na: array = [1]\na: array = [2]", "already declared", 3, 1},
		{"algorithm\na: array = [1]\nstep \"x\" {\n  swap a[0], a[9]\n}", "out of range", 4, 16},
		{"algorithm\na: array = [1]\nstep \"x\" { point k at a[0] }", "no pointer", 3, 18},
		{"algorithm\na: array = [1]\nstep \"x\" { explode a[0] }", "unknown action", 3, 12},
		{"algorithm\na: array = [1]\nstep \"x\" { highlight a[0]", "end of file", 3, 26},
		{"algorithm\na: array = [1]\nstep \"x", "unterminated", 3, 6},
		{"algorithm\na: array = [1]\nstep \"x\" {}\nb: array = [1]", "before the first step", 4, 1},
		{"algorithm\na: array = [1]\nb: array = [1]\nstep \"x\" { swap a[0], b[0] }", "same structure", 4, 12},
		{"algorithm\na: array = [1x]", "invalid number", 2, 13},
	} {
		_, err := Parse(c.src)
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: got error %v", c.src, err)
			continue
		}
		if !strings.Contains(e.Msg, c.msg) || e.Line != c.line || e.Col != c.col {
			t.Errorf("%q: got %v, want %d:%d ... %s", c.src, e, c.line, c.col, c.msg)
		}
	}
}

func TestModeLine(t *testing.T) {
	for src, title := range map[string]string{
		"algorithm\na: array = [1]":                        "",
		"# comment\n\nalgorithm \"T\" # x\na: array = [1]": "T",
	} {
		if s := mustParse(t, src); s.Mode != ModeAlgorithm || s.Title != title {
			t.Errorf("%q: got mode %q, title %q", src, s.Mode, s.Title)
		}
	}
	s := mustParse(t, "algorithm\na: array = [1]")
	if err := Check(&Scene{Mode: "other"}, s); err == nil || !strings.Contains(err.Error(), "different types") {
		t.Errorf("scenes of different modes should not compare: %v", err)
	}
}

// checkSVG verifies the output is well-formed XML and every animation obeys the
// SMIL rules; browsers silently ignore animations that break them.
func checkSVG(t *testing.T, svg []byte) (animations int) {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(svg))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return animations
		}
		if err != nil {
			t.Fatal(err)
		}
		el, ok := tok.(xml.StartElement)
		if !ok || !strings.HasPrefix(el.Name.Local, "animate") {
			continue
		}
		animations++
		at := map[string]string{}
		for _, a := range el.Attr {
			at[a.Name.Local] = a.Value
		}
		times := strings.Split(at["keyTimes"], ";")
		if n := len(times); n != len(strings.Split(at["values"], ";")) || n != len(strings.Split(at["keySplines"], ";"))+1 {
			t.Errorf("mismatched list lengths: %v", at)
		}
		prev := -1.0
		for i, s := range times {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil || v <= prev || i == 0 && v != 0 || i == len(times)-1 && v != 1 {
				t.Errorf("bad keyTimes %s", at["keyTimes"])
				break
			}
			prev = v
		}
	}
}

func TestRenderEscapesText(t *testing.T) {
	svg := render(mustParse(t, `algorithm "a < b && c"
		a: array = ["<b>", "]]>"]
		step "</text><script>" { swap a[0], a[1] }`))
	checkSVG(t, svg)
	if n := bytes.Count(svg, []byte("<script>")); n != 1 {
		t.Errorf("got %d script tags, want only the player", n)
	}
}

// Without this, browsers put white behind the round corners of an embedded drawing in dark mode.
func TestRenderDeclaresColorScheme(t *testing.T) {
	s := mustParse(t, "algorithm\na: array = [1]")
	if !strings.Contains(string(render(s)), "color-scheme: light dark;") {
		t.Error("the SVG does not declare that it has light and dark colors")
	}
}

func TestRenderWithoutSteps(t *testing.T) {
	// Only the progress bar moves.
	if n := checkSVG(t, render(mustParse(t, "algorithm\na: array = [1]"))); n != 1 {
		t.Errorf("got %d animations, want 1", n)
	}
}

func TestExamples(t *testing.T) {
	files, _ := filepath.Glob("examples/*/*.kgf")
	if len(files) == 0 {
		t.Fatal("no examples found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		checkSVG(t, mustParseAll(t, string(src)).Render())
	}
}
