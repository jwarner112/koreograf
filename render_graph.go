package koreograf

import (
	"fmt"
	"math"
	"slices"
)

// graph draws a graph's edges and node names.
func (r *renderer) graph(a int) {
	r.weights = r.placeWeights(a)
	for i := range r.s.Structures[a].Edges {
		r.edge(a, i)
	}
	r.nodeNames(a)
}

// nodeNames draws the names of a structure's nodes, if any of them shows a value
// other than its name.
func (r *renderer) nodeNames(a int) {
	if !r.named(a) {
		return
	}
	for i, name := range r.s.Structures[a].Nodes {
		var at []point
		var visible []float64
		for k := range r.s.Frames {
			p := r.pos[a][k][i]
			at = append(at, point{p.x + 4, p.y - 2})
			visible = append(visible, truth(r.s.Frames[k].alive(a, i)))
		}
		r.movingText("node-name", name, at, visible)
	}
}

func truth(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// named reports whether a graph needs its node names drawn beside the nodes. In lists
// and trees they only serve the notation, and a map has them in its nodes.
func (l *layout) named(a int) bool {
	return l.s.Structures[a].Kind == KindGraph && l.differ(a)
}

// differ reports whether any node ever has a value other than its name.
func (l *layout) differ(a int) bool {
	names := l.s.Structures[a].Nodes
	return slices.ContainsFunc(l.s.Frames, func(f Frame) bool {
		for i, id := range f.Order[a] {
			if id != none && !l.s.isBucket(Cell{a, i}) && l.s.Values[id] != names[i] {
				return true
			}
		}
		return false
	})
}

// edge draws one edge through all frames.
func (r *renderer) edge(a, i int) {
	e := r.s.Structures[a].Edges[i]
	n := len(r.s.Frames)
	lines, ends := make([]curve, n), make([][2]int, n)
	var paths, labels []string
	var middles []point
	var exists, glow []float64
	var marked []Color
	for k, f := range r.s.Frames {
		line, middle := r.edgeLine(a, k, i)
		if r.s.Mode == ModeSystem {
			middle = r.beside(e, line, middle)
		} else {
			middle = r.weights[k][i]
		}
		lines[k], ends[k] = line, [2]int{e.From, e.To}
		paths, middles = append(paths, line.String()), append(middles, middle)
		var st EdgeState
		if i < len(f.Edges[a]) {
			st = f.Edges[a][i]
		}
		exists, glow = append(exists, truth(st.Exists)), append(glow, truth(st.Highlight && st.Exists))
		if !st.Exists {
			st.Marked = ""
		}
		marked = append(marked, st.Marked)
		labels = append(labels, st.Label)
	}

	marker, size := "", ""
	if e.Style == Thick {
		size = "-thick"
	}
	if e.Both {
		marker = fmt.Sprintf(` marker-start="url(#%s-arrow-back%s)"`, r.class, size)
	}
	if e.Both || e.Directed {
		marker += fmt.Sprintf(` marker-end="url(#%s-arrow%s)"`, r.class, size)
	}
	var overlays []overlay
	for _, over := range append(markLayers("link-mark", marked), overlay{"link-glow", glow}) {
		if slices.Contains(over.visible, 1) {
			overlays = append(overlays, over)
		}
	}
	// A color goes between a line and its arrowheads, which are then drawn by themselves. It
	// ends inside them, since it is wider than their tips.
	heads, start, under := "", "", paths
	if marker != "" && len(overlays) > 0 {
		heads, marker, under = marker, "", nil
		for _, line := range lines {
			under = append(under, line.inside(e).String())
		}
		if e.Both && e.Style != "" { // keep any dashes in step with the line's own
			start = fmt.Sprintf(` stroke-dashoffset="%s"`, num(e.head()/2))
		}
	}
	done := r.gaps(fmt.Sprintf("%d-%d", a, i), a, lines, ends, exists)
	fmt.Fprintf(r, `<path class="link%s"%s d="%s" opacity="%s">`, e.class(), marker, paths[0], num(exists[0]))
	r.flow(e)
	r.animateText("d", changes(r.timing, paths, r.transition), ease)
	r.animate("opacity", changes(r.timing, exists, r.transition), "0 0 1 1")
	r.WriteString("</path>\n")
	for _, over := range overlays {
		fmt.Fprintf(r, `<path class="%s%s"%s d="%s" opacity="%s">`, over.class, e.class(), start, under[0], num(over.visible[0]))
		r.flow(e)
		r.animateText("d", changes(r.timing, under, r.transition), ease)
		r.animate("opacity", changes(r.timing, over.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</path>\n")
	}

	r.trails(i) // only a system has any
	r.walks(i)  // and only a flowchart has these
	if heads != "" {
		fmt.Fprintf(r, `<path class="heads"%s d="%s" opacity="%s">`, heads, paths[0], num(exists[0]))
		r.animateText("d", changes(r.timing, paths, r.transition), ease)
		r.animate("opacity", changes(r.timing, exists, r.transition), "0 0 1 1")
		r.WriteString("</path>\n")
	}
	done()

	// One text per distinct label, cross-fading.
	var drawn []string
	for _, label := range labels {
		if label == "" || slices.Contains(drawn, label) {
			continue
		}
		drawn = append(drawn, label)
		var visible []float64
		for k := range labels {
			visible = append(visible, truth(labels[k] == label && exists[k] == 1))
		}
		r.movingText("weight", label, middles, visible)
	}
	if r.s.Mode == ModeFlowchart {
		r.answers(i, middles[0])
	}
}

// class is what an edge's style adds to the class of its path.
func (e Edge) class() string {
	if e.Style == "" {
		return ""
	}
	return " " + string(e.Style)
}

// trail is the class of what lights up along an edge: as wide as it, but solid.
func (e Edge) trail() string {
	if e.Style == Thick {
		return e.class()
	}
	return ""
}

// gap is how far short of a node a directed edge ends, for its arrowhead to show.
func (e Edge) gap() float64 {
	if e.Style == Thick {
		return 5
	}
	return 2
}

// head is how much of its edge an arrowhead covers.
func (e Edge) head() float64 {
	if e.Style == Thick {
		return thickArrow
	}
	return arrowLength
}

// inside returns the part of an edge's line that ends halfway into its arrowheads.
func (c curve) inside(e Edge) curve {
	// A curve sets off, and arrives, at three times the distance to its control point.
	cut := func(p, q point) float64 {
		return min(0.45, e.head()/2/max(1, 3*math.Hypot(q.x-p.x, q.y-p.y)))
	}
	from, to := 0.0, 1-cut(c[2], c[3])
	if e.Both {
		from = cut(c[0], c[1])
	}
	return c.between(from, to)
}

// flow moves the dashes or dots of an edge along it, for as long as the drawing
// plays. It ends on a whole number of them, so that the loop does not show.
func (r *renderer) flow(e Edge) {
	if !e.Moves {
		return
	}
	const speed = 28.0 // units per second
	period := 14.0     // of a dash and its gap, as in style.css
	if e.Style == Dotted {
		period = 6
	}
	far := max(1, math.Round(speed*r.duration/period)) * period
	r.animate("stroke-dashoffset", []key[float64]{{0, 0}, {r.duration, -far}}, "0 0 1 1")
}

// placeWeights chooses where each edge's weight goes in each frame: halfway along,
// or as near to that as keeps it clear of other edges, weights and nodes. Where two
// edges cross, a weight on the crossing could belong to either.
//
// It allows for every edge and weight there will ever be, so that weights move only
// when nodes do.
func (l *layout) placeWeights(a int) [][]point {
	edges, frames := l.s.Structures[a].Edges, l.s.Frames
	widths := make([]float64, len(edges)) // 0 if it never has a weight
	for _, f := range frames {
		for i, e := range f.Edges[a] {
			if e.Label != "" {
				widths[i] = max(widths[i], textWidth(e.Label, 8.5))
			}
		}
	}
	const height, samples, farthest = 14.0, 60, 0.3
	const tight, roomy = 4.0, 14.0 // space around a weight
	out := make([][]point, len(frames))
	for k := range frames {
		if k > 0 && slices.Equal(l.pos[a][k], l.pos[a][k-1]) {
			out[k] = out[k-1]
			continue
		}
		lines := make([]curve, len(edges))
		out[k] = make([]point, len(edges))
		for i := range edges {
			lines[i], out[k][i] = l.edgeLine(a, k, i)
		}
		// conflicts counts what is too near a weight at p. Weights are placed in order.
		conflicts := func(i int, p point, apart float64) (n int) {
			w, h := widths[i]/2+apart, height/2+apart
			for j, line := range lines {
				if j == i {
					continue
				}
				for s := range samples + 1 {
					if q := line.at(float64(s) / samples); math.Abs(q.x-p.x) < w && math.Abs(q.y-p.y) < h {
						n++
						break
					}
				}
				if q := out[k][j]; j < i && widths[j] > 0 && math.Abs(q.x-p.x) < w+widths[j]/2 && math.Abs(q.y-p.y) < h+height/2 {
					n++
				}
			}
			for node, q := range l.pos[a][k] {
				if math.Abs(q.x+l.boxW(node)/2-p.x) < w+l.boxW(node)/2 && math.Abs(q.y+cellH/2-p.y) < h+cellH/2 {
					n++
				}
			}
			return n
		}
		for i, e := range edges {
			if widths[i] == 0 || e.From == e.To {
				continue
			}
			// Halfway is fine even if it is tight, but one that has to move goes well clear if it can.
			halfway := out[k][i]
			for _, apart := range []float64{roomy, tight} {
				out[k][i] = halfway
				best := conflicts(i, halfway, tight)
				for off := 0.02; off <= farthest && best > 0; off += 0.02 {
					for _, t := range []float64{0.5 - off, 0.5 + off} {
						p := lines[i].at(t)
						if n := conflicts(i, p, apart); n < best {
							best, out[k][i] = n, p
						}
					}
				}
				if best == 0 {
					break
				}
			}
		}
	}
	return out
}

// bow is how far an edge curves aside. Edges in both directions between two
// nodes bow apart.
func (l *layout) bow(a int, e Edge) float64 {
	for _, o := range l.s.Structures[a].Edges {
		if e.Directed && o.Directed && o.From == e.To && o.To == e.From && e.From != e.To {
			return 18
		}
	}
	return 0
}

// movingText draws text that moves and fades between frames.
func (r *renderer) movingText(class, text string, at []point, visible []float64) {
	var xs, ys []float64
	for _, p := range at {
		xs, ys = append(xs, p.x), append(ys, p.y)
	}
	fmt.Fprintf(r, `<g transform="translate(%s 0)" opacity="%s">`, num(xs[0]), num(visible[0]))
	r.animate("x", changes(r.timing, xs, r.transition), ease)
	r.animate("opacity", changes(r.timing, visible, r.transition), "0 0 1 1")
	fmt.Fprintf(r, `<g transform="translate(0 %s)">`, num(ys[0]))
	r.animate("y", changes(r.timing, ys, r.transition), ease)
	fmt.Fprintf(r, `<text class="%s">%s</text></g></g>`+"\n", class, esc(text))
}

// edgePath returns an edge's path, always one cubic curve, and its midpoint.
// p and q are the corners of the nodes it joins.
func (l *layout) edgePath(p, q point, e Edge, bow float64) (curve, point) {
	a := point{p.x + l.boxW(e.From)/2, p.y + cellH/2}
	b := point{q.x + l.boxW(e.To)/2, q.y + cellH/2}
	if e.From == e.To {
		top := a.y - cellH/2
		return curve{{a.x - 12, top}, {a.x - 26, top - loopH*4/3}, {a.x + 26, top - loopH*4/3}, {a.x + 12, top - e.gap()}},
			point{a.x, top - loopH}
	}
	d := math.Max(math.Hypot(b.x-a.x, b.y-a.y), 1)
	ux, uy := (b.x-a.x)/d, (b.y-a.y)/d
	start, end := a, b
	if e.Directed || e.Both { // stop at the outline, so the arrowhead shows
		t := min(l.reach(e.From, ux, uy), d/2-1)
		if e.Both {
			t += e.gap()
		}
		start = point{a.x + ux*t, a.y + uy*t}
		t = min(l.reach(e.To, -ux, -uy), d/2-1)
		end = point{b.x - ux*(t+e.gap()), b.y - uy*(t+e.gap())}
	}
	side := point{-uy * bow, ux * bow} // keeps each direction on its own side
	third := point{(end.x - start.x) / 3, (end.y - start.y) / 3}
	return curve{start,
			{start.x + third.x + side.x, start.y + third.y + side.y},
			{end.x - third.x + side.x, end.y - third.y + side.y}, end},
		point{(start.x+end.x)/2 + side.x*0.75, (start.y+end.y)/2 + side.y*0.75}
}

// outline is the distance from the centre of a box to its rounded edge in the
// direction of a unit vector.
func outline(width, radius, ux, uy float64) float64 {
	ux, uy = math.Abs(ux), math.Abs(uy)
	x, y := width/2-radius, cellH/2-radius // where the corners start to curve
	if ux > 0 && uy*width/2/ux <= y {
		return width / 2 / ux
	}
	if uy > 0 && ux*cellH/2/uy <= x {
		return cellH / 2 / uy
	}
	// Where the ray meets the circle at the corner.
	along := ux*x + uy*y
	return along + math.Sqrt(max(0, along*along-x*x-y*y+radius*radius))
}
