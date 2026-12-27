package koreograf

import (
	"encoding/json"
	"html"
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

// Every block of notation in a guide must be part of the file that the next
// drawing is made from, so that readers who follow along get what is shown.
func TestGuides(t *testing.T) {
	files, _ := filepath.Glob("docs/guide/*.md")
	if len(files) == 0 {
		t.Fatal("no guides found")
	}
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
			src, err := os.ReadFile(drawing + ".kgf")
			if err != nil {
				t.Fatal(err)
			}
			checkSVG(t, Render(mustParse(t, string(src))))
			for _, b := range blocks {
				// The tutorial builds its files up in parts, but the cheat sheet's can be copied as they are.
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

// The README's snippets are whole files too, though most are not drawn beside it.
func TestReadmeSnippets(t *testing.T) {
	text, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	snippets := regexp.MustCompile("(?ms)^```text\n(.*?)^```$").FindAllStringSubmatch(string(text), -1)
	if len(snippets) == 0 {
		t.Fatal("no snippets found")
	}
	for _, m := range snippets {
		s, err := Parse(m[1])
		if err != nil {
			t.Errorf("%v, in:\n%s", err, m[1])
			continue
		}
		checkSVG(t, Render(s))
	}
}

// The tutorial tells readers that its answer matches the recorded algorithm,
// which build.sh checks for the example.
func TestTutorialAnswerIsTheExample(t *testing.T) {
	answer, err := os.ReadFile("docs/guide/tutorial/5-finished.kgf")
	if err != nil {
		t.Fatal(err)
	}
	example, err := os.ReadFile("examples/insertion-sort/insertion-sort.kgf")
	if err != nil {
		t.Fatal(err)
	}
	if string(answer) != string(example) {
		t.Error("the tutorial's answer differs from examples/insertion-sort")
	}
}

// The playground should not greet anyone with an error.
func TestPlaygroundStartsWithADrawing(t *testing.T) {
	page, err := os.ReadFile("docs/guide/playground.html")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)<textarea[^>]*>\n(.*?)</textarea>`).FindSubmatch(page)
	if m == nil {
		t.Fatal("no text box found")
	}
	checkSVG(t, Render(mustParse(t, html.UnescapeString(string(m[1])))))
}

// The editor colors exactly the words that the parser accepts at the start of a statement.
func TestEditorKnowsEveryKeyword(t *testing.T) {
	want := []string{"algorithm", "system", "flowchart"}
	for _, src := range []string{"algorithm\noops", "algorithm\narray a = [1]\nstep \"\" { oops }", "system\nA: service\nstep \"\" { oops }", "flowchart\nA: process\nstep \"\" { oops }"} {
		_, err := Parse(src)
		m := regexp.MustCompile(`\(want (.*)\)`).FindStringSubmatch(err.Error())
		if m == nil {
			t.Fatalf("no list of words in %q", err)
		}
		for _, w := range regexp.MustCompile(`\w+`).FindAllString(m[1], -1) {
			if w != "a" && w != "or" && !slices.Contains(want, w) {
				want = append(want, w)
			}
		}
	}
	js, err := os.ReadFile("docs/guide/playground/editor.js")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?s)keywords = new Set\((.*?)\.split`).FindSubmatch(js)
	if m == nil {
		t.Fatal("no keywords found in editor.js")
	}
	got := regexp.MustCompile(`\w+`).FindAllString(string(m[1]), -1)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("editor.js has %v\nthe parser has %v", got, want)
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
