package koreograf

import "fmt"

// Drawing is what one file describes and one SVG shows. Its documents share nothing, not even a
// mode, and play one after another. There is at least one.
type Drawing struct {
	Documents []*Scene
}

// name is the title of a document, or its place among them.
func (d *Drawing) name(i int) string {
	if title := d.Documents[i].Title; title != "" {
		return title
	}
	return fmt.Sprintf("Part %d", i+1)
}

// timings says when each document's steps happen. Between two documents, the first fades out and
// then the second fades in, which together takes as long as a step of the second.
func (d *Drawing) timings() []timing {
	var all []timing
	at := 0.0 // when the frame before has been held for long enough
	for i, s := range d.Documents {
		t := timing{transition: s.pace()}
		for k := range s.Frames {
			if i > 0 || k > 0 {
				at += t.transition
			}
			t.settle = append(t.settle, at)
			at += s.holdOf(k)
		}
		all = append(all, t)
	}
	for i := range all {
		all[i].duration = at + endHold
	}
	return all
}

// landmark is a line in the progress bar, where a document or a scenario starts.
type landmark struct {
	name     string
	step     int     // among those of all documents
	at       float64 // in seconds
	document bool    // and perhaps its first scenario as well
}

// landmarks lists where to jump to. A drawing with one document and no scenarios has none.
func (d *Drawing) landmarks(times []timing) (all []landmark) {
	before := 0 // steps in earlier documents
	for i, s := range d.Documents {
		several := len(d.Documents) > 1
		start := landmark{d.name(i), before, max(0, times[i].startOf(0)), true}
		if several && s.starts(0) == none {
			all = append(all, start)
		}
		for _, c := range s.Scenarios {
			if several && c.First == 0 {
				start.name += ": " + c.Name
				all = append(all, start)
				continue
			}
			all = append(all, landmark{c.Name, before + c.First, max(0, times[i].startOf(c.First)), false})
		}
		before += len(s.Frames)
	}
	return all
}
