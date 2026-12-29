package koreograf

import "slices"

// Scenario is one path through a drawing. Each starts from the same state, Frames[0], and they
// play one after another. All the frames are in one list, so that they share a layout.
type Scenario struct {
	Name  string // shown under the title while it plays
	First int    // the frame that it starts from, which is no step: Frames[0], or a copy of it
}

// addScenario starts another path from the first frame.
func (s *Scene) addScenario(name string) {
	if len(s.Frames) > 1 || len(s.Scenarios) > 0 {
		s.Frames = append(s.Frames, s.restart())
	}
	s.Scenarios = append(s.Scenarios, Scenario{name, len(s.Frames) - 1})
}

// restart copies the first frame. Nodes and edges that steps have created since are still in the
// lists of their structures, so the copy says that they do not exist.
func (s *Scene) restart() Frame {
	f := s.Frames[0].next()
	for a, st := range s.Structures {
		if !st.Kind.linked() {
			continue
		}
		for len(f.Order[a]) < len(st.Nodes) {
			f.Order[a] = append(f.Order[a], none)
			f.Links[a] = append(f.Links[a], Links{none, none})
			f.Slots[a] = append(f.Slots[a], none)
		}
		for st.Kind == KindGraph && len(f.Places[a]) < len(st.Nodes) {
			f.Places[a] = append(f.Places[a], Point{})
		}
		for len(f.Edges[a]) < len(st.Edges) {
			f.Edges[a] = append(f.Edges[a], EdgeState{})
		}
	}
	return f
}

// starts returns the scenario that starts from frame k, or none.
func (s *Scene) starts(k int) int {
	return slices.IndexFunc(s.Scenarios, func(c Scenario) bool { return c.First == k })
}

// run is a range of frames that follow from each other, without the last.
type run struct{ from, to int }

// runs lists the frames of each scenario, or all of them if there are none.
func (s *Scene) runs() (out []run) {
	if len(s.Scenarios) == 0 {
		return []run{{0, len(s.Frames)}}
	}
	for i, c := range s.Scenarios {
		to := len(s.Frames)
		if i+1 < len(s.Scenarios) {
			to = s.Scenarios[i+1].First
		}
		out = append(out, run{c.First, to})
	}
	return out
}
