package koreograf

import (
	"slices"
	"strconv"
	"strings"
)

func (p *parser) algorithmStatement(s statement) error {
	switch b := s.body.(type) {
	case *rowSyntax:
		return p.row(b)
	case *nodesSyntax:
		return p.nodes(b)
	case *graphSyntax:
		p.placedAt = s.first
		return p.graph(b)
	case *hashSyntax:
		return p.hash(b)
	case *matrixSyntax:
		return p.matrix(b)
	case *pointerSyntax:
		return p.pointer(b)
	case *layoutSyntax:
		return p.layout(b, s)
	case *markSyntax:
		return p.emphasize(mark, b, p.scene.current())
	case *scenarioSyntax:
		return p.scenario(b)
	case *stepSyntax:
		return p.step(b, p.action)
	}
	return errCut
}

// declare checks the name and label of something new.
func (p *parser) declare(d declared) error {
	name := d.name
	if !name.found() {
		return errCut
	}
	if p.scene.structure(name.text) >= 0 || p.scene.pointer(name.text) >= 0 {
		return name.errorf("%q is already declared", name.text)
	}
	return d.label.blankLabel()
}

// blankLabel rejects a label that would show nothing. The grammar allows any text there.
func (t token) blankLabel() error {
	if t.kind == str && strings.TrimSpace(t.text) == "" {
		return t.errorf("a label needs some text: without one, leave it out")
	}
	return nil
}

// size checks how many there are of something.
func (s sizeSyntax) size(tooFew string) (int, error) {
	if !s.n.found() {
		return 0, errCut
	}
	n, err := s.n.whole("")
	if err != nil {
		return 0, err
	}
	if n < 1 {
		return 0, s.n.errorf("%s", tooFew)
	}
	if !s.closed {
		return 0, errCut
	}
	return n, nil
}

// row declares a structure that has no links.
func (p *parser) row(s *rowSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	var values []string
	var empty []int
	if s.size != nil {
		size, err := s.size.size("an array needs at least one cell")
		if err != nil {
			return err
		}
		values = make([]string, size)
		for i := range size {
			empty = append(empty, i)
		}
	} else if !s.closed {
		return errCut
	}
	for i, v := range s.values {
		if v.kind == nothing {
			empty = append(empty, i)
			values = append(values, "")
			continue
		}
		values = append(values, v.text)
	}
	a := p.scene.addRow(s.kind, s.name.text, values)
	p.scene.Structures[a].Label = s.label.text
	for _, i := range empty {
		p.scene.clear(Cell{a, i})
	}
	return nil
}

// nodes declares a list or tree. Trees are in level order, with _ for a missing
// child.
func (p *parser) nodes(s *nodesSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	a := p.scene.addStructure(s.kind, s.name.text)
	p.scene.Structures[a].Label = s.label.text
	var places []int // node at each position, or none
	for at, item := range s.items {
		if s.kind == KindTree && item.name.kind == nothing {
			places = append(places, none)
			continue
		}
		i, err := p.newNode(a, item)
		if err != nil {
			return err
		}
		places = append(places, i)
		if at == 0 {
			continue
		}
		from, field := at-1, next
		if s.kind == KindTree {
			from, field = (at-1)/2, (at-1)%2
		}
		if places[from] == none {
			return item.name.errorf("%s has no parent: its place in level order is under a _", item.name)
		}
		p.scene.current().Links[a][places[from]][field] = i
	}
	return nil
}

// newNode adds a node. Only a hash table's key can do without a value, or a graph's node, as they
// then show themselves.
func (p *parser) newNode(a int, n nodeSyntax) (int, error) {
	kind, structure := p.scene.Structures[a].Kind, p.scene.Structures[a].Name
	if kind != KindHash && n.name.kind != ident {
		return 0, p.unlessName(n.name.notName(), structure)
	}
	if (kind == KindList || kind == KindTree) && !n.colon.found() {
		example := n.name.text + ": 9"
		if len(p.scene.Frames) > 1 {
			example = "new " + structure + "{" + n.name.text + "} = 9"
		}
		return 0, p.unlessName(n.name.errorf("a node in a %s needs a value, as in %s", kindNames[kind], example), structure)
	}
	if p.node(a, n.name.text) != none {
		return 0, p.unlessPart(n.name.errorf("there is already a node called %s; give this one another name", n.name), p.scene.Structures[a].Name)
	}
	if err := n.label.blankLabel(); err != nil {
		return 0, err
	}
	value := n.name
	if n.colon.found() {
		if value = n.value; !value.found() {
			return 0, errCut
		}
	}
	i := p.scene.addNode(a, n.name.text, value.text)
	p.scene.Structures[a].Labels[i] = n.label.text
	return i, nil
}

func (p *parser) matrix(s *matrixSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	if len(s.sizes) > 0 {
		var size [2]int
		for i, n := range s.sizes {
			var err error
			if size[i], err = n.size("a matrix needs at least one row and one column"); err != nil {
				return err
			}
		}
		a := p.scene.addMatrix(s.name.text, size[1], slices.Repeat([]string{s.fill.text}, size[0]*size[1]))
		p.scene.Structures[a].Label = s.label.text
		return nil
	}
	var values []string
	columns := 0
	for i, row := range s.rows {
		if !row.closed {
			return errCut
		}
		if n := len(row.values); i == 0 {
			columns = n
		} else if n != columns {
			return row.open.errorf("every row needs the same number of cells: this one has %d, not %d", n, columns)
		}
		for _, v := range row.values {
			values = append(values, v.text)
		}
	}
	if columns == 0 {
		return errCut
	}
	a := p.scene.addMatrix(s.name.text, columns, values)
	p.scene.Structures[a].Label = s.label.text
	return nil
}

func (p *parser) hash(s *hashSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	size, err := s.size.size("a hash table needs at least one bucket")
	if err != nil {
		return err
	}
	a := p.scene.addHash(s.name.text, size)
	p.scene.Structures[a].Label = s.label.text
	for _, chain := range s.chains {
		last, err := chain.bucket.whole("a bucket number")
		if err != nil {
			return err
		}
		if last < 0 || last >= size {
			return chain.bucket.errorf("bucket %d is out of range: %s has buckets 0 to %d", last, s.name.text, size-1)
		}
		if p.scene.current().Links[a][last][next] != none {
			return chain.bucket.errorf("bucket %d is already filled", last)
		}
		for _, n := range chain.nodes {
			i, err := p.newNode(a, n)
			if err != nil {
				return err
			}
			p.scene.current().Links[a][last][next] = i
			last = i
		}
	}
	return nil
}

func (p *parser) pointer(s *pointerSyntax) error {
	if err := p.declare(s.declared); err != nil {
		return err
	}
	// A pointer that starts at nothing belongs to the latest list, tree or graph.
	home := none
	for a, st := range p.scene.Structures {
		if st.Kind.linked() {
			home = a
		}
	}
	c, err := p.target(s.target, home)
	if err != nil {
		return err
	}
	p.scene.addPointer(s.name.text)
	p.scene.PointerLabels[len(p.scene.Pointers)-1] = s.label.text
	f := p.scene.current()
	f.Targets = append(f.Targets, c)
	return p.over(s.target.cell)
}

// target finds what a pointer points at. home is the structure that a pointer to
// nothing stays with.
func (p *parser) target(s targetSyntax, home int) (Cell, error) {
	if !s.nothing.found() {
		return p.cellWithin(s.cell, 1)
	}
	if home == none || !p.scene.Structures[home].Kind.linked() {
		return Cell{}, p.unless(s.nothing.errorf("only pointers into a list, tree, graph or hash table can point at nothing"), homes, links)
	}
	return Cell{home, none}, nil
}

// opens checks the bracket after a structure's name: "{" where nodes have names,
// or "[" where cells have numbers.
func (p *parser) opens(a int, t token) error {
	st := p.scene.Structures[a]
	want := "["
	if st.Kind.linked() {
		want = "{"
	}
	switch {
	case t.is(want):
		return nil
	case st.Kind.linked() && t.is("["):
		return p.unlessName(t.errorf("nodes go in braces, as in %s{A}", st.Name), st.Name)
	case t.is("{"):
		return p.unlessName(t.errorf("%s has numbered cells, which go in square brackets, as in %s[0]", st.Name, st.Name), st.Name)
	}
	return p.unlessName(t.errorf("expected %q, found %s", want, t), st.Name)
}

// cell finds one that exists.
func (p *parser) cell(s *cellSyntax) (Cell, error) { return p.cellWithin(s, 0) }

// cellWithin also accepts indexes up to slack cells outside a row.
func (p *parser) cellWithin(s *cellSyntax, slack int) (Cell, error) {
	if s == nil || !s.name.found() {
		return Cell{}, errCut
	}
	name := s.name.text
	a := p.scene.structure(name)
	if a < 0 {
		return Cell{}, p.unlessName(s.name.errorf("nothing named %q has been declared", name), name)
	}
	st := p.scene.Structures[a]
	if st.Buckets > 0 && s.open.is("[") {
		i, err := p.within(s.first.from, name, "bucket", st.Buckets)
		if err != nil {
			return Cell{}, err
		}
		if s.first.dots.found() {
			return Cell{}, closing{s.first.dots, true}.noRange("]")
		}
		return Cell{a, i}, s.first.close.noRange("]")
	}
	if err := p.opens(a, s.open); err != nil {
		return Cell{}, err
	}
	if st.Kind.linked() {
		if !s.node.isKey() {
			return Cell{}, errCut
		}
		if st.Kind != KindHash && s.node.kind != ident {
			return Cell{}, p.unlessName(p.scene.byName(a, s.node), name)
		}
		i := p.node(a, s.node.text)
		if i == none && !s.close.dots {
			return Cell{}, p.unlessPart(s.node.errorf("%s has no node called %s", name, s.node), name)
		}
		return Cell{a, i}, s.close.noRange("}")
	}
	if st.Columns > 0 {
		row, err := p.within(s.first.from, name, "row", p.rows(a))
		if err != nil {
			return Cell{}, err
		}
		if err := s.hasColumn(); err != nil {
			return Cell{}, err
		}
		column, err := p.within(s.second.from, name, "column", st.Columns)
		if err != nil {
			return Cell{}, err
		}
		return Cell{a, row*st.Columns + column}, s.second.close.single()
	}
	i, err := p.index(a, s.first.from, slack)
	if err != nil {
		return Cell{}, err
	}
	return Cell{a, i}, s.first.close.single()
}

// byName explains that a list, tree or graph finds its nodes by name, to someone who used a value.
func (s *Scene) byName(a int, value token) error {
	st, f := s.Structures[a], s.current()
	example, showing := "", 0
	for i, id := range f.Order[a] {
		if id != none && s.Values[id] == value.text {
			example, showing = st.Nodes[i], showing+1
		}
	}
	if showing == 1 {
		return value.errorf("nodes go by name: the one that shows %s is %s{%s}", value.text, st.Name, example)
	}
	return value.errorf("nodes go by name, which is one word without quotes that starts with a letter; found %s", value)
}

// cells finds a cell, or a range of them that includes both ends.
func (p *parser) cells(s *cellSyntax) ([]Cell, error) {
	a := none
	if s.name.found() {
		a = p.scene.structure(s.name.text)
	}
	if a < 0 || p.scene.Structures[a].Kind.linked() {
		c, err := p.cell(s)
		return []Cell{c}, err
	}
	if err := p.opens(a, s.open); err != nil {
		return nil, err
	}
	columns := p.scene.Structures[a].Columns
	if columns == 0 {
		from, to, err := s.first.span(func(t token) (int, error) { return p.index(a, t, 0) })
		if err != nil {
			return nil, err
		}
		return row(a, from, to), s.first.close.closes("]")
	}
	top, bottom, err := s.first.span(func(t token) (int, error) { return p.within(t, s.name.text, "row", p.rows(a)) })
	if err != nil {
		return nil, err
	}
	if err := s.hasColumn(); err != nil {
		return nil, err
	}
	from, to, err := s.second.span(func(t token) (int, error) { return p.within(t, s.name.text, "column", columns) })
	if err != nil {
		return nil, err
	}
	var cells []Cell
	for i := top; i <= bottom; i++ {
		cells = append(cells, row(a, i*columns+from, i*columns+to)...)
	}
	return cells, s.second.close.closes("]")
}

// row lists the cells of a structure from one index to another.
func row(a, from, to int) (cells []Cell) {
	for i := from; i <= to; i++ {
		cells = append(cells, Cell{a, i})
	}
	return cells
}

// span finds the place of one index, or of both ends of a range.
func (s indexSyntax) span(index func(token) (int, error)) (from, to int, err error) {
	if from, err = index(s.from); err != nil || !s.dots.found() {
		return from, from, err
	}
	if to, err = index(s.to); err == nil && to < from {
		err = s.from.errorf("this range runs backwards, from %d to %d", from, to)
	}
	return from, to, err
}

func (p *parser) rows(a int) int {
	return len(p.scene.current().Order[a]) / p.scene.Structures[a].Columns
}

// hasColumn checks that a matrix's row is followed by a column.
func (s *cellSyntax) hasColumn() error {
	closed := s.first.close
	switch {
	case closed.dots:
		return closed.single()
	case !closed.is("]"):
		return s.needsColumn(closed.token)
	case !s.after.is("["):
		return s.needsColumn(s.after)
	}
	return nil
}

func (s *cellSyntax) needsColumn(found token) error {
	return found.errorf("expected a row and a column, as in %s[0][1]; found %s", s.name.text, found)
}

// extra is the bracket of a second index where there should be only one, or not
// found. The reader takes two anywhere, because it does not know what is a matrix.
func (p *parser) extra(s *cellSyntax) token {
	if s == nil || !s.after.is("[") || p.scene.Structures[p.scene.structure(s.name.text)].Columns > 0 {
		return token{}
	}
	return s.after
}

// over checks that a statement ends after a cell that it was to end with.
func (p *parser) over(s *cellSyntax) error {
	if t := p.extra(s); t.found() {
		return p.unlessName(t.leftOver(len(p.scene.Frames) > 1), s.name.text)
	}
	return nil
}

// index finds a place in a row, which may be up to slack cells outside it.
func (p *parser) index(a int, t token, slack int) (int, error) {
	name, size := p.scene.Structures[a].Name, len(p.scene.current().Order[a])
	if t.kind == ident {
		i, ok := map[Kind]map[string]int{
			KindStack: {"top": size - 1},
			KindQueue: {"front": 0, "back": size - 1},
		}[p.scene.Structures[a].Kind][t.text]
		if t.text == "last" {
			i = size - 1
		} else if !ok {
			return 0, p.unlessName(t.errorf("expected an index, found %s", t), name)
		}
		if size == 0 {
			return 0, p.unlessPart(t.errorf("%s is empty", name), name)
		}
		return i, nil
	}
	if err := t.position(); err != nil {
		return 0, err
	}
	i, _ := strconv.Atoi(t.text) // checked by position
	if i < -slack || i >= size+slack {
		if size == 0 {
			return 0, p.unlessPart(t.errorf("index %d is out of range: %s is empty", i, name), name)
		}
		return 0, p.unlessPart(t.errorf("index %d is out of range: %s has cells 0 to %d", i, name, size-1), name)
	}
	return i, nil
}

// within finds a matrix's row or column, or a bucket, where there are n of them.
func (p *parser) within(t token, name, what string, n int) (int, error) {
	if t.isWord("last") && what != "bucket" {
		return n - 1, nil
	}
	i, err := t.whole("a " + what + " number")
	if err == nil && (i < 0 || i >= n) {
		err = t.errorf("%s %d is out of range: %s has %ss 0 to %d", what, i, name, what, n-1)
	}
	if err != nil {
		err = p.unlessName(err, name)
	}
	return i, err
}

// whole finds a structure to emphasize all of.
func (p *parser) whole(how emphasis, name token) (int, error) {
	a := p.scene.structure(name.text)
	switch {
	case a < 0 && p.scene.pointer(name.text) >= 0:
		return a, name.errorf("%s is a pointer, and only structures and what is in them can be highlighted or marked", name.text)
	case a < 0:
		return a, p.unlessName(name.errorf("nothing named %q has been declared", name.text), name.text)
	}
	if cells, _ := p.scene.current().all(a); len(cells) == 0 && how != unmark {
		return a, p.unlessPart(name.errorf("%s is empty", name.text), name.text)
	}
	return a, nil
}

func (p *parser) emphasize(how emphasis, s *markSyntax, f *Frame) error {
	if len(s.parts) == 0 {
		f.unmarkAll()
		return nil
	}
	var cells []Cell
	var edges []*EdgeState
	for _, part := range s.parts {
		if part.cell != nil && part.cell.name.found() && !part.cell.open.found() {
			a, err := p.whole(how, part.cell.name)
			if err != nil {
				return err
			}
			cs, es := f.all(a)
			cells, edges = append(cells, cs...), append(edges, es...)
			continue
		}
		if part.edge != nil {
			a, i, err := p.edge(part.edge)
			if err != nil {
				return err
			}
			edges = append(edges, &f.Edges[a][i])
			continue
		}
		cs, err := p.cells(part.cell)
		if err != nil {
			return err
		}
		if err := p.over(part.cell); err != nil {
			return err
		}
		cells = append(cells, cs...)
	}
	f.emphasizeAll(how, s.color, cells, edges)
	return nil
}

func (p *parser) action(s statement, f *Frame) error {
	switch b := s.body.(type) {
	case *markSyntax:
		return p.emphasize(emphasis(s.first.text), b, f)
	case *swapSyntax:
		return p.swap(b, s.first, f)
	case *assignSyntax:
		return p.set(b, f)
	case *pushSyntax:
		a, err := p.growing(b.name)
		if err != nil {
			return err
		}
		text, origin, err := p.source(b.source, f)
		if err != nil {
			return err
		}
		p.scene.push(a, text, origin)
		p.wrote(Cell{a, len(f.Order[a]) - 1})
		return p.over(b.source.cell)
	case *popSyntax:
		a, err := p.growing(b.name)
		if err != nil {
			return err
		}
		if err := p.scene.pop(a); err != nil {
			return p.unless(b.name.errorf("%v", err), links, parts, aName+b.name.text, membersOf+b.name.text)
		}
		return nil
	case *insertSyntax:
		return p.insert(b, f)
	case *layoutSyntax:
		return p.layout(b, s)
	case *newSyntax:
		p.placedAt = s.first
		if b.edge != nil {
			return p.newEdge(b)
		}
		a, err := p.nodeStructure(b.name)
		if err != nil {
			return err
		}
		if err := p.opens(a, b.open); err != nil {
			return err
		}
		if !b.closed {
			return errCut
		}
		i, err := p.newNode(a, nodeSyntax{b.node, b.label, b.equals, b.value})
		if err == nil {
			p.wrote(Cell{a, i})
		}
		return err
	case *removeSyntax:
		return p.remove(b)
	case *tidySyntax:
		a, err := p.nodeStructure(b.name)
		if err != nil {
			return err
		}
		if p.scene.Structures[a].Kind != KindList {
			return p.unlessName(b.name.errorf("only lists need tidying"), b.name.text)
		}
		p.scene.tidy(a)
		return nil
	case *pointSyntax:
		if !b.name.found() {
			return errCut
		}
		ptr := p.scene.pointer(b.name.text)
		if ptr < 0 {
			return p.unlessName(b.name.errorf("no pointer named %q", b.name.text), b.name.text)
		}
		c, err := p.target(b.target, f.Targets[ptr].Structure)
		if err != nil {
			return err
		}
		f.Targets[ptr] = c
		return p.over(b.target.cell)
	}
	return errCut
}

func (p *parser) swap(s *swapSyntax, keyword token, f *Frame) error {
	a, err := p.cell(s.a)
	if err != nil {
		return err
	}
	if t := p.extra(s.a); t.found() {
		return p.unlessName(t.errorf("expected \",\", found %s", t), s.a.name.text)
	}
	if !s.comma.found() {
		return errCut
	}
	b, err := p.cell(s.b)
	if err != nil {
		return err
	}
	if a.Structure != b.Structure {
		return keyword.errorf("swap needs two cells of the same structure")
	}
	if p.scene.Structures[a.Structure].Kind.ends() {
		return p.unlessName(keyword.errorf("stack and queue elements cannot be changed in place"), s.a.name.text)
	}
	if p.scene.isBucket(a) || p.scene.isBucket(b) {
		return keyword.errorf("buckets hold links, not values: use set to change them")
	}
	o := f.Order[a.Structure]
	o[a.Index], o[b.Index] = o[b.Index], o[a.Index]
	p.wrote(a)
	p.wrote(b)
	return p.over(s.b)
}

// growing finds a structure that push and pop work on.
func (p *parser) growing(name token) (int, error) {
	if !name.found() {
		return none, errCut
	}
	a := p.scene.structure(name.text)
	if a < 0 || !p.scene.Structures[a].Kind.grows() {
		return none, p.unlessName(name.errorf("no stack, queue or heap named %q", name.text), name.text)
	}
	return a, nil
}

func (p *parser) insert(s *insertSyntax, f *Frame) error {
	at := s.before.name
	c, err := p.cellWithin(s.before, 1)
	if err != nil {
		return err
	}
	if p.scene.Structures[c.Structure].Kind != KindQueue {
		return p.unlessName(at.errorf("insert works only on queues"), at.text)
	}
	if c.Index < 0 {
		return at.errorf("cannot insert before the front; use index 0")
	}
	if t := p.extra(s.before); t.found() {
		return t.source()
	}
	text, origin, err := p.source(s.source, f)
	if err != nil {
		return err
	}
	p.scene.insert(c, text, origin)
	p.wrote(c)
	return p.over(s.source.cell)
}

func (p *parser) remove(s *removeSyntax) error {
	if s.edge != nil {
		a, i, err := p.edge(s.edge)
		if err != nil {
			return err
		}
		p.scene.removeEdge(a, i)
		return nil
	}
	at := s.cell.name
	c, err := p.cell(s.cell)
	if err != nil {
		return err
	}
	if !p.scene.Structures[c.Structure].Kind.linked() {
		if p.scene.Structures[c.Structure].Kind != KindQueue {
			return p.unlessName(at.errorf("only nodes, edges and queue elements can be removed"), at.text)
		}
		if err := p.scene.takeOut(c); err != nil {
			return p.unless(at.errorf("%v", err), links, parts, aName+at.text, membersOf+at.text)
		}
		return p.over(s.cell)
	}
	if p.scene.isBucket(c) {
		return p.unlessName(at.errorf("buckets cannot be removed; empty one with \"= _\""), at.text)
	}
	if err := p.scene.removeNode(c); err != nil {
		return p.unless(at.errorf("%v", err), links, parts, aName+at.text, membersOf+at.text)
	}
	return nil
}

// nodeStructure finds a structure made of nodes.
func (p *parser) nodeStructure(name token) (int, error) {
	if !name.found() {
		return 0, errCut
	}
	a := p.scene.structure(name.text)
	if a < 0 || !p.scene.Structures[a].Kind.linked() {
		return 0, p.unlessName(name.errorf("no list, tree, graph or hash table named %q", name.text), name.text)
	}
	return a, nil
}

// link changes a node's link.
func (p *parser) link(s *assignSyntax, from Cell, f *Frame) error {
	name := s.link
	if !name.found() {
		return errCut
	}
	kind := p.scene.Structures[from.Structure].Kind
	if !kind.linked() {
		return p.unlessName(name.errorf("only nodes of lists, trees and hash tables have links"), s.cell.name.text)
	}
	if p.scene.isBucket(from) {
		return p.unlessName(name.errorf("a bucket is itself a link: leave out \".%s\"", name.text), s.cell.name.text)
	}
	field := slices.Index(linkNames[kind], name.text)
	if field < 0 {
		return p.unlessName(noLink(name), s.cell.name.text)
	}
	return p.linkTo(s, from, field, f)
}

// linkTo leads a link, or a bucket, to another node or to nothing.
func (p *parser) linkTo(s *assignSyntax, from Cell, field int, f *Frame) error {
	at, cell := s.source.first, s.source.cell
	if !s.equals.found() {
		return errCut
	}
	to := Cell{from.Structure, none}
	if cell != nil || at.kind != nothing {
		if cell == nil {
			if at.kind != ident || at.text == "nil" {
				return at.notNode()
			}
			// Read as a value, because only a bucket needs a node here.
			cell = &cellSyntax{name: at, open: s.source.after}
		}
		var err error
		if to, err = p.cell(cell); err != nil {
			return err
		}
	}
	if to.Structure != from.Structure {
		return at.errorf("a link must stay within one structure")
	}
	if p.scene.isBucket(to) {
		return at.errorf("a link must lead to a node, not a bucket")
	}
	f.Links[from.Structure][from.Index][field] = to.Index
	return nil
}

// set does "a[0] = 5", "a[0] = _", "a[0] = b[1]", "l{a}.next = l{b}" or "h[1] = h{a}".
func (p *parser) set(s *assignSyntax, f *Frame) error {
	if s.edge != nil {
		a, i, err := p.edge(s.edge)
		if err != nil {
			return err
		}
		if !s.equals.found() {
			return errCut
		}
		text, _, err := p.source(s.source, f)
		if err != nil {
			return err
		}
		f.Edges[a][i].Label = text
		return p.over(s.source.cell)
	}
	dst, err := p.cell(s.cell)
	if err != nil {
		return err
	}
	extra := p.extra(s.cell)
	if s.dot.found() && !extra.found() {
		return p.link(s, dst, f)
	}
	if !p.scene.isBucket(dst) && p.scene.Structures[dst.Structure].Kind.ends() {
		return p.unlessName(s.cell.name.errorf("stack and queue elements cannot be changed in place"), s.cell.name.text)
	}
	if extra.found() {
		return p.unlessName(extra.errorf("expected \"=\", found %s", extra), s.cell.name.text)
	}
	if p.scene.isBucket(dst) {
		return p.linkTo(s, dst, next, f)
	}
	if !s.equals.found() {
		return errCut
	}
	if p.scene.Structures[dst.Structure].Kind == KindArray && s.source.cell == nil && s.source.first.kind == nothing {
		p.scene.clear(dst)
		return nil
	}
	text, origin, err := p.source(s.source, f)
	if err != nil {
		return err
	}
	p.scene.write(dst, text, origin)
	p.wrote(dst)
	return p.over(s.source.cell)
}

// source finds a value, or a cell to copy one from. It returns the text and the
// element copied, or none.
func (p *parser) source(s sourceSyntax, f *Frame) (string, int, error) {
	if !s.first.found() {
		return "", none, errCut
	}
	if s.cell == nil {
		return s.first.text, none, s.first.source()
	}
	src, err := p.cell(s.cell)
	if err != nil {
		return "", none, err
	}
	if p.scene.isBucket(src) {
		return "", none, s.first.errorf("a bucket has no value to copy")
	}
	id := f.Order[src.Structure][src.Index]
	if p.scene.Empty[id] {
		return "", none, p.unless(s.first.errorf("%s[%d] is empty, so there is nothing to copy", s.first.text, src.Index), emptiness, parts, aName+s.first.text, membersOf+s.first.text)
	}
	if slices.Contains(p.written, id) {
		return "", none, s.first.errorf("an action before this one put this value here, but a step's actions are seen together: exchange values with swap, or copy this in a later step")
	}
	return p.scene.Values[id], id, nil
}

// wrote notes that an action put a value in a cell. The rest of the step cannot copy it from
// there, since a viewer sees the two happen at once.
func (p *parser) wrote(c Cell) {
	p.written = append(p.written, p.scene.current().Order[c.Structure][c.Index])
}
