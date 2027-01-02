package koreograf

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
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

func (e *Error) at(o *Error) bool { return e.Line == o.Line && e.Col == o.Col }

// Errors are all the problems in a source, in the order they appear in it.
type Errors []*Error

// Error puts each problem on its own line.
func (e Errors) Error() string { return errors.Join(e.Unwrap()...).Error() }

// Unwrap lets errors.As find the first *Error.
func (e Errors) Unwrap() []error {
	out := make([]error, len(e))
	for i, one := range e {
		out[i] = one
	}
	return out
}

// In names the file that the problems are in.
func (e Errors) In(file string) error {
	out := make([]error, len(e))
	for i, one := range e {
		out[i] = fmt.Errorf("%s:%w", file, one)
	}
	return errors.Join(out...)
}

type kind int

const (
	eof     kind = iota
	invalid      // not a token; err says why
	newline      // a line break or ";", which the text says
	ident
	nothing // _ on its own
	number
	str
	punct   // one of = [ ] { } , : . --- and the symbols of lines
	comment // never among the tokens, but kept by the one that ends its line
)

type token struct {
	kind      kind
	text      string
	line, col int
	written   string // for text in quotes, with its quotes and escapes, which text has lost
	err       error  // if it is invalid

	comment *token // the one that a line break or eof comes right after, with its "#"
}

// errorf explains what is wrong at a token. If it is not even a token, that is
// what is wrong.
func (t token) errorf(format string, args ...any) error {
	if t.err != nil {
		return t.err
	}
	return &Error{t.line, t.col, fmt.Sprintf(format, args...)}
}

func (t token) String() string {
	switch t.kind {
	case eof:
		if t.text != "" { // another document follows
			return strconv.Quote(t.text)
		}
		return "end of file"
	case newline:
		return "end of line"
	}
	return strconv.Quote(t.text)
}

func (t token) isValue() bool { return t.kind == number || t.kind == str }

// isKey reports whether a token could name a node. In a hash table that is a key, which is data
// and so may be any value, and elsewhere it is a name.
func (t token) isKey() bool { return t.isValue() || t.kind == ident }

func isIdent(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

// lex reads the tokens of something that has no use for more than one error.
func lex(src string) ([]token, error) {
	toks := scan(src)
	for _, t := range toks {
		if t.kind == invalid {
			return nil, t.err
		}
	}
	return toks, nil
}

// scan splits a source into tokens, the last of which is eof. What is not a token
// becomes an invalid one.
func scan(src string) []token {
	rs := []rune(src)
	var toks []token
	line, lineStart := 1, 0
	var note *token // a comment whose line has not ended yet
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
			tok.kind, tok.text = newline, "\n"
			tok.comment, note = note, nil
			line, lineStart = line+1, i
		case r == ';':
			i++
			tok.kind, tok.text = newline, ";"
		case unicode.IsSpace(r):
			i++
			continue
		case r == '#':
			for i < len(rs) && rs[i] != '\n' {
				i++
			}
			tok.kind, tok.text = comment, strings.TrimSuffix(string(rs[start:i]), "\r")
			note = &tok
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
				i = min(i, len(rs))
				tok.fail(string(rs[start:i]), "unterminated string")
				break
			}
			i++
			s, err := strconv.Unquote(string(rs[start:i]))
			if err != nil {
				tok.fail(string(rs[start:i]), "invalid escape in string")
				break
			}
			tok.kind, tok.text, tok.written = str, s, string(rs[start:i])
		case strings.HasPrefix(string(rs[i:min(i+3, len(rs))]), separator):
			i += len(separator)
			tok.kind, tok.text = punct, separator
		case jointAt(rs[i:]) != "":
			tok.kind, tok.text = punct, jointAt(rs[i:])
			i += len(tok.text)
			if i < len(rs) && rs[i] == '>' { // one too many
				i++
				tok.fail(tok.text+">", "only a dashed or dotted line that goes one way can move, as in A -->> B or A ..>> B; found \"%s>\"", tok.text)
			}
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
			// ParseFloat also reads hexadecimal, as in 0x1p4.
			if _, err := strconv.ParseFloat(tok.text, 64); err != nil || strings.ContainsAny(tok.text, "xX") {
				tok.fail(tok.text, "invalid number %q", tok.text)
			}
		case isIdent(r):
			for i < len(rs) && isIdent(rs[i]) {
				i++
			}
			tok.kind, tok.text = ident, string(rs[start:i])
			if tok.text == "_" {
				tok.kind = nothing
			}
		default:
			i++
			tok.fail(string(r), "unexpected character %q", r)
		}
		toks = append(toks, tok)
	}
	return append(toks, token{kind: eof, line: line, col: len(rs) - lineStart + 1, comment: note})
}

// joints are the symbols of lines. One that begins another comes after it. A single
// "-" is not among them, as it may begin a number.
var joints = []string{"<-->", "<..>", "<->", "<=>", "-->>", "..>>", "-->", "..>", "--", "..", "->", "=>", "=="}

// jointAt returns the symbol of a line that a source continues with, or "".
func jointAt(rs []rune) string {
	next := string(rs[:min(4, len(rs))])
	for _, j := range joints {
		if strings.HasPrefix(next, j) {
			return j
		}
	}
	return ""
}

// isJoint reports whether a token draws a line. One with a ">" or "-" too many is still
// taken for a line, so that its own error is what gets reported.
func (t token) isJoint() bool {
	if t.kind == invalid {
		return t.text == separator || slices.Contains(joints, strings.TrimSuffix(t.text, ">"))
	}
	return t.is("-") || t.kind == punct && slices.Contains(joints, t.text)
}

// style sets how an edge is drawn from its symbol.
func (e *Edge) style(symbol string) {
	e.Both = strings.HasPrefix(symbol, "<")
	e.Directed = !e.Both && strings.HasSuffix(symbol, ">")
	e.Moves = strings.HasSuffix(symbol, ">>")
	switch {
	case strings.Contains(symbol, "="):
		e.Style = Thick
	case strings.Contains(symbol, "--"):
		e.Style = Dashed
	case strings.Contains(symbol, ".."):
		e.Style = Dotted
	}
}

// fail makes a token invalid.
func (t *token) fail(text, format string, args ...any) {
	t.err = t.errorf(format, args...)
	t.kind, t.text = invalid, text
}

// parser builds a scene from the syntax tree that its reader makes. See syntax.go.
type parser struct {
	reader
	scene *Scene

	placer   placer
	placedAt token   // what to blame if a layout fails
	mapped   []named // nodes named by layouts, which may be created later
	grouped  []token // the names of groups, to blame if something else ends up in one
	early    []token // messages inspected in this step before being sent
	written  []int   // elements that this step has put somewhere, which it cannot also copy

	declared *start // how things were before the first scenario

	errs   Errors
	doubts map[string]bool // see unless
}

type named struct {
	structure int
	name      token
}

// Parse compiles notation source into a Drawing. If it cannot, the error is an
// Errors, with the first problem in each statement or action of every document.
func Parse(src string) (*Drawing, error) {
	documents, errs := split(scan(src))
	d := &Drawing{}
	for _, toks := range documents {
		s, bad := parseDocument(toks)
		d.Documents = append(d.Documents, s)
		errs = append(errs, bad...)
	}
	if len(errs) > 0 {
		errs.sort()
		return nil, errs
	}
	return d, nil
}

// ParseDocument compiles one document of a source, where the first is 0, whatever is wrong with the
// others. Its Errors count lines from the start of that document. If there is no such document, the
// error is not an Errors.
func ParseDocument(src string, n int) (*Drawing, error) {
	documents, misplaced := split(scan(src))
	if n < 0 || n >= len(documents) {
		if len(documents) == 1 {
			return nil, fmt.Errorf("there is no document %d, only document 0", n)
		}
		return nil, fmt.Errorf("there is no document %d, only 0 to %d", n, len(documents)-1)
	}
	// What is wrong with a separator counts as part of the document it ends, or of the next if that
	// begins on the same line.
	before := linesBefore(documents, n)
	s, errs := parseDocument(documents[n])
	for _, e := range misplaced {
		if e.Line > before && (n+1 == len(documents) || e.Line <= linesBefore(documents, n+1)) {
			errs = append(errs, e)
		}
	}
	if len(errs) == 0 {
		return &Drawing{Documents: []*Scene{s}}, nil
	}
	errs.sort()
	for i, e := range errs {
		errs[i] = &Error{e.Line - before, e.Col, e.Msg}
	}
	return nil, errs
}

// linesBefore counts the lines of a file before a document, which starts on the line after its
// separator, unless something is wrongly beside that.
func linesBefore(documents [][]token, n int) int {
	first := documents[n][0]
	switch {
	case n == 0:
		return 0
	case first.kind == newline:
		return first.line
	}
	return first.line - 1
}

func (e Errors) sort() {
	slices.SortStableFunc(e, func(a, b *Error) int { return cmp.Or(a.Line-b.Line, a.Col-b.Col) })
}

// separator goes between two documents, on a line of its own.
const separator = "---"

// split gives each document its own tokens, the last of which is eof. So nothing in one, such as a
// missing bracket, can affect how the next is read.
func split(toks []token) (documents [][]token, errs Errors) {
	start := 0
	for i, t := range toks {
		if !t.is(separator) {
			continue
		}
		if i > 0 && !toks[i-1].endsLine() {
			toks[i].fail(t.text, "%q separates documents, so it goes on a line of its own; a dashed line is -- or -->", t.text)
			continue
		}
		documents = append(documents, append(slices.Clone(toks[start:i]), token{kind: eof, text: t.text, line: t.line, col: t.col}))
		start = i + 1
		if after := toks[start]; !after.endsLine() {
			errs = append(errs, after.errorf("%q goes on a line of its own, found %q", t.text, after.text).(*Error))
			for !after.startsDocument() && !toks[start].endsLine() {
				start++
			}
		} else if after.comment != nil {
			errs = append(errs, after.comment.errorf("%q goes on a line of its own: move the comment to another line", t.text).(*Error))
		}
	}
	return append(documents, toks[start:]), errs
}

// endsLine reports whether a token is a real line break, and not a ";", or the end of the file.
func (t token) endsLine() bool { return t.kind == eof || t.kind == newline && t.text != ";" }

func (t token) startsDocument() bool {
	return t.kind == ident && slices.Contains(modes, Mode(t.text))
}

// parseDocument builds the scene of one document, or lists what is wrong with it.
func parseDocument(toks []token) (*Scene, Errors) {
	p, tree, err := read(toks)
	if err != nil {
		return nil, Errors{err.(*Error)}
	}
	build := p.algorithmStatement
	switch p.scene.Mode {
	case ModeSystem:
		build = p.systemStatement
	case ModeFlowchart:
		build = p.flowchartStatement
	}
	for _, s := range tree {
		p.finish(s, build(s))
	}
	if len(p.scene.Frames) == 1 {
		p.report(p.settle())
	}
	for _, m := range p.mapped {
		st := p.scene.Structures[m.structure]
		if slices.Contains(st.Nodes, m.name.text) {
			continue
		}
		if p.scene.Mode != ModeAlgorithm {
			p.report(p.unknown(m.name))
		} else {
			p.report(p.unlessPart(m.name.errorf("%s has no node called %s", st.Name, m.name), st.Name))
		}
	}
	if len(p.errs) == 0 {
		switch {
		case p.scene.Mode == ModeSystem && len(p.scene.Structures[0].Nodes) == 0:
			p.report(p.peek().errorf("nothing to draw: declare a component first, as in API: service"))
		case p.scene.Mode == ModeFlowchart && len(p.scene.Structures[0].Nodes) == 0:
			p.report(p.peek().errorf("nothing to draw: declare a box first, as in Start: terminal"))
		case len(p.scene.Structures) == 0:
			p.report(p.peek().errorf("nothing to draw: declare a structure first, as in a: array = [1, 2]"))
		default:
			if p.report(p.apart()); len(p.errs) == 0 {
				return p.scene, nil
			}
		}
	}
	return nil, p.errs
}

// read makes the syntax tree of a document. The error is for one whose type of
// drawing is not known, so that nothing else can be. Any others are in the tree,
// except for one on the first line, which is reported. Even with an error, the parser has the comments.
func read(toks []token) (*parser, []statement, error) {
	p := &parser{reader: reader{toks: toks}}
	p.skipNewlines()
	start := p.pos
	t := p.next()
	if !t.startsDocument() {
		return p, nil, t.errorf("start with the type of drawing, as in: algorithm \"My title\", system \"My title\" or flowchart \"My title\"; found %s", t)
	}
	title := ""
	if p.peek().kind == str {
		title = p.next().text
	}
	p.mode = Mode(t.text)
	p.scene = newScene(p.mode, title)
	if bad := p.endOfLine(); bad != nil {
		p.report(bad)
		p.recover(start, bad)
	}
	read := p.readAlgorithmStatement
	switch p.mode {
	case ModeSystem, ModeFlowchart:
		read = p.readSystemStatement
		if p.mode == ModeFlowchart {
			read = p.readFlowchartStatement
		}
		p.placer.set(p.scene.addSystem(), topToBottom)
		p.placedAt = t
	default:
		for i, t := range p.toks {
			if t.kind == punct && strings.HasPrefix(t.text, "<") {
				p.toks[i].fail(t.text, "%s is only for a system: use -> or -", t.text)
			}
		}
	}
	return p, p.readStatements(read), nil
}

// settle lays out graphs once everything in the newest frame is known.
func (p *parser) settle() error {
	err := p.placer.settle(p.scene)
	if err == nil {
		return nil
	}
	on := []string{layouts, parts}
	for _, st := range p.scene.Structures {
		if st.Kind == KindGraph {
			on = append(on, membersOf+st.Name)
		}
	}
	err = p.unless(p.placedAt.errorf("%v", err), on...)
	p.doubt(layouts) // it would fail again after every step
	return err
}

// errCut means that the syntax tree goes no further, because the reader found an
// error there. The statement says which.
var errCut = errors.New("the source could not be read past here")

// errFollows stands for an error that may only follow from an earlier one.
var errFollows = errors.New("this may be right once an earlier error is corrected")

// outcome picks what to report about a statement: what it means comes first,
// because the reader stopped after everything that was checked.
func (s statement) outcome(err error) error {
	if err != nil && err != errCut && err != errFollows {
		return err
	}
	if s.bad == nil {
		for _, t := range s.toks {
			if t.kind == invalid { // always wrong, whatever it was meant to be
				return t.err
			}
		}
	}
	return s.bad
}

func (p *parser) report(err error) {
	if err != nil && err != errFollows {
		p.errs = append(p.errs, err.(*Error))
	}
}

// What an error can leave in doubt. The first two go before a name.
const (
	aName     = "the name "     // what it stands for
	membersOf = "the parts of " // the nodes, edges or number of elements in a structure
	names     = "all names"
	parts     = "the parts of everything"
	homes     = "whether there are nodes to point at"
	links     = "links and pointers"
	emptiness = "empty cells"
	layouts   = "layouts"
	lines     = "lines"
	sends     = "sent messages"
	windows   = "open inspectors"
	visits    = "the box being visited"
)

func (p *parser) doubt(things ...string) {
	if p.doubts == nil {
		p.doubts = map[string]bool{}
	}
	for _, thing := range things {
		p.doubts[thing] = true
	}
}

// unless returns err, unless it depends on something that an earlier error left in
// doubt. Then it may only follow from that error, and should not be reported.
func (p *parser) unless(err error, dependsOn ...string) error {
	for _, thing := range dependsOn {
		if p.doubts[thing] {
			return errFollows
		}
	}
	return err
}

// unlessName is unless for an error that depends on how a name was declared.
func (p *parser) unlessName(err error, name string) error {
	return p.unless(err, names, aName+name)
}

// unlessPart is unless for one that depends on what is in a structure by now.
func (p *parser) unlessPart(err error, name string) error {
	return p.unless(err, parts, aName+name, membersOf+name)
}

// finish reports what was wrong with a statement outside the steps, and notes what
// that leaves in doubt.
func (p *parser) finish(s statement, err error) {
	p.report(s.outcome(err))
	if err == nil && s.bad == nil {
		return
	}
	switch s.body.(type) {
	case *stepSyntax, *scenarioSyntax:
		return
	case *layoutSyntax, *arrangement:
		p.doubt(layouts)
		return
	case *markSyntax, *emphasisSyntax:
		return
	}
	if p.scene.Mode != ModeAlgorithm {
		p.doubt(lines, membersOf+p.scene.Structures[0].Name)
	}
	if s.first.kind != ident {
		p.doubt(names)
	}
	p.doubt(homes)
	for _, t := range s.toks {
		p.doubt(aName+t.text, membersOf+t.text)
	}
	if s.body == nil { // perhaps a step
		p.doubt(links, emptiness, layouts, sends, windows, visits)
	}
}

// finishAction does the same for an action.
func (p *parser) finishAction(s statement, err error) {
	p.report(s.outcome(err))
	if err == nil && s.bad == nil {
		return
	}
	switch s.first.text {
	case "highlight", "mark", "unmark", "tidy":
	case "visit": // see parser.visit
	case "layout":
		p.doubt(layouts)
	case "swap", "set", "point":
		p.doubt(links, emptiness)
	case "send":
		p.doubt(sends)
	case "inspect", "close":
		p.doubt(windows)
	default: // one that adds or removes something, or is misspelled
		p.doubt(links, emptiness, layouts, sends, windows, visits)
		if len(s.toks) < 2 || s.toks[1].kind != ident {
			p.doubt(parts)
		}
		changed := s.toks
		if slices.Contains(actions, s.first.text) { // only the structure it names first
			changed = s.toks[:min(2, len(s.toks))]
		}
		for _, t := range changed {
			p.doubt(membersOf + t.text)
		}
	}
}

// start is what each scenario starts from, besides the first frame.
type start struct {
	layouts  map[int]Layout
	placedAt token
	doubts   map[string]bool
}

// scenario goes back to how everything was declared. That also settles any doubts since then.
func (p *parser) scenario(s *scenarioSyntax) error {
	if p.declared == nil {
		if len(p.scene.Frames) == 1 {
			p.report(p.settle())
		}
		p.declared = &start{maps.Clone(p.placer.layouts), p.placedAt, maps.Clone(p.doubts)}
	} else {
		p.placer = placer{layouts: maps.Clone(p.declared.layouts), pending: map[int]bool{}}
		p.placedAt, p.doubts = p.declared.placedAt, maps.Clone(p.declared.doubts)
	}
	p.scene.addScenario(s.name.text)
	if s.name.found() && strings.TrimSpace(s.name.text) == "" {
		return s.name.errorf("a scenario needs a name, which is shown under the title")
	}
	return nil
}

// step adds a step. act does what one of its actions says.
func (p *parser) step(s *stepSyntax, act func(statement, *Frame) error) error {
	if len(p.scene.Frames) == 1 {
		p.report(p.settle())
	}
	f := p.scene.addFrame(s.caption.text)
	p.written = nil
	for _, a := range s.actions {
		p.finishAction(a, act(a, f))
	}
	if !s.closed {
		p.doubt(sends, visits) // the rest may have been cut off
	}
	p.allSent()
	p.report(p.settle())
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

// emphasizeAll changes how cells and edges look. No color means teal.
func (f *Frame) emphasizeAll(how emphasis, color token, cells []Cell, edges []*EdgeState) {
	c := Teal
	if color.found() {
		c = Color(color.text)
	}
	for _, cell := range cells {
		f.emphasize(how, c, cell)
	}
	for _, e := range edges {
		e.emphasize(how, c)
	}
}
