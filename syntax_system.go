package koreograf

import "slices"

// The syntax tree of a system, which follows grammar/system.ebnf. It holds what
// was written, without checking what it means: parse_system.go does that.

// declarationSyntax is DB: database "Postgres" { rows: 41 }, or a message or inspector.
type declarationSyntax struct {
	name, shape token
	label       token // may be left out
	properties  *propertiesSyntax
}

type propertiesSyntax struct {
	items  []propertySyntax
	closed bool
}

type propertySyntax struct{ key, value token }

// endsSyntax is A->B, A<->B or A-B.
type endsSyntax struct{ from, joint, to token }

// ownedSyntax is Order.status.
type ownedSyntax struct{ owner, key token }

// lineSyntax is API -> DB: "TLS".
type lineSyntax struct {
	ends         endsSyntax
	colon, label token // may be left out
}

// emphasisSyntax is what follows highlight, mark or unmark.
type emphasisSyntax struct {
	parts []partSyntax
	color token // may be left out
}

// partSyntax is a property if owned has an owner, a line if ends has a joint,
// and otherwise the component ends.from.
type partSyntax struct {
	ends  endsSyntax
	owned ownedSyntax
}

type sendSyntax struct {
	ends    endsSyntax
	message token // its text, or the name of one that was declared
}

type setSyntax struct {
	owned ownedSyntax
	value token
}

type inspectSyntax struct{ owner, inspector token }

type closeSyntax struct{ inspector token }

// readSystemStatement reads a component, a line between two of them, a layout, a
// mark or a step. What follows a name tells them apart, so a component can be
// called "step".
func (r *reader) readSystemStatement(t token) (any, error) {
	if t.kind == nothing && r.isPunct(":") {
		return nil, notNameable(t)
	}
	if t.kind == ident {
		switch {
		case r.isPunct(":"):
			if r.began {
				return nil, t.errorf("declare every component, message and inspector before the first step")
			}
			return r.readDeclaration(t)
		case r.atLine():
			if r.began {
				return nil, t.errorf("declare every line before the first step")
			}
			return r.readLine(t)
		case t.text == "layout":
			if r.began {
				return nil, t.errorf("a system keeps its layout: put it before the first step")
			}
			l, err := r.readArrangement()
			return &l, err
		case t.text == "mark":
			if r.began {
				return nil, t.errorf("put a later mark inside a step")
			}
			return r.readEmphasis(mark)
		case t.text == "step":
			return r.readStep(r.readSystemAction)
		}
	}
	return nil, t.errorf("expected a component such as API: service, a message, an inspector, a line such as API -> DB, layout, mark or step; found %s", t)
}

func (r *reader) readDeclaration(name token) (*declarationSyntax, error) {
	d := &declarationSyntax{name: name}
	r.next() // the colon
	shape := r.next()
	if shape.kind != ident || shape.text != "message" && shape.text != "inspector" && !slices.Contains(componentShapes, ComponentShape(shape.text)) {
		return d, shape.errorf("expected service, database, queue, person, message or inspector, found %s", shape)
	}
	d.shape = shape
	if shape.text == "inspector" {
		return d, nil
	}
	if r.peek().kind == str {
		d.label = r.next()
	}
	var err error
	if r.isPunct("{") {
		d.properties, err = r.readProperties(name.text)
	}
	return d, err
}

// readProperties reads { item: "Lamp"; count: 2 }, which may span lines.
func (r *reader) readProperties(owner string) (*propertiesSyntax, error) {
	open := r.next()
	ps := &propertiesSyntax{}
	for {
		r.skipNewlines()
		if r.isPunct("}") {
			r.next()
			if len(ps.items) == 0 {
				return ps, open.errorf("%s has no properties here: add one, as in { status: \"new\" }, or leave out the braces", owner)
			}
			ps.closed = true
			return ps, nil
		}
		key := r.next()
		if key.kind != ident && key.kind != str {
			return ps, key.errorf("expected a property such as status: \"new\", or \"}\", found %s", key)
		}
		ps.items = append(ps.items, propertySyntax{key: key})
		if err := r.punct(":"); err != nil {
			return ps, err
		}
		value, err := r.readContent()
		if err != nil {
			return ps, err
		}
		ps.items[len(ps.items)-1].value = value
		if end := r.peek(); end.kind != newline && !r.isPunct("}") {
			return ps, end.errorf("separate properties with \";\" or a new line; found %s", end)
		}
	}
}

// readContent reads the value of a property.
func (r *reader) readContent() (token, error) {
	v := r.next()
	if v.kind != str && v.kind != number {
		return token{}, v.errorf("expected a number, or text in quotes, found %s", v)
	}
	return v, nil
}

// readOwned reads Order.status, whose owner has been taken already.
func (r *reader) readOwned(owner token) (o ownedSyntax, err error) {
	if owner.kind != ident {
		return o, noContents(owner)
	}
	o.owner = owner
	if err := r.punct("."); err != nil {
		return o, err
	}
	key := r.next()
	if key.kind != ident && key.kind != str {
		return o, key.errorf("expected the name of a property, found %s", key)
	}
	o.key = key
	return o, nil
}

func noContents(t token) error {
	return t.errorf("expected the name of a component or message, found %s", t)
}

func (r *reader) readLine(first token) (*lineSyntax, error) {
	l := &lineSyntax{}
	var err error
	if l.ends, err = r.readEnds(first); err != nil || !r.isPunct(":") {
		return l, err
	}
	l.colon = r.next()
	label, err := r.filled()
	if err == nil {
		l.label = label
	}
	return l, err
}

// atLine reports whether a line's symbol is next, so that a name before it is one end.
func (r *reader) atLine() bool { return r.isPunct("->") || r.isPunct("<->") || r.isPunct("-") }

// readEnds reads A->B, A<->B or A-B, whose first name has been taken already.
// The caller has checked that a line's symbol is next.
func (r *reader) readEnds(first token) (e endsSyntax, err error) {
	if e.from, err = r.component(first); err != nil {
		return e, err
	}
	e.joint = r.next()
	e.to, err = r.component(r.next())
	return e, err
}

// component checks that a token could name one, or a flowchart's box.
func (r *reader) component(t token) (token, error) {
	if t.kind != ident {
		return token{}, t.errorf("expected the name of a %s, found %s", r.mode.part(), t)
	}
	return t, nil
}

func (r *reader) readEmphasis(how emphasis) (*emphasisSyntax, error) {
	e := &emphasisSyntax{}
	for {
		part, err := r.readPart()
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

func (r *reader) readPart() (part partSyntax, err error) {
	t := r.next()
	switch {
	case r.isPunct("."):
		part.owned, err = r.readOwned(t)
	case r.atLine():
		part.ends, err = r.readEnds(t)
	default:
		part.ends.from, err = r.component(t)
	}
	return part, err
}

func (r *reader) readSystemAction(t token) (any, error) {
	switch t.text {
	case "highlight", "mark", "unmark":
		return r.readEmphasis(emphasis(t.text))
	case "send":
		return r.readSend()
	case "set":
		return r.readSet()
	case "inspect":
		return r.readInspect()
	case "close":
		inspector, err := r.readInspector()
		return &closeSyntax{inspector}, err
	}
	return nil, t.errorf("unknown action %q (want send, set, inspect, close, highlight, mark or unmark)", t.text)
}

// readSend reads A->B "message", or A->B Order for one that was declared.
func (r *reader) readSend() (*sendSyntax, error) {
	s := &sendSyntax{}
	first := r.next()
	if first.kind == ident && !r.isPunct("->") {
		return s, r.peek().errorf("expected \"->\" to say which way the message goes, found %s", r.peek())
	}
	var err error
	if s.ends, err = r.readEnds(first); err != nil {
		return s, err
	}
	t := r.next()
	if t.kind != str && t.kind != ident {
		return s, t.errorf("expected the message in quotes, or the name of one, found %s", t)
	}
	s.message = t
	return s, nil
}

// readSet reads Order.status = "accepted".
func (r *reader) readSet() (*setSyntax, error) {
	s := &setSyntax{}
	var err error
	if s.owned, err = r.readOwned(r.next()); err != nil {
		return s, err
	}
	if err := r.punct("="); err != nil {
		return s, err
	}
	s.value, err = r.readContent()
	return s, err
}

// readInspect reads Order via Lens.
func (r *reader) readInspect() (*inspectSyntax, error) {
	owner := r.next()
	if owner.kind != ident {
		return &inspectSyntax{}, noContents(owner)
	}
	s := &inspectSyntax{owner: owner}
	if !r.isWord("via") {
		return s, r.peek().errorf("expected via and an inspector, as in inspect %s via Lens; found %s", owner.text, r.peek())
	}
	r.next()
	var err error
	s.inspector, err = r.readInspector()
	return s, err
}

func (r *reader) readInspector() (token, error) {
	t := r.next()
	if t.kind != ident {
		return token{}, noInspector(t)
	}
	return t, nil
}

func noInspector(t token) error {
	return t.errorf("expected the name of an inspector, found %s: declare one, as in Lens: inspector", t)
}
