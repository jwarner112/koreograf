package koreograf

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The one style for notation. It changes spaces, line breaks, the commas that end lists and the order of
// declarations, and never what anything says. It works on tokens, since comments and the author's own line breaks
// matter here, and the syntax tree leaves most of them out. What it gets is well formed, so it checks nothing.

const (
	formatWidth = 100 // what goes on one line has to be shorter than this
	formatMost  = 3   // and has at most this many actions or properties
)

// Format rewrites notation in koreograf's style. If there is anything wrong with it, the error is an Errors, as from
// Parse.
func Format(src string) (string, error) {
	if _, err := Parse(src); err != nil {
		return "", err
	}
	return format(src), nil
}

// FormatDocument does the same for one document, and leaves the others out. See ParseDocument.
func FormatDocument(src string, n int) (string, error) {
	if _, err := ParseDocument(src, n); err != nil {
		return "", err
	}
	documents, _ := split(scan(src))
	return formatDocument(documents[n]), nil
}

// JoinDocuments makes one source of several, which play one after another.
func JoinDocuments(sources []string) string {
	return strings.Join(sources, "\n"+separator+"\n\n")
}

func format(src string) string {
	documents, _ := split(scan(src))
	var all []string
	for _, toks := range documents {
		all = append(all, formatDocument(toks))
	}
	return JoinDocuments(all)
}

// ---------------------------------------------------------------- Lines

// formatter collects lines.
type formatter struct{ lines []formatted }

type formatted struct {
	indent  int // in spaces
	text    string
	comment string // after the text
}

func (f *formatter) add(indent int, text, comment string) {
	f.lines = append(f.lines, formatted{indent, text, comment})
}

// blank leaves one line empty, unless it would be the first or the second in a row.
func (f *formatter) blank() {
	if n := len(f.lines); n > 0 && f.lines[n-1] != (formatted{}) {
		f.lines = append(f.lines, formatted{})
	}
}

// String lines up the comments after neighboring lines.
func (f *formatter) String() string {
	var b strings.Builder
	for i := 0; i < len(f.lines); {
		end, width := i+1, runes(f.lines[i].text)
		for f.lines[i].comment != "" && end < len(f.lines) && f.lines[end].comment != "" && f.lines[end].indent == f.lines[i].indent {
			width = max(width, runes(f.lines[end].text))
			end++
		}
		for _, l := range f.lines[i:end] {
			if l.text != "" {
				b.WriteString(strings.Repeat(" ", l.indent) + l.text)
			}
			if l.comment != "" {
				b.WriteString(strings.Repeat(" ", width-runes(l.text)+1) + l.comment)
			}
			b.WriteByte('\n')
		}
		i = end
	}
	return b.String()
}

func runes(s string) int { return utf8.RuneCountInString(s) }

func shortEnough(indent int, text string) bool { return indent+runes(text) < formatWidth }

// directive is a comment meant for a program, as in #kgf:ignore, which has no space.
var directive = regexp.MustCompile(`^#[\pL\d_-]+:\S`)

func formatComment(t *token) string {
	text := strings.TrimRight(t.text, " \t")
	if len(text) == 1 || strings.ContainsAny(text[1:2], "# \t") || directive.MatchString(text) {
		return text
	}
	return "# " + text[1:]
}

// ---------------------------------------------------------------- Pieces

// piece is a statement, an action or an item in a list, with the comments about it.
type piece struct {
	notes []note // on the lines above it
	blank bool   // whether a blank line comes right before it
	toks  []token
	after string // the comment at the end of its line
}

type note struct {
	text  string
	blank bool // whether a blank line comes before it
}

// pieces is everything between two brackets, or in a document.
type pieces struct {
	open   string // a comment after the opening bracket
	all    []piece
	end    []note // after the last piece
	broken bool   // whether its author used more than one line
}

// apart splits tokens at their commas, or else at the ends of lines. inLine says that something comes before them in
// their line.
func apart(toks []token, commas, inLine bool) (b pieces) {
	depth, blank := 0, false
	var notes []note
	var now []token
	after := ""
	finish := func() {
		b.all = append(b.all, piece{notes, blank, now, after})
		notes, blank, now, after = nil, false, nil, ""
	}
	for _, t := range toks {
		lineEnds := t.kind == newline && t.text != ";" || t.kind == eof
		b.broken = b.broken || lineEnds && t.kind != eof
		switch {
		case depth > 0 && t.kind != eof:
			now = append(now, t)
			if t.is("]") || t.is("}") {
				depth--
			} else if t.is("[") || t.is("{") {
				depth++
			}
			continue
		case commas && t.is(","):
			finish()
			inLine = true
			continue
		case t.kind != newline && t.kind != eof:
			now = append(now, t)
			if t.is("[") || t.is("{") {
				depth++
			}
			inLine = true
			continue
		}
		comment := ""
		if t.comment != nil {
			comment = formatComment(t.comment)
		}
		switch {
		case len(now) > 0 && !commas && lastOf(now).is(",") && t.kind != eof:
			now = append(now, t) // a list without brackets goes on
		case len(now) > 0 && !commas:
			after = comment
			finish()
			inLine = !lineEnds
			continue
		case comment == "":
			blank = blank || lineEnds && !inLine && t.kind != eof
		case len(now) > 0 && after == "" && inLine:
			after = comment
		case len(now) > 0: // between an item and its comma
			notes = append(notes, note{comment, false})
		case inLine && len(b.all) > 0 && b.all[len(b.all)-1].after == "":
			b.all[len(b.all)-1].after = comment
		case inLine && len(b.all) == 0:
			b.open = comment
		default:
			notes = append(notes, note{comment, blank})
			blank = false
		}
		if lineEnds {
			inLine = false
		}
	}
	if len(now) > 0 {
		finish()
	}
	b.end = notes
	return b
}

func lastOf(toks []token) token {
	for _, t := range slices.Backward(toks) {
		if t.kind != newline {
			return t
		}
	}
	return token{}
}

// commented reports whether there are comments, which one line has no place for.
func (b pieces) commented() bool {
	return b.open != "" || len(b.end) > 0 || slices.ContainsFunc(b.all, func(p piece) bool {
		return p.after != "" || len(p.notes) > 0 || len(commentsIn(p.toks)) > 0
	})
}

// separated reports whether a blank line comes anywhere before a piece or its comments.
func (p piece) separated() bool {
	return p.blank || slices.ContainsFunc(p.notes, func(n note) bool { return n.blank })
}

func (f *formatter) notes(indent int, notes []note, first bool) {
	for _, n := range notes {
		if n.blank && !first {
			f.blank()
		}
		f.add(indent, n.text, "")
		first = false
	}
}

// block writes a bracket, what is in it, and the bracket that ends it.
func (f *formatter) block(indent int, head, tail string, b pieces, after string, write func(i int, p piece)) {
	f.add(indent, head, b.open)
	for i, p := range b.all {
		f.notes(indent+2, p.notes, i == 0)
		if p.blank && (i > 0 || len(p.notes) > 0) {
			f.blank()
		}
		write(i, p)
	}
	f.notes(indent+2, b.end, len(b.all) == 0)
	f.add(indent, tail, after)
}

// ---------------------------------------------------------------- On one line

func (t token) asWritten() string {
	if t.kind == str {
		return t.written
	}
	return t.text
}

// inline writes tokens on one line. Lines between components have spaces around their symbols, unlike edges, which are in
// braces. tight says that the tokens are from inside a graph's.
func inline(toks []token, tight bool) string {
	var b strings.Builder
	var last token
	depth := 0
	for i, t := range toks {
		if t.kind == newline {
			continue
		}
		if t.is(",") && i+1 < len(toks) {
			if next := firstOf(toks[i+1:]); next.is("]") || next.is("}") {
				continue // it only belongs at the end of a line
			}
		}
		near := !last.found() || t.is(",") || t.is(":") || t.is(".") || t.is("]") || t.is("}") || last.is(".") || last.is("[") || last.is("{") ||
			(t.is("[") || t.is("{")) && (last.kind == ident || last.is("]")) ||
			(t.isJoint() || last.isJoint()) && (tight || depth > 0)
		if !near {
			b.WriteByte(' ')
		}
		b.WriteString(t.asWritten())
		if t.is("[") || t.is("{") {
			depth++
		} else if t.is("]") || t.is("}") {
			depth--
		}
		last = t
	}
	return b.String()
}

func firstOf(toks []token) token {
	for _, t := range toks {
		if t.kind != newline {
			return t
		}
	}
	return token{}
}

// flat writes a statement on one line, whatever its length. Braces after a word have spaces inside.
func flat(toks []token) string {
	form, at := formOf(toks)
	if form == formPlain {
		return inline(toks, false)
	}
	head, body := inline(toks[:at], false), toks[at+1:len(toks)-1]
	var all []string
	between := "; "
	switch form {
	case formArray, formMatrix, formItems, formGraph:
		for _, p := range apart(body, true, true).all {
			all = append(all, inline(p.toks, form == formGraph))
		}
		return head + " " + toks[at].text + strings.Join(all, ", ") + toks[len(toks)-1].text
	case formPlaces:
		between = ", "
		for _, p := range apart(body, true, true).all {
			all = append(all, inline(p.toks, false))
		}
	case formMap:
		for _, p := range apart(body, false, true).all {
			all = append(all, strings.Join(mapCells(p.toks), " "))
		}
	default:
		for _, p := range apart(body, false, true).all {
			if form == formProperties {
				all = append(all, flatProperty(p.toks))
			} else {
				all = append(all, flat(p.toks))
			}
		}
	}
	if len(all) == 0 {
		return head + " {}"
	}
	return head + " { " + strings.Join(all, between) + " }"
}

func flatProperty(toks []token) string {
	if !isSection(toks) {
		return inline(toks, false)
	}
	var all []string
	for _, p := range apart(toks[2:len(toks)-1], false, true).all {
		all = append(all, inline(p.toks, false))
	}
	return toks[0].asWritten() + " { " + strings.Join(all, "; ") + " }"
}

// mapCells lists a row of a map. Two dots without a space between them are two gaps.
func mapCells(toks []token) (all []string) {
	for _, t := range toks {
		if t.is("..") {
			all = append(all, ".", ".")
		} else {
			all = append(all, t.text)
		}
	}
	return all
}

// ---------------------------------------------------------------- Statements

// form is how a statement is laid out, which depends on what is in its last brackets.
type form int

const (
	formPlain      form = iota // without any that could take several lines
	formStep                   // actions
	formArray                  // values, in an array, stack, queue or heap
	formMatrix                 // rows of values
	formItems                  // a list's or a tree's nodes, or a hash table's buckets
	formGraph                  // nodes and edges
	formPlaces                 // a group's names, or the places of "at"
	formMap                    // rows of names and dots
	formProperties             // properties and sections
)

// formOf also returns where the opening bracket is.
func formOf(toks []token) (form, int) {
	if isStep(toks) && len(toks) > 2 {
		return formStep, 2
	}
	kind := declaredType(toks)
	if kind == "" {
		if isLayout(toks) {
			for i, t := range toks {
				if t.is("{") {
					if toks[i-1].text == "map" {
						return formMap, i
					}
					return formPlaces, i
				}
			}
		}
		return formPlain, 0
	}
	if kind == "pointer" {
		return formPlain, 0
	}
	for i, t := range toks {
		switch {
		case t.is("{"):
			if kind == "group" {
				return formPlaces, i
			}
			return formProperties, i
		case t.is("=") && !toks[i+1].is("[") && !toks[i+1].is("{"):
			return formPlain, 0 // the value that fills a matrix
		case t.is("="):
			switch kind {
			case "matrix":
				return formMatrix, i + 1
			case "graph":
				return formGraph, i + 1
			case "list", "tree", "hash":
				return formItems, i + 1
			}
			return formArray, i + 1
		}
	}
	return formPlain, 0
}

// declaredType is what comes after the colon of a declaration, such as array, or nothing for other statements.
func declaredType(toks []token) string {
	for i := 1; i <= 2 && i+1 < len(toks); i++ {
		if toks[i].is(":") {
			return toks[i+1].text
		}
		if toks[i].kind != str {
			break
		}
	}
	return ""
}

func isHeading(toks []token, word string) bool {
	return toks[0].isWord(word) && len(toks) > 1 && toks[1].kind == str && declaredType(toks) == ""
}

func isStep(toks []token) bool { return isHeading(toks, "step") }

// isLayout reports whether a statement arranges something, rather than declare or connect a thing called layout.
func isLayout(toks []token) bool {
	return toks[0].isWord("layout") && len(toks) > 1 && toks[1].kind == ident
}

func isSection(toks []token) bool { return len(toks) > 1 && toks[1].is("{") }

// statement writes a statement or an action.
func (f *formatter) statement(indent int, p piece) {
	form, at := formOf(p.toks)
	if form == formPlain {
		f.plain(indent, p)
		return
	}
	commas := slices.Contains([]string{"[", "{"}, p.toks[at].text) && form != formStep && form != formMap && form != formProperties
	b := apart(p.toks[at+1:len(p.toks)-1], commas, true)
	head, tail := inline(p.toks[:at], false)+" "+p.toks[at].text, p.toks[len(p.toks)-1].text
	one := flat(p.toks)
	spread := b.broken || b.commented() || !shortEnough(indent, one)
	switch form {
	case formStep, formProperties:
		spread = spread || len(b.all) > formatMost || form == formProperties && hasSection(b)
	case formGraph:
		spread = true
	}
	if !spread || len(b.all) == 0 && !b.commented() {
		f.add(indent, one, p.after)
		return
	}
	switch form {
	case formStep:
		f.block(indent, head, tail, b, p.after, func(_ int, p piece) { f.statement(indent+2, p) })
	case formArray:
		f.values(indent, head, tail, b, p.after)
	case formMatrix:
		f.matrix(indent, head, tail, b, p.after)
	case formMap:
		f.grid(indent, head, tail, b, p.after)
	case formProperties:
		f.properties(indent, head, tail, b, p.after)
	default:
		f.items(indent, head, tail, b, p.after, form == formGraph)
	}
}

// plain writes a statement on one line, or, if that is too long, each part of its list on a line of its own.
func (f *formatter) plain(indent int, p piece) {
	one := inline(p.toks, false)
	listed := len(p.toks) > 1 && declaredType(p.toks) == "" && slices.Contains([]string{"highlight", "mark", "unmark", "swap"}, p.toks[0].text)
	if !listed || shortEnough(indent, one) && len(commentsIn(p.toks)) == 0 {
		f.add(indent, one, p.after)
		return
	}
	first := p.toks[0].text + " "
	parts := apart(p.toks[1:], true, true).all
	for i, part := range parts {
		in, text := indent+runes(first), inline(part.toks, false)
		f.notes(in, part.notes, true)
		if i == 0 {
			in, text = indent, first+text
		}
		if i < len(parts)-1 {
			f.add(in, text+",", part.after)
		} else {
			f.add(in, text, p.after)
		}
	}
}

// items writes one item of a list on each line, lined up at their colons.
func (f *formatter) items(indent int, head, tail string, b pieces, after string, graph bool) {
	pad := lineUp(b, func(p piece) string { return inline(p.toks, graph) }, func(p piece) int { return colon(p.toks, graph) })
	f.block(indent, head, tail, b, after, func(i int, p piece) {
		f.hoist(indent+2, p)
		f.add(indent+2, pad[i]+inline(p.toks, graph)+",", p.after)
	})
}

// hoist moves the comments from inside an item, which goes on one line, to above it.
func (f *formatter) hoist(indent int, p piece) {
	for _, c := range commentsIn(p.toks) {
		f.add(indent, formatComment(&c), "")
	}
}

// colon is how long an item is before its colon, or none if it has none.
func colon(toks []token, tight bool) int {
	for i, t := range toks {
		if t.is(":") {
			return runes(inline(toks[:i], tight))
		}
	}
	return none
}

// lineUp returns the spaces before each piece that put their colons in one column. What has no colon ends there. Blank
// lines separate groups, each with its own column. A group without any colons stays at the left, and so does a section.
func lineUp(b pieces, text func(piece) string, colonAt func(piece) int) []string {
	pad := make([]string, len(b.all))
	for from := 0; from < len(b.all); {
		end := from + 1
		for end < len(b.all) && !b.all[end].separated() {
			end++
		}
		widths, column, any := make([]int, end-from), 0, false
		for i, p := range b.all[from:end] {
			if isSection(p.toks) {
				continue
			}
			if widths[i] = colonAt(p); widths[i] == none {
				widths[i] = runes(text(p))
			} else {
				any = true
			}
			column = max(column, widths[i])
		}
		for i, p := range b.all[from:end] {
			if any && !isSection(p.toks) {
				pad[from+i] = strings.Repeat(" ", column-widths[i])
			}
		}
		from = end
	}
	return pad
}

// values fills each line with as many values as fit.
func (f *formatter) values(indent int, head, tail string, b pieces, after string) {
	line := ""
	flush := func(comment string) {
		if line != "" {
			f.add(indent+2, line, comment)
		}
		line = ""
	}
	f.add(indent, head, b.open)
	for i, p := range b.all {
		text := inline(p.toks, false) + ","
		if len(p.notes) > 0 || p.blank || line != "" && !shortEnough(indent+2, line+" "+text) {
			flush("")
		}
		f.notes(indent+2, p.notes, i == 0)
		if p.blank && (i > 0 || len(p.notes) > 0) {
			f.blank()
		}
		if line != "" {
			line += " "
		}
		line += text
		if p.after != "" {
			flush(p.after)
		}
	}
	flush("")
	f.notes(indent+2, b.end, len(b.all) == 0)
	f.add(indent, tail, after)
}

// matrix writes one row on each line, with its columns lined up on the right.
func (f *formatter) matrix(indent int, head, tail string, b pieces, after string) {
	rows := make([][]string, len(b.all))
	var widths []int
	for i, p := range b.all {
		for c, v := range apart(p.toks[1:len(p.toks)-1], true, true).all {
			rows[i] = append(rows[i], inline(v.toks, false))
			if c == len(widths) {
				widths = append(widths, 0)
			}
			widths[c] = max(widths[c], runes(rows[i][c]))
		}
	}
	f.block(indent, head, tail, b, after, func(i int, p piece) {
		f.hoist(indent+2, p)
		for c, v := range rows[i] {
			rows[i][c] = strings.Repeat(" ", widths[c]-runes(v)) + v
		}
		f.add(indent+2, "["+strings.Join(rows[i], ", ")+"],", p.after)
	})
}

// grid writes a map, with its columns lined up.
func (f *formatter) grid(indent int, head, tail string, b pieces, after string) {
	var widths []int
	for _, p := range b.all {
		for c, cell := range mapCells(p.toks) {
			if c == len(widths) {
				widths = append(widths, 0)
			}
			widths[c] = max(widths[c], runes(cell))
		}
	}
	f.block(indent, head, tail, b, after, func(_ int, p piece) {
		cells := mapCells(p.toks)
		for c, cell := range cells[:len(cells)-1] {
			cells[c] = cell + strings.Repeat(" ", widths[c]-runes(cell))
		}
		f.add(indent+2, strings.Join(cells, " "), p.after)
	})
}

func hasSection(b pieces) bool {
	return slices.ContainsFunc(b.all, func(p piece) bool { return isSection(p.toks) })
}

func (f *formatter) properties(indent int, head, tail string, b pieces, after string) {
	pad := lineUp(b, flatPiece, func(p piece) int { return colon(p.toks, false) })
	f.block(indent, head, tail, b, after, func(i int, p piece) {
		if !isSection(p.toks) {
			f.add(indent+2, pad[i]+inline(p.toks, false), p.after)
			return
		}
		in := apart(p.toks[2:len(p.toks)-1], false, true)
		if one := flatProperty(p.toks); !in.broken && !in.commented() && len(in.all) <= formatMost && shortEnough(indent+2, one) {
			f.add(indent+2, one, p.after)
			return
		}
		f.properties(indent+2, p.toks[0].asWritten()+" {", "}", in, p.after)
	})
}

func flatPiece(p piece) string { return inline(p.toks, false) }

// ---------------------------------------------------------------- Documents

// unit is a declaration, and for a structure also whatever is only about it. Nothing separates them.
type unit []piece

func formatDocument(toks []token) string {
	b := apart(toks, false, false)
	steps := 1 // after the mode
	for steps < len(b.all) && !isStep(b.all[steps].toks) && !isHeading(b.all[steps].toks, "scenario") {
		steps++
	}
	f := &formatter{}
	f.unit(b.all[:1])
	arrange := arrangeGraph
	if b.all[0].toks[0].isWord(string(ModeAlgorithm)) {
		arrange = arrangeAlgorithm
	}
	for _, kind := range arrange(b.all[1:steps]) {
		wasShort := false
		for _, u := range kind {
			// Only neighbors that take one line each stay together.
			this := &formatter{}
			this.statement(0, u[0])
			short := len(u) == 1 && len(this.lines) == 1 && !u[0].loose()
			if !short || !wasShort {
				f.blank()
			}
			f.unit(u)
			wasShort = short
		}
	}
	for _, p := range b.all[steps:] {
		f.blank()
		f.unit(unit{p})
	}
	if len(b.end) > 0 {
		f.blank()
		f.notes(0, b.end, false)
	}
	return f.String()
}

// loose reports whether a blank line separates a piece from a comment above it, or two of its comments.
func (p piece) loose() bool {
	return len(p.notes) > 0 && (p.blank || slices.ContainsFunc(p.notes[1:], func(n note) bool { return n.blank }))
}

func (f *formatter) unit(u unit) {
	for _, p := range u {
		if len(p.notes) > 0 {
			f.notes(0, p.notes[:1], true)
			f.notes(0, p.notes[1:], false)
			if p.blank {
				f.blank()
			}
		}
		f.statement(0, p)
	}
}

// arrangeAlgorithm puts layouts, marks and pointers with the structure they are about, and the marks of several
// structures last. Names stack in the order of their pointers, so a pointer at nothing stays with those it was written
// with.
func arrangeAlgorithm(all []piece) [][]unit {
	var structures, rest []unit
	place := map[string]int{}
	for _, p := range all {
		if kind := declaredType(p.toks); kind != "" && kind != "pointer" {
			place[p.toks[0].text] = len(structures)
			structures = append(structures, unit{p})
		}
	}
	marksAll := false // after a mark of several structures, later marks follow it, since they may replace it
	latest := ""      // the structure of the declaration before
	for _, p := range all {
		about := ""
		switch {
		case declaredType(p.toks) == "pointer":
			at := slices.IndexFunc(p.toks, func(t token) bool { return t.is(":") }) + 3
			if p.toks[at].kind != nothing {
				latest = p.toks[at].text
			}
			if latest == "" && len(structures) > 0 {
				latest = structures[0][0].toks[0].text
			}
			about = latest
		case declaredType(p.toks) != "":
			latest = p.toks[0].text
			continue
		case isLayout(p.toks):
			about = p.toks[1].text
		default:
			about = marked(p.toks)
			if marksAll = marksAll || about == ""; marksAll {
				about = ""
			}
		}
		if i, ok := place[about]; ok {
			structures[i] = append(structures[i], p)
		} else {
			rest = append(rest, unit{p})
		}
	}
	return [][]unit{structures, rest}
}

// marked is the one structure that a mark is about, or nothing if there are several.
func marked(toks []token) string {
	name := ""
	for i, p := range apart(toks[1:], true, true).all {
		if i > 0 && p.toks[0].text != name {
			return ""
		}
		name = p.toks[0].text
	}
	return name
}

// arrangeGraph puts what has a name first, and then how it is arranged, connected and marked.
func arrangeGraph(all []piece) [][]unit {
	kinds := make([][]unit, 6)
	for _, p := range all {
		kind := 4 // a line
		switch declaredType(p.toks) {
		case "message", "inspector":
			kind = 1
		case "group":
			kind = 2
		case "":
			if isLayout(p.toks) {
				kind = 3
			} else if p.toks[0].isWord("mark") && !p.toks[1].isJoint() {
				kind = 5
			}
		default:
			kind = 0
		}
		if lineBetween(p.toks) {
			kind = 4
		}
		kinds[kind] = append(kinds[kind], unit{p})
	}
	return kinds
}

// lineBetween reports whether a statement connects two things, as in API -> DB.
func lineBetween(toks []token) bool { return len(toks) > 2 && toks[1].isJoint() }
