package koreograf

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"fmt"
	"hash/fnv"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

//go:embed player.js
var playerJS string

//go:embed style.css
var styleCSS string

// Timing, in seconds.
const (
	transition = 0.7
	hold       = 1.1
	endHold    = 1.0 // extra pause before looping
)

// Geometry, in SVG units.
const (
	margin   = 24.0
	cellH    = 56.0
	cellGap  = 8.0
	titleH   = 34.0
	indexH   = 22.0
	labelH   = 14.0
	pointerH = 30.0
	rowGap   = 20.0
	listGap  = 36.0
	levelGap = 36.0
	touching = 4.0  // a line this close to a box seems to join it
	gapW     = 6.0  // between a box and a line that passes under it
	bucketW  = 28.0 // space for bucket numbers
	graphGap = 48.0
	loopH    = 26.0 // height of an edge from a node to itself
	swingH   = 30.0 // height of a list arrow as it turns round
	footerH  = 64.0
	buttonsW = 112.0
	nearLift = 32.0        // neighbours only need to clear each other
	farLift  = cellH + 8.0 // longer swaps clear the cells in between
)

// timing says when each step of a document happens. Steps can be held for different
// times, but those of one document all move for equally long.
type timing struct {
	transition float64
	settle     []float64 // by frame: when its movement has finished
	duration   float64   // of the whole drawing
}

// pace is how long a step moves for.
func (s *Scene) pace() float64 {
	switch s.Mode {
	case ModeSystem:
		return travel
	case ModeFlowchart:
		return stride
	}
	return transition
}

func (t timing) startOf(frame int) float64  { return t.settle[frame] - t.transition }
func (t timing) settleOf(frame int) float64 { return t.settle[frame] }

// textW is the width that the title and captions need.
func (s *Scene) textW() float64 {
	width := max(320, textWidth(s.Title, 11)+2*margin)
	for _, c := range s.Scenarios {
		width = max(width, textWidth(c.Name, 9)+2*margin)
	}
	for _, f := range s.Frames {
		width = max(width, textWidth(f.Caption, 9)+2*margin+buttonsW)
	}
	return width
}

// ease is the SMIL spline for all movement.
const ease = "0.45 0 0.55 1"

type renderer struct {
	bytes.Buffer
	*layout
	timing
	class string
}

// Render draws the drawing as a standalone SVG. Playback is declarative (SMIL),
// so it runs where scripts are blocked; the embedded script only adds controls.
func (d *Drawing) Render() []byte {
	times := d.timings()
	landmarks := d.landmarks(times)
	r := &renderer{timing: times[0]} // of what all documents share, which has no layout
	h := fnv.New32a()
	for _, s := range d.Documents {
		fmt.Fprintf(h, "%+v", *s)
	}
	r.class = fmt.Sprintf("koreograf-%08x", h.Sum32())

	// The SVG is as large as the largest document.
	var documents []*renderer
	var starts, settles []string
	width, footer := 0.0, 0.0
	for i, s := range d.Documents {
		one := &renderer{layout: newLayout(s), timing: times[i], class: r.class}
		if len(d.Documents) > 1 {
			one.class = fmt.Sprintf("%s-%d", r.class, i+1) // for IDs
		}
		documents = append(documents, one)
		width, footer = max(width, one.width, s.textW()), max(footer, one.height)
		for k := range s.Frames {
			starts, settles = append(starts, num(max(0, one.startOf(k)))), append(settles, num(one.settleOf(k)))
		}
	}
	for _, l := range landmarks {
		width = max(width, l.tipW()+8)
	}
	height := footer + footerH

	fmt.Fprintf(r, `<svg xmlns="http://www.w3.org/2000/svg" class="%s" role="img" width="%s" height="%s" viewBox="0 0 %[2]s %[3]s" data-start="%s" data-settle="%s" data-duration="%s">`+"\n",
		r.class, num(width), num(height), strings.Join(starts, " "), strings.Join(settles, " "), num(r.duration))
	fmt.Fprintf(r, "<title>%s</title>\n<desc>%s</desc>\n", esc(d.title()), esc(d.describe()))
	// Every rule is scoped, because inline SVG styles apply to the whole page.
	fmt.Fprintf(r, "<style>%s</style>\n", strings.ReplaceAll(styleCSS, "ROOT", "."+r.class))
	fmt.Fprintf(r, `<rect class="bg" width="%s" height="%s" rx="12"/>`+"\n", num(width), num(height))
	r.documents(documents, width, footer)
	r.footer(landmarks, len(settles), width, footer)
	fmt.Fprintf(r, "<script><![CDATA[\n%s]]></script>\n</svg>\n", playerJS)
	return r.Bytes()
}

// document draws everything that belongs to one document. Its captions go in the footer. By is how
// far to move it from the corner, though not its title.
func (r *renderer) document(footer float64, by point) {
	if r.s.Title != "" {
		fmt.Fprintf(r, `<text class="title" x="%s" y="%s">%s</text>`+"\n", num(margin), num(margin+14), esc(r.s.Title))
	}
	r.subtitles()
	if by != (point{}) {
		fmt.Fprintf(r, `<g transform="translate(%s %s)">`+"\n", num(by.x), num(by.y))
	}
	r.scenarios()
	if by != (point{}) {
		r.WriteString("</g>\n")
	}
	r.captions(footer)
}

// body draws everything between the title and the caption.
func (r *renderer) body() {
	switch r.s.Mode {
	case ModeSystem:
		r.system()
	case ModeFlowchart:
		r.flowchart()
	default:
		r.structures()
		r.arrows()
		r.elements()
		r.pointers()
	}
}

// structures draws the parts that never move.
func (r *renderer) structures() {
	slot := func(x, y float64) {
		fmt.Fprintf(r, `<rect class="slot" x="%s" y="%s" width="%s" height="%s" rx="8"/>`+"\n",
			num(x), num(y), num(r.cellW), num(cellH))
	}
	for a, st := range r.s.Structures {
		y := r.top[a]
		fmt.Fprintf(r, `<text class="name" x="%s" y="%s">%s</text>`+"\n", num(margin), num(y+cellH/2), esc(shown(st.Label, st.Name)))
		if !st.Kind.linked() {
			for i, p := range r.pos[a][0] {
				if !st.Kind.ends() && (st.Columns == 0 || i < st.Columns) {
					fmt.Fprintf(r, `<text class="index" x="%s" y="%s">%d</text>`, num(p.x+r.cellW/2), num(y-10), i)
				}
				slot(p.x, p.y)
			}
			if len(r.pos[a][0]) == 0 {
				slot(r.left, y) // never used, but still there
			}
			switch st.Kind {
			case KindStack:
				r.endLabel(a, "top", y-10, true)
			case KindQueue:
				r.endLabel(a, "front", y-10, false)
				r.endLabel(a, "back", y-10, true)
			case KindHeap:
				r.heapEdges(a)
			}
		} else if r.targeted(a, none) {
			p := r.target(0, Cell{a, none})
			slot(p.x, p.y)
			fmt.Fprintf(r, `<text class="null" x="%s" y="%s">null</text>`+"\n", num(p.x+r.cellW/2), num(p.y+cellH/2))
		}
		// Number the buckets or rows, which never move.
		rows, columns := st.Buckets, 1
		if st.Columns > 0 {
			rows, columns = len(r.pos[a][0])/st.Columns, st.Columns
		}
		for i := range rows {
			p := r.pos[a][0][i*columns]
			fmt.Fprintf(r, `<text class="index" x="%s" y="%s">%d</text>`+"\n", num(p.x-bucketW/2), num(p.y+cellH/2+4), i)
		}
	}
}

// endLabel names one end of a stack or queue, following the last cell if asked.
func (r *renderer) endLabel(a int, name string, y float64, last bool) {
	var xs, ys, visible []float64
	for _, f := range r.s.Frames {
		at, shown := 0, 0.0
		if n := len(f.Order[a]); n > 0 {
			shown = 1
			if last {
				at = n - 1
			}
		}
		up := 0.0
		if name == "back" && at == 0 {
			up = labelH // make room for "front"
		}
		xs = append(xs, r.left+float64(at)*r.step(a)+r.cellW/2)
		ys = append(ys, y-up)
		visible = append(visible, shown)
	}
	fmt.Fprintf(r, `<g transform="translate(%s 0)" opacity="%s">`, num(xs[0]), num(visible[0]))
	r.animate("x", changes(r.timing, xs, r.transition), ease)
	r.animate("opacity", changes(r.timing, visible, r.transition), "0 0 1 1")
	fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0]))
	r.animate("y", changes(r.timing, ys, r.transition), ease)
	fmt.Fprintf(r, `<text class="index">%s</text></g></g>`+"\n", name)
}

// heapEdges joins each cell of a heap's tree to its parent while it is in use.
func (r *renderer) heapEdges(a int) {
	for i, p := range r.tree[a] {
		if i == 0 {
			continue
		}
		var visible []float64
		for _, f := range r.s.Frames {
			v := 0.0
			if f.alive(a, i) {
				v = 1
			}
			visible = append(visible, v)
		}
		parent := r.tree[a][(i-1)/2]
		fmt.Fprintf(r, `<path class="link" d="M%s %sL%s %s" opacity="%s">`, num(parent.x+r.cellW/2), num(parent.y+cellH/2),
			num(p.x+r.cellW/2), num(p.y+cellH/2), num(visible[0]))
		r.animate("opacity", changes(r.timing, visible, r.transition), "0 0 1 1")
		r.WriteString("</path>\n")
	}
}

func (r *renderer) arrows() {
	marker := false
	for a, st := range r.s.Structures {
		if st.Kind.linked() && !marker {
			marker = true
			fmt.Fprintf(r, `<defs>%s</defs>`+"\n", r.arrowheads())
		}
		if st.Kind == KindGraph {
			r.graph(a)
			continue
		}
		for i := range st.Nodes {
			for field := range (Links{}) {
				r.arrow(a, i, field)
			}
		}
		r.nodeNames(a)
	}
}

// arrowheads defines the markers that end lines: for either end, and larger for thick
// ones. Those go further past the end of the line, to cover its corners. The one for
// ends is always there, as the links of lists and trees use it too.
func (r *renderer) arrowheads() string {
	any := func(is func(Edge) bool) bool {
		return slices.ContainsFunc(r.s.Structures, func(st Structure) bool { return slices.ContainsFunc(st.Edges, is) })
	}
	const (
		// Turning one marker round with orient="auto-start-reverse" is newer than having two.
		ahead, back = "M0 0l8 4-8 4z", "M8 0l-8 4 8 4z"
		normal      = `markerWidth="6" markerHeight="6"`
		large       = `markerWidth="18" markerHeight="18" markerUnits="userSpaceOnUse"`
	)
	marker := func(name string, refX int, size, path string) string {
		return fmt.Sprintf(`<marker id="%s-%s" viewBox="0 0 8 8" refX="%d" refY="4" %s orient="auto"><path class="arrowhead" d="%s"/></marker>`, r.class, name, refX, size, path)
	}
	out := marker("arrow", 7, normal, ahead)
	if any(func(e Edge) bool { return e.Both && e.Style != Thick }) {
		out += marker("arrow-back", 1, normal, back)
	}
	if any(func(e Edge) bool { return (e.Both || e.Directed) && e.Style == Thick }) {
		out += marker("arrow-thick", 6, large, ahead)
	}
	if any(func(e Edge) bool { return e.Both && e.Style == Thick }) {
		out += marker("arrow-back-thick", 2, large, back)
	}
	return out
}

// arrow draws one link of one node through all frames: it swings to a new
// target, and fades out when it leads nowhere.
func (r *renderer) arrow(a, i, field int) {
	n := len(r.s.Frames)
	targets, visible := make([]int, n), make([]float64, n)
	first := none
	for k, f := range r.s.Frames {
		targets[k] = none
		if f.alive(a, i) {
			targets[k] = f.Links[a][i][field]
		}
		if targets[k] != none {
			visible[k] = 1
			if first == none {
				first = targets[k]
			}
		} else if k > 0 {
			targets[k] = targets[k-1] // keep its shape while fading out
		}
	}
	if first == none {
		return
	}
	lines, ends, paths := make([]curve, n), make([][2]int, n), make([]string, n)
	for k, to := range targets {
		if to == none {
			to = first // take shape in place before fading in
		}
		lines[k], ends[k] = r.layout.arrow(a, k, i, field, to), [2]int{i, to}
		paths[k] = lines[k].String()
	}
	done := r.gaps(fmt.Sprintf("%d-%d-%d", a, i, field), a, lines, ends, visible)
	fmt.Fprintf(r, `<path class="link" marker-end="url(#%s-arrow)" d="%s" opacity="%s">`, r.class, paths[0], num(visible[0]))
	keys := []key[string]{{0, paths[0]}}
	for k := 1; k < n; k++ {
		if paths[k] == paths[k-1] {
			continue
		}
		keys = append(keys, key[string]{r.startOf(k), paths[k-1]})
		if targets[k-1] != none && r.flips(a, k, i, targets[k-1], targets[k]) {
			keys = append(keys, key[string]{r.startOf(k) + r.transition/2, r.upright(a, k, i).String()})
		}
		keys = append(keys, key[string]{r.settleOf(k), paths[k]})
	}
	r.animateText("d", keys, ease)
	r.animate("opacity", changes(r.timing, visible, r.transition), "0 0 1 1")
	r.WriteString("</path>\n")
	done()
}

// gaps breaks a line around the boxes it passes under, so that it does not seem
// to join them. It takes the line, the two nodes it joins and whether it is
// visible, in every frame. Draw the line, then call the returned function.
//
// The breaks are cut out with a mask, because an outline around each box would
// also cut the arrows that do end there.
func (r *renderer) gaps(id string, a int, lines []curve, ends [][2]int, visible []float64) (done func()) {
	crossed := map[int][]float64{} // by node, whether it needs a gap in each frame
	for k, f := range r.s.Frames {
		for i := range r.s.Structures[a].Nodes {
			if visible[k] == 0 || !f.alive(a, i) || slices.Contains(ends[k][:], i) || !r.under(lines[k], k, Cell{a, i}) {
				continue
			}
			if crossed[i] == nil {
				crossed[i] = make([]float64, len(lines))
			}
			crossed[i][k] = 1
		}
	}
	if len(crossed) == 0 {
		return func() {}
	}
	area := fmt.Sprintf(`x="0" y="0" width="%s" height="%s"`, num(r.width), num(r.height))
	fmt.Fprintf(r, `<mask id="%s-gaps-%s" maskUnits="userSpaceOnUse" %s><rect %[3]s fill="#fff"/>`, r.class, id, area)
	for _, i := range slices.Sorted(maps.Keys(crossed)) {
		var xs, ys []float64
		for k := range lines {
			p := r.pos[a][k][i]
			xs, ys = append(xs, p.x-gapW), append(ys, p.y-gapW)
		}
		fmt.Fprintf(r, `<g transform="translate(%s 0)" opacity="%s">`, num(xs[0]), num(crossed[i][0]))
		r.animate("x", changes(r.timing, xs, r.transition), ease)
		r.animate("opacity", changes(r.timing, crossed[i], r.transition), "0 0 1 1")
		fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0]))
		r.animate("y", changes(r.timing, ys, r.transition), ease)
		if sides := r.sidesOf(i); sides != nil {
			fmt.Fprintf(r, `<path transform="translate(%s %[1]s)" d="%s" fill="#000" stroke="#000" stroke-width="%s"/></g></g>`,
				num(gapW), polygonPath(sides), num(2*gapW))
			continue
		}
		fmt.Fprintf(r, `<rect width="%s" height="%s" rx="%s" fill="#000"/></g></g>`,
			num(r.cellWidth(Cell{a, i})+2*gapW), num(cellH+2*gapW), num(r.radius(Cell{a, i})+gapW))
	}
	fmt.Fprintf(r, `</mask><g mask="url(#%s-gaps-%s)">`+"\n", r.class, id)
	return func() { r.WriteString("</g>\n") }
}

// elements draws in ID order, so a written value covers the one it replaces.
func (r *renderer) elements() {
	r.drawEntries()
	for id := range r.s.Values {
		r.element(id, false)
		r.element(id, true)
	}
}

// element draws one element through all frames. inTree selects a heap's second
// view, which other structures do not have. In a map only the value is an element, since
// the key and the box stay when it changes.
func (r *renderer) element(id int, inTree bool) {
	const instant = 0.01
	frames := r.s.Frames
	cells := make([]Cell, len(frames)) // where it is in each frame
	first, last := -1, -1              // frames in which it exists
	for k := range frames {
		if c, ok := frames[k].find(id); ok {
			cells[k] = c
			if first < 0 {
				first = k
			}
			last = k
		}
	}
	if first < 0 {
		return // overwritten or removed within the step that wrote it
	}
	if r.s.Empty[id] && !slices.ContainsFunc(frames, func(f Frame) bool { return f.Highlight[id] || f.Marked[id] != "" }) {
		return // the slot behind it already shows an empty cell
	}
	home := cells[first]
	kind := r.s.Structures[home.Structure].Kind
	if inTree && kind != KindHeap {
		return
	}
	at := func(k int, c Cell) point {
		if inTree && c.Structure == home.Structure {
			return r.tree[c.Structure][c.Index]
		}
		p := r.pos[c.Structure][k][c.Index]
		if e := r.entry(c); e != nil {
			p.x += e.value + (textWidth(r.text[id], valueRune)-r.cellW)/2 // as if in the middle of a cell
		}
		return p
	}
	valueOnly := r.entry(home) != nil

	// Before it exists, it waits where it will appear.
	birth, copied := at(first, home), false
	if first > 0 {
		birth = at(first-1, home) // the same cell; new nodes have a position too
		if origin := r.s.Origins[id]; origin >= 0 {
			if c, ok := frames[first-1].find(origin); ok && (!inTree || c.Structure == home.Structure) {
				birth, copied = at(first-1, c), true
			}
		}
	}

	var glow []float64
	var marked []Color
	xs, ys := []key[float64]{{0, birth.x}}, []key[float64]{{0, birth.y}}
	prev := birth
	for k := range frames {
		p, swapped := birth, false
		switch {
		case k >= first && k <= last:
			p = at(k, cells[k])
			swapped = k > first && cells[k] != cells[k-1] && !kind.ends()
		case k == last+1:
			p = at(k, cells[last]) // stay with the cell while being replaced
		case k > last:
			p = prev
		}
		glow = append(glow, 0)
		if frames[k].Highlight[id] {
			glow[k] = 1
		}
		// Appear already marked if written over a marked value, and leave so.
		marked = append(marked, frames[min(max(k, first), last)].Marked[id])
		t := r.startOf(k)
		sideways := swapped && p.x == prev.x && p.y != prev.y
		if sideways || p.x != prev.x {
			xs = append(xs, key[float64]{t, prev.x})
			if sideways {
				xs = append(xs, key[float64]{t + r.transition/2, p.x + math.Copysign(r.aside(), p.y-prev.y)})
			}
			xs = append(xs, key[float64]{t + r.transition, p.x})
		}
		if swapped || p.y != prev.y {
			ys = append(ys, key[float64]{t, prev.y})
			if swapped && !sideways {
				ys = append(ys, key[float64]{t + r.transition/2, (prev.y+p.y)/2 + r.lift(home.Structure, prev, p)})
			}
			ys = append(ys, key[float64]{t + r.transition, p.y})
		}
		prev = p
	}

	shown := []key[float64]{{0, 1}}
	if first > 0 {
		fade := r.transition
		if copied {
			fade = instant
		}
		shown = []key[float64]{{0, 0}, {r.startOf(first), 0}, {r.startOf(first) + fade, 1}}
	}
	if last < len(frames)-1 {
		c, next := cells[last], frames[last+1]
		if kind != KindQueue && !valueOnly && next.alive(c.Structure, c.Index) && !r.s.Empty[next.Order[c.Structure][c.Index]] {
			t := r.settleOf(last + 1) // stay until the replacement has covered it
			shown = append(shown, key[float64]{t, 1}, key[float64]{t + instant, 0})
		} else {
			shown = append(shown, key[float64]{r.startOf(last + 1), 1}, key[float64]{r.settleOf(last + 1), 0})
		}
	}

	// x and y animate on nested groups; together they trace an arc.
	fmt.Fprintf(r, `<g transform="translate(%s 0)" opacity="%s">`, num(xs[0].v), num(shown[0].v))
	r.animate("opacity", shown, "0 0 1 1")
	r.animate("x", xs, ease)
	fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0].v))
	r.animate("y", ys, ease)
	if valueOnly {
		fmt.Fprintf(r, `<text class="value" x="%s" y="%s">%s</text></g></g>`+"\n", num(r.cellW/2), num(cellH/2), esc(r.text[id]))
		return
	}
	radius := r.radius(home)
	if inTree {
		radius = cellH / 2
	}
	box := fmt.Sprintf(`width="%s" height="%s" rx="%s"`, num(r.cellW), num(cellH), num(radius))
	if !r.s.Empty[id] {
		fmt.Fprintf(r, `<rect class="cell" %s/>`, box)
	}
	for _, m := range markLayers("mark", marked) {
		fmt.Fprintf(r, `<rect class="%s" %s opacity="%s">`, m.class, box, num(m.visible[0]))
		r.animate("opacity", changes(r.timing, m.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</rect>")
	}
	fmt.Fprintf(r, `<rect class="glow" %s opacity="%s">`, box, num(glow[0]))
	r.animate("opacity", changes(r.timing, glow, r.transition*0.3), "0 0 1 1")
	r.WriteString("</rect>")
	if !r.s.Empty[id] {
		fmt.Fprintf(r, `<text class="value" x="%s" y="%s">%s</text>`, num(r.cellW/2), num(cellH/2), esc(r.text[id]))
	}
	r.WriteString("</g></g>\n")
}

// overlay is something drawn over a shape in some frames.
type overlay struct {
	class   string
	visible []float64
}

// markLayers returns an overlay for each color that a mark ever has, so that a
// change of color is a cross-fade.
func markLayers(class string, marked []Color) (layers []overlay) {
	for _, color := range colors {
		if !slices.Contains(marked, color) {
			continue
		}
		layer := overlay{class: class}
		if color != Teal {
			layer.class += " " + string(color)
		}
		for _, m := range marked {
			layer.visible = append(layer.visible, truth(m == color))
		}
		layers = append(layers, layer)
	}
	return layers
}

func (r *renderer) pointers() {
	for p, name := range r.s.Pointers {
		var xs, ys []float64
		for k, f := range r.s.Frames {
			c := f.Targets[p]
			slot := 0 // pointers at the same cell stack downwards
			for _, other := range f.Targets[:p] {
				if other == c {
					slot++
				}
			}
			at := r.target(k, c)
			xs = append(xs, at.x+r.cellWidth(c)/2)
			ys = append(ys, at.y+cellH+6+float64(slot)*pointerH)
		}
		fmt.Fprintf(r, `<g class="pointer" transform="translate(%s 0)">`, num(xs[0]))
		r.animate("x", changes(r.timing, xs, r.transition), ease)
		fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0]))
		r.animate("y", changes(r.timing, ys, r.transition), ease)
		fmt.Fprintf(r, `<path d="M0 0l6 8h-12z"/><text y="18">%s</text></g></g>`+"\n", esc(shown(r.s.PointerLabels[p], name)))
	}
}

func (r *renderer) captions(y float64) {
	for k, f := range r.s.Frames {
		visible := make([]float64, len(r.s.Frames))
		visible[k] = 1
		fmt.Fprintf(r, `<text class="caption" x="%s" y="%s" opacity="%s">%s`, num(margin), num(y+16), num(visible[0]), esc(f.Caption))
		r.animate("opacity", changes(r.timing, visible, 0.12), "0 0 1 1")
		r.WriteString("</text>\n")
	}
}

// footer draws the progress bar and the controls.
func (r *renderer) footer(landmarks []landmark, frames int, width, y float64) {
	middle, trackW, trackH := y+46, width-2*margin, 4.0
	if len(landmarks) > 0 {
		trackH = markerH // so that the markers show
	}
	fmt.Fprintf(r, `<rect class="track" x="%s" y="%s" width="%s" height="%s" rx="2"/>`, num(margin), num(middle-trackH/2), num(trackW), num(trackH))
	fmt.Fprintf(r, `<rect class="fill" x="%s" y="%s" width="0" height="%s" rx="2">`, num(margin), num(middle-trackH/2), num(trackH))
	r.animate("width", []key[float64]{{0, 0}, {r.duration, trackW}}, "0 0 1 1")
	r.WriteString("</rect>\n")
	r.markers(landmarks, middle, trackW)

	// Hidden until the script runs, so image embeds never show dead buttons.
	r.WriteString(`<g class="controls" display="none">` + "\n")
	for i, b := range []struct{ action, label, icon string }{
		{"back", "Previous step", `<path d="M20 9v14l-9-7zM9 9h2v14H9z"/>`},
		{"play", "Pause", `<path class="icon-play" display="none" d="M11 8v16l13-8z"/><path class="icon-pause" d="M10 9h4v14h-4zM18 9h4v14h-4z"/>`},
		{"next", "Next step", `<path d="M12 9v14l9-7zM21 9h2v14h-2z"/>`},
	} {
		fmt.Fprintf(r, `<g class="button" data-action="%s" role="button" tabindex="0" aria-label="%s" transform="translate(%s %s)"><rect width="32" height="32" rx="6"/>%s</g>`+"\n",
			b.action, b.label, num(width-margin-104+float64(i)*36), num(y-5), b.icon)
	}
	fmt.Fprintf(r, `<rect class="scrub" role="slider" tabindex="0" aria-label="Step" aria-valuemin="0" aria-valuemax="%d" aria-valuenow="0" x="%s" y="%s" width="%s" height="20" rx="4"/>`+"\n",
		frames-1, num(margin), num(middle-10), num(trackW))
	r.jumps(landmarks, middle, width)
	r.WriteString("</g>\n")
}

// key is a value at a time in seconds.
type key[T any] struct {
	t float64
	v T
}

// changes turns one value per frame into keys that hold between steps and
// change over the first `over` seconds of a step.
func changes[T comparable](t timing, values []T, over float64) []key[T] {
	keys := []key[T]{{0, values[0]}}
	for k := 1; k < len(values); k++ {
		if values[k] != values[k-1] {
			keys = append(keys, key[T]{t.startOf(k), values[k-1]}, key[T]{t.startOf(k) + over, values[k]})
		}
	}
	return keys
}

// animate emits a looping animation of a number for the enclosing element.
// attr "x" and "y" animate a translate transform.
func (r *renderer) animate(attr string, keys []key[float64], spline string) {
	text := make([]key[string], len(keys))
	for i, k := range keys {
		v := num(k.v)
		switch attr {
		case "x":
			v += " 0"
		case "y":
			v = "0 " + v
		}
		text[i] = key[string]{k.t, v}
	}
	r.animateText(attr, text, spline)
}

// animateText emits a SMIL animation, or nothing if the value never changes.
func (r *renderer) animateText(attr string, keys []key[string], spline string) {
	if len(keys) < 2 {
		return
	}
	if end := keys[len(keys)-1]; end.t < r.duration {
		keys = append(keys, key[string]{r.duration, end.v})
	}
	times, values := make([]string, len(keys)), make([]string, len(keys))
	for i, k := range keys {
		times[i] = strconv.FormatFloat(k.t/r.duration, 'f', 6, 64)
		values[i] = k.v
	}
	tag := `animate attributeName="` + attr + `"`
	if attr == "x" || attr == "y" {
		tag = `animateTransform attributeName="transform" type="translate"`
	}
	splines := strings.Repeat(spline+";", len(keys)-1)
	fmt.Fprintf(r, `<%s dur="%ss" repeatCount="indefinite" calcMode="spline" keyTimes="%s" keySplines="%s" values="%s"/>`,
		tag, num(r.duration), strings.Join(times, ";"), splines[:len(splines)-1], strings.Join(values, ";"))
}

// textWidth estimates rendered width; there are no font metrics at compile time.
func textWidth(s string, perRune float64) float64 {
	return float64(utf8.RuneCountInString(s)) * perRune
}

func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*1000)/1000, 'f', -1, 64)
}

func esc(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s)) // a strings.Builder never fails
	return b.String()
}
