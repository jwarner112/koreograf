package koreograf

import (
	"fmt"
	"slices"
	"strings"
)

func (p *parser) flowchartStatement(s statement) error {
	switch b := s.body.(type) {
	case *scenarioSyntax:
		return p.scenario(b)
	case *stepSyntax:
		return p.step(b, p.flowchartAction)
	case *lineSyntax:
		return p.boxLine(b)
	}
	return p.systemStatement(s) // boxes, layouts and marks work like a system's
}

// boxLine adds a line, or an answer to one that is there.
func (p *parser) boxLine(l *lineSyntax) error {
	e, err := p.between(l.ends)
	if err != nil {
		return err
	}
	if l.colon.found() && !l.label.found() {
		return errCut
	}
	if err := p.scene.addLine(e, l.label.text); err != nil {
		return p.unless(l.ends.from.errorf("%v", err), lines)
	}
	return nil
}

func (p *parser) flowchartAction(s statement, f *Frame) error {
	switch b := s.body.(type) {
	case *emphasisSyntax:
		return p.systemEmphasis(emphasis(s.first.text), b, f)
	case *visitSyntax:
		return p.visit(b)
	}
	return errCut
}

// visit goes to a box. A mistake leaves the place in doubt only until a box that
// exists is visited.
func (p *parser) visit(v *visitSyntax) error {
	to, err := p.known(v.box)
	if err != nil {
		p.doubt(visits)
		return err
	}
	from, again := p.scene.current().At, p.scene.visited()
	answers := p.scene.visit(to, v.label.text)
	unsure := p.doubts[visits]
	delete(p.doubts, visits)
	names := p.scene.Structures[0].Nodes
	switch {
	case again:
		return v.box.errorf("a step can visit only one box: visit %s in a step of its own", v.box.text)
	case v.colon.found() && !v.label.found():
		return errCut
	case unsure:
		return nil
	case from == none:
		if v.label.found() {
			return v.label.errorf("no line leads to the first box that is visited, so leave out the label")
		}
		return nil
	case answers == nil && from == to:
		return p.unless(v.box.errorf("%s is already being visited, and no line leads from it to itself", v.box.text), lines)
	case answers == nil:
		where := "no line leads anywhere from " + names[from]
		if leads := p.scene.leads(from); len(leads) > 0 {
			where = "from there you can visit " + strings.Join(leads, " or ")
		}
		return p.unless(v.box.errorf("no line leads from %s to %s: %s", names[from], names[to], where), lines)
	case !v.label.found() && len(answers) > 1:
		return v.box.errorf("more than one line leads from %s to %s: say which, as in visit %[2]s: %[3]q (it can be %[4]s)", names[from], names[to], answers[0], either(answers))
	case v.label.found() && !slices.Contains(answers, v.label.text):
		there := "is labelled " + either(answers)
		if answers[0] == "" {
			there = "has no label"
		}
		return p.unless(v.label.errorf("no line labelled %q leads from %s to %s: the one there %s", v.label.text, names[from], names[to], there), lines)
	}
	return nil
}

// either lists labels as a choice.
func either(labels []string) string {
	quoted := make([]string, len(labels))
	for i, l := range labels {
		quoted[i] = fmt.Sprintf("%q", l)
	}
	return strings.Join(quoted, " or ")
}
