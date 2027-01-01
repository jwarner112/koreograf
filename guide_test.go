package koreograf

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// guidePart matches a block of notation, or a drawing.
var guidePart = regexp.MustCompile("(?ms)^```kgf\n(.*?)^```$|^!\\[([^\\]]*)\\]\\(([^)]+)\\.svg\\)$")

// Every block of notation in a guide or the README must be part of the file that the next
// drawing is made from, so that readers who follow along get what is shown.
func TestGuides(t *testing.T) {
	files, _ := filepath.Glob("docs/guide/*.md")
	if len(files) == 0 {
		t.Fatal("no guides found")
	}
	files = append(files, "README.md")
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var blocks []string
		for _, m := range guidePart.FindAllStringSubmatch(string(text), -1) {
			if m[3] == "" {
				blocks = append(blocks, m[1])
				continue
			}
			drawing := filepath.Join(filepath.Dir(f), m[3])
			if m[2] == "" {
				t.Errorf("%s: %s.svg needs a description", f, m[3])
			}
			if _, err := os.Stat(drawing + ".svg"); err != nil {
				t.Errorf("%s: %v; run examples/build.sh", f, err)
			}
			if drawing == filepath.Join("docs", "guide", "preview") { // the README's intro, the only one made by hand
				svg, err := os.ReadFile(drawing + ".svg")
				if err != nil {
					t.Fatal(err)
				}
				checkSVG(t, svg)
				continue
			}
			src, err := os.ReadFile(drawing + ".kgf")
			if err != nil {
				t.Fatal(err)
			}
			checkSVG(t, mustParseAll(t, string(src)).Render())
			for _, b := range blocks {
				// The tutorials build their files up in parts, but the cheat sheet's can be copied as they are.
				whole := strings.HasPrefix(b, "algorithm") || strings.HasPrefix(b, "system") || strings.HasPrefix(b, "flowchart") || filepath.Base(f) == "cheat-sheet.md"
				if whole && b != string(src) || !strings.Contains(string(src), b) {
					t.Errorf("%s: this is not in %s.kgf:\n%s", f, m[3], b)
				}
			}
			blocks = nil
		}
		if len(blocks) > 0 {
			t.Errorf("%s: no drawing follows this:\n%s", f, blocks[0])
		}
	}
}

// The algorithm tutorial ends with the example that build.sh checks against the recorded algorithm, so its
// answer sorts correctly.
func TestTutorialAnswerIsTheExample(t *testing.T) {
	answer, err := os.ReadFile("docs/guide/draw-an-algorithm/3-finished.kgf")
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile("examples/insertion-sort/insertion-sort.kgf")
	if err != nil {
		t.Fatal(err)
	}
	answer = regexp.MustCompile(`(?m)^#.*\n`).ReplaceAll(answer, nil) // only the tutorial has comments
	if string(answer) != string(example) {
		t.Error("the tutorial's answer differs from examples/insertion-sort")
	}
}

// Each starter in the playground is the first drawing of its tutorial, which TestGuides draws.
func TestPlaygroundStarters(t *testing.T) {
	page, err := os.ReadFile("docs/guide/playground.html")
	if err != nil {
		t.Fatal(err)
	}
	for tutorial, tag := range map[string]string{
		"draw-an-algorithm":     `<textarea[^>]*>\n(.*?)</textarea>`,
		"draw-a-system-diagram": `<script type="text/plain" id="starter-system">\n(.*?)</script>`,
		"draw-a-flowchart":      `<script type="text/plain" id="starter-flowchart">\n(.*?)</script>`,
	} {
		want, err := os.ReadFile("docs/guide/" + tutorial + "/1-starter.kgf")
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile("(?s)" + tag).FindSubmatch(page)
		if m == nil {
			t.Errorf("no starter found for %s", tutorial)
		} else if string(m[1]) != string(want) {
			t.Errorf("the starter differs from %s/1-starter.kgf:\n%s", tutorial, m[1])
		}
	}
}

// The editor suggests exactly the words that the parser accepts in each place, and colors those that start a statement.
func TestEditorKnowsEveryKeyword(t *testing.T) {
	js, err := os.ReadFile("docs/guide/playground/suggest.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ mode, list, src string }{
		{"algorithm", "declare", "algorithm\noops"},
		{"algorithm", "act", "algorithm\na: array = [1]\nstep \"\" { oops }"},
		{"algorithm", "shapes", "algorithm\na: oops"},
		{"system", "declare", "system\noops"},
		{"system", "act", "system\nA: service\nstep \"\" { oops }"},
		{"system", "shapes", "system\nA: oops"},
		{"flowchart", "declare", "flowchart\noops"},
		{"flowchart", "act", "flowchart\nA: process\nstep \"\" { oops }"},
		{"flowchart", "shapes", "flowchart\nA: oops"},
		{"", "layouts", "system\nA: service\nlayout oops"},
		{"", "colors", "system\nA: service\nmark A oops"},
	} {
		// The parser's message ends with the words it wanted. Before them may be examples, as in "a line such as A -> B".
		_, err := Parse(c.src)
		m := regexp.MustCompile(`(?:want |expected |, )(\w+(?:, \w+)* or \w+)\b`).FindStringSubmatch(err.Error())
		if m == nil {
			t.Fatalf("no list of words in %q", err)
		}
		want := regexp.MustCompile(`, | or `).Split(m[1], -1)
		pattern := `const ` + c.list + ` = "(.*?)"`
		if c.mode != "" {
			pattern = `(?s)\n  ` + c.mode + `: \{[^}]*?` + c.list + `: "(.*?)"`
		}
		found := regexp.MustCompile(pattern).FindSubmatch(js)
		if found == nil {
			t.Fatalf("no %s %s in suggest.js", c.mode, c.list)
		}
		got := strings.Fields(string(found[1]))
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("%s %s: suggest.js has %v\nthe parser has %v", c.mode, c.list, got, want)
		}
	}
}

// The page's import map must name every package that npm installs, or the editor will not load.
func TestImportMapMatchesPackages(t *testing.T) {
	page, err := os.ReadFile("docs/guide/playground.html")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)<script type="importmap">(.*?)</script>`).FindSubmatch(page)
	if m == nil {
		t.Fatal("no import map found")
	}
	var imports struct{ Imports map[string]string }
	if err := json.Unmarshal(m[1], &imports); err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile("cmd/playground/package-lock.json")
	if err != nil {
		t.Fatal(err)
	}
	var lock struct{ Packages map[string]any }
	if err := json.Unmarshal(text, &lock); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for path := range lock.Packages {
		if name, ok := strings.CutPrefix(path, "node_modules/"); ok {
			flat := strings.ReplaceAll(strings.TrimPrefix(name, "@"), "/", "-")
			want[name] = "./playground/codemirror/" + flat + ".js"
		}
	}
	if len(want) == 0 || !maps.Equal(imports.Imports, want) {
		t.Errorf("the import map has %v\nnpm installs %v", imports.Imports, want)
	}
}

// The cheat sheet's contents list every heading below them, in order. Other links on the page lead to a heading.
func TestCheatSheetContents(t *testing.T) {
	text, err := os.ReadFile("docs/guide/cheat-sheet.md")
	if err != nil {
		t.Fatal(err)
	}
	var headings, links []string
	for _, m := range regexp.MustCompile(`(?m)^###? (.*)$`).FindAllStringSubmatch(string(text), -1) {
		if m[1] != "Contents" {
			id := regexp.MustCompile(`[^\w -]`).ReplaceAllString(strings.ToLower(m[1]), "")
			headings = append(headings, strings.ReplaceAll(id, " ", "-"))
		}
	}
	_, page, _ := strings.Cut(string(text), "## Contents\n")
	contents, rest, _ := strings.Cut(page, "\n## ")
	link := regexp.MustCompile(`\]\(#([^)]+)\)`)
	for _, m := range link.FindAllStringSubmatch(contents, -1) {
		links = append(links, m[1])
	}
	for _, m := range link.FindAllStringSubmatch(rest, -1) {
		if !slices.Contains(headings, m[1]) {
			t.Errorf("a link to #%s leads nowhere", m[1])
		}
	}
	if !slices.Equal(headings, links) {
		t.Errorf("headings are %q\ncontents link to %q", headings, links)
	}
}

// Each example on the website has what the page needs, and the same notation as in examples, where the recorded
// algorithms check it. Only layouts is left out: it shows a feature, and not how something works.
func TestSiteExamples(t *testing.T) {
	shape := regexp.MustCompile("(?s)^---\ntitle: ([^\n:]+)\nsection: (Algorithms|Systems|Flowcharts)\norder: \\d+\n---\n[^\n]+\n\n```kgf\n(.*)```\n$")
	want, _ := filepath.Glob("examples/*/*.kgf")
	files, _ := filepath.Glob("docs/guide/_examples/*.md")
	if len(files) != len(want)-1 {
		t.Errorf("the website has %d examples, want %d", len(files), len(want)-1)
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m := shape.FindStringSubmatch(string(text))
		if m == nil {
			t.Errorf("%s: want a title, section and order, then one paragraph on one line, then the notation", f)
			continue
		}
		if strings.Contains(string(text), "{{") || strings.Contains(string(text), "{%") {
			t.Errorf("%s: Jekyll would replace what is in {{ or {%%", f)
		}
		name := strings.TrimSuffix(filepath.Base(f), ".md")
		src, err := os.ReadFile(filepath.Join("examples", name, name+".kgf"))
		if err != nil {
			t.Error(err)
		} else if string(src) != m[3] {
			t.Errorf("%s: the notation differs from examples/%s/%s.kgf", f, name, name)
		}
	}
}

// An AI that finds the site should find the skill too, without running any scripts.
func TestSiteLinksToSkill(t *testing.T) {
	const link = "https://raw.githubusercontent.com/jwarner112/koreograf/main/.claude/skills/koreograf/SKILL.md"
	for _, file := range []string{"docs/guide/README.md", "docs/guide/playground.html"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(text), link) {
			t.Errorf("%s does not link to the skill", file)
		}
	}
}

// An AI has only the skill to go by, so its examples must draw, and it must name everything it can use.
func TestSkill(t *testing.T) {
	text, err := os.ReadFile(".claude/skills/koreograf/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	blocks := regexp.MustCompile("(?ms)^```kgf\n(.*?)^```$").FindAllStringSubmatch(string(text), -1)
	if len(blocks) < 3 {
		t.Errorf("found %d examples, want at least one for each mode", len(blocks))
	}
	// The script holds a drawing too.
	script := regexp.MustCompile("(?s)String\\.raw`(.*?)`").FindStringSubmatch(string(text))
	if script == nil {
		t.Fatal("no notation in the script")
	}
	for _, m := range append(blocks, script) {
		d, err := Parse(m[1])
		if err != nil {
			t.Errorf("%v, in:\n%s", err, m[1])
			continue
		}
		checkSVG(t, d.Render())
	}
	words := append(slices.Clone(actions), "array", "matrix", "stack", "queue", "heap", "list", "tree", "hash", "graph", "pointer",
		"service", "database", "person", "message", "inspector", "terminal", "process", "decision", "input", "output",
		"circle", "map", "at", "layers", "force", "scenario")
	for _, c := range colors {
		words = append(words, string(c))
	}
	if !strings.Contains(string(text), "`"+separator+"`") {
		t.Error("the skill does not mention documents")
	}
	for _, w := range words {
		if !regexp.MustCompile(`\b` + w + `\b`).Match(text) {
			t.Errorf("the skill does not mention %s", w)
		}
	}
	for _, j := range append(slices.Clone(joints), "-") {
		if !strings.Contains(string(text), "`"+j+"`") {
			t.Errorf("the skill does not show the line %s", j)
		}
	}
}

// Links between the documents must lead to a file, and to a heading in it.
func TestDocumentLinks(t *testing.T) {
	files, _ := filepath.Glob("docs/*.md")
	guides, _ := filepath.Glob("docs/guide/*.md")
	files = append(append(files, guides...), "README.md", "CLAUDE.md")
	headings := func(file string) []string {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, m := range regexp.MustCompile(`(?m)^#+ (.*)$`).FindAllStringSubmatch(string(text), -1) {
			id := regexp.MustCompile(`[^\w -]`).ReplaceAllString(strings.ToLower(m[1]), "")
			ids = append(ids, strings.ReplaceAll(id, " ", "-"))
		}
		return ids
	}
	for _, f := range files {
		text, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile(`\]\(([^)\s]+)\)`).FindAllStringSubmatch(string(text), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			path, id, _ := strings.Cut(m[1], "#")
			target := f
			if path != "" {
				target = filepath.Join(filepath.Dir(f), path)
			}
			if _, err := os.Stat(target); err != nil {
				t.Errorf("%s: %v", f, err)
			} else if id != "" && !slices.Contains(headings(target), id) {
				t.Errorf("%s: a link to %s leads nowhere", f, m[1])
			}
		}
	}
}
