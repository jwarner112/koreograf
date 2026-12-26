package koreograf

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// systemTopLevel parses a statement of a system: a component, a line between two
// of them, a layout, a mark or a step. What follows a name tells them apart, so
// a component can be called "step".
func (p *parser) systemTopLevel(t token) error {
	const want = "a component such as API: service, a message, an inspector, a line such as API -> DB, layout, mark or step"
	if t.kind != ident {
		return t.errorf("expected %s; found %s", want, t)
	}
	began := len(p.scene.Frames) > 1
	var err error
	switch {
	case p.isPunct(":"):
		if began {
			return t.errorf("declare every component, message and inspector before the first step")
		}
		err = p.declaration(t)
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

// declaration parses what follows the name in DB: database "Postgres" { rows: 41 },
// Order: message "POST /orders" { status: "new" } or Lens: inspector.
func (p *parser) declaration(name token) error {
	if err := nameable(name); err != nil {
		return err
	}
	if p.whatIs(name.text) != "" {
		return name.errorf("%q is already declared", name.text)
	}
	p.next() // the colon
	shape := p.next()
	isMessage := shape.kind == ident && shape.text == "message"
	switch {
	case shape.kind == ident && shape.text == "inspector":
		p.scene.addInspector(name.text)
		return nil
	case !isMessage && (shape.kind != ident || !slices.Contains(componentShapes, ComponentShape(shape.text))):
		return shape.errorf("expected service, database, queue, person, message or inspector, found %s", shape)
	}
	label := name.text
	if p.peek().kind == str {
		label = p.next().text
	}
	if isMessage {
		p.scene.addMessage(name.text, label)
	} else {
		p.scene.addComponent(name.text, ComponentShape(shape.text), label)
	}
	if p.isPunct("{") {
		return p.properties(name.text)
	}
	return nil
}

// whatIs says what a name in a system stands for, or "" if nothing has it.
// Components, messages and inspectors share their names, so that Order.status
// can mean only one thing.
func (p *parser) whatIs(name string) string {
	switch {
	case p.node(0, name) != none:
		return "a component"
	case p.scene.message(name) != none:
		return "a message"
	case slices.Contains(p.scene.Inspectors, name):
		return "an inspector"
	}
	return ""
}

// longestProperty is how many letters of a property fit in an inspector.
const longestProperty = 40

// properties parses { item: "Lamp"; count: 2 }, which may span lines.
func (p *parser) properties(owner string) error {
	open := p.next()
	var keys, values []string
	for {
		p.skipNewlines()
		if p.isPunct("}") {
			p.next()
			if len(keys) == 0 {
				return open.errorf("%s has no properties here: add one, as in { status: \"new\" }, or leave out the braces", owner)
			}
			p.scene.addProperties(owner, keys, values)
			return nil
		}
		key := p.next()
		if key.kind != ident && key.kind != str {
			return key.errorf("expected a property such as status: \"new\", or \"}\", found %s", key)
		}
		if slices.Contains(keys, key.text) {
			return key.errorf("%s already has a property called %s", owner, key)
		}
		if err := p.punct(":"); err != nil {
			return err
		}
		value, err := p.property(key.text)
		if err != nil {
			return err
		}
		keys, values = append(keys, key.text), append(values, value)
		if end := p.peek(); end.kind != newline && !p.isPunct("}") {
			return end.errorf("separate properties with \";\" or a new line; found %s", end)
		}
	}
}

// property parses the value of the property called key.
func (p *parser) property(key string) (string, error) {
	v := p.next()
	if v.kind != str && v.kind != number {
		return "", v.errorf("expected a number, or text in quotes, found %s", v)
	}
	if n := utf8.RuneCountInString(key + v.text); n > longestProperty {
		return "", v.errorf("this is too long to show: %q and its value have %d letters, and %d fit, so shorten it", key, n, longestProperty)
	}
	return v.text, nil
}

// propertyOf parses what follows the name in Order.status.
func (p *parser) propertyOf(owner token) (Cell, error) {
	a, err := p.contents(owner)
	if err != nil {
		return Cell{}, err
	}
	if err := p.punct("."); err != nil {
		return Cell{}, err
	}
	key := p.next()
	if key.kind != ident && key.kind != str {
		return Cell{}, key.errorf("expected the name of a property, found %s", key)
	}
	keys := p.scene.Structures[a].Nodes
	i := slices.Index(keys, key.text)
	if i == none {
		return Cell{}, key.errorf("%s has no property called %s: it has %s", owner.text, key.text, strings.Join(keys, ", "))
	}
	return Cell{a, i}, nil
}

// contents finds what is inside a component or message.
func (p *parser) contents(owner token) (int, error) {
	what := ""
	if owner.kind == ident {
		what = p.whatIs(owner.text)
	}
	switch what {
	case "":
		return none, owner.errorf("expected the name of a component or message, found %s", owner)
	case "an inspector":
		return none, owner.errorf("%s is an inspector, which has nothing inside it", owner.text)
	}
	a := p.scene.structure(owner.text)
	if a == none {
		return none, owner.errorf("%s has no properties: add them where it is declared, as in { status: \"new\" }", owner.text)
	}
	return a, nil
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
	if what := p.whatIs(name.text); what != "" {
		return name.errorf("%s is %s, not a component", name.text, what)
	}
	return name.errorf("there is no component called %s: declare it first, as in %s: service", name.text, name.text)
}

// part parses something to highlight or mark: a component, a property such as
// DB.rows, or a line such as A->B. The line is none except for a line.
func (p *parser) part() (Cell, int, error) {
	t := p.next()
	if p.isPunct(".") {
		c, err := p.propertyOf(t)
		return c, none, err
	}
	if t.kind == ident && p.whatIs(t.text) == "a message" {
		return Cell{}, none, t.errorf("%s is a message: name one of its properties, as in %s.status", t.text, t.text)
	}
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
	case "set":
		return p.setProperty()
	case "inspect":
		return p.inspect(f)
	case "close":
		name, w, err := p.inspector()
		if err != nil {
			return err
		}
		if f.Inspects[w] == none {
			return name.errorf("%s is not open", name.text)
		}
		f.Inspects[w] = none
		return nil
	}
	return t.errorf("unknown action %q (want send, set, inspect, close, highlight, mark or unmark)", t.text)
}

// setProperty parses: Order.status = "accepted".
func (p *parser) setProperty() error {
	c, err := p.propertyOf(p.next())
	if err != nil {
		return err
	}
	if err := p.punct("="); err != nil {
		return err
	}
	value, err := p.property(p.scene.Structures[c.Structure].Nodes[c.Index])
	if err != nil {
		return err
	}
	p.scene.write(c, value, none)
	return nil
}

// inspect parses: Order via Lens.
func (p *parser) inspect(f *Frame) error {
	owner := p.next()
	a, err := p.contents(owner)
	if err != nil {
		return err
	}
	if !p.isWord("via") {
		return p.peek().errorf("expected via and an inspector, as in inspect %s via Lens; found %s", owner.text, p.peek())
	}
	p.next()
	_, w, err := p.inspector()
	if err != nil {
		return err
	}
	if m := p.scene.message(owner.text); m != none && !p.scene.sent(m) {
		p.early = append(p.early, owner)
	}
	f.Inspects[w] = a
	return nil
}

// allSent checks, once a step is complete, that the messages it inspects have
// been sent, since "send" may come after "inspect".
func (p *parser) allSent() error {
	for _, m := range p.early {
		if !p.scene.sent(p.scene.message(m.text)) {
			return m.errorf("%s has not been sent yet, so there is nothing to inspect: send it in this step or before", m.text)
		}
	}
	p.early = nil
	return nil
}

// inspector parses the name of one.
func (p *parser) inspector() (token, int, error) {
	t := p.next()
	if w := slices.Index(p.scene.Inspectors, t.text); t.kind == ident && w != none {
		return t, w, nil
	}
	return t, none, t.errorf("expected the name of an inspector, found %s: declare one, as in Lens: inspector", t)
}

// send parses: A->B "message", or A->B Order for one that was declared. Replies can go back along the same line.
func (p *parser) send() error {
	first := p.next()
	if first.kind == ident && !p.isPunct("->") {
		return p.peek().errorf("expected \"->\" to say which way the message goes, found %s", p.peek())
	}
	e, err := p.between(first)
	if err != nil {
		return err
	}
	message := none
	switch t := p.next(); {
	case t.kind == str:
		message = p.scene.addMessage("", t.text)
	case t.kind != ident:
		return t.errorf("expected the message in quotes, or the name of one, found %s", t)
	default:
		if message = p.scene.message(t.text); message == none {
			return t.errorf("there is no message called %s: declare it first, as in %s: message, or write the message in quotes", t.text, t.text)
		}
	}
	if !p.scene.send(e.From, e.To, message) {
		names := p.scene.Structures[0].Nodes
		return first.errorf("no line joins %s and %s", names[e.From], names[e.To])
	}
	return nil
}
