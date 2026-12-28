package koreograf

import (
	"fmt"
	"strconv"
)

// graph declares nodes and edges. Nodes exist from their first mention.
func (p *parser) graph(s *graphSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	a := p.scene.addStructure(KindGraph, s.name.text)
	p.scene.Structures[a].Label = s.label.text
	return p.graphItems(a, s.items)
}

func (p *parser) graphItems(a int, items []graphItemSyntax) error {
	stated := map[string]bool{} // nodes listed on their own
	mention := func(t token) int {
		if i := p.node(a, t.text); i != none {
			return i
		}
		return p.scene.addNode(a, t.text, t.text)
	}
	for _, item := range items {
		from := mention(item.from)
		unread := item.colon.found() && !item.value.found()
		if item.joint.found() {
			if unread || !item.to.found() {
				return errCut
			}
			e := Edge{From: from, To: mention(item.to)}
			e.style(item.joint.text)
			if _, err := p.scene.addEdge(a, e, item.value.text); err != nil {
				return item.from.errorf("%v", err)
			}
			continue
		}
		if stated[item.from.text] {
			return item.from.errorf("there is already a node called %s", item.from)
		}
		stated[item.from.text] = true
		if err := item.label.blankLabel(); err != nil {
			return err
		}
		p.scene.Structures[a].Labels[from] = item.label.text
		if unread {
			return errCut
		}
		if item.colon.found() {
			p.scene.Values[p.scene.current().Order[a][from]] = item.value.text
		}
	}
	return nil
}

// ends finds a graph and an edge that may not exist yet.
func (p *parser) ends(s *edgeSyntax) (int, Edge, error) {
	a := p.scene.structure(s.name.text)
	if a < 0 || p.scene.Structures[a].Kind != KindGraph {
		return 0, Edge{}, p.unlessName(s.name.errorf("no graph named %q", s.name.text), s.name.text)
	}
	e := Edge{}
	if s.joint.isJoint() { // a step only names an edge, unless it is new
		e.style(s.joint.text)
	}
	for i, n := range []token{s.from, s.to} {
		if !n.found() {
			return 0, e, errCut
		}
		at := p.node(a, n.text)
		if at == none {
			return 0, e, p.unlessPart(n.errorf("%s has no node called %s", s.name.text, n), s.name.text)
		}
		*[]*int{&e.From, &e.To}[i] = at
	}
	if !s.closed {
		return 0, e, errCut
	}
	return a, e, nil
}

// edge finds an existing edge.
func (p *parser) edge(s *edgeSyntax) (a, i int, err error) {
	a, e, err := p.ends(s)
	if err != nil {
		return 0, 0, err
	}
	i = p.scene.named(a, e.From, e.To)
	if i == none {
		return 0, 0, p.unlessPart(s.name.errorf("%s", p.scene.noEdge("edge", a, e)), s.name.text)
	}
	return a, i, nil
}

// noEdge says that nothing leads from one node to another, and whether something
// leads back.
func (s *Scene) noEdge(what string, a int, e Edge) string {
	from, to := s.Structures[a].Nodes[e.From], s.Structures[a].Nodes[e.To]
	text := fmt.Sprintf("there is no %s from %s to %s", what, from, to)
	if s.named(a, e.To, e.From) != none {
		text += fmt.Sprintf(", only one from %s to %s", to, from)
	}
	return text
}

func (p *parser) newEdge(s *newSyntax) error {
	a, e, err := p.ends(s.edge)
	if err != nil {
		return err
	}
	if s.equals.found() && !s.value.found() {
		return errCut
	}
	if _, err := p.scene.addEdge(a, e, s.value.text); err != nil {
		return p.unlessPart(s.edge.name.errorf("%v", err), s.edge.name.text)
	}
	return nil
}

// layout arranges a graph. It takes effect once the step is complete.
func (p *parser) layout(l *layoutSyntax, s statement) error {
	if !l.name.found() {
		return errCut
	}
	a := p.scene.structure(l.name.text)
	if a < 0 || p.scene.Structures[a].Kind != KindGraph {
		return p.unlessName(l.name.errorf("no graph named %q", l.name.text), l.name.text)
	}
	return p.arrange(a, s.first, l.arrangement, s.bad)
}

// arrange uses a layout that was read. If bad is not nil, it stopped the reader
// partway, and is returned unless something before it is wrong too.
func (p *parser) arrange(a int, keyword token, l arrangement, bad error) error {
	places, names, err := readMap(l.cells)
	if err != nil {
		return err
	}
	if bad != nil {
		return bad
	}
	for _, place := range l.places {
		var at [2]float64
		for i, t := range []token{place.column, place.row} {
			at[i], _ = strconv.ParseFloat(t.text, 64) // checked by the lexer
		}
		places[place.name.text] = Point{at[0], at[1]}
		names = append(names, place.name)
	}
	for _, n := range names {
		p.mapped = append(p.mapped, named{a, n})
	}
	layouts := map[string]Layout{"circle": Circle, "force": Force, "layers": Layers(l.from.text), "map": At(places), "at": At(places)}
	p.placedAt = keyword
	p.placer.set(a, layouts[l.kind.text])
	return nil
}
