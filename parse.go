package koreograf

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// Error is a problem in the source, located by 1-based line and column.
type Error struct {
	Line, Col int
	Msg       string
}

func (e *Error) Error() string { return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg) }

type kind int

const (
	eof     kind = iota
	newline      // a line break or ';'
	ident
	number
	str
	punct // one of = [ ] { } , : . - -> <->
)

type token struct {
	kind      kind
	text      string
	line, col int
}

func (t token) errorf(format string, args ...any) error {
	return &Error{t.line, t.col, fmt.Sprintf(format, args...)}
}

func (t token) String() string {
	switch t.kind {
	case eof:
		return "end of file"
	case newline:
		return "end of line"
	}
	return strconv.Quote(t.text)
}

func (t token) isValue() bool { return t.kind == number || t.kind == str || t.kind == ident }

func isIdent(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func lex(src string) ([]token, error) {
	rs := []rune(src)
	var toks []token
	line, lineStart := 1, 0
	for i := 0; i < len(rs); {
		start := i
		tok := token{line: line, col: i - lineStart + 1}
		at := func(n int) rune {
			if i+n < len(rs) {
				return rs[i+n]
			}
			return 0
		}
		switch r := rs[i]; {
		case r == '\n':
			i++
			tok.kind = newline
			line, lineStart = line+1, i
		case r == ';':
			i++
			tok.kind = newline
		case unicode.IsSpace(r):
			i++
			continue
		case r == '#':
			for i < len(rs) && rs[i] != '\n' {
				i++
			}
			continue
		case r == '"':
			i++
			for i < len(rs) && rs[i] != '"' && rs[i] != '\n' {
				if rs[i] == '\\' && at(1) != '\n' {
					i++
				}
				i++
			}
			if i >= len(rs) || rs[i] != '"' {
				return nil, tok.errorf("unterminated string")
			}
			i++
			s, err := strconv.Unquote(string(rs[start:i]))
			if err != nil {
				return nil, tok.errorf("invalid escape in string")
			}
			tok.kind, tok.text = str, s
		case r == '-' && at(1) == '>':
			i += 2
			tok.kind, tok.text = punct, "->"
		case r == '<' && at(1) == '-' && at(2) == '>':
			i += 3
			tok.kind, tok.text = punct, "<->"
		case strings.ContainsRune("=[]{},:.", r):
			i++
			tok.kind, tok.text = punct, string(r)
		case r == '-' && (!unicode.IsDigit(at(1)) || i > 0 && (isIdent(rs[i-1]) || rs[i-1] == '"')):
			i++ // joining two nodes, as in A-B or 1-2, not a negative number
			tok.kind, tok.text = punct, "-"
		case unicode.IsDigit(r) || r == '-':
			i++
			for i < len(rs) && (isIdent(rs[i]) || rs[i] == '.' && at(1) != '.') { // 0..3 is two numbers
				i++
			}
			tok.kind, tok.text = number, string(rs[start:i])
			if _, err := strconv.ParseFloat(tok.text, 64); err != nil {
				return nil, tok.errorf("invalid number %q", tok.text)
			}
		case isIdent(r):
			for i < len(rs) && isIdent(rs[i]) {
				i++
			}
			tok.kind, tok.text = ident, string(rs[start:i])
		default:
			return nil, tok.errorf("unexpected character %q", r)
		}
		toks = append(toks, tok)
	}
	return append(toks, token{kind: eof, line: line, col: len(rs) - lineStart + 1}), nil
}

// parser reads tokens and applies each statement directly to the scene.
type parser struct {
	toks  []token
	pos   int
	scene *Scene

	placer   placer
	placedAt token   // what to blame if a layout fails
	mapped   []named // nodes named by layouts, which may be created later
	early    []token // messages inspected in this step before being sent
}

type named struct {
	structure int
	name      token
}

// Parse compiles notation source into a Scene.
func Parse(src string) (*Scene, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	if err := p.mode(); err != nil {
		return nil, err
	}
	for {
		p.skipNewlines()
		t := p.next()
		if t.kind == eof {
			break
		}
		if err := p.topLevel(t); err != nil {
			return nil, err
		}
	}
	if p.scene.Mode == ModeSystem && len(p.scene.Structures[0].Nodes) == 0 {
		return nil, p.peek().errorf("nothing to draw: declare a component first, as in API: service")
	}
	if len(p.scene.Structures) == 0 {
		return nil, p.peek().errorf("nothing to draw: declare an array or other structure first")
	}
	if len(p.scene.Frames) == 1 {
		if err := p.settle(); err != nil {
			return nil, err
		}
	}
	for _, m := range p.mapped {
		if !slices.Contains(p.scene.Structures[m.structure].Nodes, m.name.text) {
			if p.scene.Mode == ModeSystem {
				return nil, p.unknown(m.name)
			}
			return nil, m.name.errorf("%s has no node called %s", p.scene.Structures[m.structure].Name, m.name)
		}
	}
	return p.scene, nil
}

// mode parses the first statement: the type of drawing and an optional title.
func (p *parser) mode() error {
	p.skipNewlines()
	t := p.next()
	if t.kind != ident || t.text != string(ModeAlgorithm) && t.text != string(ModeSystem) {
		return t.errorf("start with the type of drawing, as in: algorithm \"My title\" or system \"My title\"; found %s", t)
	}
	title := ""
	if p.peek().kind == str {
		title = p.next().text
	}
	p.scene = newScene(Mode(t.text), title)
	for _, t := range p.toks {
		if t.kind == punct && t.text == "<->" && p.scene.Mode != ModeSystem {
			return t.errorf("<-> is only for a system: use -> or -")
		}
	}
	if p.scene.Mode == ModeSystem {
		p.placer.set(p.scene.addSystem(), topToBottom)
		p.placedAt = t
	}
	return p.endOfLine()
}

// settle lays out graphs once everything in the newest frame is known.
func (p *parser) settle() error {
	if err := p.placer.settle(p.scene); err != nil {
		return p.placedAt.errorf("%v", err)
	}
	return nil
}

func (p *parser) peek() token { return p.toks[p.pos] }

func (p *parser) next() token {
	t := p.toks[p.pos]
	if t.kind != eof {
		p.pos++
	}
	return t
}

func (p *parser) skipNewlines() {
	for p.peek().kind == newline {
		p.pos++
	}
}

func (p *parser) expect(k kind, what string) (token, error) {
	t := p.next()
	if t.kind != k {
		return t, t.errorf("expected %s, found %s", what, t)
	}
	return t, nil
}

func (p *parser) punct(s string) error {
	t := p.next()
	if t.kind != punct || t.text != s {
		return t.errorf("expected %q, found %s", s, t)
	}
	return nil
}

func (p *parser) isPunct(s string) bool {
	t := p.peek()
	return t.kind == punct && t.text == s
}

func (p *parser) topLevel(t token) error {
	if p.scene.Mode == ModeSystem {
		return p.systemTopLevel(t)
	}
	if t.kind != ident {
		return t.errorf("expected pointer, step or a structure, found %s", t)
	}
	if slices.Contains([]string{"array", "list", "tree", "stack", "queue", "heap", "graph", "hash", "matrix", "pointer"}, t.text) && len(p.scene.Frames) > 1 {
		return t.errorf("declare every %s before the first step", t.text)
	}
	var err error
	switch t.text {
	case "array":
		err = p.row(KindArray)
	case "stack":
		err = p.row(KindStack)
	case "queue":
		err = p.row(KindQueue)
	case "heap":
		err = p.row(KindHeap)
	case "list":
		err = p.nodes(KindList)
	case "tree":
		err = p.nodes(KindTree)
	case "graph":
		p.placedAt = t
		err = p.graph()
	case "hash":
		err = p.hash()
	case "matrix":
		err = p.matrix()
	case "layout":
		if len(p.scene.Frames) > 1 {
			return t.errorf("put a later layout inside a step")
		}
		err = p.layout(t)
	case "mark":
		if len(p.scene.Frames) > 1 {
			return t.errorf("put a later mark inside a step")
		}
		err = p.emphasize(mark, p.scene.current())
	case "pointer":
		err = p.pointer()
	case "step":
		err = p.step()
	default:
		return t.errorf("unknown statement %q (want array, list, tree, stack, queue, heap, graph, hash, matrix, layout, mark, pointer or step)", t.text)
	}
	if err != nil {
		return err
	}
	return p.endOfLine()
}

func (p *parser) endOfLine() error {
	if end := p.peek(); end.kind != newline && end.kind != eof {
		return end.errorf("expected end of line, found %s", end)
	}
	return nil
}

func (p *parser) declare(what string) (token, error) {
	name, err := p.expect(ident, what+" name")
	if err != nil {
		return name, err
	}
	if p.scene.structure(name.text) >= 0 || p.scene.pointer(name.text) >= 0 {
		return name, name.errorf("%q is already declared", name.text)
	}
	return name, nil
}

// row parses a structure that has no links. An array may have empty cells, as
// in "a = [_, 6]", or only those, as in "a[8]".
func (p *parser) row(kind Kind) error {
	name, err := p.declare("structure")
	if err != nil {
		return err
	}
	var values []string
	var empty []int
	if kind == KindArray && p.isPunct("[") {
		p.next()
		size, at, err := p.whole("the number of cells")
		if err != nil {
			return err
		}
		if size < 1 {
			return at.errorf("an array needs at least one cell")
		}
		if err := p.punct("]"); err != nil {
			return err
		}
		values = make([]string, size)
		for i := range size {
			empty = append(empty, i)
		}
	} else if err := p.items(kind != KindArray, func() error {
		if kind == KindArray && p.isWord("_") {
			p.next()
			empty = append(empty, len(values))
			values = append(values, "")
			return nil
		}
		v, err := p.filled()
		values = append(values, v.text)
		return err
	}); err != nil {
		return err
	}
	a := p.scene.addRow(kind, name.text, values)
	for _, i := range empty {
		p.scene.clear(Cell{a, i})
	}
	return nil
}

// nodes parses a list or tree. Items are "value" or "name: value"; trees are
// in level order, with _ for a missing child.
func (p *parser) nodes(kind Kind) error {
	name, err := p.declare("structure")
	if err != nil {
		return err
	}
	a := p.scene.addStructure(kind, name.text)
	var places []int // node at each position, or none
	err = p.items(true, func() error {
		v, err := p.value()
		if err != nil {
			return err
		}
		at := len(places)
		if kind == KindTree && v.kind == ident && v.text == "_" {
			places = append(places, none)
			return nil
		}
		i, err := p.newNode(a, v, ":")
		if err != nil {
			return err
		}
		places = append(places, i)
		if at == 0 {
			return nil
		}
		from, field := at-1, next
		if kind == KindTree {
			from, field = (at-1)/2, (at-1)%2
		}
		if places[from] == none {
			return v.errorf("%s has no parent: its place in level order is under a _", v)
		}
		p.scene.current().Links[a][places[from]][field] = i
		return nil
	})
	return err
}

// matrix parses "m = [[1, 2], [3, 4]]", "m[2][3] = 0" to fill every cell, or
// "m[2][3]" to leave them blank.
func (p *parser) matrix() error {
	name, err := p.declare("matrix")
	if err != nil {
		return err
	}
	if p.isPunct("[") {
		var size [2]int
		for i, what := range []string{"the number of rows", "the number of columns"} {
			if err := p.punct("["); err != nil {
				return err
			}
			n, at, err := p.whole(what)
			if err != nil {
				return err
			}
			if n < 1 {
				return at.errorf("a matrix needs at least one row and one column")
			}
			size[i] = n
			if err := p.punct("]"); err != nil {
				return err
			}
		}
		fill, err := p.label("=")
		if err != nil {
			return err
		}
		p.scene.addMatrix(name.text, size[1], slices.Repeat([]string{fill}, size[0]*size[1]))
		return nil
	}
	var values []string
	columns := 0
	err = p.items(false, func() error {
		at, before := p.peek(), len(values)
		err := p.list(false, func() error {
			v, err := p.filled()
			values = append(values, v.text)
			return err
		})
		if n := len(values) - before; err == nil && before == 0 {
			columns = n
		} else if err == nil && n != columns {
			return at.errorf("every row needs the same number of cells: this one has %d, not %d", n, columns)
		}
		return err
	})
	if err != nil {
		return err
	}
	p.scene.addMatrix(name.text, columns, values)
	return nil
}

// hash parses "h[5] = [1: [6, 11], 3: [apple: 8]]": how many buckets there are,
// then the chains of those that are not empty.
func (p *parser) hash() error {
	name, err := p.declare("hash table")
	if err != nil {
		return err
	}
	if err := p.punct("["); err != nil {
		return err
	}
	size, at, err := p.whole("the number of buckets")
	if err != nil {
		return err
	}
	if size < 1 {
		return at.errorf("a hash table needs at least one bucket")
	}
	if err := p.punct("]"); err != nil {
		return err
	}
	a := p.scene.addHash(name.text, size)
	if !p.isPunct("=") {
		return nil
	}
	return p.items(true, func() error {
		last, at, err := p.whole("a bucket number")
		if err != nil {
			return err
		}
		if last < 0 || last >= size {
			return at.errorf("bucket %d is out of range: %s has buckets 0 to %d", last, name.text, size-1)
		}
		if p.scene.current().Links[a][last][next] != none {
			return at.errorf("bucket %d is already filled", last)
		}
		if err := p.punct(":"); err != nil {
			return err
		}
		return p.list(true, func() error {
			key, err := p.value()
			if err != nil {
				return err
			}
			i, err := p.newNode(a, key, ":")
			if err != nil {
				return err
			}
			p.scene.current().Links[a][last][next] = i
			last = i
			return nil
		})
	})
}

// whole parses a whole number.
func (p *parser) whole(what string) (int, token, error) {
	t, err := p.expect(number, what)
	if err != nil {
		return 0, t, err
	}
	i, err := strconv.Atoi(t.text)
	if err != nil {
		return 0, t, t.errorf("expected a whole number, found %s", t)
	}
	return i, t, nil
}

// newNode creates a node called name, whose value may follow after sep.
func (p *parser) newNode(a int, name token, sep string) (int, error) {
	if err := nameable(name); err != nil {
		return 0, err
	}
	if p.node(a, name.text) != none {
		return 0, name.errorf("there is already a node called %s; give this one another name", name)
	}
	value := name
	if p.isPunct(sep) {
		p.next()
		var err error
		if value, err = p.filled(); err != nil {
			return 0, err
		}
	}
	return p.scene.addNode(a, name.text, value.text), nil
}

// nameable checks that a new node is not called _, unless in quotes.
func nameable(name token) error {
	if name.kind == ident && name.text == "_" {
		return name.errorf("a node cannot be called _, which means that nothing is there; for an underscore, write \"_\" in quotes")
	}
	return nil
}

// node finds a current node by name. Buckets have numbers instead.
func (p *parser) node(a int, name string) int {
	for i, n := range p.scene.Structures[a].Nodes {
		if n == name && !p.scene.isBucket(Cell{a, i}) && p.scene.current().alive(a, i) {
			return i
		}
	}
	return none
}

// items parses "= [item, item]", which may span lines.
func (p *parser) items(allowEmpty bool, item func() error) error {
	if err := p.punct("="); err != nil {
		return err
	}
	return p.list(allowEmpty, item)
}

// list parses "[item, item]".
func (p *parser) list(allowEmpty bool, item func() error) error {
	if err := p.punct("["); err != nil {
		return err
	}
	p.skipNewlines()
	if allowEmpty && p.isPunct("]") {
		p.next()
		return nil
	}
	for {
		p.skipNewlines()
		if err := item(); err != nil {
			return err
		}
		p.skipNewlines()
		if !p.isPunct(",") {
			return p.punct("]")
		}
		p.next()
	}
}

func (p *parser) value() (token, error) {
	v := p.next()
	if !v.isValue() {
		return v, v.errorf("expected a value, found %s", v)
	}
	return v, nil
}

// filled parses a value where a cell cannot be empty.
func (p *parser) filled() (token, error) {
	if t := p.peek(); p.isWord("_") {
		return t, t.errorf("only arrays have empty cells; for an underscore, write \"_\" in quotes")
	}
	return p.value()
}

func (p *parser) pointer() error {
	name, err := p.declare("pointer")
	if err != nil {
		return err
	}
	// A pointer that starts at nothing belongs to the latest list, tree or graph.
	home := none
	for a, st := range p.scene.Structures {
		if st.Kind.linked() {
			home = a
		}
	}
	c, err := p.target(home)
	if err != nil {
		return err
	}
	p.scene.Pointers = append(p.scene.Pointers, name.text)
	f := p.scene.current()
	f.Targets = append(f.Targets, c)
	return nil
}

// target parses "-> a[0]" or "-> _". home is the structure that a pointer to
// nothing stays with.
func (p *parser) target(home int) (Cell, error) {
	if err := p.punct("->"); err != nil {
		return Cell{}, err
	}
	t := p.peek()
	if nothing, err := p.nothing(); err != nil {
		return Cell{}, err
	} else if nothing {
		if home == none || !p.scene.Structures[home].Kind.linked() {
			return Cell{}, t.errorf("only pointers into a list, tree, graph or hash table can point at nothing")
		}
		return Cell{home, none}, nil
	}
	return p.cellWithin(1)
}

// nothing consumes a _ where a node could be, and explains what to write if it
// finds nil.
func (p *parser) nothing() (bool, error) {
	if p.isWord("nil") {
		return false, p.peek().errorf("write _ for nothing, not nil")
	}
	if !p.isWord("_") {
		return false, nil
	}
	p.next()
	return true, nil
}

// isWord reports whether the next token is this bare word, such as _, and not a
// cell like _[0].
func (p *parser) isWord(word string) bool {
	t := p.peek()
	if t.kind != ident || t.text != word {
		return false
	}
	after := p.toks[p.pos+1] // eof always follows
	return after.kind != punct || after.text != "[" && after.text != "{"
}

// open parses the bracket after a structure's name: "{" where nodes have names,
// or "[" where cells have numbers.
func (p *parser) open(a int) error {
	st, t := p.scene.Structures[a], p.peek()
	switch {
	case st.Kind.linked() && t.kind == punct && t.text == "[":
		return t.errorf("nodes go in braces, as in %s{A}", st.Name)
	case st.Kind.linked():
		return p.punct("{")
	case t.kind == punct && t.text == "{":
		return t.errorf("%s has numbered cells, which go in square brackets, as in %s[0]", st.Name, st.Name)
	}
	return p.punct("[")
}

// cell parses "a[0]", "l{name}" or a bucket, "h[1]", and checks that it exists.
func (p *parser) cell() (Cell, error) { return p.cellWithin(0) }

// cellWithin also accepts indexes up to slack cells outside a row.
func (p *parser) cellWithin(slack int) (Cell, error) {
	name, err := p.expect(ident, "a cell like a[0]")
	if err != nil {
		return Cell{}, err
	}
	a := p.scene.structure(name.text)
	if a < 0 {
		return Cell{}, name.errorf("nothing named %q has been declared", name.text)
	}
	st := p.scene.Structures[a]
	if st.Buckets > 0 && p.isPunct("[") {
		p.next()
		i, err := p.within(name.text, "bucket", st.Buckets)
		if err != nil {
			return Cell{}, err
		}
		return Cell{a, i}, p.closeNode("]")
	}
	if err := p.open(a); err != nil {
		return Cell{}, err
	}
	if st.Kind.linked() {
		n, err := p.value()
		if err != nil {
			return Cell{}, err
		}
		if p.dots() {
			return Cell{}, p.closeNode("}")
		}
		i := p.node(a, n.text)
		if i == none {
			return Cell{}, n.errorf("%s has no node called %s", name.text, n)
		}
		return Cell{a, i}, p.closeNode("}")
	}
	if columns := p.scene.Structures[a].Columns; columns > 0 {
		row, err := p.within(name.text, "row", p.rows(a))
		if err != nil {
			return Cell{}, err
		}
		if err := p.betweenIndexes(name.text); err != nil {
			return Cell{}, err
		}
		column, err := p.within(name.text, "column", columns)
		if err != nil {
			return Cell{}, err
		}
		return Cell{a, row*columns + column}, p.closeCell()
	}
	i, err := p.index(a, slack)
	if err != nil {
		return Cell{}, err
	}
	return Cell{a, i}, p.closeCell()
}

// cells parses a cell, or a range of them that includes both ends: "a[0..3]", or
// "m[0..1][2]" in a matrix.
func (p *parser) cells() ([]Cell, error) {
	name := p.peek()
	a := p.scene.structure(name.text)
	if name.kind != ident || a < 0 || p.scene.Structures[a].Kind.linked() {
		c, err := p.cell()
		return []Cell{c}, err
	}
	p.next()
	if err := p.open(a); err != nil {
		return nil, err
	}
	columns := p.scene.Structures[a].Columns
	if columns == 0 {
		from, to, err := p.span(func() (int, error) { return p.index(a, 0) })
		if err != nil {
			return nil, err
		}
		return row(a, from, to), p.punct("]")
	}
	top, bottom, err := p.span(func() (int, error) { return p.within(name.text, "row", p.rows(a)) })
	if err != nil {
		return nil, err
	}
	if err := p.betweenIndexes(name.text); err != nil {
		return nil, err
	}
	from, to, err := p.span(func() (int, error) { return p.within(name.text, "column", columns) })
	if err != nil {
		return nil, err
	}
	var cells []Cell
	for i := top; i <= bottom; i++ {
		cells = append(cells, row(a, i*columns+from, i*columns+to)...)
	}
	return cells, p.punct("]")
}

// row lists the cells of a structure from one index to another.
func row(a, from, to int) (cells []Cell) {
	for i := from; i <= to; i++ {
		cells = append(cells, Cell{a, i})
	}
	return cells
}

// span parses one index, or two joined by "..".
func (p *parser) span(index func() (int, error)) (from, to int, err error) {
	at := p.peek()
	if from, err = index(); err != nil || !p.dots() {
		return from, from, err
	}
	p.next()
	p.next()
	if to, err = index(); err == nil && to < from {
		err = at.errorf("this range runs backwards, from %d to %d", from, to)
	}
	return from, to, err
}

// dots reports whether ".." is next. It is two tokens, because each "." is an
// empty place in a map layout.
func (p *parser) dots() bool {
	return p.isPunct(".") && p.toks[p.pos+1].kind == punct && p.toks[p.pos+1].text == "."
}

// closeCell parses the end of a single cell.
func (p *parser) closeCell() error {
	if p.dots() {
		return p.peek().errorf("ranges work only in highlight, mark and unmark")
	}
	return p.punct("]")
}

// closeNode parses the bracket that ends a node's name or a bucket's number.
func (p *parser) closeNode(bracket string) error {
	if p.dots() {
		return p.peek().errorf("nodes and buckets have no ranges, so name each one")
	}
	return p.punct(bracket)
}

func (p *parser) rows(a int) int {
	return len(p.scene.current().Order[a]) / p.scene.Structures[a].Columns
}

// betweenIndexes parses the "][" between a matrix's row and column.
func (p *parser) betweenIndexes(name string) error {
	for _, s := range []string{"]", "["} {
		if s == "]" && p.dots() {
			return p.closeCell()
		}
		if t := p.peek(); !p.isPunct(s) {
			return t.errorf("expected a row and a column, as in %s[0][1]; found %s", name, t)
		}
		p.next()
	}
	return nil
}

// index parses a place in a row, which may be up to slack cells outside it.
func (p *parser) index(a, slack int) (int, error) {
	name, size := p.scene.Structures[a].Name, len(p.scene.current().Order[a])
	if t := p.peek(); t.kind == ident {
		i, ok := map[Kind]map[string]int{
			KindStack: {"top": size - 1},
			KindQueue: {"front": 0, "back": size - 1},
			KindHeap:  {"last": size - 1},
		}[p.scene.Structures[a].Kind][t.text]
		if ok {
			p.next()
			if size == 0 {
				return 0, t.errorf("%s is empty", name)
			}
			return i, nil
		}
	}
	n, err := p.expect(number, "an index")
	if err != nil {
		return 0, err
	}
	i, err := strconv.Atoi(n.text)
	if err != nil {
		return 0, n.errorf("index must be a whole number")
	}
	if i < -slack || i >= size+slack {
		if size == 0 {
			return 0, n.errorf("index %d is out of range: %s is empty", i, name)
		}
		return 0, n.errorf("index %d is out of range: %s has cells 0 to %d", i, name, size-1)
	}
	return i, nil
}

// within parses the number of a matrix's row or column, or of a bucket, where there are n of them.
func (p *parser) within(name, what string, n int) (int, error) {
	i, at, err := p.whole("a " + what + " number")
	if err == nil && (i < 0 || i >= n) {
		err = at.errorf("%s %d is out of range: %s has %ss 0 to %d", what, i, name, what, n-1)
	}
	return i, err
}

func (p *parser) step() error {
	caption, err := p.expect(str, "a quoted step caption")
	if err != nil {
		return err
	}
	if err := p.punct("{"); err != nil {
		return err
	}
	if len(p.scene.Frames) == 1 {
		if err := p.settle(); err != nil {
			return err
		}
	}
	f := p.scene.addFrame(caption.text)
	for {
		p.skipNewlines()
		if p.isPunct("}") {
			p.next()
			if err := p.allSent(); err != nil {
				return err
			}
			return p.settle()
		}
		if err := p.action(f); err != nil {
			return err
		}
		if end := p.peek(); end.kind != newline && !p.isPunct("}") {
			return end.errorf("expected end of line or \"}\", found %s", end)
		}
	}
}

// emphasize parses what follows highlight, mark or unmark: cells and edges, and
// for a mark perhaps a color.
func (p *parser) emphasize(how emphasis, f *Frame) error {
	var cells []Cell
	var edges []*EdgeState
	for {
		if p.scene.Mode == ModeSystem {
			c, e, err := p.part()
			if err != nil {
				return err
			}
			if e != none {
				edges = append(edges, &f.Edges[0][e])
			} else {
				cells = append(cells, c)
			}
		} else if p.edgeAhead() {
			a, i, err := p.edge()
			if err != nil {
				return err
			}
			edges = append(edges, &f.Edges[a][i])
		} else {
			cs, err := p.cells()
			if err != nil {
				return err
			}
			cells = append(cells, cs...)
		}
		if !p.isPunct(",") {
			break
		}
		p.next()
	}
	color := Teal
	if t := p.peek(); t.kind == ident {
		color = Color(t.text)
		if !slices.Contains(colors, color) {
			return t.errorf("unknown color %q (want teal, red, blue, purple or black)", t.text)
		}
		if how != mark {
			return t.errorf("only mark takes a color, not %s", how)
		}
		p.next()
	}
	for _, c := range cells {
		f.emphasize(how, color, c)
	}
	for _, e := range edges {
		e.emphasize(how, color)
	}
	return nil
}

func (p *parser) action(f *Frame) error {
	t := p.next()
	if t.kind != ident {
		return t.errorf("expected an action or \"}\", found %s", t)
	}
	if p.scene.Mode == ModeSystem {
		return p.systemAction(t, f)
	}
	switch t.text {
	case "highlight", "mark", "unmark":
		return p.emphasize(emphasis(t.text), f)
	case "swap":
		a, err := p.cell()
		if err != nil {
			return err
		}
		if err := p.punct(","); err != nil {
			return err
		}
		b, err := p.cell()
		if err != nil {
			return err
		}
		if a.Structure != b.Structure {
			return t.errorf("swap needs two cells of the same structure")
		}
		if p.scene.Structures[a.Structure].Kind.ends() {
			return t.errorf("stack and queue elements cannot be changed in place")
		}
		if p.scene.isBucket(a) || p.scene.isBucket(b) {
			return t.errorf("buckets hold links, not values: use set to change them")
		}
		o := f.Order[a.Structure]
		o[a.Index], o[b.Index] = o[b.Index], o[a.Index]
		return nil
	case "set":
		return p.set(f)
	case "push", "pop":
		name, err := p.expect(ident, "the name of a stack, queue or heap")
		if err != nil {
			return err
		}
		a := p.scene.structure(name.text)
		if a < 0 || !p.scene.Structures[a].Kind.grows() {
			return name.errorf("no stack, queue or heap named %q", name.text)
		}
		if t.text == "pop" {
			if err := p.scene.pop(a); err != nil {
				return name.errorf("%v", err)
			}
			return nil
		}
		text, origin, err := p.source(f)
		if err != nil {
			return err
		}
		p.scene.push(a, text, origin)
		return nil
	case "insert":
		at := p.peek()
		c, err := p.cellWithin(1)
		if err != nil {
			return err
		}
		if p.scene.Structures[c.Structure].Kind != KindQueue {
			return at.errorf("insert works only on queues")
		}
		if c.Index < 0 {
			return at.errorf("cannot insert before the front; use index 0")
		}
		text, origin, err := p.source(f)
		if err != nil {
			return err
		}
		p.scene.insert(c, text, origin)
		return nil
	case "layout":
		return p.layout(t)
	case "new":
		p.placedAt = t
		if p.edgeAhead() {
			return p.newEdge()
		}
		a, _, err := p.nodeStructure()
		if err != nil {
			return err
		}
		if err := p.open(a); err != nil {
			return err
		}
		name, err := p.value()
		if err != nil {
			return err
		}
		if err := p.punct("}"); err != nil {
			return err
		}
		_, err = p.newNode(a, name, "=")
		return err
	case "remove":
		if p.edgeAhead() {
			a, i, err := p.edge()
			if err != nil {
				return err
			}
			p.scene.removeEdge(a, i)
			return nil
		}
		at := p.peek()
		c, err := p.cell()
		if err != nil {
			return err
		}
		if !p.scene.Structures[c.Structure].Kind.linked() {
			if p.scene.Structures[c.Structure].Kind != KindQueue {
				return at.errorf("only nodes, edges and queue elements can be removed")
			}
			if err := p.scene.takeOut(c); err != nil {
				return at.errorf("%v", err)
			}
			return nil
		}
		if p.scene.isBucket(c) {
			return at.errorf("buckets cannot be removed; empty one with \"= _\"")
		}
		if err := p.scene.removeNode(c); err != nil {
			return at.errorf("%v", err)
		}
		return nil
	case "tidy":
		a, name, err := p.nodeStructure()
		if err != nil {
			return err
		}
		if p.scene.Structures[a].Kind != KindList {
			return name.errorf("only lists need tidying")
		}
		p.scene.tidy(a)
		return nil
	case "move":
		name, err := p.expect(ident, "a pointer name")
		if err != nil {
			return err
		}
		ptr := p.scene.pointer(name.text)
		if ptr < 0 {
			return name.errorf("no pointer named %q", name.text)
		}
		c, err := p.target(f.Targets[ptr].Structure)
		if err != nil {
			return err
		}
		f.Targets[ptr] = c
		return nil
	}
	return t.errorf("unknown action %q (want highlight, mark, unmark, swap, set, move, push, pop, insert, new, remove, tidy or layout)", t.text)
}

// nodeStructure parses the name of a structure made of nodes.
func (p *parser) nodeStructure() (int, token, error) {
	name, err := p.expect(ident, "the name of a list, tree, graph or hash table")
	if err != nil {
		return 0, name, err
	}
	a := p.scene.structure(name.text)
	if a < 0 || !p.scene.Structures[a].Kind.linked() {
		return 0, name, name.errorf("no list, tree, graph or hash table named %q", name.text)
	}
	return a, name, nil
}

// link parses ".next = l{b}" or ".next = _" after a node.
func (p *parser) link(f *Frame, from Cell) error {
	p.next() // the dot
	name, err := p.expect(ident, "a link name")
	if err != nil {
		return err
	}
	kind := p.scene.Structures[from.Structure].Kind
	if !kind.linked() {
		return name.errorf("only nodes of lists, trees and hash tables have links")
	}
	if p.scene.isBucket(from) {
		return name.errorf("a bucket is itself a link: leave out \".%s\"", name.text)
	}
	field := slices.Index(linkNames[kind], name.text)
	if name.text == "" || field < 0 {
		return name.errorf("no link named %q here (lists and hash tables have next, trees have left and right, graphs have edges)", name.text)
	}
	return p.linkTo(f, from, field)
}

// linkTo parses "= l{b}" or "= _" after a link.
func (p *parser) linkTo(f *Frame, from Cell, field int) error {
	if err := p.punct("="); err != nil {
		return err
	}
	to := Cell{from.Structure, none}
	at := p.peek()
	if nothing, err := p.nothing(); err != nil {
		return err
	} else if !nothing {
		if p.peek().kind != ident {
			return at.errorf("expected a node or _, found %s", at)
		}
		var err error
		if to, err = p.cell(); err != nil {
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

// set parses "a[0] = 5", "a[0] = _", "a[0] = b[1]", "l{a}.next = l{b}" or "h[1] = h{a}" after the keyword.
func (p *parser) set(f *Frame) error {
	at := p.peek()
	if p.edgeAhead() {
		a, i, err := p.edge()
		if err != nil {
			return err
		}
		if err := p.punct("="); err != nil {
			return err
		}
		text, _, err := p.source(f)
		if err != nil {
			return err
		}
		f.Edges[a][i].Label = text
		return nil
	}
	dst, err := p.cell()
	if err != nil {
		return err
	}
	if p.isPunct(".") {
		return p.link(f, dst)
	}
	if p.scene.isBucket(dst) {
		return p.linkTo(f, dst, next)
	}
	if p.scene.Structures[dst.Structure].Kind.ends() {
		return at.errorf("stack and queue elements cannot be changed in place")
	}
	if err := p.punct("="); err != nil {
		return err
	}
	if p.scene.Structures[dst.Structure].Kind == KindArray && p.isWord("_") {
		p.next()
		p.scene.clear(dst)
		return nil
	}
	text, origin, err := p.source(f)
	if err != nil {
		return err
	}
	p.scene.write(dst, text, origin)
	return nil
}

// source parses a value, or a cell to copy one from. It returns the text and
// the element copied, or none.
func (p *parser) source(f *Frame) (string, int, error) {
	v := p.peek()
	if after := p.toks[min(p.pos+1, len(p.toks)-1)]; v.kind == ident && after.kind == punct && (after.text == "[" || after.text == "{") {
		src, err := p.cell()
		if err != nil {
			return "", none, err
		}
		if p.scene.isBucket(src) {
			return "", none, v.errorf("a bucket has no value to copy")
		}
		id := f.Order[src.Structure][src.Index]
		if p.scene.Empty[id] {
			return "", none, v.errorf("%s[%d] is empty, so there is nothing to copy", v.text, src.Index)
		}
		return p.scene.Values[id], id, nil
	}
	if !v.isValue() {
		return "", none, v.errorf("expected a value or a cell, found %s", v)
	}
	if _, err := p.filled(); err != nil {
		return "", none, err
	}
	return v.text, none, nil
}
