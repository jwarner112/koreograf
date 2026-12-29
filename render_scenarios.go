package koreograf

import (
	"fmt"
	"strings"
)

const subtitleH = 24.0

// headH is the height of the title and of the scenarios' names under it.
func (s *Scene) headH() float64 {
	h := 0.0
	if s.Title != "" {
		h += titleH
	}
	if len(s.Scenarios) > 0 {
		h += subtitleH
	}
	return h
}

// describe tells the steps as text, for someone who cannot see them.
func (s *Scene) describe() string {
	var paths []string
	for i, run := range s.runs() {
		var captions []string
		for _, f := range s.Frames[run.from+1 : run.to] {
			captions = append(captions, f.Caption)
		}
		path := strings.Join(captions, "; ")
		if len(s.Scenarios) > 0 {
			path = s.Scenarios[i].Name + ": " + path
		}
		paths = append(paths, path)
	}
	return strings.Join(paths, ". ")
}

// subtitles shows the name of each scenario while it plays.
func (r *renderer) subtitles() {
	for i, run := range r.s.runs()[:len(r.s.Scenarios)] {
		visible := make([]float64, len(r.s.Frames))
		for k := run.from; k < run.to; k++ {
			visible[k] = 1
		}
		fmt.Fprintf(r, `<text class="subtitle" x="%s" y="%s" opacity="%s">%s`, num(margin), num(margin+r.s.headH()-20), num(visible[0]), esc(r.s.Scenarios[i].Name))
		r.animate("opacity", changes(r.timing, visible, r.transition/2), "0 0 1 1")
		r.WriteString("</text>\n")
	}
}

// scenarios draws the body once for each scenario, in the same layout, so that nothing in one
// follows from another. A scenario covers the one before it and only then does that one go, so
// that what they share does not flicker.
func (r *renderer) scenarios() {
	runs := r.s.runs()
	if len(runs) == 1 {
		r.body()
		return
	}
	for i, run := range runs {
		shown := []key[float64]{{0, 1}}
		if i > 0 {
			at := r.startOf(run.from)
			shown = []key[float64]{{0, 0}, {at, 0}, {at + r.transition/2, 1}}
		}
		if run.to < len(r.s.Frames) {
			shown = append(shown, key[float64]{r.startOf(run.to) + r.transition/2, 1}, key[float64]{r.settleOf(run.to), 0})
		}
		fmt.Fprintf(r, `<g class="scenario" opacity="%s">`, num(shown[0].v))
		r.animate("opacity", shown, "0 0 1 1")
		r.WriteString("\n")
		one := r.only(run)
		one.class = fmt.Sprintf("%s-%d", r.class, i+1) // for IDs, which each defines again
		one.body()
		r.Write(one.Bytes())
		r.WriteString("</g>\n")
	}
}

// only returns a renderer for some of the frames, which keep their places and times.
func (r *renderer) only(run run) *renderer {
	s, l := *r.s, *r.layout
	s.Frames, s.Scenarios = s.Frames[run.from:run.to], nil
	l.s = &s
	l.pos, l.sides = make([][][]point, len(r.pos)), make([][][]float64, len(r.sides))
	for a, frames := range r.pos {
		l.pos[a] = frames[run.from:run.to]
	}
	for a, frames := range r.sides {
		if frames != nil {
			l.sides[a] = frames[run.from:run.to]
		}
	}
	if l.routes != nil {
		l.routes = l.routes[run.from:run.to]
	}
	if l.weights != nil {
		l.weights = l.weights[run.from:run.to]
	}
	t := r.timing
	t.settle = t.settle[run.from:run.to]
	return &renderer{layout: &l, timing: t, class: r.class}
}
