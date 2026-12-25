package koreograf

import (
	"slices"
	"unicode/utf8"
)

// A system is drawn from one graph, whose nodes are its components. So layouts,
// highlights, marks and the breaks in lines are those of any other graph.
// Messages are what it adds.

// ComponentShape is how a component of a system is drawn.
type ComponentShape string

const (
	ShapeService  ComponentShape = "service"
	ShapeDatabase ComponentShape = "database"
	ShapeQueue    ComponentShape = "queue"
	ShapePerson   ComponentShape = "person"
)

var componentShapes = []ComponentShape{ShapeService, ShapeDatabase, ShapeQueue, ShapePerson}

// Send is a message travelling along an edge. It rests where it arrives until
// the next step. A message has an ID of its own, so that one could later be sent
// several times, or be looked at more closely.
type Send struct {
	Message int
	Edge    int
	Back    bool // against the direction the edge was declared in
}

// arrives is the component that the message ends at, given the edge it is sent along.
func (m Send) arrives(e Edge) int {
	if m.Back {
		return e.From
	}
	return e.To
}

func (s *Scene) addSystem() int {
	a := s.addStructure(KindGraph, "")
	s.Structures[a].Shapes = []ComponentShape{}
	return a
}

func (s *Scene) addComponent(name string, shape ComponentShape, label string) {
	s.addNode(0, name, label)
	s.Structures[0].Shapes = append(s.Structures[0].Shapes, shape)
}

// send starts a new message in the newest frame. It reports false if no line
// joins the two components.
func (s *Scene) send(from, to int, text string) bool {
	edge, back := s.edge(0, from, to, true), false
	if edge == none {
		edge = s.edge(0, from, to, false)
		if edge == none {
			edge = s.edge(0, to, from, true)
		}
		if edge == none {
			return false
		}
		back = s.Structures[0].Edges[edge].From != from
	}
	s.Messages = append(s.Messages, text)
	f := s.current()
	f.Sends = append(f.Sends, Send{len(s.Messages) - 1, edge, back})
	return true
}

// holdOf is how long to rest on a frame, in seconds. In a system it depends on
// how much there is to read.
func (s *Scene) holdOf(f Frame) float64 {
	if s.Mode != ModeSystem {
		return hold
	}
	const perRune, longest = 0.05, 4.0
	n := utf8.RuneCountInString(f.Caption)
	for _, m := range f.Sends {
		n += utf8.RuneCountInString(s.Messages[m.Message])
	}
	return min(max(hold, float64(n)*perRune), longest)
}

// topToBottom puts each component one row below the last of those that lead to
// it, ignoring edges that close a loop, and straight under them if there is room.
// Pages scroll down, so a long system should grow that way. Components in the same
// row go from left to right.
func topToBottom(s Shape) ([]Point, error) {
	n := len(s.Nodes)
	after := make([][]int, n)
	const unseen, open, done = 0, 1, 2
	state := make([]int, n)
	var order []int // each node after all those it leads to
	var visit func(i int)
	visit = func(i int) {
		state[i] = open
		for _, e := range s.Edges {
			if e.From != i || state[e.To] == open {
				continue
			}
			after[i] = append(after[i], e.To)
			if state[e.To] == unseen {
				visit(e.To)
			}
		}
		state[i] = done
		order = append(order, i)
	}
	for i := range n {
		if state[i] == unseen {
			visit(i)
		}
	}
	slices.Reverse(order)
	row, before := make([]int, n), make([][]int, n)
	for _, i := range order {
		for _, to := range after[i] {
			row[to] = max(row[to], row[i]+1)
			before[to] = append(before[to], i)
		}
	}

	out := make([]Point, n)
	for c := range slices.Max(append([]int{0}, row...)) + 1 {
		var nodes []int
		for i := range n {
			if row[i] == c {
				nodes = append(nodes, i)
				for _, b := range before[i] {
					out[i].X += out[b].X / float64(len(before[i]))
				}
				out[i].Y = float64(c)
			}
		}
		slices.SortStableFunc(nodes, func(a, b int) int {
			switch {
			case out[a].X < out[b].X:
				return -1
			case out[a].X > out[b].X:
				return 1
			}
			return 0
		})
		// Spread out those that want the same place, moving each group as little
		// as possible: a group's members are 1 apart, around the mean they want.
		type group struct {
			start, size int
			first       float64 // the column of its first member
		}
		var groups []group
		for k, i := range nodes {
			g := group{k, 1, out[i].X}
			for len(groups) > 0 {
				last := groups[len(groups)-1]
				if last.first+float64(last.size) <= g.first {
					break
				}
				size := last.size + g.size
				g.first = (last.first*float64(last.size) + (g.first-float64(last.size))*float64(g.size)) / float64(size)
				g.start, g.size = last.start, size
				groups = groups[:len(groups)-1]
			}
			groups = append(groups, g)
		}
		for _, g := range groups {
			for k := range g.size {
				out[nodes[g.start+k]].X = round(g.first + float64(k))
			}
		}
	}
	return out, nil
}
