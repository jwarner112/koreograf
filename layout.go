package koreograf

import (
	"math"
	"slices"
)

type point struct{ x, y float64 }

func (p point) plus(q point) point { return point{p.x + q.x, p.y + q.y} }

// layout holds the top-left corner of every cell in every frame.
type layout struct {
	s             *Scene
	whole         *Scene // with the frames of every scenario, while s has those of the one being drawn
	cellW         float64
	weights       [][]point      // of the graph being drawn, by frame and edge
	widths        []float64      // of each component in a system or box in a flowchart, which differ; else nil
	routes        [][]route      // routes[frame]: the paths of a system's messages
	entries       [][]entry      // entries[structure][node] of a map, which differ in width; else nil
	text          []string       // text[element]: what it shows, which can be a label
	sides         [][][]float64  // sides[structure][frame][node]: where the text above it goes
	spread        []float64      // by structure: how much further apart than usual its columns are, for labels
	detours       map[int]detour // by edge: a flowchart's lines that go round something
	groups        []groupBox     // by group: a system's boxes round its components
	windows       []window       // a system's inspectors, if they are ever open
	windowsBelow  bool           // or above it; else beside it
	left          float64        // x of the first column
	top           []float64      // y of each structure's first row
	pos           [][][]point    // pos[structure][frame][cell]
	tree          [][]point      // tree[structure][cell]: a heap's second view, else nil
	width, height float64        // of everything above the footer
}

func newLayout(s *Scene) *layout {
	if s.Mode != ModeAlgorithm {
		return newSystemLayout(s)
	}
	l := &layout{s: s, whole: s, cellW: 64, text: texts(s), sides: make([][][]float64, len(s.Structures)), spread: make([]float64, len(s.Structures))}
	inEntry := l.placeEntries()
	for id, v := range l.text {
		if !inEntry[id] {
			l.cellW = max(l.cellW, textWidth(v, valueRune)+20)
		}
	}
	for p, name := range s.Pointers {
		if label := s.PointerLabels[p]; label != "" {
			l.cellW = max(l.cellW, textWidth(label, pointerRune)+16)
			continue
		}
		l.cellW = max(l.cellW, textWidth(name, valueRune)+20)
	}

	// Leave a column for pointers at nothing or just before an array.
	nameW, before, overhang := 0.0, 0.0, 0.0
	l.pos = make([][][]point, len(s.Structures)) // only while making room
	for a, st := range s.Structures {
		overhang = max(overhang, l.makeRoom(a))
		nameW = max(nameW, textWidth(shown(st.Label, st.Name), 10))
		if l.targeted(a, none) {
			before = max(before, l.step(a))
		} else if st.Kind == KindHash || st.Kind == KindMatrix {
			before = max(before, bucketW)
		}
	}
	l.left = margin + max(nameW+16+before, overhang)
	l.pos = nil

	y := margin + s.headH()
	right := l.left + l.cellW
	for a, st := range s.Structures {
		stack := 0
		for _, f := range s.Frames {
			n := 0
			for _, c := range f.Targets {
				if c.Structure == a {
					n++
				}
			}
			stack = max(stack, n)
		}
		pointers := float64(stack)*pointerH + 8
		labels := 0.0
		if l.labelled(a) {
			labels = labelH + aboveNode
		}

		// Positions relative to the first cell.
		pitch := cellH + max(levelGap, pointers+labels)
		if st.Kind == KindHash {
			pitch = cellH + max(rowGap, pointers+labels)
		}
		if st.Kind == KindMatrix {
			pitch = cellH + max(cellGap, pointers)
		}
		cells := make([][]point, len(s.Frames))
		for k := range s.Frames {
			cells[k] = l.place(a, k, pitch)
		}
		l.fillGaps(a, cells)
		l.pos = append(l.pos, cells)

		above, below, body := 4.0, pointers, 0.0
		if st.Kind == KindList {
			above = swingH + 4
		}
		if l.named(a) {
			above += labelH
		} else if st.Kind != KindList {
			above += labels
		}
		if st.Kind == KindGraph {
			for _, e := range st.Edges {
				if e.From == e.To {
					above = loopH + 14
				}
			}
		}
		if !st.Kind.linked() {
			above = indexH
			if st.Kind == KindQueue {
				above += labelH // front and back can be the same cell
			}
			if n := s.size(a); l.targeted(a, n) {
				right = max(right, l.left+float64(n)*l.step(a)+l.cellW)
			}
		}
		for k, f := range s.Frames {
			for i, p := range cells[k] {
				right = max(right, l.left+p.x+l.cellWidth(Cell{a, i}))
				body = max(body, p.y)
				if l.labelled(a) && l.notes(a, k, i) {
					right = max(right, l.left+l.labelBox(a, k, i).plus(p).right)
				}
				if (st.Kind == KindList || st.Kind == KindHash) && f.alive(a, i) {
					if to := f.Links[a][i][next]; to != none {
						above = max(above, l.arc(a, k, i, to)+8-p.y)
					}
				}
				if k == 0 || s.starts(k) != none || !f.alive(a, i) || st.Kind.ends() {
					continue
				}
				if from := slices.Index(s.Frames[k-1].Order[a], f.Order[a][i]); from >= 0 && from != i {
					if p.x == cells[k-1][from].x {
						right = max(right, l.left+p.x+l.cellW+l.aside())
						continue
					}
					lift := math.Abs(l.lift(a, cells[k-1][from], p))
					above, below = max(above, lift), max(below, lift)
				}
			}
		}
		y += above
		l.top = append(l.top, y)
		for k := range cells {
			for i := range cells[k] {
				cells[k][i].x += l.left
				cells[k][i].y += y
			}
		}
		y += body + cellH + below
		var tree []point
		if st.Kind == KindHeap {
			// Sized for the fullest frame, so that nodes keep their places.
			y += rowGap / 2
			for _, p := range heapPlaces(s.size(a)) {
				p = point{l.left + p.x*l.step(a)*0.6, y + p.y*(cellH+levelGap)}
				tree = append(tree, p)
				right, body = max(right, p.x+l.cellW), max(body, p.y+cellH-y)
			}
			y += body
		}
		l.tree = append(l.tree, tree)
		y += rowGap
	}
	l.width, l.height = right+margin, y
	return l
}

// heapPlaces gives the column and depth of each index in a heap of n cells.
func heapPlaces(n int) []point {
	out := make([]point, n)
	column := 0.0
	var descend func(i, depth int)
	descend = func(i, depth int) {
		if i >= n {
			return
		}
		descend(2*i+1, depth+1)
		out[i] = point{column, float64(depth)}
		column++
		descend(2*i+2, depth+1)
	}
	descend(0, 0)
	return out
}

// step is the distance between neighbouring columns.
func (l *layout) step(a int) float64 {
	switch l.s.Structures[a].Kind {
	case KindList, KindHash:
		return l.cellW + l.apart(a)
	case KindGraph:
		return l.cellW + graphGap + l.apart(a) - listGap
	case KindTree:
		return l.cellW + cellGap + l.apart(a) - listGap
	}
	return l.cellW + cellGap
}

// targeted reports whether any pointer is ever at this index.
func (l *layout) targeted(a, index int) bool {
	return slices.ContainsFunc(l.whole.Frames, func(f Frame) bool {
		return slices.Contains(f.Targets, Cell{a, index})
	})
}

// place positions one structure's cells in one frame. Cells that do not exist
// are left at NaN for fillGaps.
func (l *layout) place(a, k int, levelH float64) []point {
	f := &l.s.Frames[k]
	out := make([]point, l.s.size(a))
	for i := range out {
		out[i] = point{math.NaN(), math.NaN()}
	}
	switch l.s.Structures[a].Kind {
	default:
		for i := range out {
			out[i] = point{float64(i) * l.step(a), 0}
		}
	case KindMatrix:
		columns := l.s.Structures[a].Columns
		for i := range out {
			out[i] = point{float64(i%columns) * l.step(a), float64(i/columns) * levelH}
		}
	case KindList:
		for i, slot := range f.Slots[a] {
			if f.alive(a, i) {
				out[i] = point{float64(slot) * l.step(a), 0}
			}
		}
	case KindGraph:
		for i, p := range f.Places[a] {
			if f.alive(a, i) {
				out[i] = point{p.X * l.step(a), p.Y * l.step(a)}
			}
		}
	case KindHash:
		// A row per bucket, then one for chains that no bucket leads to.
		buckets := l.s.Structures[a].Buckets
		loose := l.step(a) // where there is room in the last row
		for _, chain := range f.walk(a) {
			row, x := chain[0].node, 0.0
			if row >= buckets {
				row, x = buckets, loose
			}
			for _, v := range chain {
				out[v.node] = point{x, float64(row) * levelH}
				x += l.cellWidth(Cell{a, v.node}) + l.apart(a)
			}
			if row == buckets {
				loose = x + l.step(a)
			}
		}
	case KindTree:
		// In-order rank gives x, so left children are always to the left and
		// rotations keep every node in its own column.
		rank := 0
		for _, tree := range f.walk(a) {
			for _, v := range tree {
				out[v.node] = point{float64(rank) * l.step(a) * 0.6, float64(v.depth) * levelH}
				rank++
			}
			rank++ // separate trees that sit side by side
		}
	}
	return out
}

// fillGaps gives cells a position before they are created and after they are
// removed, so that they appear and disappear in place.
func (l *layout) fillGaps(a int, cells [][]point) {
	missing := func(p point) bool { return math.IsNaN(p.x) }
	for i := range cells[0] {
		for k := 1; k < len(cells); k++ {
			if missing(cells[k][i]) {
				cells[k][i] = cells[k-1][i]
			}
		}
		for k := len(cells) - 2; k >= 0; k-- {
			if missing(cells[k][i]) {
				cells[k][i] = cells[k+1][i]
			}
		}
		if missing(cells[0][i]) { // created and removed in the same step
			for k := range cells {
				cells[k][i] = point{}
			}
		}
	}
}

// target is the position of a pointer's cell, including those off the ends.
func (l *layout) target(k int, c Cell) point {
	if cells := l.pos[c.Structure][k]; c.Index >= 0 && c.Index < len(cells) {
		return cells[c.Index]
	}
	return point{l.left + float64(c.Index)*l.step(c.Structure), l.top[c.Structure]}
}

// lift is the arc height for an element moving between cells: rightward movers
// pass above (negative y), leftward movers below, so swaps never collide.
func (l *layout) lift(a int, from, to point) float64 {
	h := farLift
	if math.Abs(to.x-from.x) <= l.step(a)+1 {
		h = nearLift
	}
	if to.x < from.x {
		return h
	}
	return -h
}

// aside is how far elements swapping within a column move out of each other's
// way: downward movers to the right, upward movers to the left.
func (l *layout) aside() float64 { return l.cellW/2 + 4 }

// arc is how far a list arrow rises above the row, or 0 if it runs straight
// between neighbours.
func (l *layout) arc(a, k, from, to int) float64 {
	if l.pos[a][k][to].y != l.pos[a][k][from].y {
		return 0
	}
	dx := l.pos[a][k][to].x - l.pos[a][k][from].x
	steps := math.Abs(dx) / l.step(a)
	apart := dx - l.cellWidth(Cell{a, from})
	if dx < 0 {
		apart = -dx - l.cellWidth(Cell{a, to})
	}
	mutual := l.s.Frames[k].alive(a, to) && l.s.Frames[k].Links[a][to][next] == from
	if dx != 0 && apart < l.apart(a)+1 && (dx > 0 || !mutual) {
		return 0
	}
	return min(18+10*steps, 70)
}

// arrow is the SVG path of a link. It is always a single cubic curve, so that
// any arrow can morph into any other.
func (l *layout) arrow(a, k, from, field, to int) curve {
	p, q := l.pos[a][k][from], l.pos[a][k][to]
	pw, qw := l.cellWidth(Cell{a, from}), l.cellWidth(Cell{a, to})
	var start, end point
	if l.s.Structures[a].Kind == KindTree {
		start = point{p.x + l.cellW/4, p.y + cellH}
		if field == right {
			start.x += l.cellW / 2
		}
		end = point{q.x + l.cellW/2, q.y - 2}
	} else if p.y != q.y && q.x <= p.x { // between rows of a hash table
		start, end = point{p.x + pw/2, p.y}, point{q.x + qw/2, q.y + cellH + 2}
		if q.y > p.y {
			start.y, end.y = p.y+cellH, q.y-2
		}
	} else if h := l.arc(a, k, from, to); h > 0 {
		start, end = point{p.x + pw/2, p.y}, point{q.x + qw/2, q.y - 2}
		if from == to {
			start.x, end.x = start.x-12, end.x+12
		}
		return curve{start, {start.x, start.y - h*4/3}, {end.x, end.y - h*4/3}, end}
	} else if q.x > p.x {
		start, end = point{p.x + pw, p.y + cellH/2}, point{q.x - 2, q.y + cellH/2}
	} else {
		start, end = point{p.x, p.y + cellH/2}, point{q.x + qw + 2, q.y + cellH/2}
	}
	third := point{(end.x - start.x) / 3, (end.y - start.y) / 3}
	return curve{start, {start.x + third.x, start.y + third.y}, {end.x - third.x, end.y - third.y}, end}
}

// flips reports whether a list arrow turns round in frame k. It would pass
// behind its own node, so it swings over the top by way of upright.
func (l *layout) flips(a, k, from, before, after int) bool {
	was := l.pos[a][k-1][before].x - l.pos[a][k-1][from].x
	is := l.pos[a][k][after].x - l.pos[a][k][from].x
	return l.s.Structures[a].Kind == KindList && was*is < 0
}

// upright is an arrow pointing straight up, halfway through frame k's movement.
func (l *layout) upright(a, k, from int) curve {
	p, q := l.pos[a][k-1][from], l.pos[a][k][from]
	x, y := (p.x+q.x)/2+l.cellW/2, (p.y+q.y)/2
	return curve{{x, y}, {x, y - swingH/3}, {x, y - swingH*2/3}, {x, y - swingH}}
}

// curve is a cubic curve: its start, two control points and its end.
type curve [4]point

func (c curve) String() string {
	return "M" + num(c[0].x) + " " + num(c[0].y) + "C" + num(c[1].x) + " " + num(c[1].y) + " " +
		num(c[2].x) + " " + num(c[2].y) + " " + num(c[3].x) + " " + num(c[3].y)
}

// at returns the point a fraction t of the way through the curve.
func (c curve) at(t float64) point {
	u := 1 - t
	w := [4]float64{u * u * u, 3 * u * u * t, 3 * u * t * t, t * t * t}
	var p point
	for i := range c {
		p.x += w[i] * c[i].x
		p.y += w[i] * c[i].y
	}
	return p
}

// upTo returns the part of the curve before at(t).
func (c curve) upTo(t float64) curve {
	mid := func(p, q point) point { return point{p.x + (q.x-p.x)*t, p.y + (q.y-p.y)*t} }
	a, b, d := mid(c[0], c[1]), mid(c[1], c[2]), mid(c[2], c[3])
	ab, bd := mid(a, b), mid(b, d)
	return curve{c[0], a, ab, mid(ab, bd)}
}

// between returns the part of the curve from at(from) to at(to).
func (c curve) between(from, to float64) curve {
	if from >= to {
		p := c.at(to)
		return curve{p, p, p, p}
	}
	c = c.upTo(to)
	slices.Reverse(c[:])
	c = c.upTo(1 - from/to)
	slices.Reverse(c[:])
	return c
}

func (c curve) plus(by point) curve {
	for i := range c {
		c[i] = c[i].plus(by)
	}
	return c
}

// radius is the corner radius of the box drawn at a cell.
func (l *layout) radius(c Cell) float64 {
	switch kind := l.s.Structures[c.Structure].Kind; {
	case l.widths != nil:
		return l.radiusOf(c.Index)
	case kind == KindTree, kind == KindGraph, kind == KindHash && !l.s.isBucket(c):
		return cellH / 2
	}
	return 8
}

// boxW is the width of node i's box. Only the components of a system differ.
func (l *layout) boxW(i int) float64 {
	if l.widths != nil {
		return l.widths[i]
	}
	return l.cellW
}

// cellWidth is the width of the box drawn at a cell.
func (l *layout) cellWidth(c Cell) float64 {
	if e := l.entry(c); e != nil {
		return e.width
	}
	return l.boxW(c.Index)
}

// radiusOf is the corner radius of a graph's node or a system's component.
func (l *layout) radiusOf(i int) float64 {
	if l.widths != nil && !slices.Contains([]ComponentShape{ShapePerson, ShapeTerminal}, l.s.Structures[0].Shapes[i]) {
		return 8
	}
	return cellH / 2
}

// under reports whether a line passes beneath the box of cell c in frame k, or
// so close that it seems to touch it.
func (l *layout) under(line curve, k int, c Cell) bool {
	const samples = 200
	p, radius := l.pos[c.Structure][k][c.Index], l.radius(c)
	width := l.cellWidth(c)
	centre := point{p.x + width/2, p.y + cellH/2}
	sides := l.sidesOf(c.Index)
	for i := range samples + 1 {
		q := line.at(float64(i) / samples)
		if sides != nil {
			if fromPolygon(point{q.x - p.x, q.y - p.y}, sides) < touching {
				return true
			}
			continue
		}
		// How far q is outside the box shrunk by its corner radius.
		dx := max(0, math.Abs(q.x-centre.x)-(width/2-radius))
		dy := max(0, math.Abs(q.y-centre.y)-(cellH/2-radius))
		if math.Hypot(dx, dy) < radius+touching {
			return true
		}
	}
	return false
}
