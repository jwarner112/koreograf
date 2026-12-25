package koreograf

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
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
				whole := strings.HasPrefix(b, "algorithm")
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
