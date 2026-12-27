package koreograf

import "slices"

// The syntax tree of a flowchart, which follows grammar/flowchart.ebnf. Its lines,
// emphasis and declarations are a system's, but with fewer choices, so they use the
// same types.

// visitSyntax is visit Check, or visit Check: "no".
type visitSyntax struct {
	box          token
	colon, label token // may be left out
}

// readFlowchartStatement reads a box, a line between two of them, a layout, a
// mark or a step. As in a system, what follows a name tells them apart.
func (r *reader) readFlowchartStatement(t token) (any, error) {
	if t.kind == nothing && r.isPunct(":") {
		return nil, notNameable(t)
	}
	if t.kind == ident {
		switch {
		case r.isPunct(":"):
			if r.began {
				return nil, t.errorf("declare every box before the first step")
			}
			return r.readBox(t)
		case r.atLine():
			if r.began {
				return nil, t.errorf("declare every line before the first step")
			}
			if err := r.oneWay(); err != nil {
				return nil, err
			}
			return r.readLine(t)
		case t.text == "layout":
			if r.began {
				return nil, t.errorf("a flowchart keeps its layout: put it before the first step")
			}
			l, err := r.readArrangement()
			return &l, err
		case t.text == "mark":
			if r.began {
				return nil, t.errorf("put a later mark inside a step")
			}
			return r.readBoxEmphasis(mark)
		case t.text == "step":
			return r.readStep(r.readFlowchartAction)
		}
	}
	return nil, t.errorf("expected a box such as Start: terminal, a line such as Start -> Check, layout, mark or step; found %s", t)
}

func (r *reader) readBox(name token) (*declarationSyntax, error) {
	d := &declarationSyntax{name: name}
	r.next() // the colon
	shape := r.next()
	if shape.kind != ident || !slices.Contains(boxShapes, ComponentShape(shape.text)) {
		return d, shape.errorf("expected terminal, process, decision, input or output, found %s", shape)
	}
	d.shape = shape
	if r.peek().kind == str {
		d.label = r.next()
	}
	return d, nil
}

// oneWay checks that the symbol of a line, which is next, is an arrow.
func (r *reader) oneWay() error {
	if r.isPunct("->") {
		return nil
	}
	return r.peek().errorf("a flowchart's lines go one way, so use ->, with a second line for a way back; found %s", r.peek())
}

func (r *reader) readBoxEmphasis(how emphasis) (*emphasisSyntax, error) {
	e := &emphasisSyntax{}
	for {
		var part partSyntax
		var err error
		if first := r.next(); !r.atLine() {
			part.ends.from, err = r.component(first)
		} else if part.ends.from, err = r.component(first); err == nil {
			if err = r.oneWay(); err == nil {
				part.ends, err = r.readEnds(first)
			}
		}
		e.parts = append(e.parts, part)
		if err != nil {
			return e, err
		}
		if !r.isPunct(",") {
			break
		}
		r.next()
	}
	var err error
	e.color, err = r.color(how)
	return e, err
}

func (r *reader) readFlowchartAction(t token) (any, error) {
	switch t.text {
	case "highlight", "mark", "unmark":
		return r.readBoxEmphasis(emphasis(t.text))
	case "visit":
		return r.readVisit()
	}
	return nil, t.errorf("unknown action %q (want visit, highlight, mark or unmark)", t.text)
}

func (r *reader) readVisit() (*visitSyntax, error) {
	v := &visitSyntax{}
	var err error
	if v.box, err = r.component(r.next()); err != nil {
		return v, err
	}
	if r.isPunct("->") {
		return v, r.peek().errorf("name only the box to visit, since the way there starts from the last one")
	}
	if !r.isPunct(":") {
		return v, nil
	}
	v.colon = r.next()
	label, err := r.filled()
	if err == nil {
		v.label = label
	}
	return v, err
}
