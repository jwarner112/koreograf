package koreograf

import (
	"fmt"
	"slices"
)

// An inspector is a window in a space of its own, beside or below the system.
// While it is open, a dashed line joins it to whatever it shows.

// Geometry of an inspector.
const (
	windowGap   = 48.0 // from the system to its windows
	windowApart = 20.0 // between windows
	windowPad   = 14.0
	windowMinW  = 160.0
	windowTitle = 36.0 // height of its title
	propertyH   = 26.0
	sectionIn   = 12.0 // how far the properties in a section are indented
	keyGap      = 16.0 // between a property's name and its value
	titleRune   = 8.6  // estimated widths of a letter
	keyRune     = 8.0
	tetherEnd   = 4.0 // radius of the dot where a line meets what is shown
)

// window is where an inspector goes. It has the size of the largest thing that
// it ever shows, so that nothing moves or gets cut off.
type window struct {
	inspector int
	at        point // the top left
	above     bool  // whether it is above the system, not below or beside it
	w, h      float64
	keyW      float64 // the width of its longest property name
}

// shows lists the structures that an inspector ever shows, in order.
func (s *Scene) shows(inspector int) (out []int) {
	for _, f := range s.Frames {
		if a := f.Inspects[inspector]; a != none && !slices.Contains(out, a) {
			out = append(out, a)
		}
	}
	return out
}

// rowOf is the row of a window that shows a property, counting the names of sections.
func (st Structure) rowOf(i int) int {
	row := i
	for j := range i + 1 {
		if st.begins(j) {
			row++
		}
	}
	return row
}

// indentOf is how far to indent a property.
func (st Structure) indentOf(i int) float64 {
	if st.sectionOf(i) == "" {
		return 0
	}
	return sectionIn
}

// titleOf is the text of the component or message that a structure is inside.
func (s *Scene) titleOf(a int) string {
	name := s.Structures[a].Name
	if m := s.message(name); m != none {
		return s.Messages[m].Text
	}
	return s.Values[s.Frames[0].Order[0][slices.Index(s.Structures[0].Nodes, name)]]
}

// placeWindows finds room for every inspector that is used, next to a system
// that fills the space from low to high. Pages scroll down, so windows go below
// a system that is wide, and otherwise beside it. If there are several, those that mostly show
// something in the upper half go above it instead, so that their lines cross less of it.
func (l *layout) placeWindows(low, high point) {
	for i := range l.s.Inspectors {
		shows := l.s.shows(i)
		if len(shows) == 0 {
			continue
		}
		w := window{inspector: i, w: windowMinW}
		valueW := 0.0
		for _, a := range shows {
			st := l.s.Structures[a]
			w.w = max(w.w, textWidth(l.s.titleOf(a), titleRune)+2*windowPad)
			w.h = max(w.h, windowTitle+float64(st.rowOf(len(st.Nodes)-1)+1)*propertyH+windowPad/2)
			for j, key := range st.Nodes {
				w.keyW = max(w.keyW, st.indentOf(j)+textWidth(key, keyRune))
				w.w = max(w.w, textWidth(st.sectionOf(j), keyRune)+2*windowPad)
				for _, f := range l.s.Frames {
					valueW = max(valueW, textWidth(l.s.Values[f.Order[a][j]], keyRune))
				}
			}
		}
		w.w = max(w.w, w.keyW+keyGap+valueW+2*windowPad)
		l.windows = append(l.windows, w)
	}
	l.windowsBelow = high.x-low.x > high.y-low.y
	if !l.windowsBelow {
		total := -windowApart
		for _, w := range l.windows {
			total += w.h + windowApart
		}
		at := point{high.x + windowGap, (low.y + high.y - total) / 2}
		for i := range l.windows {
			l.windows[i].at = at
			at.y += l.windows[i].h + windowApart
		}
		return
	}
	middles := make([]point, len(l.windows)) // of what each one shows
	for i := range l.windows {
		w := &l.windows[i]
		middles[i] = l.middleOf(w.inspector, point{(low.x + high.x) / 2, high.y})
		w.above = len(l.windows) > 1 && middles[i].y < (low.y+high.y)/2
	}
	for _, above := range []bool{true, false} {
		var row []int
		total := -windowApart
		for i, w := range l.windows {
			if w.above == above {
				row = append(row, i)
				total += w.w + windowApart
			}
		}
		x := (low.x + high.x - total) / 2
		if len(row) == 1 && len(l.windows) > 1 { // it has the whole side, so it can be close to what it shows
			x = max(low.x, min(middles[row[0]].x-total/2, high.x-total))
		}
		for _, i := range row {
			w := &l.windows[i]
			w.at = point{x, high.y + windowGap}
			if above {
				w.at.y = low.y - windowGap - w.h
			}
			x += w.w + windowApart
		}
	}
}

// middleOf is the mean place of the things that an inspector ever has a line to, or otherwise
// if there are none.
func (l *layout) middleOf(inspector int, otherwise point) point {
	var sum point
	n := 0.0
	add := func(p point) { sum, n = sum.plus(p), n+1 }
	for _, a := range l.s.shows(inspector) {
		name := l.s.Structures[a].Name
		if i := slices.Index(l.s.Structures[0].Nodes, name); i != none {
			add(l.pos[0][0][i].plus(point{l.widths[i] / 2, cellH / 2}))
			continue
		}
		for k, f := range l.s.Frames {
			for i, m := range f.Sends {
				if f.Inspects[inspector] == a && l.s.Messages[m.Message].Name == name {
					add(l.routes[k][i].to)
				}
			}
		}
	}
	if n == 0 {
		return otherwise
	}
	return point{sum.x / n, sum.y / n}
}

// tether is the line from a window to something of the given size around c. Like
// any other line it is a single curve, so that it can follow a message.
func (l *layout) tether(w window, c point, width, height float64) curve {
	if w.above {
		from, to := point{w.at.x + w.w/2, w.at.y + w.h}, point{c.x, c.y - height/2 - tetherEnd}
		bend := (to.y - from.y) / 2
		return curve{from, {from.x, from.y + bend}, {to.x, to.y - bend}, to}
	}
	if l.windowsBelow {
		from, to := point{w.at.x + w.w/2, w.at.y}, point{c.x, c.y + height/2 + tetherEnd}
		bend := (from.y - to.y) / 2
		return curve{from, {from.x, from.y - bend}, {to.x, to.y + bend}, to}
	}
	from, to := point{w.at.x, w.at.y + w.h/2}, point{c.x + width/2 + tetherEnd, c.y}
	bend := (from.x - to.x) / 2
	return curve{from, {from.x - bend, from.y}, {to.x + bend, to.y}, to}
}

// spells fades something in and out, given the frames that show it. As with
// messages, it appears once whatever the frame before showed has gone.
func (r *renderer) spells(visible []bool) []key[float64] {
	fade := r.fade()
	keys := []key[float64]{{0, truth(visible[0])}}
	for k := 1; k < len(visible); k++ {
		switch {
		case visible[k] && !visible[k-1]:
			keys = append(keys, key[float64]{r.departs(k), 0}, key[float64]{r.departs(k) + fade, 1})
		case visible[k-1] && !visible[k]:
			keys = append(keys, key[float64]{r.startOf(k), 1}, key[float64]{r.startOf(k) + fade, 0})
		}
	}
	return keys
}

// framesWhere lists whether something is true of each frame.
func (r *renderer) framesWhere(is func(f Frame) bool) []bool {
	out := make([]bool, len(r.s.Frames))
	for k, f := range r.s.Frames {
		out[k] = is(f)
	}
	return out
}

// tethers draws the lines from windows to what they show. A message has one only
// while it travels.
func (r *renderer) tethers() {
	if len(r.windows) == 0 {
		return
	}
	fmt.Fprintf(r, `<defs><marker id="%s-dot" viewBox="0 0 8 8" refX="4" refY="4" markerWidth="8" markerHeight="8" markerUnits="userSpaceOnUse"><circle class="tether-end" cx="4" cy="4" r="4"/></marker></defs>`+"\n", r.class)
	for _, w := range r.windows {
		for _, a := range r.s.shows(w.inspector) {
			name := r.s.Structures[a].Name
			open := r.framesWhere(func(f Frame) bool { return f.Inspects[w.inspector] == a })
			id := fmt.Sprintf("inspect-%d-%d", w.inspector, a)
			if i := slices.Index(r.s.Structures[0].Nodes, name); i != none {
				p := r.pos[0][0][i]
				line := r.tether(w, point{p.x + r.widths[i]/2, p.y + cellH/2}, r.widths[i], cellH)
				r.tetherLine(id, open, i, []key[string]{{0, line.String()}}, line)
				continue
			}
			for k, f := range r.s.Frames {
				for i, m := range f.Sends {
					if !open[k] || r.s.Messages[m.Message].Name != name {
						continue
					}
					at, width := r.routes[k][i], messageW(r.s.Messages[m.Message].Text)
					from, to := r.tether(w, at.from, width, messageH), r.tether(w, at.to, width, messageH)
					keys := []key[string]{{0, from.String()}}
					if from != to {
						keys = append(keys, key[string]{r.departs(k), from.String()}, key[string]{r.settleOf(k), to.String()})
					}
					only := make([]bool, len(r.s.Frames))
					only[k] = true
					r.tetherLine(fmt.Sprintf("%s-%d-%d", id, k, i), only, none, keys, to)
				}
			}
		}
	}
}

// tetherLine draws one tether, given its path over time and where it rests. It
// ends at a component, unless that is none.
func (r *renderer) tetherLine(id string, visible []bool, component int, path []key[string], rest curve) {
	lines, ends, shown := make([]curve, len(visible)), make([][2]int, len(visible)), make([]float64, len(visible))
	for k := range visible {
		lines[k], ends[k], shown[k] = rest, [2]int{component, none}, truth(visible[k])
	}
	done := r.gaps(id, 0, lines, ends, shown)
	fmt.Fprintf(r, `<path class="tether" marker-end="url(#%s-dot)" d="%s" opacity="0">`, r.class, path[0].v)
	r.animate("opacity", r.spells(visible), "0 0 1 1")
	r.animateText("d", path, ease)
	r.WriteString("</path>\n")
	done()
}

// inspectors draws each window, and in it everything that it ever shows.
func (r *renderer) inspectors() {
	for _, w := range r.windows {
		fmt.Fprintf(r, `<g class="inspector" transform="translate(%s %s)" opacity="0">`, num(w.at.x), num(w.at.y))
		r.animate("opacity", r.spells(r.framesWhere(func(f Frame) bool { return f.Inspects[w.inspector] != none })), "0 0 1 1")
		fmt.Fprintf(r, `<rect class="window" width="%s" height="%s" rx="8"/><path class="rule" d="M0 %sH%s"/>`+"\n",
			num(w.w), num(w.h), num(windowTitle-4), num(w.w))
		for _, a := range r.s.shows(w.inspector) {
			r.WriteString(`<g opacity="0">`)
			r.animate("opacity", r.spells(r.framesWhere(func(f Frame) bool { return f.Inspects[w.inspector] == a })), "0 0 1 1")
			fmt.Fprintf(r, `<text class="heading" x="%s" y="%s">%s</text>`+"\n", num(windowPad), num((windowTitle-4)/2), esc(r.s.titleOf(a)))
			for i := range r.s.Structures[a].Nodes {
				r.property(w, a, i)
			}
			r.WriteString("</g>\n")
		}
		r.WriteString("</g>\n")
	}
}

// property draws one row of a window: a name, and each value it ever has. The name of a
// section goes above the first of its properties.
func (r *renderer) property(w window, a, i int) {
	st := r.s.Structures[a]
	y := windowTitle + float64(st.rowOf(i))*propertyH
	if st.begins(i) {
		fmt.Fprintf(r, `<text class="section" x="%s" y="%s">%s</text>`+"\n", num(windowPad), num(y-propertyH/2), esc(st.sectionOf(i)))
	}
	var glow []float64
	var marked []Color
	var values []int
	for _, f := range r.s.Frames {
		id := f.Order[a][i]
		glow, marked = append(glow, truth(f.Highlight[id])), append(marked, f.Marked[id])
		if !slices.Contains(values, id) {
			values = append(values, id)
		}
	}
	for _, over := range append(markLayers("mark", marked), overlay{"glow", glow}) {
		if !slices.Contains(over.visible, 1) {
			continue
		}
		fmt.Fprintf(r, `<rect class="%s" x="6" y="%s" width="%s" height="%s" rx="4" opacity="%s">`,
			over.class, num(y+1), num(w.w-12), num(propertyH-2), num(over.visible[0]))
		r.animate("opacity", changes(r.timing, over.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</rect>")
	}
	middle := num(y + propertyH/2)
	fmt.Fprintf(r, `<text class="key" x="%s" y="%s">%s</text>`, num(windowPad+st.indentOf(i)), middle, esc(st.Nodes[i]))
	for _, id := range values {
		keys := r.spells(r.framesWhere(func(f Frame) bool { return f.Order[a][i] == id }))
		fmt.Fprintf(r, `<text x="%s" y="%s" opacity="%s">%s`, num(windowPad+w.keyW+keyGap), middle, num(keys[0].v), esc(r.s.Values[id]))
		r.animate("opacity", keys, "0 0 1 1")
		r.WriteString("</text>")
	}
	r.WriteString("\n")
}
