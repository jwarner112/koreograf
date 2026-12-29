package koreograf

import (
	"cmp"
	"slices"
	"unicode/utf8"
)

// A system is drawn from one graph, whose nodes are its components. So layouts,
// highlights, marks and the breaks in lines are those of any other graph.
// Messages, and inspectors that show what is inside something, are what it adds.
//
// Whatever has contents shares its name with the structure that holds them. For
// now that is always a list of properties, whose values are elements like those
// of any other structure.

// ComponentShape is how a component of a system, or a box of a flowchart, is drawn.
type ComponentShape string

const (
	ShapeService  ComponentShape = "service"
	ShapeDatabase ComponentShape = "database"
	ShapeQueue    ComponentShape = "queue"
	ShapePerson   ComponentShape = "person"
)

var componentShapes = []ComponentShape{ShapeService, ShapeDatabase, ShapeQueue, ShapePerson}

// Send is a message travelling along an edge. It rests where it arrives until
// the next step. A message that was declared can be sent several times.
type Send struct {
	Message int
	Edge    int
	Back    bool // from the end that was declared last, on a line without a direction
}

// arrives is the component that the message ends at, given the edge it is sent along.
func (m Send) arrives(e Edge) int {
	if m.Back {
		return e.From
	}
	return e.To
}

// Message is what a message says. Only one that was declared has a name.
type Message struct{ Name, Text string }

// Group is a box round some components, which only says that they belong together.
type Group struct {
	Name, Label string
	Members     []int // nodes, each in one group at most
}

// groupOf finds the group that a component is in, or none.
func (s *Scene) groupOf(node int) int {
	return slices.IndexFunc(s.Groups, func(g Group) bool { return slices.Contains(g.Members, node) })
}

// addSystem adds the one graph that a system or flowchart is drawn from.
func (s *Scene) addSystem() int {
	a := s.addStructure(KindGraph, "")
	s.Structures[a].Shapes = []ComponentShape{}
	return a
}

func (s *Scene) addComponent(name string, shape ComponentShape, label string) {
	s.addNode(0, name, label)
	s.Structures[0].Shapes = append(s.Structures[0].Shapes, shape)
}

// addMessage returns the new message's ID.
func (s *Scene) addMessage(name, text string) int {
	s.Messages = append(s.Messages, Message{name, text})
	return len(s.Messages) - 1
}

// message finds a declared message by name.
func (s *Scene) message(name string) int {
	return slices.IndexFunc(s.Messages, func(m Message) bool { return name != "" && m.Name == name })
}

func (s *Scene) addInspector(name string) {
	s.Inspectors = append(s.Inspectors, name)
	f := s.current()
	f.Inspects = append(f.Inspects, none)
}

// addProperties gives the component or message called name its contents. Sections names the
// section of each property, or is nil if there are none. Those of one section are together.
func (s *Scene) addProperties(name string, keys, values, sections []string) {
	a := s.addRow(KindProperties, name, values)
	s.Structures[a].Nodes, s.Structures[a].Sections = keys, sections
}

// sectionOf is the section that a property is in, or empty.
func (st Structure) sectionOf(i int) string {
	if st.Sections == nil {
		return ""
	}
	return st.Sections[i]
}

// begins reports whether a property is the first in its section.
func (st Structure) begins(i int) bool {
	section := st.sectionOf(i)
	return section != "" && (i == 0 || st.Sections[i-1] != section)
}

// inSection lists the properties in a section, or those in none if it is empty.
func (st Structure) inSection(section string) (out []int) {
	for i := range st.Nodes {
		if st.sectionOf(i) == section {
			out = append(out, i)
		}
	}
	return out
}

// sent reports whether a message has been sent by the newest frame, in the same scenario.
func (s *Scene) sent(message int) bool {
	runs := s.runs()
	return slices.ContainsFunc(s.Frames[runs[len(runs)-1].from:], func(f Frame) bool {
		return slices.ContainsFunc(f.Sends, func(m Send) bool { return m.Message == message })
	})
}

// send starts a message on its way along a line in the newest frame. A line carries one
// message each way in a step, so it reports false if another already goes the same way.
func (s *Scene) send(from, edge, message int) bool {
	f, back := s.current(), s.Structures[0].Edges[edge].From != from
	if slices.ContainsFunc(f.Sends, func(m Send) bool { return m.Edge == edge && m.Back == back }) {
		return false
	}
	f.Sends = append(f.Sends, Send{message, edge, back})
	return true
}

// holdOf is how long to rest on frame k, in seconds. In a system or flowchart it depends on
// how much there is to read that was not there before.
func (s *Scene) holdOf(k int) float64 {
	if s.Mode == ModeAlgorithm {
		return hold
	}
	const perRune, longest = 0.05, 4.0
	f := s.Frames[k]
	n := utf8.RuneCountInString(f.Caption)
	if i := s.starts(k); i != none {
		n += utf8.RuneCountInString(s.Scenarios[i].Name)
	}
	for _, m := range f.Sends {
		n += utf8.RuneCountInString(s.Messages[m.Message].Text)
	}
	for w, a := range f.Inspects {
		if a == none {
			continue
		}
		opened := s.Frames[k-1].Inspects[w] != a // nothing is open in the first frame
		for i, id := range f.Order[a] {
			if opened {
				n += utf8.RuneCountInString(s.Structures[a].Nodes[i])
				if s.Structures[a].begins(i) {
					n += utf8.RuneCountInString(s.Structures[a].sectionOf(i))
				}
			}
			if opened || s.Frames[k-1].Order[a][i] != id {
				n += utf8.RuneCountInString(s.Values[id])
			}
		}
	}
	return min(max(hold, float64(n)*perRune), longest)
}

// gather makes the members of a group in one row want the same place, the mean of what
// they wanted, so that nothing else comes between them.
func (s Shape) gather(row []int, at []Point) {
	if s.groups == nil {
		return
	}
	sum, count := map[int]float64{}, map[int]float64{}
	for _, i := range row {
		sum[s.groups[i]] += at[i].X
		count[s.groups[i]]++
	}
	// Put members next to each other, since those that want one place keep their order.
	slices.SortStableFunc(row, func(a, b int) int { return cmp.Or(s.groups[a]-s.groups[b], cmp.Compare(at[a].X, at[b].X)) })
	for _, i := range row {
		if g := s.groups[i]; g != none {
			at[i].X = sum[g] / count[g]
		}
	}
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
		s.gather(nodes, out)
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
