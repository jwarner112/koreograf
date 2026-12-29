package koreograf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Geometry and timing of a system.
const (
	travel      = 1.2 // seconds for a message to arrive
	messageH    = 28.0
	messageGap  = 6.0  // between messages that rest side by side
	arrowRoom   = 14.0 // between a resting message and its component
	lineRoom    = 42.0 // of a line for a message to travel along before it rests
	componentW  = 88.0 // the narrowest component
	systemGap   = 56.0 // the least space between rows and between columns
	besideLine  = 24.0 // from a line between columns to its label
	labelLine   = 20.0 // height of a label
	arrowLength = 10.5 // how far an arrowhead covers its line
	thickArrow  = 13.5 // and a thick line
	labelRune   = 9.0  // estimated widths of a letter
	messageRune = 8.2
)

// route is where a message starts and where it rests, both as its centre, and the
// part of the line behind it at each.
type route struct {
	from, to      point
	before, after curve
}

func messageW(text string) float64 { return textWidth(text, messageRune) + 20 }

// stacked reports whether an edge's ends have a gap between their rows, which is
// then where its messages rest. Otherwise they rest between columns.
func (l *layout) stacked(e Edge) bool {
	p := l.s.Frames[0].Places[0]
	return math.Abs(p[e.From].Y-p[e.To].Y) >= 1 || math.Abs(p[e.From].X-p[e.To].X) < 0.5
}

// newSystemLayout places the components of a system, or the boxes of a flowchart, in columns
// as wide as what they hold, with room between them, and between rows, for the
// messages that will pass.
func newSystemLayout(s *Scene) *layout {
	l := &layout{s: s, cellW: componentW, left: margin}
	st, places := s.Structures[0], s.Frames[0].Places[0]
	for i, shape := range st.Shapes {
		text := textWidth(s.Values[s.Frames[0].Order[0][i]], labelRune)
		w := boxWidth(shape, text)
		switch shape {
		case ShapePerson:
			w += 28
		case ShapeQueue:
			w += 12
		}
		l.widths = append(l.widths, max(componentW, w))
	}

	// The space that lines need between columns, and between rows.
	across, down := make([]float64, len(st.Edges)), 0.0
	for i := range st.Edges {
		if label := s.Frames[0].Edges[0][i].Label; label != "" && !l.stacked(st.Edges[i]) {
			across[i] = textWidth(label, labelRune) + lineRoom + arrowRoom
		}
	}
	for _, f := range s.Frames {
		w, n := make([]float64, len(st.Edges)), make([]float64, len(st.Edges))
		for _, m := range f.Sends {
			for i, e := range st.Edges { // lines both ways between two components share their space
				if o := st.Edges[m.Edge]; e.joins(o.From, o.To, e.Directed) || e.joins(o.To, o.From, e.Directed) {
					w[i] += messageW(s.Messages[m.Message].Text) + messageGap
					n[i]++
				}
			}
		}
		arrivals := make([]float64, len(st.Nodes)) // messages that queue up at one component
		for _, m := range f.Sends {
			if e := st.Edges[m.Edge]; l.stacked(e) {
				arrivals[m.arrives(e)]++
			}
		}
		for i, e := range st.Edges {
			if n[i] == 0 {
				continue
			}
			if !l.stacked(e) {
				across[i] = max(across[i], w[i]+lineRoom+arrowRoom)
				continue
			}
			const each = messageH + messageGap
			oneEnd := max(arrivals[e.From], arrivals[e.To])
			down = max(down, max(n[i], oneEnd)*each+lineRoom+arrowRoom)
			if s.Frames[0].Edges[0][i].Label != "" { // which is halfway, so leave room on both sides
				down = max(down, 2*(oneEnd*each+arrowRoom)+labelLine)
			}
		}
	}

	all := make([]int, len(places))
	for i := range all {
		all[i] = i
	}
	centre := l.columnsOf(all, systemGap, across)
	rowRoom := systemGap
	if s.Groups != nil {
		rowRoom += groupRowRoom
	}

	cells := make([]point, len(places))
	for i, p := range places {
		cells[i] = point{centre(p.X) - l.widths[i]/2, p.Y * (cellH + max(rowRoom, down))}
	}
	l.pullTogether(cells, across)
	l.pos = [][][]point{make([][]point, len(s.Frames))}
	for k := range l.pos[0] {
		l.pos[0][k] = cells // nothing moves but the messages
	}
	if s.Mode == ModeFlowchart {
		l.goRound()
		l.weights = l.placeWeights(0)
	}
	for _, f := range s.Frames {
		l.routes = append(l.routes, l.route(f))
	}

	l.placeGroups()

	// Move everything so that nothing, labels and messages included, is cut off.
	low, high := point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}
	include := func(c point, w, h float64) {
		low = point{min(low.x, c.x-w/2), min(low.y, c.y-h/2)}
		high = point{max(high.x, c.x+w/2), max(high.y, c.y+h/2)}
	}
	for i, p := range cells {
		include(point{p.x + l.widths[i]/2, p.y + cellH/2}, l.widths[i], cellH)
	}
	for k, f := range s.Frames {
		for i, m := range f.Sends {
			for _, at := range []point{l.routes[k][i].from, l.routes[k][i].to} {
				include(at, messageW(s.Messages[m.Message].Text), messageH)
			}
		}
	}
	for i, e := range st.Edges {
		line, middle := l.edgeLine(0, 0, i)
		if s.Mode == ModeFlowchart {
			middle = l.weights[0][i]
			for t := range 21 {
				include(line.at(float64(t)/20), 0, 0)
			}
		} else {
			middle = l.beside(e, line, middle)
		}
		if label := s.Frames[0].Edges[0][i].Label; label != "" {
			include(middle, textWidth(label, labelRune), labelLine)
		}
	}
	for _, g := range l.groups {
		include(g.at.plus(point{g.w / 2, g.h / 2}), g.w, g.h)
	}
	l.placeWindows(low, high)
	for _, w := range l.windows {
		include(w.at.plus(point{w.w / 2, w.h / 2}), w.w, w.h)
	}
	top := margin
	if s.Title != "" {
		top += titleH
	}
	// A drawing narrower than its captions sits in the middle.
	l.width = max(high.x-low.x+2*margin, s.textW())
	by := point{(l.width - high.x - low.x) / 2, top - low.y}
	for i := range cells {
		cells[i] = cells[i].plus(by)
	}
	for _, routes := range l.routes {
		for i, r := range routes {
			routes[i] = route{r.from.plus(by), r.to.plus(by), r.before.plus(by), r.after.plus(by)}
		}
	}
	for i, d := range l.detours {
		l.detours[i] = detour{d.line.plus(by), d.middle.plus(by)}
	}
	if s.Mode == ModeFlowchart {
		for i := range l.weights[0] { // which every frame shares
			l.weights[0][i] = l.weights[0][i].plus(by)
		}
	}
	for i, g := range l.groups {
		l.groups[i].at, l.groups[i].label = g.at.plus(by), g.label.plus(by)
	}
	for i := range l.windows {
		l.windows[i].at = l.windows[i].at.plus(by)
	}
	l.top, l.tree = []float64{top}, [][]point{nil}
	l.height = high.y + by.y + rowGap
	return l
}

// columnsOf finds where the columns of some components go, given the least space between them and
// how much each line needs. It returns the centre of any place across, counted in columns.
func (l *layout) columnsOf(nodes []int, least float64, across []float64) func(x float64) float64 {
	s, st, places := l.s, l.s.Structures[0], l.s.Frames[0].Places[0]
	origin, last := math.Inf(1), 0.0
	for _, i := range nodes {
		origin, last = min(origin, math.Floor(places[i].X)), max(last, math.Ceil(places[i].X))
	}
	if len(nodes) == 0 {
		origin = 0
	}
	columns := int(last-origin) + 1

	// A component between two columns counts towards both.
	width, gap := make([]float64, columns), make([]float64, columns)
	for c := range columns {
		gap[c] = least
		for _, i := range nodes {
			if math.Abs(places[i].X-origin-float64(c)) < 1 {
				width[c] = max(width[c], l.widths[i])
			}
		}
	}
	if len(nodes) == len(places) {
		l.labelColumns(width)
	}
	centre := func(x float64) float64 {
		x -= origin
		c := int(x)
		at := 0.0
		for i := range c {
			at += width[i]/2 + gap[i] + width[i+1]/2
		}
		if c+1 < columns {
			at += (x - float64(c)) * (width[c]/2 + gap[c] + width[c+1]/2)
		}
		return at
	}
	// Leave room for a line from a box to itself, on either side of it.
	for i, e := range st.Edges {
		if s.Mode != ModeFlowchart || e.From != e.To {
			continue
		}
		p := places[e.From]
		if slices.ContainsFunc(places, func(q Point) bool { return q != p && math.Abs(q.Y-p.Y) < 1 }) {
			for _, c := range []float64{math.Floor(p.X), math.Ceil(p.X)} {
				gap[int(c)] = max(gap[int(c)], textWidth(s.Frames[0].Edges[0][i].Label, labelRune)+systemGap)
			}
		}
	}
	// Widen the gaps that are too narrow, shortest lines first, since that may
	// already make enough room for the longer ones.
	span := func(i int) (left, right int) {
		left, right = st.Edges[i].From, st.Edges[i].To
		if places[left].X > places[right].X {
			left, right = right, left
		}
		return left, right
	}
	length := func(i int) float64 {
		left, right := span(i)
		return places[right].X - places[left].X
	}
	byLength := make([]int, len(st.Edges))
	for i := range byLength {
		byLength[i] = i
	}
	slices.SortStableFunc(byLength, func(a, b int) int { return cmp.Compare(length(a), length(b)) })
	for _, i := range byLength {
		if e := st.Edges[i]; l.stacked(e) || !slices.Contains(nodes, e.From) || !slices.Contains(nodes, e.To) {
			continue
		}
		left, right := span(i)
		room := centre(places[right].X) - l.widths[right]/2 - centre(places[left].X) - l.widths[left]/2
		if room < across[i] {
			gap[int(places[left].X-origin)] += (across[i] - room) / min(1, length(i))
		}
	}
	return centre
}

// route finds where a frame's messages travel. Each rests on its line, as near
// to where it arrives as it can without covering a component or another message.
// It starts just outside its sender, so that the whole trip can be seen.
func (l *layout) route(f Frame) (out []route) {
	type box struct {
		c    point
		w, h float64
	}
	overlap := func(a, b box, apart float64) bool {
		return math.Abs(a.c.x-b.c.x) < (a.w+b.w)/2+apart && math.Abs(a.c.y-b.c.y) < (a.h+b.h)/2+apart
	}
	cells := l.pos[0][0]
	var components, resting []box
	for i, p := range cells {
		components = append(components, box{point{p.x + l.widths[i]/2, p.y + cellH/2}, l.widths[i], cellH})
	}
	for _, m := range f.Sends {
		e := l.s.Structures[0].Edges[m.Edge]
		line, _ := l.edgePath(cells[e.From], cells[e.To], e, l.bow(0, e))
		from, to := e.From, e.To
		if m.Back {
			from, to = to, from
			slices.Reverse(line[:])
		}
		w := messageW(l.s.Messages[m.Message].Text)
		rest, end := box{line.at(0.5), w, messageH}, 0.5
		const samples = 200
		for i := range samples + 1 {
			t := 1 - float64(i)/samples
			at := box{line.at(t), w, messageH}
			if overlap(at, components[to], arrowRoom) ||
				slices.ContainsFunc(components, func(b box) bool { return overlap(at, b, 0) }) ||
				slices.ContainsFunc(resting, func(b box) bool { return overlap(at, b, messageGap) }) {
				continue
			}
			rest, end = at, t
			break
		}
		start := 0.0
		for start < end && overlap(box{line.at(start), w, messageH}, components[from], 0) {
			start += 1.0 / samples
		}
		start = min(start, end)
		resting = append(resting, rest)
		// The line behind the message, leaving out an arrowhead that points at its sender.
		head := 0.0
		if e.Both {
			head = e.head() / max(e.head(), math.Hypot(line[3].x-line[0].x, line[3].y-line[0].y))
		}
		out = append(out, route{line.at(start), rest.c, line.between(head, start), line.between(head, end)})
	}
	return out
}

// beside is where a line's label goes: above a line between columns, clear of the
// messages that rest on it, or halfway along one between rows, which it interrupts.
func (l *layout) beside(e Edge, line curve, middle point) point {
	if l.stacked(e) {
		return middle
	}
	return point{middle.x, middle.y - besideLine}
}

// system draws groups, then lines and trails, then messages, components and inspectors.
func (r *renderer) system() {
	fmt.Fprintf(r, "<defs>%s</defs>\n", r.arrowheads())
	r.groupBoxes()
	r.tethers()
	for i := range r.s.Structures[0].Edges {
		r.edge(0, i)
	}
	r.groupLabels()
	for k, f := range r.s.Frames {
		for i, m := range f.Sends {
			r.message(k, r.routes[k][i], r.s.Messages[m.Message].Text)
		}
	}
	for i := range r.s.Structures[0].Nodes {
		r.component(i)
	}
	r.inspectors()
}

func (t timing) fade() float64 { return t.transition / 8 }

// departs is when the messages of frame k start to move.
func (t timing) departs(k int) float64 { return t.startOf(k) + t.fade() }

// during shows something for frame k only. It appears once whatever the frame
// before showed has gone, since a reply often starts where a message rested.
func (r *renderer) during(k int) []key[float64] {
	only := make([]bool, len(r.s.Frames))
	only[k] = true
	return r.spells(only)
}

// trails light up an edge behind each message that travels along it.
func (r *renderer) trails(edge int) {
	for k, routes := range r.routes {
		for i, at := range routes {
			if r.s.Frames[k].Sends[i].Edge != edge {
				continue
			}
			before, after := at.before.String(), at.after.String()
			fmt.Fprintf(r, `<path class="trail%s" d="%s" opacity="0">`, r.s.Structures[0].Edges[edge].trail(), before)
			r.animate("opacity", r.during(k), "0 0 1 1")
			if before != after {
				r.animateText("d", []key[string]{{0, before}, {r.departs(k), before}, {r.settleOf(k), after}}, ease)
			}
			r.WriteString("</path>\n")
		}
	}
}

// message draws a message that is sent in frame k and is gone after it.
func (r *renderer) message(k int, at route, text string) {
	move := func(from, to float64) []key[float64] {
		if from == to {
			return []key[float64]{{0, from}}
		}
		return []key[float64]{{0, from}, {r.departs(k), from}, {r.settleOf(k), to}}
	}
	fmt.Fprintf(r, `<g class="message" transform="translate(%s 0)" opacity="0">`, num(at.from.x))
	r.animate("opacity", r.during(k), "0 0 1 1")
	r.animate("x", move(at.from.x, at.to.x), ease)
	fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(at.from.y))
	r.animate("y", move(at.from.y, at.to.y), ease)
	w := messageW(text)
	fmt.Fprintf(r, `<rect x="%s" y="%s" width="%s" height="%s" rx="%s"/><text>%s</text></g></g>`+"\n",
		num(-w/2), num(-messageH/2), num(w), num(messageH), num(messageH/2), esc(text))
}

func (r *renderer) component(i int) {
	id, w := r.s.Frames[0].Order[0][i], r.widths[i]
	shape := r.s.Structures[0].Shapes[i]
	p := r.pos[0][0][i]
	path, detail, label := outlineOf(shape, w)
	fmt.Fprintf(r, `<g class="component" transform="translate(%s %s)"><path class="cell" d="%s"/>`, num(p.x), num(p.y), path)

	current, visited := r.presence(i)
	for _, over := range []struct {
		class string
		keys  []key[float64]
	}{{"visited", visited}, {"current", current}} {
		if over.keys != nil {
			fmt.Fprintf(r, `<path class="%s" d="%s" opacity="0">`, over.class, path)
			r.animate("opacity", over.keys, "0 0 1 1")
			r.WriteString("</path>")
		}
	}

	var glow []float64
	var marked []Color
	for _, f := range r.s.Frames {
		glow, marked = append(glow, truth(f.Highlight[id])), append(marked, f.Marked[id])
	}
	for _, over := range append(markLayers("mark", marked), overlay{"glow", glow}) {
		if !slices.Contains(over.visible, 1) {
			continue
		}
		fmt.Fprintf(r, `<path class="%s" d="%s" opacity="%s">`, over.class, path, num(over.visible[0]))
		r.animate("opacity", changes(r.timing, over.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</path>")
	}
	r.WriteString(detail)
	fmt.Fprintf(r, `<text x="%s" y="%s">%s</text>`, num(label.x), num(label.y), esc(r.s.Values[id]))
	if current != nil { // the same text again, to stand out on the fill
		fmt.Fprintf(r, `<text class="here" x="%s" y="%s" opacity="0">%s`, num(label.x), num(label.y), esc(r.s.Values[id]))
		r.animate("opacity", current, "0 0 1 1")
		r.WriteString("</text>")
	}
	r.WriteString("</g>\n")
}

// outlineOf returns a shape's outline, whatever is drawn on top of it, and the
// centre of its label.
func outlineOf(shape ComponentShape, w float64) (path, detail string, label point) {
	h, width := num(cellH), num(w)
	label = point{w / 2, cellH / 2}
	if sides := corners(shape, w); sides != nil {
		return polygonPath(sides), "", label
	}
	switch shape {
	case ShapeTerminal:
		return roundedPath(w, cellH/2), "", label
	case ShapeDatabase: // a cylinder
		label.y += 5
		return "M0 7A" + num(w/2) + " 7 0 0 1 " + width + " 7V" + num(cellH-7) + "A" + num(w/2) + " 7 0 0 1 0 " + num(cellH-7) + "Z",
			`<path class="detail" d="M0 7A` + num(w/2) + ` 7 0 0 0 ` + width + ` 7"/>`, label
	case ShapeQueue: // a cylinder on its side
		label.x -= 4
		end := num(w - 8)
		return "M8 0H" + end + "A8 28 0 0 1 " + end + " " + h + "H8A8 28 0 0 1 8 0Z",
			`<path class="detail" d="M` + end + ` 0A8 28 0 0 0 ` + end + " " + h + `"/>`, label
	case ShapePerson:
		label.x += 14
		return roundedPath(w, cellH/2), `<path class="figure" d="M18 21a7 7 0 1 1 14 0a7 7 0 1 1 -14 0ZM13 42a12 11 0 0 1 24 0Z"/>`, label
	}
	return roundedPath(w, 8), "", label
}

func roundedPath(w, radius float64) string {
	arc := func(x, y float64) string {
		return "A" + num(radius) + " " + num(radius) + " 0 0 1 " + num(x) + " " + num(y)
	}
	return "M" + num(radius) + " 0H" + num(w-radius) + arc(w, radius) + "V" + num(cellH-radius) + arc(w-radius, cellH) +
		"H" + num(radius) + arc(0, cellH-radius) + "V" + num(radius) + arc(radius, 0) + "Z"
}
