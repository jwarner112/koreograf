package koreograf

import (
	"slices"
	"strings"
	"unicode/utf8"
)

func (p *parser) systemStatement(s statement) error {
	switch b := s.body.(type) {
	case *declarationSyntax:
		return p.declaration(b)
	case *groupSyntax:
		return p.group(b)
	case *lineSyntax:
		return p.line(b)
	case *arrangement:
		return p.arrange(0, s.first, *b, s.bad)
	case *emphasisSyntax:
		return p.systemEmphasis(mark, b, p.scene.current())
	case *scenarioSyntax:
		return p.scenario(b)
	case *stepSyntax:
		return p.step(b, p.systemAction)
	}
	return errCut
}

func (p *parser) declaration(d *declarationSyntax) error {
	name := d.name.text
	if p.whatIs(name) != "" {
		return d.name.errorf("%q is already declared", name)
	}
	if err := d.label.blankLabel(); err != nil {
		return err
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
// Components, messages, inspectors and groups share their names, so that Order.status
// can mean only one thing.
func (p *parser) whatIs(name string) string {
	switch {
	case p.node(0, name) != none:
		return "a " + p.mode.part()
	case p.scene.message(name) != none:
		return "a message"
	case slices.Contains(p.scene.Inspectors, name):
		return "an inspector"
	case slices.ContainsFunc(p.scene.Groups, func(g Group) bool { return g.Name == name }):
		return "a group"
	}
	return ""
}

func (p *parser) group(g *groupSyntax) error {
	name := g.name.text
	if p.whatIs(name) != "" {
		return g.name.errorf("%q is already declared", name)
	}
	if err := g.label.blankLabel(); err != nil {
		return err
	}
	label := name
	if g.label.found() {
		label = g.label.text
	}
	var members []int
	for _, m := range g.members {
		if p.whatIs(m.text) == "a group" {
			return p.unlessName(m.errorf("%s is a group, and a group cannot be inside another", m.text), m.text)
		}
		i, err := p.known(m)
		if err != nil {
			return err
		}
		if slices.Contains(members, i) {
			return m.errorf("%s is already in this group", m.text)
		}
		if other := p.scene.groupOf(i); other != none {
			return m.errorf("%s is already in the group %s, and can only be in one", m.text, p.scene.Groups[other].Name)
		}
		members = append(members, i)
	}
	if !g.closed {
		return errCut
	}
	p.scene.Groups = append(p.scene.Groups, Group{name, label, members})
	p.grouped = append(p.grouped, g.name)
	return nil
}

// apart checks that each group's box has only its own components in it, since it would
// otherwise say something untrue. That depends on how wide everything is.
func (p *parser) apart() error {
	if len(p.scene.Groups) == 0 {
		return nil
	}
	l := newSystemLayout(p.scene)
	for g, group := range p.scene.Groups {
		if i := l.stranger(g); i != none {
			name := p.scene.Structures[0].Nodes[i]
			return p.grouped[g].errorf("%s would be inside the box of %s, but is not in that group: move it with layout map, or add it to the group", name, group.Name)
		}
		for other := range g {
			if l.groups[g].overlaps(l.groups[other]) {
				return p.grouped[g].errorf("the boxes of %s and %s would overlap: keep them apart with layout map", p.scene.Groups[other].Name, group.Name)
			}
		}
	}
	return nil
}

func (p *parser) properties(owner string, ps *propertiesSyntax) error {
	var keys, values, sections []string
	named := map[string]string{} // what each name outside a section stands for
	var last token               // the newest section
	add := func(item propertySyntax, section string) error {
		if err := fits(item.key.text, item.value); err != nil {
			return err
		}
		keys, values, sections = append(keys, item.key.text), append(values, item.value.text), append(sections, section)
		return nil
	}
	for _, item := range ps.items {
		key := item.key
		if what := named[key.text]; what != "" {
			return key.errorf("%s already has a %s called %s", owner, what, key)
		}
		if item.section == nil {
			if !item.value.found() {
				return errCut
			}
			if last.found() {
				return key.errorf("put %s before the section %s, or it would look like a part of it", key.text, last.text)
			}
			named[key.text] = "property"
			if err := add(item, ""); err != nil {
				return err
			}
			continue
		}
		if key.text == "" {
			return key.errorf("a section needs a name, as in headers { ... }")
		}
		if n := utf8.RuneCountInString(key.text); n > longestProperty {
			return key.errorf("this is too long to show: it has %d letters, and %d fit, so shorten it", n, longestProperty)
		}
		named[key.text], last = "section", key
		inside := map[string]bool{}
		for _, item := range item.section.items {
			if inside[item.key.text] {
				return item.key.errorf("%s already has a property called %s", key.text, item.key)
			}
			inside[item.key.text] = true
			if err := add(item, key.text); err != nil {
				return err
			}
		}
	}
	if !ps.closed {
		return errCut
	}
	if !last.found() {
		sections = nil
	}
	p.scene.addProperties(owner, keys, values, sections)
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

// owned finds Order.status, Order.headers.Accept, or everything in the section Order.headers.
// It also reports whether it is a whole section.
func (p *parser) owned(o ownedSyntax) (cells []Cell, section bool, err error) {
	a, err := p.contents(o.owner)
	if err != nil {
		return nil, false, err
	}
	if !o.key.found() {
		return nil, false, errCut
	}
	st, owner, key := p.scene.Structures[a], o.owner.text, o.key
	fail := func(t token, format string, args ...any) ([]Cell, bool, error) {
		return nil, false, p.unlessName(t.errorf(format, args...), owner)
	}
	// find looks for a property in one section, or outside them all.
	find := func(name, section string) int {
		for _, i := range st.inSection(section) {
			if st.Nodes[i] == name {
				return i
			}
		}
		return none
	}
	loose := find(key.text, "")
	var inside []int
	if key.text != "" {
		inside = st.inSection(key.text)
	}
	if !o.dot.found() {
		if loose != none {
			return []Cell{{a, loose}}, false, nil
		}
		for _, i := range inside {
			cells = append(cells, Cell{a, i})
		}
		if cells != nil {
			return cells, true, nil
		}
		if i := slices.Index(st.Nodes, key.text); i != none {
			return fail(key, "%s is in a section: write %s.%s.%s", key.text, owner, nodeText(st.sectionOf(i)), nodeText(key.text))
		}
		var has []string
		for i, name := range st.Nodes {
			if section := st.sectionOf(i); section == "" {
				has = append(has, name)
			} else if st.begins(i) {
				has = append(has, section)
			}
		}
		return fail(key, "%s has no property called %s: it has %s", owner, key.text, strings.Join(has, ", "))
	}
	if inside == nil {
		if loose != none {
			return fail(key, "%s is a property, not a section, so nothing is inside it", key.text)
		}
		return fail(key, "%s has no section called %s", owner, key.text)
	}
	if !o.inner.found() {
		return nil, false, errCut
	}
	if i := find(o.inner.text, key.text); i != none {
		return []Cell{{a, i}}, false, nil
	}
	var has []string
	for _, i := range inside {
		has = append(has, st.Nodes[i])
	}
	return fail(o.inner, "%s has no property called %s: it has %s", key.text, o.inner.text, strings.Join(has, ", "))
}

// contents finds what is inside a component or message.
func (p *parser) contents(owner token) (int, error) {
	if !owner.found() {
		return none, errCut
	}
	switch p.whatIs(owner.text) {
	case "":
		return none, p.unlessName(noContents(owner), owner.text)
	case "an inspector":
		return none, p.unlessName(owner.errorf("%s is an inspector, which has nothing inside it", owner.text), owner.text)
	case "a group":
		return none, p.unlessName(owner.onlyABox(), owner.text)
	}
	a := p.scene.structure(owner.text)
	if a == none {
		return none, p.unlessName(owner.errorf("%s has no properties: add them where it is declared, as in { status: \"new\" }", owner.text), owner.text)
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
		return p.unless(l.ends.from.errorf("%v", err), lines)
	}
	return nil
}

// between finds the two components that a line joins.
func (p *parser) between(ends endsSyntax) (e Edge, err error) {
	if e.From, err = p.known(ends.from); err != nil {
		return e, err
	}
	if ends.joint.isJoint() { // a step only names a line
		e.style(ends.joint.text)
	}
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

// onlyABox explains why nothing can be done with a group.
func (t token) onlyABox() error {
	return t.errorf("%s is a group, which is only a box round its components: name one of those instead", t.text)
}

func (p *parser) unknown(name token) error {
	if p.whatIs(name.text) == "a group" {
		return p.unlessName(name.onlyABox(), name.text)
	}
	if what := p.whatIs(name.text); what != "" {
		return p.unlessName(name.errorf("%s is %s, not a %s", name.text, what, p.mode.part()), name.text)
	}
	example := ShapeService
	if p.mode == ModeFlowchart {
		example = ShapeProcess
	}
	return p.unlessName(name.errorf("there is no %s called %s: declare it first, as in %s: %s", p.mode.part(), name.text, name.text, example), name.text)
}

func (p *parser) systemEmphasis(how emphasis, s *emphasisSyntax, f *Frame) error {
	if len(s.parts) == 0 {
		f.unmarkAll()
		return nil
	}
	var cells []Cell
	var edges []*EdgeState
	for _, part := range s.parts {
		if part.owned.owner.found() {
			owned, _, err := p.owned(part.owned)
			if err != nil {
				return err
			}
			cells = append(cells, owned...)
			continue
		}
		c, e, err := p.part(part.ends)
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

// part finds a component to highlight or mark, or a line such as from A to B. The
// line is none except for a line.
func (p *parser) part(ends endsSyntax) (Cell, int, error) {
	first := ends.from
	if first.found() && p.whatIs(first.text) == "a message" {
		return Cell{}, none, p.unlessName(first.errorf("%s is a message: name one of its properties, as in %s.status", first.text, first.text), first.text)
	}
	if !ends.joint.found() {
		i, err := p.known(first)
		return Cell{0, i}, none, err
	}
	e, err := p.between(ends)
	if err != nil {
		return Cell{}, none, err
	}
	i := p.scene.named(0, e.From, e.To)
	if i == none {
		return Cell{}, none, p.unless(first.errorf("%s", p.scene.noEdge("line", 0, e)), lines)
	}
	return Cell{}, i, nil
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
			return p.unless(b.inspector.errorf("%s is not open", b.inspector.text), windows)
		}
		f.Inspects[w] = none
		return nil
	}
	return errCut
}

func (p *parser) setProperty(s *setSyntax) error {
	cells, section, err := p.owned(s.owned)
	if err != nil {
		return err
	}
	owner, name := s.owned.owner.text, p.scene.Structures[cells[0].Structure].Nodes[cells[0].Index]
	if section {
		key := s.owned.key
		return p.unlessName(key.errorf("%s is a section: name one of its properties, as in %s.%s.%s", key.text, owner, nodeText(key.text), nodeText(name)), owner)
	}
	if err := fits(name, s.value); err != nil {
		return err
	}
	p.scene.write(cells[0], s.value.text, none)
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
func (p *parser) allSent() {
	for _, m := range p.early {
		if !p.scene.sent(p.scene.message(m.text)) {
			p.report(p.unless(m.errorf("%s has not been sent yet, so there is nothing to inspect: send it in this step or before", m.text), sends))
		}
	}
	p.early = nil
}

// inspector finds one by name.
func (p *parser) inspector(name token) (int, error) {
	if !name.found() {
		return none, errCut
	}
	w := slices.Index(p.scene.Inspectors, name.text)
	if w == none {
		return none, p.unlessName(noInspector(name), name.text)
	}
	return w, nil
}

// send sends a message along a line, in its direction if it has one.
func (p *parser) send(s *sendSyntax) error {
	message := none
	declared := func() error {
		name := s.message
		if name.kind != ident {
			return nil
		}
		if message = p.scene.message(name.text); message == none {
			return p.unlessName(name.errorf("there is no message called %s: declare it first, as in %s: message, or write the message in quotes", name.text, name.text), name.text)
		}
		return nil
	}
	if !s.routeFirst { // report whichever mistake comes first
		if err := declared(); err != nil {
			return err
		}
	}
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
	if err := declared(); err != nil {
		return err
	}
	if s.message.kind == str {
		message = p.scene.addMessage("", s.message.text)
	}
	names := p.scene.Structures[0].Nodes
	from, to := names[e.From], names[e.To]
	edge := p.scene.named(0, e.From, e.To)
	switch {
	case edge == none && p.scene.named(0, e.To, e.From) != none:
		return p.unless(s.ends.from.errorf("the line from %s to %s goes one way: use %[1]s <-> %[2]s if %[2]s replies", to, from), lines)
	case edge == none:
		return p.unless(s.ends.from.errorf("no line joins %s and %s", from, to), lines)
	case !p.scene.send(e.From, edge, message):
		return s.ends.from.errorf("a message already goes from %s to %s in this step: send this one in a later step", from, to)
	}
	return nil
}
