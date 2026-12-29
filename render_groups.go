package koreograf

import (
	"fmt"
	"math"
	"slices"
)

// Geometry of a group.
const (
	groupPad     = 16.0 // from its components to its box
	groupLabel   = 22.0 // the height that its label adds, above or below them
	groupGap     = 24.0 // the least space between its columns, which is less than elsewhere
	groupRowRoom = 38.0 // how much further apart rows are, for the boxes between them
	groupRune    = 7.6  // estimated width of a letter
)

// groupBox is where a group is drawn. Its label is above or below the components, in a corner if possible.
type groupBox struct {
	at    point // the top left
	w, h  float64
	label point // the left end of its text, halfway up
	busy  bool  // whether something runs over the label wherever it goes
}

func (b groupBox) overlaps(o groupBox) bool {
	return b.at.x < o.at.x+o.w && o.at.x < b.at.x+b.w && b.at.y < o.at.y+o.h && o.at.y < b.at.y+b.h
}

// groupWidth is the least width that a group needs for its label.
func groupWidth(g Group) float64 { return textWidth(g.Label, groupRune) + 2*groupPad }

// labelColumns widens columns that hold a group, so that there is room for its label.
func (l *layout) labelColumns(width []float64) {
	places := l.s.Frames[0].Places[0]
	for _, g := range l.s.Groups {
		first, last := len(width), 0
		for _, i := range g.Members {
			first, last = min(first, int(places[i].X)), max(last, int(math.Ceil(places[i].X)))
		}
		for c := first; c <= last; c++ {
			width[c] = max(width[c], groupWidth(g)/float64(last-first+1))
		}
	}
}

// pullTogether moves the components of each group closer to each other than the columns of the
// whole drawing would. They keep their arrangement, and the middle of the space that they had.
func (l *layout) pullTogether(cells []point, across []float64) {
	places := l.s.Frames[0].Places[0]
	across = slices.Clone(across)
	for i := range across { // a line should not be squeezed until only its arrowhead shows
		across[i] = max(across[i], systemGap)
	}
	for _, g := range l.s.Groups {
		centre := l.columnsOf(g.Members, groupGap, across)
		extent := func(x func(i int) float64) (low, high float64) {
			low, high = math.Inf(1), math.Inf(-1)
			for _, i := range g.Members {
				low, high = min(low, x(i)), max(high, x(i)+l.widths[i])
			}
			return low, high
		}
		closer := func(i int) float64 { return centre(places[i].X) - l.widths[i]/2 }
		low, high := extent(func(i int) float64 { return cells[i].x })
		newLow, newHigh := extent(closer)
		if newHigh-newLow >= high-low {
			continue
		}
		by := (low + high - newLow - newHigh) / 2
		for _, i := range g.Members {
			cells[i].x = closer(i) + by
		}
	}
}

// placeGroups puts a box round each group once everything else has a place.
func (l *layout) placeGroups() {
	cells := l.pos[0][0]
	for _, g := range l.s.Groups {
		low, high := point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}
		for _, i := range g.Members {
			low = point{min(low.x, cells[i].x), min(low.y, cells[i].y)}
			high = point{max(high.x, cells[i].x+l.widths[i]), max(high.y, cells[i].y+cellH)}
		}
		wider := max(0, groupWidth(g)-(high.x-low.x)-2*groupPad) / 2
		low, high = low.plus(point{-groupPad - wider, -groupPad}), high.plus(point{groupPad + wider, groupPad})

		// Take the place where the fewest things run over the label, preferably the first: a corner,
		// or else somewhere between two of them.
		type place struct {
			below bool
			x     float64 // the left of the label
		}
		left, right := low.x+groupPad, high.x-groupPad-textWidth(g.Label, groupRune)
		tries := []place{{false, left}, {false, right}, {true, left}, {true, right}}
		for _, below := range []bool{false, true} {
			for x := left; x < right; x += 4 {
				tries = append(tries, place{below, x})
			}
		}
		var best groupBox
		fewest := math.Inf(1)
		for _, try := range tries {
			b := groupBox{at: low, w: high.x - low.x, h: high.y - low.y + groupLabel}
			b.label = point{try.x, high.y + groupLabel/2 - groupPad/2}
			if !try.below {
				b.at.y -= groupLabel
				b.label.y = b.at.y + (groupPad+groupLabel)/2
			}
			if n := l.over(b.labelBox(g)); n < fewest {
				best, fewest = b, n
				best.busy = n > 0
			}
		}
		l.groups = append(l.groups, best)
	}
}

// labelBox is the space that a group's label takes.
func (b groupBox) labelBox(g Group) groupBox {
	return groupBox{at: point{b.label.x, b.label.y - labelLine/2}, w: textWidth(g.Label, groupRune), h: labelLine}
}

// over counts what is drawn over a space: lines, their labels, and messages that rest there.
func (l *layout) over(space groupBox) (n float64) {
	around := func(c point, w, h float64) groupBox { return groupBox{at: point{c.x - w/2, c.y - h/2}, w: w, h: h} }
	for i, e := range l.s.Structures[0].Edges {
		line, middle := l.edgeLine(0, 0, i)
		for t := range 101 {
			if space.overlaps(around(line.at(float64(t)/100), 1, 1)) {
				n++
				break
			}
		}
		label := l.s.Frames[0].Edges[0][i].Label
		if label != "" && space.overlaps(around(l.beside(e, line, middle), textWidth(label, labelRune), labelLine)) {
			n++
		}
	}
	for k, f := range l.s.Frames {
		for i, m := range f.Sends {
			if space.overlaps(around(l.routes[k][i].to, messageW(l.s.Messages[m.Message].Text), messageH)) {
				n++
			}
		}
	}
	return n
}

// stranger finds a component that is in the box of a group without being in the group, or none.
func (l *layout) stranger(g int) int {
	for i, p := range l.pos[0][0] {
		if !slices.Contains(l.s.Groups[g].Members, i) && l.groups[g].overlaps(groupBox{at: p, w: l.widths[i], h: cellH}) {
			return i
		}
	}
	return none
}

// groupBoxes draws the groups, which go behind everything else.
func (r *renderer) groupBoxes() {
	for _, b := range r.groups {
		fmt.Fprintf(r, `<g class="group"><rect x="%s" y="%s" width="%s" height="%s" rx="12"/></g>`+"\n", num(b.at.x), num(b.at.y), num(b.w), num(b.h))
	}
}

// groupLabels draws their labels, which go in front of the lines. A label that cannot avoid a line interrupts it.
func (r *renderer) groupLabels() {
	for i, b := range r.groups {
		class := "group"
		if b.busy {
			class += " busy"
		}
		fmt.Fprintf(r, `<g class="%s"><text x="%s" y="%s">%s</text></g>`+"\n", class, num(b.label.x), num(b.label.y), esc(r.s.Groups[i].Label))
	}
}
