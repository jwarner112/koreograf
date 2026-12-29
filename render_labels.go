package koreograf

import "slices"

// Labels are for readers. That of a structure or pointer is drawn instead of its name, and that of
// a graph's node too. Those of other nodes are small, and go above the node.

// shown returns the first that is not empty, for a label and the name it stands in for.
func shown(label, name string) string {
	if label != "" {
		return label
	}
	return name
}

const (
	noteRune  = 8.0  // the width of a character in a small label above a node
	aboveNode = 5.0  // between a node and its label
	besideTop = 10.0 // between a label and the arrow that it makes room for
)

// texts returns what each element shows. That is its value, except that a graph's node without one shows its
// label instead of its name, as does the node in a queue or anywhere else it was copied to. The Scene keeps the
// name, so that the checker sees no labels.
func texts(s *Scene) []string {
	out := slices.Clone(s.Values)
	nodes := map[int]Cell{} // by element, the labelled node that it is ever in
	for a, st := range s.Structures {
		if st.Kind != KindGraph {
			continue
		}
		for i, label := range st.Labels {
			if label == "" {
				continue
			}
			for _, f := range s.Frames {
				if !f.alive(a, i) {
					continue
				}
				id := f.Order[a][i]
				if _, known := nodes[id]; !known {
					nodes[id] = Cell{a, i}
				}
				if s.Values[id] == st.Nodes[i] {
					out[id] = label
				}
			}
		}
	}
	for id, from := range s.Origins {
		if from < 0 {
			continue
		}
		if c, ok := nodes[from]; ok && s.Values[id] == s.Structures[c.Structure].Nodes[c.Index] {
			out[id] = s.Structures[c.Structure].Labels[c.Index]
		} else if s.Values[id] == s.Values[from] {
			out[id] = out[from]
		}
	}
	return out
}

// above is the small text over a node, or nothing.
func (l *layout) above(a, i int) string {
	st := l.s.Structures[a]
	if l.s.isBucket(Cell{a, i}) || i >= len(st.Labels) {
		return ""
	}
	if st.Kind == KindGraph {
		if !l.named(a) {
			return ""
		}
		return shown(st.Labels[i], st.Nodes[i])
	}
	return st.Labels[i]
}

// notes reports whether the text above a node is there in frame k. If a graph has any labels, it is there only
// while the node shows something else.
func (l *layout) notes(a, k, i int) bool {
	f := l.s.Frames[k]
	if !f.alive(a, i) || l.above(a, i) == "" {
		return false
	}
	return l.s.Structures[a].Kind != KindGraph || !l.labelled(a) || l.text[f.Order[a][i]] != l.above(a, i)
}

// labelled reports whether there are labels above any of a structure's nodes.
func (l *layout) labelled(a int) bool {
	return slices.ContainsFunc(l.s.Structures[a].Labels, func(label string) bool { return label != "" }) &&
		(l.s.Structures[a].Kind != KindGraph || l.named(a))
}

// labelAt is the middle of the bottom of the text above a node, relative to the node's corner.
func (l *layout) labelAt(a, k, i int) point {
	st := l.s.Structures[a]
	middle := l.cellWidth(Cell{a, i}) / 2
	beside := besideTop + textWidth(l.above(a, i), noteRune)/2
	if st.Kind == KindGraph {
		if st.Labels[i] == "" {
			return point{4, -2}
		}
		if l.sides[a][k][i] > 0 {
			return point{max(2*middle-4, middle+beside), -aboveNode}
		}
		return point{min(4, middle-beside), -aboveNode}
	}
	return point{middle + l.sides[a][k][i]*beside, -aboveNode}
}

// labelBox is the space that the text above a node takes, relative to the node's corner.
func (l *layout) labelBox(a, k, i int) box {
	p, w := l.labelAt(a, k, i), textWidth(l.above(a, i), noteRune)
	return box{p.x - w/2, p.y - 11, p.x + w/2, p.y + 1}
}

// box is a rectangle, from its left and top to its right and bottom.
type box struct{ left, top, right, bottom float64 }

func (b box) plus(p point) box { return box{b.left + p.x, b.top + p.y, b.right + p.x, b.bottom + p.y} }

// near reports whether two boxes are closer than this from side to side, at the same height.
func (b box) near(c box, apart float64) bool {
	return b.left < c.right+apart && c.left < b.right+apart && b.top < c.bottom && c.top < b.bottom
}

// makeRoom moves a structure's nodes apart until the text above each is clear of the others. It
// returns how far that text reaches to the left of the first column.
func (l *layout) makeRoom(a int) (overhang float64) {
	if !l.labelled(a) {
		return 0
	}
	const more, most = 8.0, 100
	for range most {
		cells := make([][]point, len(l.s.Frames))
		for k := range cells {
			cells[k] = l.place(a, k, cellH+levelGap)
		}
		l.fillGaps(a, cells)
		l.pos[a] = cells
		l.chooseSides(a)
		overhang = 0
		clear := true
		for k, f := range l.s.Frames {
			for i, p := range cells[k] {
				if !l.notes(a, k, i) {
					continue
				}
				text := l.labelBox(a, k, i).plus(p)
				overhang = max(overhang, -text.left)
				for j, q := range cells[k] {
					if i == j || !f.alive(a, j) {
						continue
					}
					node := box{q.x, q.y, q.x + l.cellWidth(Cell{a, j}), q.y + cellH}
					if text.near(node, 6) || l.notes(a, k, j) && text.near(l.labelBox(a, k, j).plus(q), 10) {
						clear = false
					}
				}
			}
		}
		if clear {
			break
		}
		l.spread[a] += more
	}
	return overhang
}

// chooseSides says where the text above each node goes, in each frame: -1 for the left, 1 for the right,
// and 0 for the middle. Arrows end in the middle of a node's top, so text there makes room for them. In a
// tree it goes away from the parent. In a list it stays on one side for good, so that it does not
// jump whenever a link changes. In a graph it moves only if edges are in the way.
func (l *layout) chooseSides(a int) {
	st := l.s.Structures[a]
	sides := make([][]float64, len(l.s.Frames))
	for k, f := range l.s.Frames {
		sides[k] = make([]float64, len(st.Nodes))
		if k > 0 && l.s.starts(k) == none {
			copy(sides[k], sides[k-1])
		}
		if st.Kind == KindGraph {
			l.sides[a] = sides
			l.avoidEdges(a, k)
			continue
		}
		for i, links := range f.Links[a] {
			for field, to := range links {
				switch {
				case to == none:
				case st.Kind == KindTree:
					sides[k][to] = float64(2*field - 1)
				default:
					for _, node := range l.tops(a, k, i, to) {
						sides[k][node] = 1
					}
				}
			}
		}
	}
	for k := len(sides) - 2; k >= 0 && st.Kind != KindTree && st.Kind != KindGraph; k-- {
		for i := range sides[k] {
			sides[k][i] = max(sides[k][i], sides[k+1][i])
		}
	}
	l.sides[a] = sides
}

// avoidEdges moves the text above a graph's nodes to the other side in frame k, if fewer edges cross it there.
func (l *layout) avoidEdges(a, k int) {
	var lines []curve
	for i, e := range l.s.Frames[k].Edges[a] {
		if e.Exists {
			line, _ := l.edgeLine(a, k, i)
			lines = append(lines, line)
		}
	}
	const samples = 60
	for i, p := range l.pos[a][k] {
		if !l.notes(a, k, i) {
			continue
		}
		crossed := func(side float64) (n int) {
			l.sides[a][k][i] = side
			text := l.labelBox(a, k, i).plus(p)
			for _, line := range lines {
				for s := range samples + 1 {
					if q := line.at(float64(s) / samples); q.x > text.left-3 && q.x < text.right+3 && q.y > text.top && q.y < text.bottom {
						n++
						break
					}
				}
			}
			return n
		}
		now := l.sides[a][k][i]
		if now == 0 {
			now = -1
		}
		if crossed(now) <= crossed(-now) {
			l.sides[a][k][i] = now
		}
	}
}

// tops returns the nodes whose top an arrow of a list or hash table starts or ends at.
func (l *layout) tops(a, k, from, to int) []int {
	p, q := l.pos[a][k][from], l.pos[a][k][to]
	switch {
	case p.y != q.y && q.x <= p.x && q.y > p.y:
		return []int{to}
	case p.y != q.y && q.x <= p.x:
		return []int{from}
	case l.arc(a, k, from, to) > 0:
		return []int{from, to}
	}
	return nil
}

// nodeNames draws the text above a structure's nodes.
func (r *renderer) nodeNames(a int) {
	for i := range r.s.Structures[a].Nodes {
		text := r.above(a, i)
		if text == "" {
			continue
		}
		var at []point
		var visible []float64
		for k := range r.s.Frames {
			at = append(at, r.pos[a][k][i].plus(r.labelAt(a, k, i)))
			visible = append(visible, truth(r.notes(a, k, i)))
		}
		r.movingText("node-name", text, at, visible)
	}
}

// labelBoxes returns the space that the labels above a graph's nodes take in a frame.
func (l *layout) labelBoxes(a, k int) (boxes []box) {
	if l.s.Mode != ModeAlgorithm || !l.labelled(a) {
		return nil
	}
	for i, p := range l.pos[a][k] {
		boxes = append(boxes, l.labelBox(a, k, i).plus(p))
	}
	return boxes
}

// apart is the space between neighbours in a list or a hash table's chain.
func (l *layout) apart(a int) float64 {
	if a < len(l.spread) {
		return listGap + l.spread[a]
	}
	return listGap
}
