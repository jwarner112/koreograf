package koreograf

import (
	"errors"
	"maps"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// The files in grammar are the source of truth for the notation's syntax. These
// tests read them, and check that the reader accepts exactly what they describe.

// rule is one expression of the grammar.
type rule struct {
	op    byte // | choice, & sequence, ( group, [ option, { repetition, " literal, … range, or a for the name of a rule
	text  string
	to    string // the end of a range
	parts []*rule
}

type grammar map[string]*rule

// described are the rules that the grammar can only put in words.
var described = map[string]func(rune) bool{
	"letter": unicode.IsLetter,
	"plain":  func(r rune) bool { return r != '"' && r != '\\' && r != '\n' },
}

var ebnfToken = regexp.MustCompile("(?s)/\\*.*?\\*/|//[^\n]*|\"(?:[^\"\\\\]|\\\\.)*\"|`[^`]*`|\\pL+|[^\\s]")

// readGrammar reads a file written like the Go specification's syntax.
func readGrammar(t *testing.T, name string) grammar {
	t.Helper()
	src, err := os.ReadFile("grammar/" + name + ".ebnf")
	if err != nil {
		t.Fatal(err)
	}
	var toks []string
	for _, tok := range ebnfToken.FindAllString(string(src), -1) {
		if !strings.HasPrefix(tok, "//") && !strings.HasPrefix(tok, "/*") {
			toks = append(toks, tok)
		}
	}
	at := 0
	next := func() string { at++; return toks[at-1] }
	want := func(tok string) {
		if got := next(); got != tok {
			t.Fatalf("%s.ebnf: found %s after %q, want %s", name, got, toks[max(0, at-6):at-1], tok)
		}
	}
	var choice func() *rule
	factor := func() *rule {
		tok := next()
		if end, ok := map[string]string{"(": ")", "[": "]", "{": "}"}[tok]; ok {
			r := &rule{op: tok[0], parts: []*rule{choice()}}
			want(end)
			return r
		}
		if unicode.IsLetter([]rune(tok)[0]) {
			return &rule{op: 'a', text: tok}
		}
		text, err := strconv.Unquote(tok)
		if err != nil {
			t.Fatalf("%s.ebnf: did not expect %s", name, tok)
		}
		if toks[at] != "…" {
			return &rule{op: '"', text: text}
		}
		next()
		to, _ := strconv.Unquote(next())
		return &rule{op: '-', text: text, to: to}
	}
	choice = func() *rule {
		c := &rule{op: '|'}
		for {
			s := &rule{op: '&'}
			for !slices.Contains([]string{"|", ")", "]", "}", "."}, toks[at]) {
				s.parts = append(s.parts, factor())
			}
			c.parts = append(c.parts, s)
			if toks[at] != "|" {
				return c
			}
			next()
		}
	}
	g := grammar{}
	for at < len(toks) {
		rule := next()
		if g[rule] != nil {
			t.Fatalf("%s.ebnf: %s is defined twice", name, rule)
		}
		want("=")
		g[rule] = choice()
		want(".")
	}
	return g
}

// names lists the rules that an expression uses.
func (r *rule) names() (out []string) {
	if r.op == 'a' {
		out = append(out, r.text)
	}
	for _, p := range r.parts {
		out = append(out, p.names()...)
	}
	return out
}

// wholeGrammar joins the files, and checks that each mode keeps to its own rules
// and the shared ones.
func wholeGrammar(t *testing.T) grammar {
	t.Helper()
	shared := readGrammar(t, "shared")
	all := maps.Clone(shared)
	used := map[string]bool{"File": true}
	files, err := filepath.Glob("grammar/*.ebnf")
	if err != nil || len(files) < 3 {
		t.Fatalf("found only %v: %v", files, err)
	}
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".ebnf")
		g := readGrammar(t, name)
		for n, r := range g {
			if name != "shared" && all[n] != nil {
				t.Errorf("%s.ebnf: another file has a rule called %s", name, n)
			}
			all[n] = r
			for _, u := range r.names() {
				used[u] = true
				if name != "shared" && g[u] == nil && shared[u] == nil {
					t.Errorf("%s.ebnf: %s uses %s, which is neither here nor in shared.ebnf", name, n, u)
				}
			}
		}
	}
	for n := range used {
		if all[n] == nil {
			t.Errorf("there is no rule called %s", n)
		}
	}
	for n := range all {
		if !used[n] {
			t.Errorf("nothing uses the rule %s", n)
		}
	}
	if t.Failed() {
		t.FailNow()
	}
	return all
}

// matcher follows the grammar literally, trying everything it allows. It works
// on tokens or, for the rules that describe a token, on characters.
type matcher struct {
	grammar grammar
	toks    []token
	chars   []rune // if there are no toks
	seen    map[ruleAt][]int
}

type ruleAt struct {
	rule string
	at   int
}

// ends lists where an expression could end if it starts at a place.
func (m *matcher) ends(r *rule, at int) []int {
	switch r.op {
	case '|':
		var out []int
		for _, p := range r.parts {
			out = append(out, m.ends(p, at)...)
		}
		return distinct(out)
	case '&':
		from := []int{at}
		for _, p := range r.parts {
			var to []int
			for _, a := range from {
				to = append(to, m.ends(p, a)...)
			}
			from = distinct(to)
		}
		return from
	case '(':
		return m.ends(r.parts[0], at)
	case '[':
		return distinct(append(m.ends(r.parts[0], at), at))
	case '{':
		out := []int{at}
		for i := 0; i < len(out); i++ {
			for _, end := range m.ends(r.parts[0], out[i]) {
				if !slices.Contains(out, end) {
					out = append(out, end)
				}
			}
		}
		return out
	case 'a':
		if m.toks != nil && unicode.IsLower(rune(r.text[0])) {
			return one(at, m.isToken(r.text, m.toks[at]))
		}
		if is := described[r.text]; is != nil {
			return one(at, at < len(m.chars) && is(m.chars[at]))
		}
		key := ruleAt{r.text, at}
		out, ok := m.seen[key]
		if !ok {
			out = m.ends(m.grammar[r.text], at)
			m.seen[key] = out
		}
		return out
	case '-':
		return one(at, at < len(m.chars) && string(m.chars[at]) >= r.text && string(m.chars[at]) <= r.to)
	}
	if m.toks != nil {
		t := m.toks[at]
		return one(at, t.kind != str && t.kind != eof && t.text == r.text)
	}
	return one(at, at < len(m.chars) && string(m.chars[at]) == r.text)
}

func (m *matcher) isToken(rule string, t token) bool {
	switch rule {
	case "name":
		return t.kind == ident
	case "string":
		return t.kind == str
	case "number":
		return t.kind == number
	case "newline":
		return t.kind == newline && t.text == "\n"
	}
	return t.kind != str && t.kind != eof && m.grammar.spells(rule, t.text)
}

func one(at int, ok bool) []int {
	if ok {
		return []int{at + 1}
	}
	return nil
}

func distinct(at []int) []int {
	slices.Sort(at)
	return slices.Compact(at)
}

// allows reports whether the tokens are a well-formed file.
func (g grammar) allows(toks []token) bool {
	m := &matcher{grammar: g, toks: toks, seen: map[ruleAt][]int{}}
	return slices.Contains(m.ends(&rule{op: 'a', text: "File"}, 0), len(toks)-1)
}

// spells reports whether the text is one token of this kind.
func (g grammar) spells(token, text string) bool {
	m := &matcher{grammar: g, chars: []rune(text), seen: map[ruleAt][]int{}}
	return slices.Contains(m.ends(&rule{op: 'a', text: token}, 0), len(m.chars))
}

// write makes up something that the grammar allows.
func (g grammar) write(r *rule, rnd *rand.Rand, out *[]string) {
	switch r.op {
	case '|':
		g.write(r.parts[rnd.Intn(len(r.parts))], rnd, out)
	case '&', '(':
		for _, p := range r.parts {
			g.write(p, rnd, out)
		}
	case '[', '{':
		for n := rnd.Intn(2) + rnd.Intn(2)*int(r.op/'{'); n > 0; n-- {
			g.write(r.parts[0], rnd, out)
		}
	case '"':
		*out = append(*out, r.text)
	default:
		words := map[string][]string{"name": {"a", "step", "nil", "top", "_x", "é"}, "number": {"0", "-1", "1.5", "1e3"}, "string": {`"s"`, `"_"`}, "whole": {"0", "-1", "12"}, "newline": {"\n"}}[r.text]
		if words == nil {
			g.write(g[r.text], rnd, out)
			return
		}
		*out = append(*out, words[rnd.Intn(len(words))])
	}
}

// follows compares the reader with the grammar on one source, and returns
// whether the grammar allows it.
func (g grammar) follows(t *testing.T, src string) bool {
	t.Helper()
	toks, err := lex(src)
	if err != nil {
		return false // TestTokensFollowGrammar compares tokens
	}
	allowed := g.allows(toks)
	documents, errs := split(scan(src))
	if len(errs) > 0 {
		err = errs
	}
	for _, d := range documents {
		if err != nil {
			break
		}
		var p *parser
		var tree []statement
		if p, tree, err = read(d); err == nil {
			err = firstBad(p, tree)
		}
	}
	if allowed && err != nil {
		t.Errorf("the grammar allows this, but the reader says %v:\n%s", err, src)
	} else if !allowed && err == nil {
		t.Errorf("the grammar does not allow this, but the reader does:\n%s", src)
	}
	return allowed
}

// firstBad finds an error that the reader left in a tree.
func firstBad(p *parser, tree []statement) error {
	if len(p.errs) > 0 {
		return p.errs[0]
	}
	for _, s := range tree {
		if step, ok := s.body.(*stepSyntax); ok {
			for _, a := range step.actions {
				if a.bad != nil {
					return a.bad
				}
			}
		}
		if s.bad != nil {
			return s.bad
		}
	}
	return nil
}

var roughToken = regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"|---|<(?:-{1,2}|\.\.|=)>|(?:--|\.\.)>{0,2}|->|=>|==|[\pL_][\pL\d_]*|\d[\w]*(?:\.\d+)?|\n|\S`)

func TestReaderFollowsGrammar(t *testing.T) {
	g := wholeGrammar(t)
	var files []string
	for _, pattern := range []string{"examples/*/*.kgf", "docs/guide/*/*.kgf"} {
		found, _ := filepath.Glob(pattern)
		files = append(files, found...)
	}
	if len(files) < 50 {
		t.Fatalf("found only %d files", len(files))
	}
	// Short sources with everything in them, so that damage reaches every rule.
	var sources []string
	rnd := rand.New(rand.NewSource(1))
	for range 4000 {
		var words []string
		g.write(g["File"], rnd, &words)
		src := strings.Join(words, " ")
		if len(words) < 400 && !g.follows(t, src) {
			t.Errorf("made from the grammar, but not allowed:\n%s", src)
		}
		if len(words) > 5 && len(words) < 40 {
			sources = append(sources, src)
		}
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !g.follows(t, string(src)) {
			t.Errorf("%s is not allowed", file)
		}
		if len(src) < 1000 {
			sources = append(sources, string(src))
		}
	}
	for _, src := range []string{
		"algorithm\na: array = [1;, 2]", "algorithm\narray _ = [1]", "algorithm\nl: list = {_}", "algorithm\nstep \"\" {}\na: array = [1]",
		"algorithm\nstep \"\" { set l{a}.other = _ }", "algorithm\nstep \"\" { set l{a}.next = h[0] }", "algorithm\nstep \"\" { set a[0].next = _ }",
		"system\n_: service", "system\nA: service { _: 1 }", "system\nstep \"\" {}\nA: service",
		"flowchart\nA: service", "flowchart\nA <-> B", "flowchart\nA: process { a: 1 }", "flowchart\nstep \"\" {}\nA -> B", "flowchart\nstep \"\" { visit A->B }",
		"---\nsystem", "system\n---", "system\n---\n", "system ---\nsystem", "system\n--- system", "system\n---;system", "system; ---\nsystem", "system\n---\n---\nsystem",
		"system\n---\nA: service", "system\nA --- B", "system\nA: service {\n---\nsystem\n}", "algorithm\nstep \"\" {\n---\nsystem", "system\n----\nsystem",
		"algorithm\npointer p to a[0]", "algorithm\nstep \"\" { point p -> a[0] }", "algorithm\nstep \"\" { highlight g{A-B} }", "algorithm\nstep \"\" { new g{A to B} }",
		"system\nA to B", "system\nmark A->B", "system\nmark A to B", "system\nmark from A", "system\nmark from A to", "algorithm\nstep \"\" { mark g{A to B} }", "algorithm\nstep \"\" { new g{from A->B} }", "flowchart\nmark A to B", "system\nstep \"\" { send A->B \"m\" }", "system\nstep \"\" { send \"m\" from A to B \"m\" }", "flowchart\nA .. B",
	} {
		if g.follows(t, src) {
			t.Errorf("this should not be allowed:\n%s", src)
		}
	}
	// Every kind of statement, with each token in turn replaced by every symbol, or
	// left out. Chance alone would rarely try the wrong symbol in the right place.
	symbols := append(strings.Fields("-> => == <=> point at <-> - --> <--> -->> -- ..> <..> ..>> .. to from , : . = [ ] { } ; _ x 1 ---"), `"s"`, `""`, "\n", "")
	for _, kind := range []struct{ rule, before, after string }{
		{"AlgorithmDeclaration", "algorithm\n", ""}, {"AlgorithmAction", "algorithm\nstep \"\" {", "}"},
		{"SystemDeclaration", "system\n", ""}, {"SystemAction", "system\nstep \"\" {", "}"},
		{"FlowchartDeclaration", "flowchart\n", ""}, {"FlowchartAction", "flowchart\nstep \"\" {", "}"},
	} {
		for _, statement := range g[kind.rule].parts {
			for range 12 {
				var toks []string
				g.write(statement, rnd, &toks)
				for at := range min(len(toks), 25) {
					was := toks[at]
					for _, toks[at] = range symbols {
						g.follows(t, kind.before+strings.Join(toks, " ")+kind.after)
					}
					toks[at] = was
				}
				if t.Failed() {
					return
				}
			}
		}
	}
	// Damage uses each word equally often, and also those that only the code knows,
	// in case one was added there and not in the grammar.
	words := strings.Fields("--- -> => == <=> point at <-> - --> <--> -->> -- ..> <..> ..>> .. to from , : . = [ ] { } ; _")
	for _, src := range sources {
		words = append(words, roughToken.FindAllString(src, -1)...)
	}
	for _, file := range []string{"syntax.go", "syntax_algorithm.go", "syntax_system.go", "syntax_flowchart.go", "system.go", "flowchart.go", "scene.go"} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`"([a-z]+)"`).FindAllSubmatch(src, -1) {
			words = append(words, string(m[1]))
		}
	}
	slices.Sort(words)
	words = slices.Compact(words)
	allowed := 0
	const damaged = 40000
	for range damaged {
		toks := roughToken.FindAllString(sources[rnd.Intn(len(sources))], -1)
		at, word := rnd.Intn(len(toks)), words[rnd.Intn(len(words))]
		switch rnd.Intn(4) {
		case 0:
			toks = slices.Delete(toks, at, at+1)
		case 1:
			toks[at] = word
		case 2:
			toks = slices.Insert(toks, at, word)
		case 3:
			other := rnd.Intn(len(toks))
			toks[at], toks[other] = toks[other], toks[at]
		}
		if g.follows(t, strings.Join(toks, " ")) {
			allowed++
		}
		if t.Failed() {
			return // one is enough to look into
		}
	}
	if allowed < damaged/20 {
		t.Errorf("%d of %d damaged sources are allowed, so this compares too little", allowed, damaged)
	}
}

// The parser gives up silently where the reader stopped, since the reader has said why. So it must never
// do that in something well formed, or an action would vanish without an error.
func TestNothingVanishes(t *testing.T) {
	g := wholeGrammar(t)
	rnd := rand.New(rand.NewSource(1))
	for range 4000 {
		var words []string
		g.write(g["Document"], rnd, &words)
		src := strings.Join(words, " ")
		p, tree, err := read(scan(src))
		if err != nil {
			t.Fatal(err)
		}
		statement, action := p.algorithmStatement, p.action
		switch p.scene.Mode {
		case ModeSystem:
			statement, action = p.systemStatement, p.systemAction
		case ModeFlowchart:
			statement, action = p.flowchartStatement, p.flowchartAction
		}
		for _, s := range tree {
			body, step := s.body.(*stepSyntax)
			if !step {
				if statement(s) == errCut {
					t.Fatalf("%s is ignored without an error in:\n%s", s.first, src)
				}
				continue
			}
			f := p.scene.addFrame("")
			for _, a := range body.actions {
				if action(a, f) == errCut {
					t.Fatalf("%s is ignored without an error in:\n%s", a.first, src)
				}
			}
		}
	}
}

// The lexer must also agree with the rules that are made of characters.
func TestTokensFollowGrammar(t *testing.T) {
	g := wholeGrammar(t)
	rnd := rand.New(rand.NewSource(1))
	found := map[kind]int{}
	check := func(text string) {
		toks, err := lex(text)
		if tooLarge(text) {
			return
		}
		got := eof
		if err == nil && len(toks) == 2 && toks[0].col == 1 && toks[1].col == len([]rune(text))+1 {
			got = toks[0].kind
			found[got]++
		}
		for rule, k := range map[string]kind{"name": ident, "number": number, "string": str} {
			if g.spells(rule, text) != (got == k) {
				t.Errorf("%q: the grammar says it is a %s: %v, but the lexer read %v, %v", text, rule, !(got == k), toks, err)
			}
		}
	}
	for _, text := range []string{"0x1p4", "0x10", "1_000", "_", "__", "_1", "1e5", "1.", "-7", `"\377"`, `"\400"`, `"\x4"`, `"\u00e9"`, `"\'"`} {
		check(text)
	}
	for i := range 60000 {
		from := []rune([]string{`0123_.eExp-`, `\\\"abnx0179uU{'é`, `aé_19Z`}[i%3])
		var text []rune
		for range 1 + rnd.Intn(7) {
			text = append(text, from[rnd.Intn(len(from))])
		}
		if i%3 == 1 {
			check(`"` + string(text) + `"`)
		} else {
			check(string(text))
		}
	}
	for _, k := range []kind{ident, number, str, nothing} {
		if found[k] == 0 {
			t.Errorf("no token of kind %d was compared", k)
		}
	}
}

// tooLarge reports whether text is well formed, but stands for a number or a
// character that does not exist, which is beyond a grammar.
func tooLarge(text string) bool {
	_, err := strconv.ParseFloat(text, 64)
	return errors.Is(err, strconv.ErrRange) || strings.Contains(text, `\U`) || strings.Contains(text, `\ud`)
}
