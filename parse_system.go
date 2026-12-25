package koreograf

import (
	"slices"
)

// systemTopLevel parses a statement of a system: a component, a line between two
// of them, a layout, a mark or a step. What follows a name tells them apart, so
// a component can be called "step".
func (p *parser) systemTopLevel(t token) error {
	const want = "a component such as API: service, a line such as API -> DB, layout, mark or step"
	if t.kind != ident {
		return t.errorf("expected %s; found %s", want, t)
	}
	began := len(p.scene.Frames) > 1
	var err error
	switch {
	case p.isPunct(":"):
		if began {
			return t.errorf("declare every component before the first step")
		}
		err = p.component(t)
	case p.atLine():
		if began {
			return t.errorf("declare every line before the first step")
		}
		err = p.line(t)
	case t.text == "layout":
		if began {
			return t.errorf("a system keeps its layout: put it before the first step")
		}
		err = p.layoutOf(0, t)
	case t.text == "mark":
		if began {
			return t.errorf("put a later mark inside a step")
		}
		err = p.emphasize(mark, p.scene.current())
	case t.text == "step":
		err = p.step()
	default:
		return t.errorf("expected %s; found %s", want, t)
	}
	if err != nil {
		return err
	}
	return p.endOfLine()
}

// component parses what follows the name in: DB: database "Postgres".
func (p *parser) component(name token) error {
	if err := nameable(name); err != nil {
		return err
	}
	if p.node(0, name.text) != none {
		return name.errorf("%q is already declared", name.text)
	}
	p.next() // the colon
	shape := p.next()
	if shape.kind != ident || !slices.Contains(componentShapes, ComponentShape(shape.text)) {
		return shape.errorf("expected service, database, queue or person, found %s", shape)
	}
	label := name.text
	if p.peek().kind == str {
		label = p.next().text
	}
	p.scene.addComponent(name.text, ComponentShape(shape.text), label)
	return nil
}

// line parses what follows the first name in: API -> DB: "TLS".
func (p *parser) line(first token) error {
	e, err := p.between(first)
	if err != nil {
		return err
	}
	if e.From == e.To {
		return first.errorf("a line needs two different components")
	}
	label, err := p.label(":")
	if err != nil {
		return err
	}
	if _, err := p.scene.addEdge(0, e, label); err != nil {
		return first.errorf("%v", err)
	}
	return nil
}

// atLine reports whether a line's symbol is next, so that a name before it is one end.
func (p *parser) atLine() bool { return p.isPunct("->") || p.isPunct("<->") || p.isPunct("-") }

// symbol is how the notation writes an edge.
func (e Edge) symbol() string {
	switch {
	case e.Directed:
		return "->"
	case e.Both:
		return "<->"
	}
	return "-"
}

// between parses what follows the first name in A->B, A<->B or A-B.
func (p *parser) between(first token) (e Edge, err error) {
	if e.From, err = p.known(first); err != nil {
		return e, err
	}
	joint := p.next().text // atLine is true here
	e.Directed, e.Both = joint == "->", joint == "<->"
	if e.To, err = p.known(p.next()); err != nil {
		return e, err
	}
	return e, nil
}

// known finds a component that was declared earlier.
func (p *parser) known(t token) (int, error) {
	if t.kind != ident {
		return none, t.errorf("expected the name of a component, found %s", t)
	}
	i := p.node(0, t.text)
	if i == none {
		return none, p.unknown(t)
	}
	return i, nil
}

func (p *parser) unknown(name token) error {
	return name.errorf("there is no component called %s: declare it first, as in %s: service", name.text, name.text)
}

// part parses something to highlight or mark: a component, or a line such as
// A->B. The line is none for a component.
func (p *parser) part() (Cell, int, error) {
	t := p.next()
	if !p.atLine() {
		i, err := p.known(t)
		return Cell{0, i}, none, err
	}
	e, err := p.between(t)
	if err != nil {
		return Cell{}, none, err
	}
	i := p.scene.edge(0, e.From, e.To, e.Directed)
	if i == none || p.scene.Structures[0].Edges[i].Both != e.Both {
		names := p.scene.Structures[0].Nodes
		return Cell{}, none, t.errorf("there is no line %s%s%s", names[e.From], e.symbol(), names[e.To])
	}
	return Cell{}, i, nil
}

func (p *parser) systemAction(t token, f *Frame) error {
	switch t.text {
	case "highlight", "mark", "unmark":
		return p.emphasize(emphasis(t.text), f)
	case "send":
		return p.send()
	}
	return t.errorf("unknown action %q (want send, highlight, mark or unmark)", t.text)
}

// send parses: A->B "message". Replies can go back along the same line.
func (p *parser) send() error {
	first := p.next()
	if first.kind == ident && !p.isPunct("->") {
		return p.peek().errorf("expected \"->\" to say which way the message goes, found %s", p.peek())
	}
	e, err := p.between(first)
	if err != nil {
		return err
	}
	text, err := p.expect(str, "the message in quotes")
	if err != nil {
		return err
	}
	if !p.scene.send(e.From, e.To, text.text) {
		names := p.scene.Structures[0].Nodes
		return first.errorf("no line joins %s and %s", names[e.From], names[e.To])
	}
	return nil
}
