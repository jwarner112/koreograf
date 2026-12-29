package koreograf

import (
	"fmt"
	"strings"
)

const (
	subtitleH = 24.0
	markerH   = 8.0  // of the progress bar and the lines in it, if there are scenarios
	markerW   = 2.0  // of a line in the progress bar
	jumpW     = 16.0 // the most of the bar that one of them responds to
	tipRune   = 7.8  // estimated width of a letter in a tooltip
	tipH      = 24.0
)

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

// startsAt is where the line for a scenario goes in the progress bar.
func (r *renderer) startsAt(c Scenario, trackW float64) float64 {
	return margin + trackW*max(0, r.startOf(c.First))/r.duration
}

// markers draws a line in the progress bar where each scenario starts.
func (r *renderer) markers(middle, trackW float64) {
	for _, c := range r.s.Scenarios {
		fmt.Fprintf(r, `<rect class="marker" x="%s" y="%s" width="%s" height="%s"/>`+"\n",
			num(r.startsAt(c, trackW)), num(middle-markerH/2), num(markerW), num(markerH))
	}
}

// jumps makes each of those lines a button, wider than the line, with the scenario's name in a tooltip.
func (r *renderer) jumps(middle, width float64) {
	var at []float64
	for _, c := range r.s.Scenarios {
		at = append(at, r.startsAt(c, width-2*margin)+markerW/2)
	}
	for i, c := range r.s.Scenarios {
		w := jumpW
		if i > 0 {
			w = min(w, at[i]-at[i-1])
		}
		if i+1 < len(at) {
			w = min(w, at[i+1]-at[i])
		}
		tipW := textWidth(c.Name, tipRune) + 20
		x := max(4+tipW/2, min(at[i], width-4-tipW/2))
		fmt.Fprintf(r, `<g class="jump" data-step="%d" role="button" tabindex="0" aria-label="%s"><rect class="hit" x="%s" y="%s" width="%s" height="20" rx="4"/>`,
			c.First, esc(c.Name), num(at[i]-w/2), num(middle-10), num(w))
		fmt.Fprintf(r, `<g class="tip"><rect x="%s" y="%s" width="%s" height="%s" rx="6"/><text x="%s" y="%s">%s</text></g></g>`+"\n",
			num(x-tipW/2), num(middle-14-tipH), num(tipW), num(tipH), num(x), num(middle-14-tipH/2), esc(c.Name))
	}
}
