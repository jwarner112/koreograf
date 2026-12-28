package koreograf

import (
	"fmt"
	"slices"
)

// valueRune is the width of one character of a value.
const valueRune = 12

// pointerRune is the width of one character of a pointer's label.
const pointerRune = 8.5

// entry is a node of a map, which is a hash table that has a value for each key. It is
// as wide as its longest text, so that it stays the same while its value changes.
type entry struct {
	width float64
	key   float64 // where the key starts, from the left of the node
	value float64 // where the value starts
}

// placeEntries measures the nodes of every map, and returns the elements that are in one.
func (l *layout) placeEntries() (inEntry map[int]bool) {
	inEntry = map[int]bool{}
	l.entries = make([][]entry, len(l.s.Structures))
	for a, st := range l.s.Structures {
		if st.Kind != KindHash || !l.differ(a) {
			continue
		}
		for i, name := range st.Nodes {
			longest := 0.0
			for _, f := range l.s.Frames {
				if f.alive(a, i) && i >= st.Buckets {
					id := f.Order[a][i]
					inEntry[id] = true
					longest = max(longest, textWidth(l.s.Values[id], valueRune))
				}
			}
			before := textWidth(name+": ", valueRune)
			width := max(64, before+longest+20)
			start := (width - before - longest) / 2
			l.entries[a] = append(l.entries[a], entry{width, start, start + before})
		}
	}
	return inEntry
}

// entry is what is drawn at a cell if it is a node of a map, and otherwise nil.
func (l *layout) entry(c Cell) *entry {
	if c.Structure >= len(l.entries) || l.entries[c.Structure] == nil || c.Index < l.s.Structures[c.Structure].Buckets {
		return nil
	}
	return &l.entries[c.Structure][c.Index]
}

// drawEntries draws the nodes of maps, all but their values.
func (r *renderer) drawEntries() {
	for a, st := range r.s.Structures {
		for i := range st.Nodes {
			if e := r.entry(Cell{a, i}); e != nil {
				r.drawEntry(Cell{a, i}, *e)
			}
		}
	}
}

func (r *renderer) drawEntry(c Cell, e entry) {
	var xs, ys, visible, glow []float64
	var marked []Color
	for k, f := range r.s.Frames {
		p := r.pos[c.Structure][k][c.Index]
		xs, ys = append(xs, p.x), append(ys, p.y)
		alive := f.alive(c.Structure, c.Index)
		visible = append(visible, truth(alive))
		if alive {
			id := f.Order[c.Structure][c.Index]
			glow, marked = append(glow, truth(f.Highlight[id])), append(marked, f.Marked[id])
		} else if k > 0 { // keep the mark while fading out
			glow, marked = append(glow, 0), append(marked, marked[k-1])
		} else {
			glow, marked = append(glow, 0), append(marked, "")
		}
	}
	first := slices.Index(visible, 1)
	if first < 0 {
		return // removed in the step that created it
	}
	for k := range first { // appear already marked
		marked[k] = marked[first]
	}
	fmt.Fprintf(r, `<g transform="translate(%s 0)" opacity="%s">`, num(xs[0]), num(visible[0]))
	r.animate("opacity", changes(r.timing, visible, r.transition), "0 0 1 1")
	r.animate("x", changes(r.timing, xs, r.transition), ease)
	fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0]))
	r.animate("y", changes(r.timing, ys, r.transition), ease)
	box := fmt.Sprintf(`width="%s" height="%s" rx="%s"`, num(e.width), num(cellH), num(r.radius(c)))
	fmt.Fprintf(r, `<rect class="cell" %s/>`, box)
	for _, m := range append(markLayers("mark", marked), overlay{"glow", glow}) {
		fmt.Fprintf(r, `<rect class="%s" %s opacity="%s">`, m.class, box, num(m.visible[0]))
		r.animate("opacity", changes(r.timing, m.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</rect>")
	}
	fmt.Fprintf(r, `<text class="entry-key" x="%s" y="%s">%s:</text></g></g>`+"\n", num(e.key), num(cellH/2), esc(r.s.Structures[c.Structure].Nodes[c.Index]))
}
