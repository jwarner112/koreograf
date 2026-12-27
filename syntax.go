package koreograf

import "slices"

// reader reads tokens and checks only that they are well formed, as the files in
// grammar describe. What they mean is up to the parser.
type reader struct {
	toks []token
	pos  int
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

func (r *reader) skipNewlines() {
	for r.peek().kind == newline {
		r.pos++
	}
}

func (r *reader) expect(k kind, what string) (token, error) {
	t := r.next()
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
		return end.errorf("expected end of line, found %s", end)
	}
	return nil
}

// list parses "[item, item]".
func (r *reader) list(allowEmpty bool, item func() error) error {
	if err := r.punct("["); err != nil {
		return err
	}
	r.skipNewlines()
	if allowEmpty && r.isPunct("]") {
		r.next()
		return nil
	}
	for {
		r.skipNewlines()
		if err := item(); err != nil {
			return err
		}
		r.skipNewlines()
		if !r.isPunct(",") {
			return r.punct("]")
		}
		r.next()
	}
}

func (r *reader) value() (token, error) {
	v := r.next()
	if !v.isValue() {
		return v, v.errorf("expected a value, found %s", v)
	}
	return v, nil
}

// filled parses a value where a cell cannot be empty.
func (r *reader) filled() (token, error) {
	if t := r.peek(); r.isWord("_") {
		return t, t.errorf("only arrays have empty cells; for an underscore, write \"_\" in quotes")
	}
	return r.value()
}

// isWord reports whether the next token is this bare word, such as _, and not a
// cell like _[0].
func (r *reader) isWord(word string) bool {
	t := r.peek()
	if t.kind != ident || t.text != word {
		return false
	}
	after := r.toks[r.pos+1] // eof always follows
	return after.kind != punct || after.text != "[" && after.text != "{"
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
// "at [A: 0 0, ...]". With an error, it also returns what came before it.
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
		l.from, err = r.value()
		return l, err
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
			if t.kind != newline && !t.isValue() && (t.kind != punct || t.text != ".") {
				l.cells = l.cells[:i]
				return l, t.notOnMap()
			}
		}
		return l, nil
	case "at":
		err := r.list(false, func() (err error) {
			var at place
			if at.name, err = r.value(); err != nil {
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
