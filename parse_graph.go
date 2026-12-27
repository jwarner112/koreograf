package koreograf

import "strconv"

// graph parses nodes and edges: "[A-B: 4, B->C, D, E: value]". Nodes exist from
// their first mention.
func (p *parser) graph() error {
	name, err := p.declare("graph")
	if err != nil {
		return err
	}
	if err := p.punct("="); err != nil {
		return err
	}
	return p.graphItems(p.scene.addStructure(KindGraph, name.text))
}

func (p *parser) graphItems(a int) error {
	stated := map[string]bool{} // nodes listed on their own
	mention := func(t token) int {
		if i := p.node(a, t.text); i != none {
			return i
		}
		return p.scene.addNode(a, t.text, t.text)
	}
	return p.list(true, func() error {
		first, err := p.value()
		if err != nil {
			return err
		}
		if err := nameable(first); err != nil {
			return err
		}
		from := mention(first)
		if directed, ok := p.joint(); ok {
			second, err := p.value()
			if err != nil {
				return err
			}
			if err := nameable(second); err != nil {
				return err
			}
			label, err := p.label(":")
			if err != nil {
				return err
			}
			if _, err := p.scene.addEdge(a, Edge{From: from, To: mention(second), Directed: directed}, label); err != nil {
				return first.errorf("%v", err)
			}
			return nil
		}
		if stated[first.text] {
			return first.errorf("there is already a node called %s", first)
		}
		stated[first.text] = true
		if p.isPunct(":") {
			text, err := p.label(":")
			if err != nil {
				return err
			}
			p.scene.Values[p.scene.current().Order[a][from]] = text
		}
		return nil
	})
}

// joint consumes "-" or "->" if it is next.
func (p *parser) joint() (directed, ok bool) {
	if p.isPunct("-") || p.isPunct("->") {
		return p.next().text == "->", true
	}
	return false, false
}

// label parses an optional value after sep.
func (p *parser) label(sep string) (string, error) {
	if !p.isPunct(sep) {
		return "", nil
	}
	p.next()
	v, err := p.filled()
	return v.text, err
}

// edgeAhead reports whether what follows is an edge like g{A-B}.
func (p *parser) edgeAhead() bool {
	if len(p.toks) < p.pos+4 {
		return false
	}
	t := p.toks[p.pos:]
	return t[0].kind == ident && t[1].kind == punct && t[1].text == "{" && t[2].isValue() &&
		t[3].kind == punct && (t[3].text == "-" || t[3].text == "->")
}

// ends parses "g[A-B]" into a graph and an edge that may not exist yet.
func (p *parser) ends() (int, Edge, token, error) {
	name := p.next()
	a := p.scene.structure(name.text)
	if a < 0 || p.scene.Structures[a].Kind != KindGraph {
		return 0, Edge{}, name, name.errorf("no graph named %q", name.text)
	}
	p.next() // the bracket
	var e Edge
	for _, end := range []*int{&e.From, &e.To} {
		n, err := p.value()
		if err != nil {
			return 0, e, name, err
		}
		if *end = p.node(a, n.text); *end == none {
			return 0, e, name, n.errorf("%s has no node called %s", name.text, n)
		}
		if end == &e.From {
			e.Directed, _ = p.joint()
		}
	}
	return a, e, name, p.punct("}")
}

// edge parses an existing edge.
func (p *parser) edge() (a, i int, err error) {
	a, e, at, err := p.ends()
	if err != nil {
		return 0, 0, err
	}
	i = p.scene.edge(a, e.From, e.To, e.Directed)
	if i == none {
		names := p.scene.Structures[a].Nodes
		joint := "-"
		if e.Directed {
			joint = "->"
		}
		return 0, 0, at.errorf("there is no edge %s%s%s", names[e.From], joint, names[e.To])
	}
	return a, i, nil
}

// newEdge parses "g[A-B]" or "g[A-B] = 4".
func (p *parser) newEdge() error {
	a, e, at, err := p.ends()
	if err != nil {
		return err
	}
	label, err := p.label("=")
	if err != nil {
		return err
	}
	if _, err := p.scene.addEdge(a, e, label); err != nil {
		return at.errorf("%v", err)
	}
	return nil
}

// layout parses "g circle", "g force", "g layers from A", "g map {...}" or
// "g at [A: 0 0, ...]". It takes effect once the step is complete.
func (p *parser) layout(keyword token) error {
	name, err := p.expect(ident, "the name of a graph")
	if err != nil {
		return err
	}
	a := p.scene.structure(name.text)
	if a < 0 || p.scene.Structures[a].Kind != KindGraph {
		return name.errorf("no graph named %q", name.text)
	}
	return p.layoutOf(a, keyword)
}

// layoutOf parses the layout itself.
func (p *parser) layoutOf(a int, keyword token) error {
	l, bad := p.readArrangement()
	return p.arrange(a, keyword, l, bad)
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
