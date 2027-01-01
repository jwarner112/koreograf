package koreograf

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func commentTexts(comments []token) (all []string) {
	for _, c := range comments {
		all = append(all, c.text)
	}
	return all
}

// about lists the comments of every statement and action, each after its first word.
func about(tree []statement) (all []string) {
	for _, s := range tree {
		all = append(all, s.first.text+": "+strings.Join(commentTexts(s.comments), " "))
		if step, ok := s.body.(*stepSyntax); ok {
			all = append(all, about(step.actions)...)
		}
	}
	return all
}

func TestCommentsStayInTree(t *testing.T) {
	for _, test := range []struct {
		name, src  string
		all, about []string
	}{
		{"algorithm", `# file
algorithm "A # in a title" # mode
# loose

# above 1
  # above 2
a: array = [1, # one
  # two
  2] # after
b: array = ["#"]; c: array = [3] # last on its line
# of the step
step "x # y" { # caption
  # of the mark
  mark a[0], # first
    a[1] # second
  # loose in the step

  highlight b[0]; highlight c[0] # of c
  # at its end
} # closed
# at the end`,
			strings.Split("# file|# mode|# loose|# above 1|# above 2|# one|# two|# after|# last on its line|# of the step|# caption|# of the mark|# first|# second|# loose in the step|# of c|# at its end|# closed|# at the end", "|"),
			[]string{"a: # above 1 # above 2 # one # two # after", "b: ", "c: # last on its line", "step: # of the step # caption # closed",
				"mark: # of the mark # first # second", "highlight: ", "highlight: # of c"}},
		{"system", "system\n# a part\nA: service { # inside\n  x: 1 # x\n}\nstep \"s\" { set A.x = 2 } # one line",
			[]string{"# a part", "# inside", "# x", "# one line"},
			[]string{"A: # a part # inside # x", "step: # one line", "set: "}},
		{"flowchart", "flowchart\nA: terminal #no space\n#\nstep \"s\" {\n  visit A #\n}",
			[]string{"#no space", "#", "#"}, []string{"A: #no space", "step: #", "visit: #"}},
		{"Windows line endings", "flowchart\r\nA: terminal # a\r\n", []string{"# a"}, []string{"A: # a"}},
		{"errors", "algorithm # mode\n# above\na: arry = [1] # typo\nstep \"s\" { # caption\n  mark # nothing\n  highlight a # fine",
			[]string{"# mode", "# above", "# typo", "# caption", "# nothing", "# fine"},
			[]string{"a: # above # typo", "step: # caption", "mark: # nothing", "highlight: # fine"}},
		{"unknown mode", "# top\ndrawing # what", []string{"# top", "# what"}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			p, tree, _ := read(scan(test.src))
			if got := commentTexts(p.comments()); !slices.Equal(got, test.all) {
				t.Errorf("comments:\n got %q\nwant %q", got, test.all)
			}
			if got := about(tree); !slices.Equal(got, test.about) {
				t.Errorf("about:\n got %q\nwant %q", got, test.about)
			}
		})
	}
}

// Each document keeps its own comments, with their places in the whole file.
func TestCommentsInDocuments(t *testing.T) {
	documents, errs := split(scan("# é one\nsystem\nA: service # two\n# three\n---\n# four\n  # five\nflowchart\n# six"))
	if len(errs) > 0 || len(documents) != 2 {
		t.Fatal(len(documents), errs)
	}
	want := [][]token{
		{{kind: comment, text: "# é one", line: 1, col: 1}, {kind: comment, text: "# two", line: 3, col: 12}, {kind: comment, text: "# three", line: 4, col: 1}},
		{{kind: comment, text: "# four", line: 6, col: 1}, {kind: comment, text: "# five", line: 7, col: 3}, {kind: comment, text: "# six", line: 9, col: 1}},
	}
	for i, toks := range documents {
		p, _, err := read(toks)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.comments(); !slices.Equal(got, want[i]) {
			t.Errorf("document %d: got %v, want %v", i+1, got, want[i])
		}
	}
}

// A comment after every line, except between documents, changes no drawing, and none of them is lost.
func TestCommentsChangeNothing(t *testing.T) {
	files, _ := filepath.Glob("examples/*/*.kgf")
	if len(files) == 0 {
		t.Fatal("no examples")
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := Parse(string(src))
		if err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(string(src), "\n")
		added := 0
		for i, line := range lines {
			if line != separator {
				lines[i] += " # \"note\" {"
				added++
			}
		}
		commented := strings.Join(lines, "\n")
		drawing, err := Parse(commented)
		if err != nil {
			t.Errorf("%s: %v", file, err)
			continue
		}
		if string(drawing.Render()) != string(plain.Render()) {
			t.Errorf("%s: comments change the drawing", file)
		}
		kept := 0
		documents, _ := split(scan(commented))
		for _, toks := range documents {
			p, _, _ := read(toks)
			kept += len(p.comments())
		}
		if kept != added {
			t.Errorf("%s: kept %d comments of %d", file, kept, added)
		}
	}
}
