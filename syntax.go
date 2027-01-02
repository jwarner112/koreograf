package koreograf

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// reader reads tokens and checks only that they are well formed, as the files in
// grammar describe. What they mean is up to the parser.
type reader struct {
	toks  []token
	pos   int
	mode  Mode
	began bool // whether there has been a step or a scenario, after which nothing can be declared

	scenarios bool // whether there has been a scenario
	loose     bool // whether there has been a step before any scenario
	braced    bool // whether the last scenario had a "{", which was reported
}

// first is what a declaration has to come before.
func (r *reader) first() string {
	if r.scenarios {
		return "the first scenario: scenarios share everything that is declared"
	}
	return "the first step"
}

// found reports whether the reader got as far as this token. The zero token
// stands for one that is missing, because it was left out or something before it
// is wrong.
func (t token) found() bool { return t.line > 0 }

func (r *reader) peek() token { return r.toks[r.pos] }

func (r *reader) next() token {
	t := r.toks[r.pos]
	if t.kind != eof {
		r.pos++
	}
	return t
}

// comments returns every comment in the document, in order, whatever is wrong with the rest of it.
func (r *reader) comments() []token { return commentsIn(r.toks) }

func commentsIn(toks []token) (all []token) {
	for _, t := range toks {
		if t.comment != nil {
			all = append(all, *t.comment)
		}
	}
	return all
}

// commentsAbove returns the comments on the lines right above the token at start, if it begins its line.
// A blank line ends them.
func (r *reader) commentsAbove(start int) []token {
	first := start
	for first > 1 && r.toks[first-1].comment != nil && r.toks[first-2].endsLine() {
		first--
	}
	return commentsIn(r.toks[first:start])
}

// commentsOn returns the comments about a statement or action that began at start and has just been read: those
// right above it, those between its lines, and the one after it. Those in a step are about its actions instead, except
// beside its caption.
func (r *reader) commentsOn(s statement, start int) []token {
	all := r.commentsAbove(start)
	if step, ok := s.body.(*stepSyntax); !ok {
		all = append(all, commentsIn(r.toks[start:r.pos])...)
	} else {
		if step.comment != nil {
			all = append(all, *step.comment)
		}
		if !step.closed {
			return all // the next comment is not after it
		}
	}
	return append(all, commentsIn(r.toks[r.pos:r.pos+1])...)
}

func (r *reader) skipNewlines() {
	for r.peek().kind == newline {
		r.pos++
	}
}

func (r *reader) expect(k kind, what string) (token, error) {
	t := r.next()
	if k == ident && t.kind == nothing {
		return t, t.errorf("expected %s, found %s, which means that nothing is there", what, t)
	}
	if t.kind != k {
		return t, t.errorf("expected %s, found %s", what, t)
	}
	return t, nil
}

func (r *reader) punct(s string) error {
	t := r.next()
	if t.kind != punct || t.text != s {
		return t.errorf("expected %q, found %s", s, t)
	}
	return nil
}

func (r *reader) isPunct(s string) bool {
	t := r.peek()
	return t.kind == punct && t.text == s
}

func (r *reader) endOfLine() error {
	if end := r.peek(); end.kind != newline && end.kind != eof {
		return end.leftOver(false)
	}
	return nil
}

// skipBreaks skips real line breaks, which a list may have between its items.
func (r *reader) skipBreaks() error {
	for r.peek().kind == newline {
		if t := r.next(); t.text == ";" {
			return t.errorf("separate the items of a list with \",\", not \";\"")
		}
	}
	return nil
}

// comma reads a "," in a list without brackets, which may go on in the next line.
func (r *reader) comma() error {
	comma := r.peek()
	if err := r.punct(","); err != nil {
		return err
	}
	after := r.pos
	for r.lineBreak() {
		r.next()
	}
	if t := r.peek(); r.pos > after && (t.is("}") || t.kind == eof || r.startsAnew()) {
		r.pos = after
		return comma.errorf("expected more after this \",\": write it on the next line, or remove the \",\"")
	}
	return nil
}

// unmarksAll reports whether an unmark names nothing, and so clears every mark.
func (r *reader) unmarksAll(how emphasis) bool {
	t := r.peek()
	return how == unmark && (t.kind == newline || t.kind == eof || t.is("}"))
}

// lineBreak reports whether a real line break is next, and not a ";".
func (r *reader) lineBreak() bool { return r.peek().kind == newline && r.peek().text != ";" }

// startsAnew reports whether a new action or step is next, rather than more of a list. Words
// are not reserved, so a part may be called mark, and even be followed by a color.
func (r *reader) startsAnew() bool {
	if r.atStep() {
		return true
	}
	t, after := r.peek(), r.toks[min(r.pos+1, len(r.toks)-1)]
	return t.kind == ident && slices.Contains(actions, t.text) &&
		(after.kind == str || after.kind == ident && !slices.Contains(colors, Color(after.text)))
}

// goesOn reports whether the statement that began at start continues after the line break that is next.
func (r *reader) goesOn(start int) bool {
	if !r.lineBreak() || !r.toks[r.pos-1].is(",") || !slices.Contains([]string{"highlight", "mark", "unmark", "swap"}, r.toks[start].text) {
		return false
	}
	at := r.pos
	defer func() { r.pos = at }()
	for r.lineBreak() {
		r.next()
	}
	return !r.startsAnew()
}

// list parses "[item, item]", or "{item, item}" if open is a brace. In case of the other
// bracket, other says why it is the wrong one.
func (r *reader) list(open, other string, allowEmpty bool, item func() error) error {
	end := map[string]string{"[": "]", "{": "}"}[open]
	if t := r.peek(); (t.is("[") || t.is("{")) && !t.is(open) {
		return t.errorf("%s", other)
	}
	if err := r.punct(open); err != nil {
		return err
	}
	if err := r.skipBreaks(); err != nil {
		return err
	}
	if allowEmpty && r.isPunct(end) {
		r.next()
		return nil
	}
	for {
		if err := r.skipBreaks(); err != nil {
			return err
		}
		if err := item(); err != nil {
			return err
		}
		if err := r.skipBreaks(); err != nil {
			return err
		}
		if !r.isPunct(",") {
			return r.punct(end)
		}
		r.next()
		if closed, err := r.closesAfterComma(end); closed || err != nil {
			return err
		}
	}
}

// closesAfterComma reads the bracket that ends a list whose last item has a "," too, which it may if the bracket is
// on a later line.
func (r *reader) closesAfterComma(end string) (bool, error) {
	if !r.lineBreak() {
		return false, nil
	}
	if err := r.skipBreaks(); err != nil || !r.isPunct(end) {
		return false, err
	}
	r.next()
	return true, nil
}

// value reads a number, or text in quotes.
func (r *reader) value() (token, error) {
	t := r.next()
	switch {
	case t.isValue():
		return t, nil
	case t.kind == nothing:
		return t, t.notEmpty()
	case t.kind == ident:
		return t, t.errorf("text goes in quotes: write %q, not %s", t.text, t.text)
	}
	return t, t.errorf("expected a number, or text in quotes, found %s", t)
}

func (t token) notEmpty() error {
	return t.errorf("only arrays have empty cells: write \"\" to leave this blank, or \"_\" for an underscore")
}

// hyphenated returns a name with hyphens in it, such as order-api, if the next tokens go on that way right
// after first. It is empty if they do not. The end is the token after it.
func (r *reader) hyphenated(first token) (name string, end int) {
	name, end = first.text, r.pos
	last := first
	for end+1 < len(r.toks) {
		hyphen, part := r.toks[end], r.toks[end+1]
		if !hyphen.is("-") || !hyphen.touches(last) || !part.touches(hyphen) || part.kind != ident && part.kind != number {
			break
		}
		name, last, end = name+"-"+part.text, part, end+2
	}
	if end == r.pos {
		return "", end
	}
	return name, end
}

// touches reports whether t comes right after another token, without a space.
func (t token) touches(before token) bool {
	return t.line == before.line && t.col == before.col+utf8.RuneCountInString(before.text)
}

// hyphenDeclared rejects a declaration such as order-api: service, which looks like a line from order to api
// until the type of thing.
func (r *reader) hyphenDeclared(first token, types []string) error {
	name, end := r.hyphenated(first)
	if name == "" {
		return nil
	}
	if r.toks[end].kind == str {
		end++ // a label
	}
	if end+1 < len(r.toks) && r.toks[end].is(":") && r.toks[end+1].kind == ident && slices.Contains(types, r.toks[end+1].text) {
		return r.noHyphens(first, name)
	}
	return nil
}

// noHyphens explains a name with hyphens, whose first part has just been read. From here on it is read as one name,
// so that using it does not cause more errors.
func (r *reader) noHyphens(first token, name string) error {
	better := strings.ReplaceAll(name, "-", "_")
	err := first.errorf("a name cannot contain hyphens: write %s, not %s", better, name)
	all := *r
	toks := slices.Clone(r.toks[:r.pos-1])
	for i := r.pos - 1; i < len(r.toks); {
		t := r.toks[i]
		all.pos = i + 1
		if found, end := all.hyphenated(t); found == name && t.kind == ident {
			t.text, i = better, end
		} else {
			i++
		}
		toks = append(toks, t)
	}
	r.toks = toks
	return err
}

// nodeName reads the name of a node or component.
func (r *reader) nodeName() (token, error) {
	t := r.next()
	if t.kind != ident {
		return t, t.notName()
	}
	return t, nil
}

// notName explains what is wrong with a token where a node's name should be.
func (t token) notName() error {
	switch t.kind {
	case nothing:
		return t.errorf("_ means that nothing is there, so it cannot be a name")
	case number:
		return t.errorf("a name starts with a letter, as in n1; found %s", t)
	case str:
		return t.errorf("a name is one word without quotes, as in n1; found %s", t)
	}
	return t.errorf("expected the name of a node, found %s", t)
}

// isWord reports whether the next token is this bare word, such as nil, and
// not a cell like nil[0].
func (r *reader) isWord(word string) bool {
	t := r.peek()
	if t.kind != ident || t.text != word {
		return false
	}
	after := r.toks[r.pos+1] // eof always follows
	return after.kind != punct || after.text != "[" && after.text != "{"
}

// leftOver explains a token where a statement should have ended.
func (t token) leftOver(inStep bool) error {
	if inStep {
		return t.errorf("expected end of line or \"}\", found %s", t)
	}
	return t.errorf("expected end of line, found %s", t)
}

// isWord reports whether a token is a certain word, without quotes.
func (t token) isWord(word string) bool { return t.kind == ident && t.text == word }

// atTo reports whether "to" is next, as in from A to B, which is how a step names a line.
func (r *reader) atTo() bool { return r.peek().isWord("to") }

// arrowInStep explains a symbol that draws a line, where a line is only named.
func (t token) arrowInStep(example string) error {
	return t.errorf("arrows only draw lines: name one with \"from\" and \"to\", as in %s; found %s", example, t)
}

// color reads the color that may end a mark. Without one, the token is not found.
func (r *reader) color(how emphasis) (token, error) {
	t := r.peek()
	if t.kind != ident {
		return token{}, nil
	}
	if !slices.Contains(colors, Color(t.text)) {
		return token{}, t.errorf("unknown color %q (want teal, red, blue, purple or black)", t.text)
	}
	if how != mark {
		return token{}, t.errorf("only mark takes a color, not %s", how)
	}
	return r.next(), nil
}

// arrangement is a layout as written. Only the fields for its kind are filled.
type arrangement struct {
	kind   token
	from   token   // where layers start
	cells  []token // of a map: names, dots and line breaks
	places []place // of at
}

type place struct{ name, column, row token }

// readArrangement reads "circle", "force", "layers from A", "map {...}" or
// "at {A: 0 0, ...}". With an error, it also returns what came before it.
func (r *reader) readArrangement() (l arrangement, err error) {
	if l.kind, err = r.expect(ident, "a layout"); err != nil {
		return l, err
	}
	switch l.kind.text {
	case "circle", "force":
		return l, nil
	case "layers":
		if t := r.next(); t.kind != ident || t.text != "from" {
			return l, t.errorf("expected \"from\" and a node, found %s", t)
		}
		from, err := r.nodeName()
		return l, into(&l.from, from, err)
	case "map":
		if err := r.punct("{"); err != nil {
			return l, err
		}
		start := r.pos
		for !r.isPunct("}") {
			if t := r.next(); t.kind == eof {
				return l, t.errorf("expected \"}\" at the end of the map")
			}
		}
		l.cells = r.toks[start:r.pos]
		r.next()
		for i, t := range l.cells {
			if t.kind != newline && t.kind != ident && !t.is(".") && !t.is("..") {
				l.cells = l.cells[:i]
				return l, t.notOnMap()
			}
		}
		return l, nil
	case "at":
		err := r.list("{", "names go in braces, as in at {A: 0 0}", false, func() (err error) {
			var at place
			if at.name, err = r.nodeName(); err != nil {
				return err
			}
			if err = r.punct(":"); err != nil {
				return err
			}
			for _, t := range []*token{&at.column, &at.row} {
				if *t, err = r.expect(number, "a column and a row"); err != nil {
					return err
				}
			}
			l.places = append(l.places, at)
			return nil
		})
		return l, err
	}
	return l, l.kind.errorf("unknown layout %q (want map, at, circle, layers or force)", l.kind.text)
}

// statement is one statement, or one action in a step.
//
// The reader stops at the first error in it, and goes on with the next. It is then
// only partly filled, so that anything wrong before the error is still found first.
// Tokens that the reader did not reach are not found().
type statement struct {
	first token
	body  any     // a pointer to one of the mode's types, or nil
	bad   error   // what stopped the reader here, or nil
	toks  []token // all of it, but for a step only what is wrong after it

	comments []token // those about it: see commentsOn. reader.comments has the others too
}

// scenarioSyntax is scenario "It works". The steps after it belong to it.
type scenarioSyntax struct{ name token }

type stepSyntax struct {
	caption token
	actions []statement
	closed  bool
	comment *token // beside the caption
}

// readStatements reads everything after the mode line. read is for what follows
// the first token of a statement.
func (r *reader) readStatements(read func(token) (any, error)) []statement {
	var all []statement
	add := func(s statement, start int) {
		s.comments = r.commentsOn(s, start)
		all = append(all, s)
	}
	broken := false // whether something was wrong in the statement before
	for {
		r.skipNewlines()
		start := r.pos
		began := start
		t := r.next()
		if t.kind == eof {
			return all
		}
		s := statement{first: t}
		s.body, s.bad = read(t)
		body, step := s.body.(*stepSyntax)
		_, scenario := s.body.(*scenarioSyntax)
		if s.bad != nil && (broken && r.strayed(start) || r.braced && t.is("}")) {
			r.recover(start, s.bad)
			s.bad, s.toks = errFollows, r.toks[start:r.pos]
			add(s, began)
			continue
		}
		broken = step && slices.ContainsFunc(body.actions, func(a statement) bool { return a.bad != nil })
		r.began = r.began || step || scenario
		r.loose = r.loose || step && !r.scenarios
		r.scenarios = r.scenarios || scenario
		if s.bad == nil && (!step || body.closed) {
			s.bad = r.endOfLine()
		}
		broken = broken || s.bad != nil
		if step && r.atStep() { // read it, even if it should not be here
			add(s, began)
			continue
		}
		if s.bad != nil {
			if step {
				start = r.pos // its actions have been read
			}
			r.recover(start, s.bad)
		}
		if !step || s.bad != nil {
			s.toks = r.toks[start:r.pos]
		}
		add(s, began)
	}
}

// readScenario reads "It works". It is a heading, so there is nothing more to it.
func (r *reader) readScenario(keyword token) (any, error) {
	s := &scenarioSyntax{}
	r.braced = false
	name, err := r.expect(str, "a quoted name for the scenario")
	if err != nil {
		return s, err
	}
	s.name = name
	if t := r.peek(); t.is("{") {
		r.braced = true
		return s, t.errorf("a scenario is a heading, without braces: the steps after it belong to it, up to the next scenario")
	}
	if r.loose {
		r.loose = false // once is enough
		return s, keyword.errorf("if there are scenarios, every step belongs to one: put a scenario before the first step too")
	}
	return s, nil
}

// atStep reports whether a new step or scenario is next, which cannot be inside another. A string and
// then a colon would label something that is called step.
func (r *reader) atStep() bool {
	if !r.isWord("step") && !r.isWord("scenario") {
		return false
	}
	caption := r.toks[r.pos+1]
	return caption.kind == str && !r.toks[r.pos+2].is(":") || caption.isOpenString()
}

// declares reports whether the name that has just been read is that of something new, which a
// colon follows. There may be a label before it.
func (r *reader) declares() bool {
	return r.isPunct(":") || r.peek().kind == str && r.toks[r.pos+1].is(":")
}

// strayed reports whether a bad statement looks like the rest of a broken one: a
// "}", or an action or a symbol after a step.
func (r *reader) strayed(start int) bool {
	t := r.toks[start]
	return t.is("}") || r.began && (t.kind == punct || t.kind == ident && slices.Contains(actions, t.text))
}

var actions = strings.Fields("highlight mark unmark swap set point push pop insert new remove tidy layout send inspect close visit")

func (t token) isOpenString() bool { return t.kind == invalid && strings.HasPrefix(t.text, "\"") }

// failedAt finds the token that an error is about, if the reader has just passed
// it, and otherwise the next.
func (r *reader) failedAt(start int, err error) int {
	e := err.(*Error)
	if last := r.pos - 1; last >= start && r.toks[last].line == e.Line && r.toks[last].col == e.Col {
		return last
	}
	return r.pos
}

// recover skips the rest of a bad statement that began at start. It may span
// lines, so it ends where its brackets are closed. If they never are, or not before
// the next step, it ends with its line.
func (r *reader) recover(start int, err error) {
	from, depth := r.failedAt(start, err), 0
	for r.pos = start; r.peek().kind != eof; r.pos++ {
		switch t := r.peek(); {
		case t.is("[") || t.is("{"):
			depth++
		case t.is("]") || t.is("}"):
			depth = max(0, depth-1)
		case t.kind == newline && r.pos >= from && depth == 0 && !r.goesOn(start):
			return
		}
		if r.pos > start && r.toks[r.pos-1].kind == newline && r.atStep() {
			if r.pos <= from {
				return // the reader had gone into the step
			}
			depth = 1
			break
		}
	}
	if depth == 0 {
		return // at the end of the file
	}
	for r.pos = from; r.peek().kind != newline && r.peek().kind != eof; r.pos++ {
	}
}

// recoverAction skips the rest of a bad action that began at start, up to the end
// of its line or of the step. Only a layout may span lines, or a list after a comma. A "}" ends
// the step only at the end of a line, since it may belong to the action.
func (r *reader) recoverAction(start int, err error) {
	from, depth := r.failedAt(start, err), 0
	spans := r.toks[start].text == "layout"
	for r.pos = start; r.peek().kind != eof; r.pos++ {
		switch t := r.peek(); {
		case r.pos >= from && t.kind == newline && (depth == 0 || !spans) && !r.goesOn(start):
			return
		case r.pos >= from && t.is("}") && depth == 0:
			if after := r.toks[r.pos+1]; after.kind == newline || after.kind == eof {
				return
			}
		case t.is("[") || t.is("{"):
			depth++
		case t.is("]") || t.is("}"):
			depth = max(0, depth-1)
		}
	}
	if spans { // its bracket was never closed
		for r.pos = from; r.peek().kind != newline && r.peek().kind != eof; r.pos++ {
		}
	}
}

// readStep reads "caption" { action; action }. read is for what follows an
// action's first token. The error is for the step itself: each action has its own.
// Without a caption or a "{", it is not taken to be a step.
func (r *reader) readStep(read func(token) (any, error)) (any, error) {
	s := &stepSyntax{}
	bad := r.readCaption(s)
	if bad != nil && !s.caption.found() && !r.toks[r.pos-1].is("{") {
		return nil, bad
	}
	s.comment = r.peek().comment
	for {
		r.skipNewlines()
		if r.isPunct("}") {
			r.next()
			s.closed = true
			return s, bad
		}
		if t := r.peek(); t.kind == eof || r.atStep() {
			// An action with a bracket missing may have taken the one that closes the step.
			if bad == nil && !slices.ContainsFunc(s.actions, func(a statement) bool { return a.bad != nil }) {
				bad = t.errorf("expected an action or \"}\", found %s", t)
			}
			return s, bad
		}
		start := r.pos
		a := statement{first: r.next()}
		if a.first.kind != ident {
			a.bad = a.first.errorf("expected an action or \"}\", found %s", a.first)
		} else if a.body, a.bad = read(a.first); a.bad == nil {
			if end := r.peek(); end.kind != newline && !r.isPunct("}") {
				a.bad = end.leftOver(true)
			}
		}
		if a.bad != nil {
			r.recoverAction(start, a.bad)
		}
		a.toks = r.toks[start:r.pos]
		a.comments = r.commentsOn(a, start)
		if a.bad != nil && bad != nil && a.bad.(*Error).at(bad.(*Error)) {
			continue // the step's own error says enough
		}
		s.actions = append(s.actions, a)
	}
}

// readCaption reads what comes before a step's actions. If something is wrong
// there, it goes on to where the actions should be.
func (r *reader) readCaption(s *stepSyntax) error {
	start := r.pos
	caption, err := r.expect(str, "a quoted step caption")
	if err == nil {
		s.caption = caption
		open := r.peek()
		if r.isPunct("{") {
			r.next()
			return nil
		}
		return open.errorf("expected %q, found %s", "{", open)
	}
	for r.pos = start; r.peek().kind != newline && r.peek().kind != eof; r.pos++ {
		if r.isPunct("{") {
			for r.isPunct("{") {
				r.next()
			}
			return err
		}
	}
	return err
}
