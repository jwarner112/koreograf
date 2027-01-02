package koreograf

import (
	"slices"
	"strings"
)

// The syntax tree of a system, which follows grammar/system.ebnf. It holds what
// was written, without checking what it means: parse_system.go does that.

// declarationSyntax is DB "Postgres": database { rows: 41 }, or a message or inspector.
type declarationSyntax struct {
	name, shape token
	label       token // may be left out
	properties  *propertiesSyntax
}

type propertiesSyntax struct {
	items  []propertySyntax
	closed bool
}

// propertySyntax is status: "new", or headers { Accept: "json" } if it has a section.
type propertySyntax struct {
	key, value token
	section    *propertiesSyntax
}

// endsSyntax is A->B or any other line, or from A to B where a step names one.
type endsSyntax struct{ from, joint, to token }

// ownedSyntax is Order.status, or Order.headers.Accept if there is a second dot.
type ownedSyntax struct{ owner, key, dot, inner token }

// lineSyntax is API -> DB: "TLS".
type lineSyntax struct {
	ends         endsSyntax
	colon, label token // may be left out
}

// groupSyntax is Pods "Order pods": group { A, B }.
type groupSyntax struct {
	name, label token // the label may be left out
	members     []token
	closed      bool
}

// emphasisSyntax is what follows highlight, mark or unmark.
type emphasisSyntax struct {
	parts []partSyntax // none for an unmark of everything
	color token        // may be left out
}

// partSyntax is a property if owned has an owner, a line if ends has a joint,
// and otherwise the component ends.from.
type partSyntax struct {
	ends  endsSyntax
	owned ownedSyntax
}

type sendSyntax struct {
	ends       endsSyntax
	message    token // its text, or the name of one that was declared
	routeFirst bool  // whether the ends came before the message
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
	if t.kind == nothing && r.declares() {
		return nil, t.notName()
	}
	if t.kind == ident {
		if err := r.hyphenDeclared(t, systemTypes); err != nil {
			return nil, err
		}
		switch {
		case r.declares():
			if r.began {
				return nil, t.errorf("declare every component, message, inspector and group before %s", r.first())
			}
			return r.readDeclaration(t)
		case r.peek().isJoint():
			if r.began {
				return nil, t.errorf("declare every line before %s", r.first())
			}
			return r.readLine(t)
		case t.text == "layout":
			if r.began {
				return nil, t.errorf("a system keeps its layout: put it before %s", r.first())
			}
			l, err := r.readArrangement()
			return &l, err
		case t.text == "mark":
			if r.began {
				return nil, t.errorf("put a later mark inside a step")
			}
			return r.readEmphasis(mark)
		case t.text == "scenario":
			return r.readScenario(t)
		case t.text == "step":
			return r.readStep(r.readSystemAction)
		}
		if label := r.peek(); label.kind == str {
			return nil, r.toks[r.pos+1].noType(t, label, "service")
		}
	}
	return nil, t.errorf("expected a component such as API: service, a message, an inspector, a group, a line such as API -> DB, layout, mark, scenario or step; found %s", t)
}

// systemTypes are the types that a declaration in a system can have.
var systemTypes = append(shapeWords(componentShapes), "message", "inspector", "group")

func shapeWords(shapes []ComponentShape) (words []string) {
	for _, s := range shapes {
		words = append(words, string(s))
	}
	return words
}

func (r *reader) readDeclaration(name token) (any, error) {
	d := &declarationSyntax{name: name, label: r.label()}
	shape := r.next()
	if shape.isWord("group") {
		return r.readGroup(name, d.label, shape)
	}
	if shape.kind != ident || !slices.Contains(systemTypes, shape.text) {
		return d, shape.errorf("expected service, database, queue, person, message, inspector or group, found %s", shape)
	}
	d.shape = shape
	if shape.text == "inspector" {
		if d.label.found() {
			return d, d.label.errorf("an inspector has no label")
		}
		return d, nil
	}
	if t := r.peek(); t.kind == str {
		return d, t.labelFirst(d.name, d.shape)
	}
	var err error
	if r.isPunct("{") {
		d.properties, err = r.readProperties(name.text, false)
	}
	return d, err
}

// readGroup reads { A, B }, whose "group" has been taken already.
func (r *reader) readGroup(name, label, group token) (*groupSyntax, error) {
	g := &groupSyntax{name: name, label: label}
	open := r.next()
	if open.kind == str {
		return g, open.labelFirst(name, group)
	}
	if !open.is("{") {
		return g, open.errorf("a group lists its components in braces, as in %s: group { A, B }; found %s", name.text, open)
	}
	for {
		if err := r.skipBreaks(); err != nil {
			return g, err
		}
		t := r.next()
		if t.is("}") && len(g.members) == 0 {
			return g, open.errorf("%s has nothing in it: name its components, as in { A, B }", name.text)
		}
		member, err := r.component(t)
		if err != nil {
			return g, err
		}
		g.members = append(g.members, member)
		if err := r.skipBreaks(); err != nil {
			return g, err
		}
		switch end := r.next(); {
		case end.is("}"):
			g.closed = true
			return g, nil
		case !end.is(","):
			return g, end.errorf("separate the components of a group with \",\", and end them with \"}\"; found %s", end)
		}
		if closed, err := r.closesAfterComma("}"); closed || err != nil {
			g.closed = closed
			return g, err
		}
	}
}

// label reads what may be between a new name and its type: a label, and the colon.
func (r *reader) label() (label token) {
	if r.peek().kind == str {
		label = r.next()
	}
	r.next() // the colon, which declares has seen
	return label
}

// labelFirst explains a label that comes after the type.
func (t token) labelFirst(name, shape token) error {
	return t.errorf("a label comes before the colon, as in %s %s: %s", name.text, t.literal(), shape.text)
}

// noType explains what is missing after a name and a label.
func (t token) noType(name, label token, example string) error {
	return t.errorf("expected \":\" and a type, as in %s %s: %s; found %s", name.text, label.literal(), example, t)
}

// readProperties reads { item: "Lamp"; count: 2 }, which may span lines, and any sections in it.
func (r *reader) readProperties(owner string, inSection bool) (*propertiesSyntax, error) {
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
		if name, _ := r.hyphenated(key); name != "" && key.kind == ident {
			return ps, key.errorf("a name cannot contain hyphens: write %q in quotes, or %s", name, strings.ReplaceAll(name, "-", "_"))
		}
		item := &ps.items[len(ps.items)-1]
		if r.isPunct("{") {
			if inSection {
				return ps, key.errorf("a section cannot be inside another: %s is already in %s", key.text, owner)
			}
			var err error
			if item.section, err = r.readProperties(key.text, true); err != nil {
				return ps, err
			}
		} else {
			if err := r.punct(":"); err != nil {
				return ps, err
			}
			if t := r.peek(); t.is("{") {
				if inSection {
					return ps, t.errorf("a property holds a number, or text in quotes, and sections go only one level deep")
				}
				return ps, t.errorf("a section has no colon: write %s { ... }", key.literal())
			}
			value, err := r.value()
			if err != nil {
				return ps, err
			}
			item.value = value
		}
		if end := r.peek(); end.kind != newline && !r.isPunct("}") {
			return ps, end.errorf("separate properties with \";\" or a new line; found %s", end)
		}
	}
}

// readOwned reads Order.status or Order.headers.Accept, whose owner has been taken already.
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
	if !r.isPunct(".") {
		return o, nil
	}
	o.dot = r.next()
	inner := r.next()
	if inner.kind != ident && inner.kind != str {
		return o, inner.errorf("expected the name of a property in %s, found %s", key.text, inner)
	}
	o.inner = inner
	if t := r.peek(); t.is(".") {
		return o, t.errorf("sections go only one level deep, as in %s.%s.%s", owner.text, key.literal(), inner.literal())
	}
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
	label, err := r.value()
	if err == nil {
		l.label = label
	}
	return l, err
}

// readEnds reads A->B, or A to B, whose first name has been taken already. The
// caller has checked that a line's symbol or "to" is next.
func (r *reader) readEnds(first token) (e endsSyntax, err error) {
	if e.from, err = r.component(first); err != nil {
		return e, err
	}
	if e.joint = r.next(); e.joint.kind == invalid {
		return endsSyntax{from: e.from}, e.joint.err
	}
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
	if r.unmarksAll(how) {
		return e, nil
	}
	for {
		part, err := r.readPart()
		e.parts = append(e.parts, part)
		if err != nil {
			return e, err
		}
		if !r.isPunct(",") {
			break
		}
		if err := r.comma(); err != nil {
			return e, err
		}
	}
	var err error
	e.color, err = r.color(how)
	return e, err
}

func (r *reader) readPart() (part partSyntax, err error) {
	t := r.next()
	switch {
	case r.mode == ModeSystem && r.isPunct("."):
		part.owned, err = r.readOwned(t)
	case r.routeAhead(t):
		part.ends, err = r.readRoute("highlight from A to B")
	case r.atTo():
		err = t.errorf("expected \"from\", as in highlight from A to B, found %s", t)
	case r.peek().isJoint():
		if part.ends.from, err = r.component(t); err == nil {
			err = r.next().arrowInStep("highlight from A to B")
		}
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

// readSend reads "message" from A to B, or from A to B "message". The message may
// also be the name of one that was declared.
func (r *reader) readSend() (s *sendSyntax, err error) {
	const example = `send "hi" from A to B`
	s = &sendSyntax{}
	word := func(ahead int, text string) bool { return r.toks[min(r.pos+ahead, len(r.toks)-1)].isWord(text) }
	// Words are not reserved, so in "send from from A to B" the first is a message's name.
	s.routeFirst = word(0, "from") && (!word(1, "from") || word(2, "to"))
	if s.routeFirst {
		r.next()
		if s.ends, err = r.readRoute(example); err != nil {
			return s, err
		}
	}
	t := r.next()
	if t.kind != str && t.kind != ident {
		return s, t.errorf("expected the message in quotes, or the name of one, found %s", t)
	}
	if !s.routeFirst && r.peek().isJoint() {
		return s, r.next().arrowInStep(example)
	}
	s.message = t
	if s.routeFirst {
		return s, nil
	}
	if from := r.next(); !from.isWord("from") {
		return s, from.errorf("expected \"from\", as in %s, found %s", example, from)
	}
	s.ends, err = r.readRoute(example)
	return s, err
}

// routeAhead reports whether a token begins from A to B, rather than being a part
// that is called from. In "mark from red" it is one, with a color.
func (r *reader) routeAhead(t token) bool {
	next := r.peek()
	return t.isWord("from") && next.kind == ident && (r.toks[r.pos+1].isWord("to") || !slices.Contains(colors, Color(next.text)))
}

// readRoute reads A to B, whose "from" has been taken already.
func (r *reader) readRoute(example string) (endsSyntax, error) {
	first := r.next()
	if first.kind == ident && !r.atTo() {
		return endsSyntax{}, r.peek().errorf("expected \"to\", as in %s, found %s", example, r.peek())
	}
	return r.readEnds(first)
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
	value, err := r.value()
	return s, into(&s.value, value, err)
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
