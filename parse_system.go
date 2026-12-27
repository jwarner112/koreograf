package koreograf

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// errCut means that the syntax tree goes no further, because the reader found an
// error there. The statement says which.
var errCut = errors.New("the source could not be read past here")

// system builds the scene from a system's syntax tree, in the order it was
// written, so that whatever is wrong first is what gets reported.
func (p *parser) system(tree []statement) error {
	for _, s := range tree {
		if err := s.outcome(p.systemStatement(s)); err != nil {
			return err
		}
	}
	return nil
}

// outcome picks what to report about a statement: what it means comes first,
// because the reader stopped after everything that was checked.
func (s statement) outcome(err error) error {
	if err == nil || err == errCut {
		return s.bad
	}
	return err
}

func (p *parser) systemStatement(s statement) error {
	began := len(p.scene.Frames) > 1
	switch b := s.body.(type) {
	case *declarationSyntax:
		if began {
			return s.first.errorf("declare every component, message and inspector before the first step")
		}
		return p.declaration(b)
	case *lineSyntax:
		if began {
			return s.first.errorf("declare every line before the first step")
		}
		return p.line(b)
	case *arrangement:
		if began {
			return s.first.errorf("a system keeps its layout: put it before the first step")
		}
		return p.arrange(0, s.first, *b, s.bad)
	case *emphasisSyntax:
		if began {
			return s.first.errorf("put a later mark inside a step")
		}
		return p.systemEmphasis(mark, b, p.scene.current())
	case *stepSyntax:
		return p.systemStep(b)
	}
	return errCut
}

func (p *parser) declaration(d *declarationSyntax) error {
	name := d.name.text
	if p.whatIs(name) != "" {
		return d.name.errorf("%q is already declared", name)
	}
	if !d.shape.found() {
		return errCut
	}
	label := name
	if d.label.found() {
		label = d.label.text
	}
	switch d.shape.text {
	case "inspector":
		p.scene.addInspector(name)
	case "message":
		p.scene.addMessage(name, label)
	default:
		p.scene.addComponent(name, ComponentShape(d.shape.text), label)
	}
	if d.properties != nil {
		return p.properties(name, d.properties)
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

func (p *parser) properties(owner string, ps *propertiesSyntax) error {
	var keys, values []string
	for _, item := range ps.items {
		if slices.Contains(keys, item.key.text) {
			return item.key.errorf("%s already has a property called %s", owner, item.key)
		}
		if err := fits(item.key.text, item.value); err != nil {
			return err
		}
		keys, values = append(keys, item.key.text), append(values, item.value.text)
	}
	if !ps.closed {
		return errCut
	}
	p.scene.addProperties(owner, keys, values)
	return nil
}

// longestProperty is how many letters of a property fit in an inspector.
const longestProperty = 40

// fits checks that there is room to show a property.
func fits(key string, value token) error {
	if !value.found() {
		return errCut
	}
	if n := utf8.RuneCountInString(key + value.text); n > longestProperty {
		return value.errorf("this is too long to show: %q and its value have %d letters, and %d fit, so shorten it", key, n, longestProperty)
	}
	return nil
}

// property finds Order.status.
func (p *parser) property(o ownedSyntax) (Cell, error) {
	a, err := p.contents(o.owner)
	if err != nil {
		return Cell{}, err
	}
	if !o.key.found() {
		return Cell{}, errCut
	}
	keys := p.scene.Structures[a].Nodes
	i := slices.Index(keys, o.key.text)
	if i == none {
		return Cell{}, o.key.errorf("%s has no property called %s: it has %s", o.owner.text, o.key.text, strings.Join(keys, ", "))
	}
	return Cell{a, i}, nil
}

// contents finds what is inside a component or message.
func (p *parser) contents(owner token) (int, error) {
	if !owner.found() {
		return none, errCut
	}
	switch p.whatIs(owner.text) {
	case "":
		return none, noContents(owner)
	case "an inspector":
		return none, owner.errorf("%s is an inspector, which has nothing inside it", owner.text)
	}
	a := p.scene.structure(owner.text)
	if a == none {
		return none, owner.errorf("%s has no properties: add them where it is declared, as in { status: \"new\" }", owner.text)
	}
	return a, nil
}

func (p *parser) line(l *lineSyntax) error {
	e, err := p.between(l.ends)
	if err != nil {
		return err
	}
	if e.From == e.To {
		return l.ends.from.errorf("a line needs two different components")
	}
	if l.colon.found() && !l.label.found() {
		return errCut
	}
	if _, err := p.scene.addEdge(0, e, l.label.text); err != nil {
		return l.ends.from.errorf("%v", err)
	}
	return nil
}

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

// between finds the two components that a line joins.
func (p *parser) between(ends endsSyntax) (e Edge, err error) {
	if e.From, err = p.known(ends.from); err != nil {
		return e, err
	}
	e.Directed, e.Both = ends.joint.text == "->", ends.joint.text == "<->"
	e.To, err = p.known(ends.to)
	return e, err
}

// known finds a component that was declared earlier.
func (p *parser) known(name token) (int, error) {
	if !name.found() {
		return none, errCut
	}
	i := p.node(0, name.text)
	if i == none {
		return none, p.unknown(name)
	}
	return i, nil
}

func (p *parser) unknown(name token) error {
	if what := p.whatIs(name.text); what != "" {
		return name.errorf("%s is %s, not a component", name.text, what)
	}
	return name.errorf("there is no component called %s: declare it first, as in %s: service", name.text, name.text)
}

func (p *parser) systemEmphasis(how emphasis, s *emphasisSyntax, f *Frame) error {
	var cells []Cell
	var edges []*EdgeState
	for _, part := range s.parts {
		c, e, err := p.part(part)
		if err != nil {
			return err
		}
		if e != none {
			edges = append(edges, &f.Edges[0][e])
		} else {
			cells = append(cells, c)
		}
	}
	f.emphasizeAll(how, s.color, cells, edges)
	return nil
}

// part finds something to highlight or mark: a component, a property such as
// DB.rows, or a line such as A->B. The line is none except for a line.
func (p *parser) part(s partSyntax) (Cell, int, error) {
	if s.owned.owner.found() {
		c, err := p.property(s.owned)
		return c, none, err
	}
	first := s.ends.from
	if first.found() && p.whatIs(first.text) == "a message" {
		return Cell{}, none, first.errorf("%s is a message: name one of its properties, as in %s.status", first.text, first.text)
	}
	if !s.ends.joint.found() {
		i, err := p.known(first)
		return Cell{0, i}, none, err
	}
	e, err := p.between(s.ends)
	if err != nil {
		return Cell{}, none, err
	}
	i := p.scene.edge(0, e.From, e.To, e.Directed)
	if i == none || p.scene.Structures[0].Edges[i].Both != e.Both {
		names := p.scene.Structures[0].Nodes
		return Cell{}, none, first.errorf("there is no line %s%s%s", names[e.From], e.symbol(), names[e.To])
	}
	return Cell{}, i, nil
}

func (p *parser) systemStep(s *stepSyntax) error {
	if !s.open.found() {
		return errCut
	}
	if len(p.scene.Frames) == 1 {
		if err := p.settle(); err != nil {
			return err
		}
	}
	f := p.scene.addFrame(s.caption.text)
	for _, a := range s.actions {
		if err := a.outcome(p.systemAction(a, f)); err != nil {
			return err
		}
	}
	if err := p.allSent(); err != nil {
		return err
	}
	return p.settle()
}

func (p *parser) systemAction(s statement, f *Frame) error {
	switch b := s.body.(type) {
	case *emphasisSyntax:
		return p.systemEmphasis(emphasis(s.first.text), b, f)
	case *sendSyntax:
		return p.send(b)
	case *setSyntax:
		return p.setProperty(b)
	case *inspectSyntax:
		return p.inspect(b, f)
	case *closeSyntax:
		w, err := p.inspector(b.inspector)
		if err != nil {
			return err
		}
		if f.Inspects[w] == none {
			return b.inspector.errorf("%s is not open", b.inspector.text)
		}
		f.Inspects[w] = none
		return nil
	}
	return errCut
}

func (p *parser) setProperty(s *setSyntax) error {
	c, err := p.property(s.owned)
	if err != nil {
		return err
	}
	if err := fits(s.owned.key.text, s.value); err != nil {
		return err
	}
	p.scene.write(c, s.value.text, none)
	return nil
}

func (p *parser) inspect(s *inspectSyntax, f *Frame) error {
	a, err := p.contents(s.owner)
	if err != nil {
		return err
	}
	w, err := p.inspector(s.inspector)
	if err != nil {
		return err
	}
	if m := p.scene.message(s.owner.text); m != none && !p.scene.sent(m) {
		p.early = append(p.early, s.owner)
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

// inspector finds one by name.
func (p *parser) inspector(name token) (int, error) {
	if !name.found() {
		return none, errCut
	}
	w := slices.Index(p.scene.Inspectors, name.text)
	if w == none {
		return none, noInspector(name)
	}
	return w, nil
}

// send sends a message, which can also go back along a line, as a reply.
func (p *parser) send(s *sendSyntax) error {
	if !s.ends.joint.found() {
		return errCut
	}
	e, err := p.between(s.ends)
	if err != nil {
		return err
	}
	if !s.message.found() {
		return errCut
	}
	message := none
	if name := s.message; name.kind == str {
		message = p.scene.addMessage("", name.text)
	} else if message = p.scene.message(name.text); message == none {
		return name.errorf("there is no message called %s: declare it first, as in %s: message, or write the message in quotes", name.text, name.text)
	}
	if !p.scene.send(e.From, e.To, message) {
		names := p.scene.Structures[0].Nodes
		return s.ends.from.errorf("no line joins %s and %s", names[e.From], names[e.To])
	}
	return nil
}
