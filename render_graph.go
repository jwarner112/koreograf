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
		if r.s.isBucket(Cell{a, i}) {
			continue
		}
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

// named reports whether a graph or hash table needs its node names drawn beside
// the nodes. In lists and trees they only serve the notation.
func (l *layout) named(a int) bool {
	if k := l.s.Structures[a].Kind; k != KindGraph && k != KindHash {
		return false
	}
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
	bow := r.bow(a, e)

	n := len(r.s.Frames)
	lines, ends := make([]curve, n), make([][2]int, n)
	var paths, labels []string
	var middles []point
	var exists, glow []float64
	var marked []Color
	for k, f := range r.s.Frames {
		line, middle := r.edgePath(r.pos[a][k][e.From], r.pos[a][k][e.To], e, bow)
		if r.widths != nil {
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

	marker := ""
	if e.Directed {
		marker = fmt.Sprintf(` marker-end="url(#%s-arrow)"`, r.class)
	}
	if e.Both {
		marker = fmt.Sprintf(` marker-start="url(#%s-arrow-back)" marker-end="url(#%[1]s-arrow)"`, r.class)
	}
	done := r.gaps(fmt.Sprintf("%d-%d", a, i), a, lines, ends, exists)
	fmt.Fprintf(r, `<path class="link"%s d="%s" opacity="%s">`, marker, paths[0], num(exists[0]))
	r.animateText("d", changes(r.timing, paths, r.transition), ease)
	r.animate("opacity", changes(r.timing, exists, r.transition), "0 0 1 1")
	r.WriteString("</path>\n")
	for _, over := range append(markLayers("link-mark", marked), overlay{"link-glow", glow}) {
		if !slices.Contains(over.visible, 1) {
			continue
		}
		fmt.Fprintf(r, `<path class="%s" d="%s" opacity="%s">`, over.class, paths[0], num(over.visible[0]))
		r.animateText("d", changes(r.timing, paths, r.transition), ease)
		r.animate("opacity", changes(r.timing, over.visible, r.transition*0.3), "0 0 1 1")
		r.WriteString("</path>\n")
	}

	r.trails(i) // only a system has any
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
		for i, e := range edges {
			lines[i], out[k][i] = l.edgePath(l.pos[a][k][e.From], l.pos[a][k][e.To], e, l.bow(a, e))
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
		return curve{{a.x - 12, top}, {a.x - 26, top - loopH*4/3}, {a.x + 26, top - loopH*4/3}, {a.x + 12, top - 2}},
			point{a.x, top - loopH}
	}
	d := math.Max(math.Hypot(b.x-a.x, b.y-a.y), 1)
	ux, uy := (b.x-a.x)/d, (b.y-a.y)/d
	start, end := a, b
	if e.Directed || e.Both { // stop at the outline, so the arrowhead shows
		t := min(outline(l.boxW(e.From), l.radiusOf(e.From), ux, uy), d/2-1)
		if e.Both {
			t += 2
		}
		start = point{a.x + ux*t, a.y + uy*t}
		t = min(outline(l.boxW(e.To), l.radiusOf(e.To), ux, uy), d/2-1)
		end = point{b.x - ux*(t+2), b.y - uy*(t+2)}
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
