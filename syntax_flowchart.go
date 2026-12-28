package koreograf

import (
	"slices"
	"strings"
)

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
	if t.kind == nothing && r.declares() {
		return nil, t.notName()
	}
	if t.kind == ident {
		if err := r.hyphenDeclared(t, shapeWords(boxShapes)); err != nil {
			return nil, err
		}
		switch {
		case r.declares():
			if r.began {
				return nil, t.errorf("declare every box before the first step")
			}
			return r.readBox(t)
		case r.peek().isJoint():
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
			return r.readEmphasis(mark)
		case t.text == "step":
			return r.readStep(r.readFlowchartAction)
		}
		if label := r.peek(); label.kind == str {
			return nil, r.toks[r.pos+1].noType(t, label, "process")
		}
	}
	return nil, t.errorf("expected a box such as Start: terminal, a line such as Start -> Check, layout, mark or step; found %s", t)
}

func (r *reader) readBox(name token) (*declarationSyntax, error) {
	d := &declarationSyntax{name: name, label: r.label()}
	if err := d.label.blankLabel(); err != nil {
		return d, err
	}
	shape := r.next()
	if shape.kind != ident || !slices.Contains(boxShapes, ComponentShape(shape.text)) {
		return d, shape.errorf("expected terminal, process, decision, input or output, found %s", shape)
	}
	d.shape = shape
	if t := r.peek(); t.kind == str {
		return d, t.labelFirst(d.name, d.shape)
	}
	return d, nil
}

// oneWay checks that the symbol of a line, which is next, is an arrow.
func (r *reader) oneWay() error {
	if t := r.peek().text; strings.HasSuffix(t, ">") && !strings.HasPrefix(t, "<") {
		return nil
	}
	return r.peek().errorf("a flowchart's lines go one way, so use ->, with a second line for a way back; found %s", r.peek())
}

func (r *reader) readFlowchartAction(t token) (any, error) {
	switch t.text {
	case "highlight", "mark", "unmark":
		return r.readEmphasis(emphasis(t.text))
	case "visit":
		return r.readVisit()
	}
	return nil, t.errorf("unknown action %q (want visit, highlight, mark or unmark)", t.text)
}

func (r *reader) readVisit() (*visitSyntax, error) {
	v := &visitSyntax{}
	const onlyBox = "name only the box to visit, since the way there starts from the last one"
	t := r.next()
	if r.routeAhead(t) {
		return v, t.errorf(onlyBox)
	}
	var err error
	if v.box, err = r.component(t); err != nil {
		return v, err
	}
	if r.peek().isJoint() || r.atTo() {
		return v, r.peek().errorf(onlyBox)
	}
	if !r.isPunct(":") {
		return v, nil
	}
	v.colon = r.next()
	label, err := r.value()
	if err == nil {
		v.label = label
	}
	return v, err
}
