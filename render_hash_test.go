package koreograf

import (
	"strings"
	"testing"
)

const mapSource = `algorithm
	a: array = [1, 2]
	h: hash[2] = [0: {ann: 41, x: 1}, 1: {bob: 7}]
	p: pointer at h{bob}
`

func TestMapDrawsKeysAndValues(t *testing.T) {
	s := mustParse(t, mapSource+`step "s" { set h{bob} = h{ann} }
		step "t" { set a[0] = h{ann}; set h{x} = a[1]; swap h{ann}, h{bob} }
		step "u" { mark h{bob} red; set h[1] = _; point p at _ }
		step "v" { remove h{bob}; new h{cat} = "a long value" }`)
	svg := string(Render(s))
	checkSVG(t, []byte(svg))
	for _, key := range []string{"ann:", "x:", "bob:", "cat:"} {
		if n := strings.Count(svg, ">"+key+"</text>"); n != 1 {
			t.Errorf("key %s is drawn %d times, want once", key, n)
		}
	}
	if strings.Contains(svg, `class="node-name"`) {
		t.Error("a map's keys should not also be labels")
	}
}

func TestSetShowsOnlyKeys(t *testing.T) {
	s := mustParse(t, "algorithm\nh: hash[2] = [0: {ann, bob}]\nstep \"x\" { new h{cat} }")
	if svg := string(Render(s)); strings.Contains(svg, `class="entry-key"`) || !strings.Contains(svg, ">ann</text>") {
		t.Error("a set should show each key once, as a value")
	}
}

// Nodes are as wide as their text needs, whatever else is in the drawing.
func TestMapLayout(t *testing.T) {
	s := mustParse(t, mapSource+`step "s" { set h{x} = "a long value" }
		step "t" { set h{ann}.next = _ }`)
	l := newLayout(s)
	const ann, x = 2, 3
	width := func(i int) float64 { return l.cellWidth(Cell{1, i}) }
	if l.cellW != 64 || width(0) != 64 {
		t.Errorf("a long value in a map made other cells %v wide", l.cellW)
	}
	if got, want := width(x), textWidth("x: a long value", valueRune)+20; got != want {
		t.Errorf("x is %v wide, want %v", got, want)
	}
	if got, want := width(ann), textWidth("ann: 41", valueRune)+20; got != want {
		t.Errorf("ann is %v wide, want %v", got, want)
	}
	for k := range s.Frames[:2] {
		p, q := l.pos[1][k][ann], l.pos[1][k][x]
		if gap := q.x - p.x - width(ann); gap != listGap {
			t.Errorf("frame %d: the gap after ann is %v, want %v", k, gap, listGap)
		}
		if line := l.arrow(1, k, ann, next, x); line[0].x != p.x+width(ann) || line[0].y != line[3].y {
			t.Errorf("frame %d: the arrow to a neighbour should run straight from the side: %v", k, line)
		}
	}
	if p := l.pos[1][2][x]; p.x+width(x)+margin > l.width {
		t.Errorf("x ends at %v, outside a drawing %v wide", p.x+width(x), l.width)
	}
}
