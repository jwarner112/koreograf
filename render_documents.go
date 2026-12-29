package koreograf

import (
	"fmt"
	"strings"
)

const (
	markerH = 8.0  // of the progress bar and the lines in it, if there are any
	tallH   = 18.0 // of the line where a document starts, which goes past the bar
	markerW = 2.0  // of a line in the progress bar
	jumpW   = 16.0 // the most of the bar that one of them responds to
	tipRune = 7.8  // estimated width of a letter in a tooltip
	tipH    = 24.0
)

// title names the whole drawing.
func (d *Drawing) title() string {
	if len(d.Documents) > 1 {
		names := make([]string, len(d.Documents))
		for i := range names {
			names[i] = d.name(i)
		}
		return strings.Join(names, ", ")
	}
	s := d.Documents[0]
	switch {
	case s.Title != "":
		return s.Title
	case s.Mode == ModeSystem:
		return "System animation"
	case s.Mode == ModeFlowchart:
		return "Flowchart animation"
	}
	return "Data structure animation"
}

// describe tells the steps as text, for someone who cannot see them.
func (d *Drawing) describe() string {
	if len(d.Documents) == 1 {
		return d.Documents[0].describe()
	}
	all := make([]string, len(d.Documents))
	for i, s := range d.Documents {
		all[i] = d.name(i) + ": " + s.describe()
	}
	return strings.Join(all, ". ")
}

// documents draws each document while it plays. They have different layouts, so one is gone before
// the next appears. A small one is in the middle of the space that the largest needs.
func (r *renderer) documents(all []*renderer, width, footer float64) {
	if len(all) == 1 {
		all[0].document(footer, point{})
		r.Write(all[0].Bytes())
		return
	}
	for i, one := range all {
		one.document(footer, point{(width - one.width) / 2, (footer - one.height) / 2})
		shown := []key[float64]{{0, 1}}
		if i > 0 {
			shown = []key[float64]{{0, 0}, {one.startOf(0) + one.transition/2, 0}, {one.settleOf(0), 1}}
		}
		if i+1 < len(all) {
			next := all[i+1]
			shown = append(shown, key[float64]{next.startOf(0), 1}, key[float64]{next.startOf(0) + next.transition/2, 0})
		}
		fmt.Fprintf(r, `<g class="document" opacity="%s">`, num(shown[0].v))
		r.animate("opacity", shown, "0 0 1 1")
		r.WriteString("\n")
		r.Write(one.Bytes())
		r.WriteString("</g>\n")
	}
}

// markers draws the lines in the progress bar.
func (r *renderer) markers(all []landmark, middle, trackW float64) {
	for _, l := range all {
		class, h := "marker", markerH
		if l.document {
			class, h = "marker tall", tallH
		}
		fmt.Fprintf(r, `<rect class="%s" x="%s" y="%s" width="%s" height="%s"/>`+"\n",
			class, num(margin+trackW*l.at/r.duration), num(middle-h/2), num(markerW), num(h))
	}
}

func (l landmark) tipW() float64 { return textWidth(l.name, tipRune) + 20 }

// jumps makes each of those lines a button, wider than the line, with its name in a tooltip.
func (r *renderer) jumps(all []landmark, middle, width float64) {
	var at []float64
	for _, l := range all {
		at = append(at, margin+(width-2*margin)*l.at/r.duration+markerW/2)
	}
	for i, l := range all {
		w := jumpW
		if i > 0 {
			w = min(w, at[i]-at[i-1])
		}
		if i+1 < len(at) {
			w = min(w, at[i+1]-at[i])
		}
		tipW := l.tipW()
		x := max(4+tipW/2, min(at[i], width-4-tipW/2))
		fmt.Fprintf(r, `<g class="jump" data-step="%d" role="button" tabindex="0" aria-label="%s"><rect class="hit" x="%s" y="%s" width="%s" height="20" rx="4"/>`,
			l.step, esc(l.name), num(at[i]-w/2), num(middle-10), num(w))
		fmt.Fprintf(r, `<g class="tip"><rect x="%s" y="%s" width="%s" height="%s" rx="6"/><text x="%s" y="%s">%s</text></g></g>`+"\n",
			num(x-tipW/2), num(middle-14-tipH), num(tipW), num(tipH), num(x), num(middle-14-tipH/2), esc(l.name))
	}
}
