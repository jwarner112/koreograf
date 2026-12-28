package koreograf

import (
	"fmt"
	"slices"
	"strconv"
)

// The syntax tree of an algorithm, which follows grammar/algorithm.ebnf. As in
// syntax_system.go, it holds what was written, and parse_algorithm.go checks what
// it means.
//
// What may stand in a cell's brackets, and what to say if something else does,
// depends on the structure. So a cell keeps the tokens it found, even the one
// that stopped the reader.

// rowSyntax is a = [5, _, 8], or a[8] for an array of empty cells. It also
// serves stacks, queues and heaps.
type rowSyntax struct {
	name   token
	size   *sizeSyntax
	values []token // _ is an empty cell
	closed bool
}

// sizeSyntax is [8].
type sizeSyntax struct {
	n      token
	closed bool
}

// nodesSyntax is l = [a, b: 5], for a list or tree.
type nodesSyntax struct {
	name  token
	items []nodeSyntax
}

// nodeSyntax is b: 5, or in a tree, _ for a missing child.
type nodeSyntax struct {
	name, colon, value token // the last two may be left out
}

// matrixSyntax is m = [[1, 2], [3, 4]], or m[2][3] = 0.
type matrixSyntax struct {
	name  token
	sizes []sizeSyntax
	fill  token // may be left out
	rows  []matrixRowSyntax
}

type matrixRowSyntax struct {
	open   token
	values []token
	closed bool
}

// hashSyntax is h[5] = [1: [6, 11], 3: [apple: 8]].
type hashSyntax struct {
	name   token
	size   sizeSyntax
	chains []chainSyntax // may be left out
}

type chainSyntax struct {
	bucket token
	nodes  []nodeSyntax
}

// graphSyntax is g = [A-B: 4, B->C, D, E: value].
type graphSyntax struct {
	name  token
	items []graphItemSyntax
}

// graphItemSyntax is a node if it has no joint, and otherwise an edge.
type graphItemSyntax struct {
	from, joint, to token
	colon, label    token // may be left out
}

type pointerSyntax struct {
	name   token
	target targetSyntax
}

// targetSyntax is what a pointer points at: a cell, or _ for nothing.
type targetSyntax struct {
	nothing token
	cell    *cellSyntax
}

// layoutSyntax is g circle.
type layoutSyntax struct {
	name        token
	arrangement arrangement
}

// cellSyntax is a[0], a[0..3], m[0][1] or l{name}.
type cellSyntax struct {
	name, open token
	first      indexSyntax // in square brackets
	after      token       // what follows the first index
	second     indexSyntax // if that is another bracket
	node       token       // in braces
	close      closing
}

// indexSyntax is what follows "[": 0], top] or 0..3].
type indexSyntax struct {
	from, dots, to token // the last two only in a range
	close          closing
}

// closing is the token found where a bracket should close, and whether
// it begins "..".
type closing struct {
	token
	dots bool
}

// edgeSyntax is g{from A to B}, or g{A-B} for a new one.
type edgeSyntax struct {
	name, from, joint, to token
	closed                bool
}

// markSyntax is what follows highlight, mark or unmark.
type markSyntax struct {
	parts []markedSyntax // none for an unmark of everything
	color token          // may be left out
}

// markedSyntax is an edge or a cell, or a whole structure if the cell has no bracket.
type markedSyntax struct {
	edge *edgeSyntax
	cell *cellSyntax
}

type swapSyntax struct {
	a, b  *cellSyntax
	comma token
}

// assignSyntax is a[0] = 5, g{A-B} = 5 or l{a}.next = l{b}.
type assignSyntax struct {
	markedSyntax
	dot, link token // only for a link
	equals    token
	source    sourceSyntax
}

// sourceSyntax is a value, _, or a cell to copy from.
type sourceSyntax struct {
	first, after token
	cell         *cellSyntax
}

type pointSyntax struct{ pointerSyntax }

type pushSyntax struct {
	name   token
	source sourceSyntax
}

type popSyntax struct{ name token }

type insertSyntax struct {
	before *cellSyntax
	source sourceSyntax
}

// newSyntax is l{b} = 5 or g{A-B} = 4.
type newSyntax struct {
	edge          *edgeSyntax
	name, open    token // of a node's structure
	node          token
	closed        bool
	equals, value token // may be left out
}

type removeSyntax struct{ markedSyntax }

type tidySyntax struct{ name token }

func (r *reader) readAlgorithmStatement(t token) (any, error) {
	if t.kind != ident {
		return nil, t.errorf("expected pointer, step or a structure, found %s", t)
	}
	if r.began {
		switch t.text {
		case "array", "stack", "queue", "heap", "list", "tree", "graph", "hash", "matrix", "pointer":
			return nil, t.errorf("declare every %s before the first step", t.text)
		case "layout", "mark":
			return nil, t.errorf("put a later %s inside a step", t.text)
		}
	}
	switch t.text {
	case "array", "stack", "queue", "heap":
		return r.readRow(t.text == "array")
	case "list", "tree":
		return r.readNodes(t.text == "tree")
	case "graph":
		return r.readGraph()
	case "hash":
		return r.readHash()
	case "matrix":
		return r.readMatrix()
	case "layout":
		return r.readLayout()
	case "mark":
		return r.readMark(mark)
	case "pointer":
		s := &pointerSyntax{}
		err := r.readPointer(s, "pointer name", false)
		return s, err
	case "step":
		return r.readStep(r.readAlgorithmAction)
	}
	return nil, t.errorf("unknown statement %q (want array, list, tree, stack, queue, heap, graph, hash, matrix, layout, mark, pointer or step)", t.text)
}

// into reads a token into place, and leaves it unfound if there is an error.
func into(place *token, t token, err error) error {
	if err == nil {
		*place = t
	}
	return err
}

// name reads the name of something.
func (r *reader) name(place *token, what string) error {
	t, err := r.expect(ident, what)
	return into(place, t, err)
}

// items reads "= [item, item]", which may span lines.
func (r *reader) items(allowEmpty bool, item func() error) error {
	if err := r.punct("="); err != nil {
		return err
	}
	return r.list(allowEmpty, item)
}

// whole reads a whole number.
func (r *reader) whole(what string) (token, error) {
	t := r.next()
	_, err := t.whole(what)
	return t, err
}

func (t token) whole(what string) (int, error) {
	if t.kind != number {
		return 0, t.errorf("expected %s, found %s", what, t)
	}
	i, err := strconv.Atoi(t.text)
	if err != nil {
		return 0, t.errorf("expected a whole number, found %s", t)
	}
	return i, nil
}

func (r *reader) readSize(s *sizeSyntax, what string) error {
	if err := r.punct("["); err != nil {
		return err
	}
	n, err := r.whole(what)
	if err := into(&s.n, n, err); err != nil {
		return err
	}
	err = r.punct("]")
	s.closed = err == nil
	return err
}

func (r *reader) readRow(array bool) (*rowSyntax, error) {
	s := &rowSyntax{}
	if err := r.name(&s.name, "structure name"); err != nil {
		return s, err
	}
	if array && r.isPunct("[") {
		s.size = &sizeSyntax{}
		return s, r.readSize(s.size, "the number of cells")
	}
	err := r.items(!array, func() error {
		if array && r.peek().kind == nothing {
			s.values = append(s.values, r.next())
			return nil
		}
		v, err := r.filled()
		s.values = append(s.values, v)
		return err
	})
	s.closed = err == nil
	return s, err
}

func (r *reader) readNodes(tree bool) (*nodesSyntax, error) {
	s := &nodesSyntax{}
	if err := r.name(&s.name, "structure name"); err != nil {
		return s, err
	}
	return s, r.items(true, func() error { return r.readNode(&s.items, tree) })
}

// readNode reads "name" or "name: value", and in a tree also _.
func (r *reader) readNode(nodes *[]nodeSyntax, tree bool) error {
	if tree && r.peek().kind == nothing {
		*nodes = append(*nodes, nodeSyntax{name: r.next()})
		return nil
	}
	name, err := r.nodeName()
	if err != nil {
		return err
	}
	n := nodeSyntax{name: name}
	n.colon, n.value, err = r.optional(":")
	*nodes = append(*nodes, n)
	return err
}

// nodeName reads the name of a new node or component.
func (r *reader) nodeName() (token, error) {
	if t := r.peek(); t.kind == nothing {
		return t, notNameable(t)
	}
	return r.value()
}

func notNameable(t token) error {
	return t.errorf("a node cannot be called _, which means that nothing is there; for an underscore, write \"_\" in quotes")
}

// optional reads a value that may follow sep.
func (r *reader) optional(sep string) (at, value token, err error) {
	if !r.isPunct(sep) {
		return at, value, nil
	}
	at = r.next()
	v, err := r.filled()
	return at, value, into(&value, v, err)
}

func (r *reader) readMatrix() (*matrixSyntax, error) {
	s := &matrixSyntax{}
	if err := r.name(&s.name, "matrix name"); err != nil {
		return s, err
	}
	if r.isPunct("[") {
		for _, what := range []string{"the number of rows", "the number of columns"} {
			s.sizes = append(s.sizes, sizeSyntax{})
			if err := r.readSize(&s.sizes[len(s.sizes)-1], what); err != nil {
				return s, err
			}
		}
		var err error
		_, s.fill, err = r.optional("=")
		return s, err
	}
	return s, r.items(false, func() error {
		row := matrixRowSyntax{open: r.peek()}
		err := r.list(false, func() error {
			v, err := r.filled()
			row.values = append(row.values, v)
			return err
		})
		row.closed = err == nil
		s.rows = append(s.rows, row)
		return err
	})
}

func (r *reader) readHash() (*hashSyntax, error) {
	s := &hashSyntax{}
	if err := r.name(&s.name, "hash table name"); err != nil {
		return s, err
	}
	if err := r.readSize(&s.size, "the number of buckets"); err != nil || !r.isPunct("=") {
		return s, err
	}
	return s, r.items(true, func() error {
		bucket, err := r.whole("a bucket number")
		if err != nil {
			return err
		}
		s.chains = append(s.chains, chainSyntax{bucket: bucket})
		if err := r.punct(":"); err != nil {
			return err
		}
		return r.list(true, func() error { return r.readNode(&s.chains[len(s.chains)-1].nodes, false) })
	})
}

func (r *reader) readGraph() (*graphSyntax, error) {
	s := &graphSyntax{}
	err := r.name(&s.name, "graph name")
	if err == nil {
		err = r.punct("=")
	}
	if err == nil {
		s.items, err = r.readGraphItems()
	}
	return s, err
}

// readGraphItems reads "[A-B: 4, B->C, D, E: value]".
func (r *reader) readGraphItems() (items []graphItemSyntax, err error) {
	err = r.list(true, func() error {
		from, err := r.nodeName()
		if err != nil {
			return err
		}
		item := graphItemSyntax{from: from}
		if r.peek().isJoint() {
			if item.joint = r.next(); item.joint.kind == invalid {
				return item.joint.err
			}
			to, err := r.nodeName()
			if err := into(&item.to, to, err); err != nil {
				items = append(items, item)
				return err
			}
		}
		item.colon, item.label, err = r.optional(":")
		items = append(items, item)
		return err
	})
	return items, err
}

func (r *reader) readLayout() (*layoutSyntax, error) {
	s := &layoutSyntax{}
	err := r.name(&s.name, "the name of a graph")
	if err == nil {
		s.arrangement, err = r.readArrangement()
	}
	return s, err
}

// readPointer reads "p -> a[0]" or "p -> _", or "p at a[0]" if it moves there.
func (r *reader) readPointer(s *pointerSyntax, what string, moves bool) error {
	if err := r.name(&s.name, what); err != nil {
		return err
	}
	if t := r.peek(); moves && !t.isWord("at") {
		return t.errorf("expected \"at\", as in point %s at a[0], found %s", s.name.text, t)
	} else if moves {
		r.next()
	} else if err := r.punct("->"); err != nil {
		return err
	}
	if r.isWord("nil") {
		return notNil(r.peek())
	}
	if r.peek().kind == nothing {
		s.target.nothing = r.next()
		return nil
	}
	var err error
	s.target.cell, err = r.readCell(false)
	return err
}

func notNil(t token) error { return t.errorf("write _ for nothing, not nil") }

// readCell reads a[0], m[0][1] or l{name}, and with ranges also a[0..3].
func (r *reader) readCell(ranges bool) (*cellSyntax, error) {
	c := &cellSyntax{}
	if err := r.name(&c.name, "a cell like a[0]"); err != nil {
		return c, err
	}
	c.open = r.next()
	switch {
	case c.open.is("{"):
		c.node = r.next()
		if !c.node.isValue() {
			return c, c.node.errorf("expected a value, found %s", c.node)
		}
		c.close = r.readClose()
		return c, c.close.noRange("}")
	case !c.open.is("["):
		return c, c.open.errorf("expected \"[\", found %s", c.open)
	}
	if err := r.readIndex(&c.first, ranges); err != nil {
		return c, err
	}
	c.after = r.peek()
	if !c.after.is("[") {
		return c, nil
	}
	r.next()
	return c, r.readIndex(&c.second, ranges)
}

func (r *reader) readIndex(i *indexSyntax, ranges bool) error {
	i.from = r.next()
	if err := i.from.position(); err != nil {
		return err
	}
	if ranges && r.dots() {
		i.dots = r.next()
		i.to = r.next()
		if err := i.to.position(); err != nil {
			return err
		}
	}
	i.close = r.readClose()
	return i.close.single()
}

// positions are the words that stand for an index. Every structure with numbered cells has
// a last one, and the others belong to stacks and queues.
var positions = []string{"top", "front", "back", "last"}

// position checks that a token could be an index in some structure.
func (t token) position() error {
	if t.kind == ident && slices.Contains(positions, t.text) {
		return nil
	}
	if t.kind != number {
		return t.errorf("expected an index, found %s", t)
	}
	if _, err := strconv.Atoi(t.text); err != nil {
		return t.errorf("index must be a whole number")
	}
	return nil
}

func (r *reader) readClose() closing {
	dots := r.dots()
	return closing{r.next(), dots}
}

// is reports whether a token is this symbol.
func (t token) is(symbol string) bool { return t.kind == punct && t.text == symbol }

// closes checks that a bracket closes here.
func (t closing) closes(bracket string) error {
	if !t.is(bracket) {
		return t.errorf("expected %q, found %s", bracket, t.token)
	}
	return nil
}

// single checks the end of a place where only emphasis could have a range.
func (t closing) single() error {
	if t.dots {
		return t.errorf("ranges work only in highlight, mark and unmark")
	}
	return t.closes("]")
}

// noRange checks the end of a node's name or a bucket's number.
func (t closing) noRange(bracket string) error {
	if t.dots {
		return t.errorf("nodes and buckets have no ranges, so name each one")
	}
	return t.closes(bracket)
}

// dots reports whether ".." is next, which makes a range.
func (r *reader) dots() bool { return r.isPunct("..") }

// edgeAhead reports whether what follows is an edge like g{from A to B} or g{A-B}. Where
// one is only named, ".." is more likely meant as a range.
func (r *reader) edgeAhead(drawn bool) bool {
	if len(r.toks) < r.pos+4 {
		return false
	}
	t := r.toks[r.pos:]
	if t[0].kind != ident || !t[1].is("{") || !t[2].isValue() {
		return false
	}
	return t[3].isJoint() && (drawn || !t[3].is("..")) || t[3].isWord("to") || t[2].isWord("from") && t[3].isValue()
}

// readEdge reads g{from A to B}, or g{A-B} for a new one, once edgeAhead has seen it.
func (r *reader) readEdge(drawn bool) (*edgeSyntax, error) {
	e := &edgeSyntax{name: r.next()}
	r.next()                                              // the brace
	from := r.isWord("from") && r.toks[r.pos+1].isValue() // or a node with that name
	if from && drawn {
		return e, r.next().errorf("a new edge needs a line, as in new %s{A->B}, found \"from\"", e.name.text)
	} else if from {
		r.next()
	}
	e.from, e.joint = r.next(), r.next()
	if joint := e.joint; joint.kind == invalid {
		return e, joint.err
	} else if joint.isJoint() != drawn {
		if drawn {
			return e, joint.errorf("a new edge needs a line, as in new %s{A->B}, found %s", e.name.text, joint)
		}
		return e, joint.arrowInStep(fmt.Sprintf("%s{from A to B}", e.name.text))
	} else if !drawn && !from {
		return e, e.from.errorf("expected \"from\", as in %s{from A to B}, found %s", e.name.text, e.from)
	} else if !drawn && !joint.isWord("to") {
		return e, joint.errorf("expected \"to\", as in %s{from A to B}, found %s", e.name.text, joint)
	}
	to, err := r.value()
	if err := into(&e.to, to, err); err != nil {
		return e, err
	}
	err = r.punct("}")
	e.closed = err == nil
	return e, err
}

// readMarked reads what an action is for. Only emphasis can be for a range or a whole structure.
func (r *reader) readMarked(whole bool) (m markedSyntax, err error) {
	if r.edgeAhead(false) {
		m.edge, err = r.readEdge(false)
	} else if after := r.toks[min(r.pos+1, len(r.toks)-1)]; whole && r.peek().kind == ident && !after.is("[") && !after.is("{") {
		m.cell = &cellSyntax{name: r.next()}
	} else {
		m.cell, err = r.readCell(whole)
	}
	return m, err
}

func (r *reader) readMark(how emphasis) (*markSyntax, error) {
	s := &markSyntax{}
	if r.unmarksAll(how) {
		return s, nil
	}
	for {
		part, err := r.readMarked(true)
		s.parts = append(s.parts, part)
		if err != nil {
			return s, err
		}
		if !r.isPunct(",") {
			break
		}
		if err := r.comma(); err != nil {
			return s, err
		}
	}
	var err error
	s.color, err = r.color(how)
	return s, err
}

func (r *reader) readAlgorithmAction(t token) (any, error) {
	const structures = "the name of a stack, queue or heap"
	switch t.text {
	case "highlight", "mark", "unmark":
		return r.readMark(emphasis(t.text))
	case "swap":
		return r.readSwap()
	case "set":
		return r.readAssign()
	case "push":
		s := &pushSyntax{}
		err := r.name(&s.name, structures)
		if err == nil {
			err = r.readSource(&s.source, false)
		}
		return s, err
	case "pop":
		s := &popSyntax{}
		return s, r.name(&s.name, structures)
	case "insert":
		s := &insertSyntax{}
		var err error
		if s.before, err = r.readCell(false); err == nil {
			err = r.readSource(&s.source, false)
		}
		return s, err
	case "layout":
		return r.readLayout()
	case "new":
		return r.readNew()
	case "remove":
		part, err := r.readMarked(false)
		return &removeSyntax{part}, err
	case "tidy":
		s := &tidySyntax{}
		return s, r.name(&s.name, nodeStructures)
	case "move":
		return nil, t.errorf("a pointer moves with \"point\", as in point i at a[0]")
	case "point":
		s := &pointSyntax{}
		err := r.readPointer(&s.pointerSyntax, "a pointer name", true)
		return s, err
	}
	return nil, t.errorf("unknown action %q (want highlight, mark, unmark, swap, set, point, push, pop, insert, new, remove, tidy or layout)", t.text)
}

const nodeStructures = "the name of a list, tree, graph or hash table"

func (r *reader) readSwap() (*swapSyntax, error) {
	s := &swapSyntax{}
	var err error
	if s.a, err = r.readCell(false); err != nil {
		return s, err
	}
	comma := r.peek()
	if err := into(&s.comma, comma, r.comma()); err != nil {
		return s, err
	}
	s.b, err = r.readCell(false)
	return s, err
}

func (r *reader) readAssign() (*assignSyntax, error) {
	s := &assignSyntax{}
	var err error
	if s.markedSyntax, err = r.readMarked(false); err != nil {
		return s, err
	}
	if s.cell != nil && r.isPunct(".") {
		s.dot = r.next()
		if err := r.name(&s.link, "a link name"); err != nil {
			return s, err
		}
		if !s.cell.open.is("{") {
			return s, s.link.errorf("only nodes of lists, trees and hash tables have links")
		}
		if !slices.Contains([]string{"next", "left", "right"}, s.link.text) {
			return s, noLink(s.link)
		}
	}
	equals := r.peek()
	if err := into(&s.equals, equals, r.punct("=")); err != nil {
		return s, err
	}
	if s.dot.found() {
		return s, r.readLinked(&s.source)
	}
	return s, r.readSource(&s.source, s.cell != nil)
}

func noLink(name token) error {
	return name.errorf("no link named %q here (lists and hash tables have next, trees have left and right, graphs have edges)", name.text)
}

// readSource reads a value or a cell, and _ where a cell can be emptied.
func (r *reader) readSource(s *sourceSyntax, canEmpty bool) error {
	s.first = r.peek()
	if s.first.kind == ident && (r.toks[r.pos+1].is("[") || r.toks[r.pos+1].is("{")) {
		var err error
		s.cell, err = r.readCell(false)
		return err
	}
	r.next()
	s.after = r.peek()
	if canEmpty && s.first.kind == nothing {
		return nil
	}
	return s.first.source()
}

// source checks that a token is a value.
func (t token) source() error {
	if t.kind == nothing {
		return t.notEmpty()
	}
	if !t.isValue() {
		return t.errorf("expected a value or a cell, found %s", t)
	}
	return nil
}

// readLinked reads what a link leads to: a node, or _ for nothing.
func (r *reader) readLinked(s *sourceSyntax) error {
	s.first = r.peek()
	if s.first.kind == nothing {
		r.next()
		return nil
	}
	if r.isWord("nil") || s.first.kind != ident {
		return s.first.notNode()
	}
	var err error
	s.cell, err = r.readCell(false)
	if err == nil && !s.cell.open.is("{") {
		err = s.first.errorf("a link leads to a node, as in l{A}, or to _ for nothing")
	}
	return err
}

// notNode explains what to write instead of a token that is not a node.
func (t token) notNode() error {
	if t.kind == ident {
		return notNil(t)
	}
	return t.errorf("expected a node or _, found %s", t)
}

func (r *reader) readNew() (*newSyntax, error) {
	s := &newSyntax{}
	var err error
	if r.edgeAhead(true) {
		if s.edge, err = r.readEdge(true); err != nil {
			return s, err
		}
	} else {
		if err := r.name(&s.name, nodeStructures); err != nil {
			return s, err
		}
		s.open = r.peek()
		if err := r.punct("{"); err != nil {
			return s, err
		}
		node, err := r.nodeName()
		if err := into(&s.node, node, err); err != nil {
			return s, err
		}
		if err := r.punct("}"); err != nil {
			return s, err
		}
		s.closed = true
	}
	s.equals, s.value, err = r.optional("=")
	return s, err
}
