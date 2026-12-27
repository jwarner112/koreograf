package koreograf

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Geometry and timing of a flowchart.
const (
	stride     = 0.9  // seconds to get from one box to the next
	slant      = 18.0 // how far an input or output leans
	decisionPt = 0.6  // how much of a decision's width is wide enough for its text
	besideBox  = 14.0 // from a box to a line that goes round it
	closeLines = 14.0 // lines nearer than this are hard to tell apart
)

// detour is a line that goes round the side of what is in its way.
type detour struct {
	line   curve
	middle point
}

// boxWidth is how wide a flowchart's box must be for its text.
func boxWidth(shape ComponentShape, text float64) float64 {
	switch shape {
	case ShapeTerminal:
		return text + 44
	case ShapeDecision:
		return (text + 12) / decisionPt
	case ShapeInput, ShapeOutput:
		return text + 24 + 2*slant
	}
	return text + 32
}

// corners returns the outline of a box with straight sides, from its top left, or
// nil for a shape that has rounded corners.
func corners(shape ComponentShape, w float64) []point {
	switch shape {
	case ShapeDecision:
		return []point{{w / 2, 0}, {w, cellH / 2}, {w / 2, cellH}, {0, cellH / 2}}
	case ShapeInput, ShapeOutput:
		return []point{{slant, 0}, {w, 0}, {w - slant, cellH}, {0, cellH}}
	}
	return nil
}

// sidesOf returns the corners of node i, if its shape has straight sides.
func (l *layout) sidesOf(i int) []point {
	if l.widths == nil {
		return nil
	}
	return corners(l.s.Structures[0].Shapes[i], l.boxW(i))
}

func polygonPath(corners []point) string {
	path := ""
	for i, p := range corners {
		path += string("ML"[min(i, 1)]) + num(p.x) + " " + num(p.y)
	}
	return path + "Z"
}

// reach is the distance from the centre of node i to its outline, in the direction
// of a unit vector.
func (l *layout) reach(i int, ux, uy float64) float64 {
	sides := l.sidesOf(i)
	for k, p := range sides {
		// Where the ray from the centre meets the side from p to q.
		q := sides[(k+1)%len(sides)]
		px, py := p.x-l.boxW(i)/2, p.y-cellH/2
		dx, dy := q.x-p.x, q.y-p.y
		cross := ux*dy - uy*dx
		if math.Abs(cross) < 1e-9 {
			continue
		}
		along, part := (px*dy-py*dx)/cross, (px*uy-py*ux)/cross
		if along > 0 && part >= -1e-9 && part <= 1+1e-9 {
			return along
		}
	}
	return outline(l.boxW(i), l.radiusOf(i), ux, uy)
}

// fromPolygon is how far q is from a shape with straight sides, or 0 inside it.
func fromPolygon(q point, sides []point) float64 {
	inside, nearest := true, math.Inf(1)
	for k, a := range sides {
		b := sides[(k+1)%len(sides)]
		dx, dy := b.x-a.x, b.y-a.y
		if dx*(q.y-a.y)-dy*(q.x-a.x) < 0 { // the corners go clockwise
			inside = false
		}
		t := max(0, min(1, ((q.x-a.x)*dx+(q.y-a.y)*dy)/(dx*dx+dy*dy)))
		nearest = min(nearest, math.Hypot(q.x-a.x-t*dx, q.y-a.y-t*dy))
	}
	if inside {
		return 0
	}
	return nearest
}

// edgeLine returns where edge i runs in frame k, and its midpoint.
func (l *layout) edgeLine(a, k, i int) (curve, point) {
	if d, ok := l.detours[i]; ok {
		return d.line, d.middle
	}
	e := l.s.Structures[a].Edges[i]
	bow := l.bow(a, e)
	for j := range l.detours { // no need to make room for the way back if it goes round
		if o := l.s.Structures[a].Edges[j]; o.From == e.To && o.To == e.From {
			bow = 0
		}
	}
	return l.edgePath(l.pos[a][k][e.From], l.pos[a][k][e.To], e, bow)
}

// goRound finds the lines that cannot be straight, because they lead back up or a
// box is in the way, and takes each round the side. It is still a single curve.
func (l *layout) goRound() {
	edges, cells := l.s.Structures[0].Edges, l.pos[0][0]
	var long []int
	for i, e := range edges {
		up := e.From == e.To || cells[e.To].y < cells[e.From].y-1
		line, _ := l.edgePath(cells[e.From], cells[e.To], e, 0)
		for j := range cells {
			up = up || j != e.From && j != e.To && l.under(line, 0, Cell{0, j})
		}
		if up {
			long = append(long, i)
		}
	}
	l.detours = map[int]detour{}
	for _, i := range long {
		l.detours[i] = detour{} // so that the others know which lines go round
	}
	var placed []curve
	for i := range edges {
		if !slices.Contains(long, i) {
			line, _ := l.edgeLine(0, 0, i)
			placed = append(placed, line)
		}
	}
	// The shortest go first, so that longer ones go round them. Those from a box to
	// itself go last, as they can take whichever side is left.
	slices.SortStableFunc(long, func(i, j int) int {
		far := func(e Edge) float64 {
			if e.From == e.To {
				return math.Inf(1)
			}
			return math.Hypot(cells[e.From].x-cells[e.To].x, 2*(cells[e.From].y-cells[e.To].y))
		}
		return cmp.Compare(far(edges[i]), far(edges[j]))
	})
	for _, i := range long {
		e := edges[i]
		sides, shape, least := []point{{1, 0}, {-1, 0}}, l.aroundSide, 40.0
		if e.From == e.To {
			shape, least = l.loopAt, 76
		} else if math.Abs(cells[e.From].y-cells[e.To].y) < 1 { // in one row, so over or under it
			sides = []point{{0, -1}, {0, 1}}
		}
		best, cost := curve{}, math.Inf(1)
		for _, side := range sides {
			for out := least; out < 800; out += 12 {
				line := shape(e, side, out)
				if c := out + l.trouble(e, line, placed, l.s.Frames[0].Edges[0][i].Label); c < cost {
					best, cost = line, c
				}
			}
		}
		l.detours[i] = detour{best, best.at(0.5)}
		placed = append(placed, best)
	}
}

// loopAt is a line from a box to itself, at its left or right side.
func (l *layout) loopAt(e Edge, side point, out float64) curve {
	const apart, spread = 14.0, 60.0 // of its ends from the middle, and of its bends from those: about as high as a box
	at := func(down, extra float64) point {
		dx, dy := side.x*l.boxW(e.From)/2, down*apart
		far := math.Hypot(dx, dy)
		d := l.reach(e.From, dx/far, dy/far) + extra
		p := l.pos[0][0][e.From]
		return point{p.x + l.boxW(e.From)/2 + dx/far*d, p.y + cellH/2 + dy/far*d}
	}
	from, to := at(1, 0), at(-1, e.gap())
	far := side.x * out
	return curve{from, {from.x + far, from.y + spread}, {to.x + far, to.y - spread}, to}
}

// aroundSide is a line that leaves and arrives at the same side of its boxes, and
// bends as far out as given.
func (l *layout) aroundSide(e Edge, side point, out float64) curve {
	centre := func(i int, extra float64) point {
		p, d := l.pos[0][0][i], l.reach(i, side.x, side.y)+extra
		return point{p.x + l.boxW(i)/2 + side.x*d, p.y + cellH/2 + side.y*d}
	}
	from, to := centre(e.From, 0), centre(e.To, e.gap()) // as in edgePath, so that the arrowhead shows
	along := func(p point) float64 { return p.x*side.x + p.y*side.y }
	far := max(along(from), along(to)) + out
	bend := func(p point) point {
		by := far - along(p)
		return point{p.x + side.x*by, p.y + side.y*by}
	}
	return curve{from, bend(from), bend(to), to}
}

// trouble is how much is wrong with taking a line this way, in units of distance:
// a longer way round is better than any of it.
func (l *layout) trouble(e Edge, line curve, placed []curve, label string) (cost float64) {
	const samples = 40
	near := func(p, q point, by float64) bool { return math.Hypot(p.x-q.x, p.y-q.y) < by }
	text := line.at(0.5)
	for i, c := range l.pos[0][0] {
		centre := point{c.x + l.boxW(i)/2, c.y + cellH/2}
		apart, first, last := besideBox, 0, samples
		if i == e.From || i == e.To { // it must touch these, but not cross them
			apart, first, last = 0, 3, samples-3
		}
		for s := first; s <= last && !(e.From == e.To && i == e.From); s++ { // a loop starts and ends here
			q := line.at(float64(s) / samples)
			if math.Abs(q.x-centre.x) < l.boxW(i)/2+apart && math.Abs(q.y-centre.y) < cellH/2+apart {
				cost += 1000
				break
			}
		}
		room := touching
		if e.From == e.To {
			room = besideBox // its label is right beside the box, so would look crowded
		}
		if label != "" && math.Abs(text.x-centre.x) < (l.boxW(i)+textWidth(label, labelRune))/2+room && math.Abs(text.y-centre.y) < (cellH+labelLine)/2 {
			cost += 300
		}
	}
	for _, other := range placed {
		cost += 80 * float64(crossings(line, other))
		// One line should not seem to go on as another.
		if near(line[0], other[3], closeLines) || near(line[3], other[0], closeLines) {
			cost += 200
		}
		for s := 8; s <= samples-8; s++ { // they may meet at their ends
			q := line.at(float64(s) / samples)
			for t := range samples + 1 {
				if near(q, other.at(float64(t)/samples), closeLines) {
					cost += 5
					break
				}
			}
		}
	}
	return cost
}

// crossings counts how often two lines cross, which may be more than once.
func crossings(a, b curve) (n int) {
	const parts = 24
	turn := func(p, q, r point) bool { return (q.x-p.x)*(r.y-p.y) > (q.y-p.y)*(r.x-p.x) }
	for i := range parts {
		p, q := a.at(float64(i)/parts), a.at(float64(i+1)/parts)
		for j := range parts {
			r, s := b.at(float64(j)/parts), b.at(float64(j+1)/parts)
			if turn(p, q, r) != turn(p, q, s) && turn(r, s, p) != turn(r, s, q) {
				n++
			}
		}
	}
	return n
}

// flowchart draws lines with the trail along them, then boxes.
func (r *renderer) flowchart() {
	fmt.Fprintf(r, "<defs>%s</defs>\n", r.arrowheads())
	for i := range r.s.Structures[0].Edges {
		r.edge(0, i)
	}
	for i := range r.s.Structures[0].Nodes {
		r.component(i)
	}
}

// answers draws the taken part of a line's label over the whole of it: brightly
// on the way, and then quietly. Letters keep their places, whatever the font, since
// the rest of the label is there too, unseen.
func (r *renderer) answers(i int, at point) {
	answers := r.s.Structures[0].Answers[i]
	if answers[0] == "" {
		return
	}
	draw := func(class string, answer int, visible []key[float64]) {
		fmt.Fprintf(r, `<text class="weight %s" x="%s" y="%s" opacity="0">`, class, num(at.x), num(at.y))
		for j, text := range answers {
			if j > 0 {
				fmt.Fprintf(r, `<tspan class="unseen">%s</tspan>`, answerGap)
			}
			if j == answer {
				r.WriteString(esc(text))
			} else {
				fmt.Fprintf(r, `<tspan class="unseen">%s</tspan>`, esc(text))
			}
		}
		r.animate("opacity", visible, "0 0 1 1")
		r.WriteString("</text>\n")
	}
	var taken []int
	for k, f := range r.s.Frames {
		if f.Via != i || f.Answer == none {
			continue
		}
		if !slices.Contains(taken, f.Answer) {
			taken = append(taken, f.Answer)
			draw("taken", f.Answer, []key[float64]{{0, 0}, {r.settleOf(k) - r.fade(), 0}, {r.settleOf(k), 1}})
		}
		draw("taking", f.Answer, r.during(k))
	}
}

// walks lights a line on the way along it, and leaves a quieter trail behind.
func (r *renderer) walks(i int) {
	var frames []int
	for k, f := range r.s.Frames {
		if f.Via == i {
			frames = append(frames, k)
		}
	}
	if len(frames) == 0 {
		return
	}
	e := r.s.Structures[0].Edges[i]
	line, _ := r.edgeLine(0, 0, i)
	// Leave out the arrowhead, as the line under it does not show.
	const samples = 100
	end := 1.0
	for end > 0.5 && math.Hypot(line.at(end).x-line[3].x, line.at(end).y-line[3].y) < e.head() {
		end -= 1.0 / samples
	}
	first := r.settleOf(frames[0])
	fmt.Fprintf(r, `<path class="walked%s" d="%s" opacity="0">`, e.class(), line.upTo(end))
	r.flow(e)
	r.animate("opacity", []key[float64]{{0, 0}, {first - r.fade(), 0}, {first, 1}}, "0 0 1 1")
	r.WriteString("</path>\n")
	for _, k := range frames {
		// A part of a curve does not grow evenly into the rest, so go there in small steps.
		const parts = 10
		start := line.upTo(end / samples).String()
		keys := []key[string]{{0, start}}
		for p := range parts + 1 {
			t := float64(p) / parts
			far := end * max(1.0/samples, t*t*(3-2*t)) // slow at both ends
			keys = append(keys, key[string]{r.departs(k) + t*(r.settleOf(k)-r.fade()-r.departs(k)), line.upTo(far).String()})
		}
		fmt.Fprintf(r, `<path class="trail%s" d="%s" opacity="0">`, e.trail(), start)
		r.animate("opacity", r.during(k), "0 0 1 1")
		r.animateText("d", keys, "0 0 1 1")
		r.WriteString("</path>\n")
	}
}

// presence says when box i is the current one, and when it has been visited. It
// lights up as the line to it is complete, and goes quiet as the next one starts.
func (r *renderer) presence(i int) (current, visited []key[float64]) {
	here := false
	for k, f := range r.s.Frames {
		switch now := f.At == i; {
		case now && !here:
			if current == nil {
				current, visited = []key[float64]{{0, 0}}, []key[float64]{{0, 0}}
			}
			from, to := r.settleOf(k)-r.fade(), r.settleOf(k)
			current = append(current, key[float64]{from, 0}, key[float64]{to, 1})
			if len(visited) == 1 {
				visited = append(visited, key[float64]{from, 0}, key[float64]{to, 1})
			}
		case !now && here:
			current = append(current, key[float64]{r.startOf(k), 1}, key[float64]{r.startOf(k) + r.fade(), 0})
		}
		here = f.At == i
	}
	return current, visited
}
