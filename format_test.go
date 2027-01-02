package koreograf

import (
	"bytes"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// said lists everything that formatting has to keep: the words, without commas and line breaks, and the comments.
// Declarations may move, so the order does not count.
func said(src string) (words, comments []string) {
	for _, t := range scan(src) {
		if t.comment != nil {
			comments = append(comments, strings.ReplaceAll(t.comment.text, " ", ""))
		}
		switch {
		case t.kind == newline || t.kind == eof || t.is(","):
		case t.is(".."): // in a map, the same as two dots
			words = append(words, ".", ".")
		default:
			words = append(words, t.asWritten())
		}
	}
	slices.Sort(words)
	slices.Sort(comments)
	return words, comments
}

// checkFormat formats a source, and checks that nothing is lost and that doing it again changes nothing.
func checkFormat(t *testing.T, src string) string {
	t.Helper()
	got := format(src)
	words, comments := said(src)
	gotWords, gotComments := said(got)
	if !slices.Equal(words, gotWords) || !slices.Equal(comments, gotComments) {
		t.Errorf("something was lost:\n%s\nbecame\n%s", src, got)
	}
	if again := format(got); again != got {
		t.Errorf("formatting twice changes\n%s\nto\n%s\nfrom\n%s", got, again, src)
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.TrimRight(line, " \t") != line {
			t.Errorf("spaces at the end of %q", line)
		}
	}
	return got
}

// The grammar makes up everything that could be written, and comments go wherever a line ends.
func TestFormatKeepsEverything(t *testing.T) {
	g := wholeGrammar(t)
	rnd := rand.New(rand.NewSource(1))
	for range 6000 {
		var words []string
		g.write(g["File"], rnd, &words)
		if len(words) > 400 {
			continue
		}
		for i, w := range words {
			beside := i > 0 && words[i-1] == "---" || i+1 < len(words) && words[i+1] == "---"
			if w == "\n" && !beside && rnd.Intn(3) == 0 {
				words[i] = []string{"# c\n", "#c\n", "\n# c\n", "\n\n", "#a:b\n\n"}[rnd.Intn(5)]
			}
		}
		src := strings.Join(words, " ")
		if !g.follows(t, src) {
			continue
		}
		if got := checkFormat(t, src); !t.Failed() && !g.follows(t, got) {
			t.Errorf("no longer allowed:\n%s\nbecame\n%s", src, got)
		}
		if t.Failed() {
			return
		}
	}
}

// Nothing that is drawn may change.
func TestFormatKeepsDrawings(t *testing.T) {
	for _, pattern := range []string{"examples/*/*.kgf", "docs/guide/*/*.kgf"} {
		files, _ := filepath.Glob(pattern)
		for _, file := range files {
			src, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			got := checkFormat(t, string(src))
			if !bytes.Equal(mustParseAll(t, string(src)).Render(), mustParseAll(t, got).Render()) {
				t.Errorf("%s: drawn differently", file)
			}
		}
	}
}

// Each rule of the style, as agreed with the user.
func TestFormatStyle(t *testing.T) {
	const a = "algorithm\n\na: array = [1, 2]\n"
	long := strings.Repeat("x", 90)
	for _, c := range []struct{ name, src, want string }{
		{"one line stays", a + "step \"x\"{mark a[0];unmark a[1];swap a[0],a[1];}", a + "\nstep \"x\" { mark a[0]; unmark a[1]; swap a[0], a[1] }\n"},
		{"several lines stay", a + "step \"x\" {\nmark a[0] }", a + "\nstep \"x\" {\n  mark a[0]\n}\n"},
		{"four actions", a + "step \"x\" { mark a[0]; mark a[1]; unmark; mark a }", a + "\nstep \"x\" {\n  mark a[0]\n  mark a[1]\n  unmark\n  mark a\n}\n"},
		{"100 characters", a + "step \"" + long[:79] + "\" { mark a[0] }", a + "\nstep \"" + long[:79] + "\" {\n  mark a[0]\n}\n"},
		{"99 characters", a + "step \"" + long[:78] + "\" { mark a[0] }", a + "\nstep \"" + long[:78] + "\" { mark a[0] }\n"},
		{"no actions", a + "step \"x\" {\n}", a + "\nstep \"x\" {}\n"},
		{"blank lines between actions", a + "step \"x\" {\n\nmark a[0]\n\n\nunmark\n\n}", a + "\nstep \"x\" {\n  mark a[0]\n\n  unmark\n}\n"},
		{"graph", "algorithm\ng: graph = {alpha: 1, b, alpha-b: 2,\n\nb->c}\nlayout g at {b: 0 0}",
			"algorithm\n\ng: graph = {\n    alpha: 1,\n        b,\n  alpha-b: 2,\n\n  b->c,\n}\nlayout g at { b: 0 0 }\n"},
		{"list", "algorithm\nl: list = {\none: 1, n2: 2}", "algorithm\n\nl: list = {\n  one: 1,\n   n2: 2,\n}\n"},
		{"array", "algorithm\na: array = [1,\n2, # two\n3]", "algorithm\n\na: array = [\n  1, 2, # two\n  3,\n]\n"},
		{"matrix", "algorithm\nm: matrix = [[1, 20],\n[300, 4]]", "algorithm\n\nm: matrix = [\n  [  1, 20],\n  [300,  4],\n]\n"},
		{"hash table", "algorithm\nh: hash[12] = [1: {6,\n11}, 10: {\"a\": 8}]", "algorithm\n\nh: hash[12] = [\n   1: {6, 11},\n  10: {\"a\": 8},\n]\n"},
		{"map", "algorithm\ng: graph = {A-Bee}\nlayout g map {\n. Bee .\nA .. }", "algorithm\n\ng: graph = {\n  A-Bee,\n}\nlayout g map {\n  . Bee .\n  A .   .\n}\n"},
		{"order", "algorithm\na: array = [1]\nb: array = [2]\nc: array = [3]\nmark b[0], a[0]\nlo: pointer at a[0]\nx: pointer at c[0]\nnil: pointer at _\nhi: pointer at a[0]\nmark c[0]",
			"algorithm\n\na: array = [1]\nlo: pointer at a[0]\nhi: pointer at a[0]\n\nb: array = [2]\n\nc: array = [3]\nx: pointer at c[0]\nnil: pointer at _\n\nmark b[0], a[0]\nmark c[0]\n"},
		{"comment inside a row", "algorithm\nm: matrix = [\n[1, 20], # beside\n[300, # inside\n4]]", "algorithm\n\nm: matrix = [\n  [  1, 20], # beside\n  # inside\n  [300,  4],\n]\n"},
		{"comment inside a bucket", "algorithm\nh: hash[3] = [0: {6, # inside\n9}]", "algorithm\n\nh: hash[3] = [\n  # inside\n  0: {6, 9},\n]\n"},
		{"later marks", "algorithm\na: array = [1, 2]\nb: array = [3]\nmark a[1] blue\nmark a, b red\nmark a[0] blue", "algorithm\n\na: array = [1, 2]\nmark a[1] blue\n\nb: array = [3]\n\nmark a, b red\nmark a[0] blue\n"},
		{"system", "system\nA: service\nM \"m\": message {a: 1;bcd: 2}\nB: service { x: 1; \"long one\": 2; s { y: 1 } }\nmark A\nA->B:\"z\"\nlayout map {A B}\nG: group {A,B}",
			"system\n\nA: service\n\nB: service {\n           x: 1\n  \"long one\": 2\n  s { y: 1 }\n}\n\nM \"m\": message { a: 1; bcd: 2 }\n\nG: group { A, B }\n\nlayout map { A B }\n\nA -> B: \"z\"\n\nmark A\n"},
		{"long list", a + "step \"x\" { highlight " + strings.Repeat("a[0], ", 16) + "a[1] }", a + "\nstep \"x\" {\n  highlight " + strings.Repeat("a[0],\n            ", 16) + "a[1]\n}\n"},
		{"short list", a + "step \"x\" {\nhighlight a[0],\na[1]\n}", a + "\nstep \"x\" {\n  highlight a[0], a[1]\n}\n"},
		{"comments", "#one\n#kgf:x\n##\nalgorithm\na: array = [1] #a\nbc: array = [2]   # b\n\n# far\n\n# near\nstep \"x\" { #c\n# d\n}\n#end",
			"# one\n#kgf:x\n##\nalgorithm\n\na: array = [1]  # a\nbc: array = [2] # b\n\n# far\n\n# near\nstep \"x\" { # c\n  # d\n}\n\n# end\n"},
		{"documents and scenarios", "flowchart\nA: terminal\nscenario \"s\"\nstep \"x\" {visit A}\n---\nsystem\nA: service", "flowchart\n\nA: terminal\n\nscenario \"s\"\n\nstep \"x\" { visit A }\n\n---\n\nsystem\n\nA: service\n"},
	} {
		if got := checkFormat(t, c.src); got != c.want {
			t.Errorf("%s: got\n%s\nwant\n%s", c.name, got, c.want)
		}
	}
	if _, err := Format("algorithm\na: arry"); err == nil {
		t.Error("formatted something with a mistake")
	}
	if got, err := FormatDocument("algorithm\na: arry\n---\nsystem\nA: service", 1); err != nil || got != "system\n\nA: service\n" {
		t.Errorf("one document: got %q and %v", got, err)
	}
}

// The style guide shows exactly what the formatter writes, and the skill shows only that.
func TestStyleGuide(t *testing.T) {
	for file, fence := range map[string]string{"docs/guide/style-guide.md": "", ".claude/skills/koreograf/SKILL.md": "kgf"} {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		found := 0
		for i, block := range strings.Split(string(text), "```") {
			src, ok := strings.CutPrefix(block, fence+"\n")
			if i%2 == 0 || !ok {
				continue
			}
			found++
			if got, err := Format(src); err != nil || got != src {
				t.Errorf("%s: this is not formatted (%v):\n%s\nit should be\n%s", file, err, src, got)
			}
		}
		if found < 4 {
			t.Errorf("%s: found only %d examples", file, found)
		}
	}
}
