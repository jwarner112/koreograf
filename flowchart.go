package koreograf

import (
	"fmt"
	"slices"
	"strings"
)

// A flowchart is drawn from one graph, like a system, whose nodes are its boxes.
// What it adds is a place in it: one box is visited at a time, and the way there
// is along a line. The boxes and lines visited before form a trail, which follows
// from the frames so far and so is not stored.

const (
	ShapeTerminal ComponentShape = "terminal"
	ShapeProcess  ComponentShape = "process"
	ShapeDecision ComponentShape = "decision"
	ShapeInput    ComponentShape = "input"
	ShapeOutput   ComponentShape = "output"
)

var boxShapes = []ComponentShape{ShapeTerminal, ShapeProcess, ShapeDecision, ShapeInput, ShapeOutput}

// addLine joins two boxes, which may be the same one. Lines from one box to
// another are drawn as one, whose label lists the answers that lead there.
func (s *Scene) addLine(e Edge, label string) error {
	st := &s.Structures[0]
	i := s.edge(0, e.From, e.To, true)
	if i == none {
		if _, err := s.addEdge(0, e, label); err != nil {
			return err
		}
		st.Answers = append(st.Answers, []string{label})
		return nil
	}
	from, to := st.Nodes[e.From], st.Nodes[e.To]
	if was := st.Edges[i]; was != e {
		return fmt.Errorf("lines from %s to %s are drawn as one, so give them all the same arrow", from, to)
	}
	if label == "" || st.Answers[i][0] == "" {
		return fmt.Errorf("a line already leads from %s to %s: label both, to tell them apart", from, to)
	}
	if slices.Contains(st.Answers[i], label) {
		return fmt.Errorf("a line labelled %q already leads from %s to %s", label, from, to)
	}
	st.Answers[i] = append(st.Answers[i], label)
	s.current().Edges[0][i].Label = strings.Join(st.Answers[i], answerGap)
	return nil
}

// answerGap goes between the answers that share a line.
const answerGap = " | "

// visit goes to a box in the newest frame, along the line from the last one if
// there is one. The box is visited even if there is not, so that later steps can
// still be checked. answer is the label to take; it may be left out if there is
// only one. The result lists the answers there are, or is nil without a line.
func (s *Scene) visit(box int, answer string) []string {
	f := s.current()
	from := f.At
	f.At, f.Via, f.Answer = box, none, none
	if from != none {
		f.Via = s.edge(0, from, box, true)
	}
	if f.Via == none {
		return nil
	}
	answers := s.Structures[0].Answers[f.Via]
	if f.Answer = slices.Index(answers, answer); answer == "" && len(answers) == 1 {
		f.Answer = 0
	}
	return answers
}

// visited reports whether a visit to some box has begun in the newest frame.
func (s *Scene) visited() bool {
	f := s.current()
	return len(s.Frames) > 1 && (f.Via != none || f.At != s.Frames[len(s.Frames)-2].At)
}

// leads lists the boxes that lines lead to from this one.
func (s *Scene) leads(from int) (names []string) {
	for _, e := range s.Structures[0].Edges {
		if e.From == from && !slices.Contains(names, s.Structures[0].Nodes[e.To]) {
			names = append(names, s.Structures[0].Nodes[e.To])
		}
	}
	return names
}
