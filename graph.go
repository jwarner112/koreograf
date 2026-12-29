package koreograf

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Edge joins two of a graph's nodes, given by index.
type Edge struct {
	From, To int
	Directed bool
	Both     bool // in a system: arrowheads at both ends, and not Directed
	Style    LineStyle
	Moves    bool // its dashes or dots travel along it; only if Directed
}

// LineStyle is how a line is drawn. The empty one is solid.
type LineStyle string

const (
	Thick  LineStyle = "thick"
	Dashed LineStyle = "dashed"
	Dotted LineStyle = "dotted"
)

// EdgeState is an edge in one frame.
type EdgeState struct {
	Exists    bool
	Label     string // usually a weight
	Highlight bool   // lasts for this step only
	Marked    Color  // empty for none; lasts until unmarked
}

// joins reports whether e leads from one node to the other or, if it is not directed, joins them.
func (e Edge) joins(from, to int, directed bool) bool {
	if e.Directed != directed {
		return false
	}
	return e.From == from && e.To == to || !directed && e.From == to && e.To == from
}

// edge finds a current edge, or none.
func (s *Scene) edge(a, from, to int, directed bool) int {
	for i, e := range s.Structures[a].Edges {
		if s.current().Edges[a][i].Exists && e.joins(from, to, directed) {
			return i
		}
	}
	return none
}

// named finds the edge that a step calls "from to to": the one that leads that way, or
// one without a direction.
func (s *Scene) named(a, from, to int) int {
	if i := s.edge(a, from, to, true); i != none {
		return i
	}
	return s.edge(a, from, to, false)
}

// addEdge joins two nodes in the newest frame. A pair may have one undirected
// edge, or one directed edge each way.
func (s *Scene) addEdge(a int, e Edge, label string) (int, error) {
	st := &s.Structures[a]
	if s.edge(a, e.From, e.To, true) != none && e.Directed ||
		s.edge(a, e.From, e.To, false) != none ||
		!e.Directed && s.edge(a, e.To, e.From, true) != none ||
		!e.Directed && s.edge(a, e.From, e.To, true) != none {
		return 0, fmt.Errorf("%s and %s are already joined", st.Nodes[e.From], st.Nodes[e.To])
	}
	st.Edges = append(st.Edges, e)
	f := s.current()
	f.Edges[a] = append(f.Edges[a], EdgeState{Exists: true, Label: label})
	return len(st.Edges) - 1, nil
}

func (s *Scene) removeEdge(a, i int) { s.current().Edges[a][i] = EdgeState{} }

// Point is a position in a graph layout. Neighbours in a grid are 1 apart, and
// y grows downwards.
type Point struct{ X, Y float64 }

// Shape is what a Layout sees of a graph.
type Shape struct {
	Nodes []string
	Edges []Edge // From and To are indexes into Nodes

	groups []int // of a system: the group that each node is in, or none; nil if there are no groups
}

// Layout chooses a position for each node of a graph, in the order of
// Shape.Nodes. Only relative positions matter.
type Layout func(Shape) ([]Point, error)

// placer applies layouts to a scene as its frames are completed. A graph is
// laid out when asked and when it gains nodes; otherwise nodes stay put.
type placer struct {
	layouts map[int]Layout // by structure; Circle if absent
	pending map[int]bool
}

func (p *placer) set(a int, l Layout) {
	if p.layouts == nil {
		p.layouts, p.pending = map[int]Layout{}, map[int]bool{}
	}
	p.layouts[a], p.pending[a] = l, true
}

// settle positions the graphs in the newest frame.
func (p *placer) settle(s *Scene) error {
	f := s.current()
	for a, st := range s.Structures {
		if st.Kind != KindGraph || !p.pending[a] && len(f.Places[a]) == len(st.Nodes) {
			continue
		}
		var shape Shape
		var nodes []int // shape index to node
		index := make([]int, len(st.Nodes))
		for i, node := range st.Nodes {
			if f.alive(a, i) {
				index[i] = len(nodes)
				nodes = append(nodes, i)
				shape.Nodes = append(shape.Nodes, node)
				if s.Groups != nil {
					shape.groups = append(shape.groups, s.groupOf(i))
				}
			}
		}
		for i, e := range st.Edges {
			if f.Edges[a][i].Exists {
				e.From, e.To = index[e.From], index[e.To]
				shape.Edges = append(shape.Edges, e)
			}
		}
		l := p.layouts[a]
		if l == nil {
			l = Circle
		}
		points, err := l(shape)
		if err == nil && len(points) != len(nodes) {
			err = fmt.Errorf("the layout placed %d of %d nodes", len(points), len(nodes))
		}
		if err != nil {
			return fmt.Errorf("cannot lay out %s: %w", s.nameOf(st), err)
		}
		low := Point{math.Inf(1), math.Inf(1)}
		for _, q := range points {
			if math.IsNaN(q.X+q.Y) || math.IsInf(q.X+q.Y, 0) {
				return fmt.Errorf("cannot lay out %s: the layout gave an impossible position", s.nameOf(st))
			}
			low.X, low.Y = min(low.X, q.X), min(low.Y, q.Y)
		}
		places := make([]Point, len(st.Nodes))
		copy(places, f.Places[a])
		for i, q := range points {
			places[nodes[i]] = Point{q.X - low.X, q.Y - low.Y}
		}
		f.Places[a] = places
		delete(p.pending, a)
	}
	return nil
}

// nameOf names a structure in an error. A system or flowchart has no name of its own.
func (s *Scene) nameOf(st Structure) string {
	if st.Shapes != nil {
		return "the " + string(s.Mode)
	}
	return st.Name
}

// At puts each named node at a position of your choice.
func At(places map[string]Point) Layout {
	return func(s Shape) ([]Point, error) {
		out := make([]Point, len(s.Nodes))
		for i, name := range s.Nodes {
			p, ok := places[name]
			if !ok {
				return nil, fmt.Errorf("%s has no position", name)
			}
			out[i] = p
		}
		return out, nil
	}
}

// Map puts nodes where their names appear in rows of text, with "." for an
// empty space:
//
//	A . C
//	. B .
func Map(text string) Layout {
	toks, err := lex(text)
	if err != nil {
		return func(Shape) ([]Point, error) { return nil, err }
	}
	places, _, err := readMap(toks[:len(toks)-1])
	if err != nil {
		return func(Shape) ([]Point, error) { return nil, err }
	}
	return At(places)
}

// readMap also returns the tokens that name nodes.
func readMap(toks []token) (map[string]Point, []token, error) {
	places := map[string]Point{}
	var names []token
	row, column := 0, 0
	for _, t := range toks {
		switch {
		case t.kind == newline:
			if column > 0 {
				row, column = row+1, 0
			}
			continue
		case t.is("."):
		case t.is(".."):
			column++ // one more than any other
		case t.kind == ident:
			if _, ok := places[t.text]; ok {
				return nil, nil, t.errorf("%s is already on the map", t)
			}
			places[t.text] = Point{float64(column), float64(row)}
			names = append(names, t)
		default:
			return nil, nil, t.notOnMap()
		}
		column++
	}
	return places, names, nil
}

func (t token) notOnMap() error { return t.errorf("expected a node name or \".\", found %s", t) }

// Circle spaces nodes evenly around a ring, clockwise from the top.
func Circle(s Shape) ([]Point, error) {
	n := len(s.Nodes)
	out := make([]Point, n)
	if n < 2 {
		return out, nil
	}
	const apart = 1.3 // between neighbours
	r := apart / 2 / math.Sin(math.Pi/float64(n))
	for i := range out {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		out[i] = Point{round(r * sin), round(-r * cos)}
	}
	return out, nil
}

// Layers puts nodes in columns by their distance in edges from a start node,
// following directed edges forwards. Unreachable nodes go in a last column.
func Layers(from string) Layout {
	return func(s Shape) ([]Point, error) {
		start := slices.Index(s.Nodes, from)
		if start < 0 {
			return nil, fmt.Errorf("there is no node called %s to start from", from)
		}
		seen := make([]bool, len(s.Nodes))
		seen[start] = true
		columns := [][]int{{start}}
		for {
			var column []int
			for _, i := range columns[len(columns)-1] {
				for _, e := range s.Edges {
					to := e.To
					if e.To == i && !e.Directed {
						to = e.From
					} else if e.From != i {
						continue
					}
					if !seen[to] {
						seen[to] = true
						column = append(column, to)
					}
				}
			}
			if column == nil {
				break
			}
			columns = append(columns, column)
		}
		var rest []int
		for i := range s.Nodes {
			if !seen[i] {
				rest = append(rest, i)
			}
		}
		columns = append(columns, rest)

		out := make([]Point, len(s.Nodes))
		for x, column := range columns {
			for y, i := range column {
				out[i] = Point{float64(x) * 1.4, float64(y) - float64(len(column)-1)/2}
			}
		}
		return out, nil
	}
}

// Force treats edges as springs and lets nodes push each other apart. The same
// graph always gives the same picture.
func Force(s Shape) ([]Point, error) {
	n := len(s.Nodes)
	pos, err := Circle(s)
	if err != nil || n < 3 {
		return pos, err
	}
	for i := range pos { // break the symmetry, which can hold nodes in place
		pos[i].X += 0.05 * math.Sin(float64(i*7))
		pos[i].Y += 0.05 * math.Cos(float64(i*3))
	}
	const ideal, rounds = 1.4, 500
	for round := range rounds {
		push := make([]Point, n)
		for i := range n {
			// A weak pull to the centre keeps separate parts together.
			push[i].X -= pos[i].X * 0.05
			push[i].Y -= pos[i].Y * 0.05
			for j := range i {
				dx, dy := pos[i].X-pos[j].X, pos[i].Y-pos[j].Y
				d2 := max(dx*dx+dy*dy, 0.01)
				f := ideal * ideal / d2
				push[i].X += dx * f
				push[i].Y += dy * f
				push[j].X -= dx * f
				push[j].Y -= dy * f
			}
		}
		for _, e := range s.Edges {
			dx, dy := pos[e.From].X-pos[e.To].X, pos[e.From].Y-pos[e.To].Y
			f := math.Hypot(dx, dy) / ideal
			push[e.From].X -= dx * f
			push[e.From].Y -= dy * f
			push[e.To].X += dx * f
			push[e.To].Y += dy * f
		}
		limit := 0.3 * (1 - float64(round)/rounds) // settle down gradually
		for i, p := range push {
			if d := math.Hypot(p.X, p.Y); d > 0 {
				step := min(d, limit) / d
				pos[i].X += p.X * step
				pos[i].Y += p.Y * step
			}
		}
	}
	closest := math.Inf(1)
	for i := range pos {
		for _, q := range pos[:i] {
			closest = min(closest, math.Hypot(pos[i].X-q.X, pos[i].Y-q.Y))
		}
	}
	if closest < 0.01 {
		return nil, errors.New("force could not separate the nodes")
	}
	scale := max(1, 1.1/closest) // never let nodes touch
	for i := range pos {
		pos[i] = Point{round(pos[i].X * scale), round(pos[i].Y * scale)}
	}
	return pos, nil
}

func round(v float64) float64 { return math.Round(v*100) / 100 }
