package koreograf

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const threeParts = `system "Logging in"
API: service
DB: database
API -> DB
scenario "It works"
step "ask" { send "who?" from API to DB }
scenario "It fails"
step "ask again" { send "who?" from API to DB }

---
# its own names and mode
flowchart
API: process
B: decision
API -> B
step "go" { visit API }
step "on" { visit B }
---
algorithm "Sort & search"
API: array = [2, 1]
step "swap" { swap API[0], API[1] }`

func TestDocumentsShareNothing(t *testing.T) {
	parts := strings.Split(threeParts, "---\n")
	d := mustParseAll(t, threeParts)
	if len(d.Documents) != 3 {
		t.Fatalf("got %d documents, want 3", len(d.Documents))
	}
	for i, s := range d.Documents {
		alone := mustParse(t, parts[i])
		if string(render(s)) != string(render(alone)) {
			t.Errorf("document %d differs from the same notation alone", i+1)
		}
	}
}

func TestDocumentErrors(t *testing.T) {
	const start = "start with the type of drawing, as in: algorithm \"My title\", system \"My title\" or flowchart \"My title\"; found "
	const apart = "\"---\" separates documents, so it goes on a line of its own; a dashed line is -- or -->"
	for src, want := range map[string]string{
		// Errors in every document, and a missing bracket does not hide the next one.
		"algorithm\na: array = [1,\n---\nsystem\nA: servise\n---\nflowchart\nA -> B": "3:1: expected a number, or text in quotes, found \"---\"\n5:4: expected service, database, queue\n8:1: there is no box called A",
		"system\nA: service\nstep \"s\" {\n---\nsystem\nB: service":                  "4:1: expected an action or \"}\", found \"---\"",
		"system\nA: service\n---\nsystem\nB: service\nstep \"s\" { highlight A }":    "6:22: there is no component called A",
		"---\nsystem\nA: service":                                      "1:1: " + start + "\"---\"",
		"system\nA: service\n---\n":                                    "4:1: " + start + "end of file",
		"system\nA: service\n---\nA: service":                          "4:1: " + start + "\"A\"",
		"system\n---\nsystem\nA: service":                              "2:1: nothing to draw",
		"system\nA: service\n--- system\nA: service":                   "3:5: \"---\" goes on a line of its own, found \"system\"",
		"system\nA: service\n--- \"T\"\nsystem\nA: service":            "3:5: \"---\" goes on a line of its own, found \"T\"",
		"system\nA: service\n----\nsystem\nA: service":                 "3:4: \"---\" goes on a line of its own, found \"-\"",
		"system\nA: service\n--- # B\nsystem\nB: servise":              "3:5: \"---\" goes on a line of its own: move the comment to another line\n5:4: expected service, database, queue",
		"system\nA: service\n---# B\nsystem\nB: service":               "3:4: \"---\" goes on a line of its own: move the comment to another line",
		"system\nA: service\n--- # B":                                  "3:5: \"---\" goes on a line of its own: move the comment to another line\n3:8: " + start + "end of file",
		"system\nA: service\n--- system # B\nA: service":               "3:5: \"---\" goes on a line of its own, found \"system\"",
		"system\nA: service; ---\nB: service":                          "2:13: " + apart,
		"system\nA: service\nB: service\nA --- B":                      "4:3: " + apart,
		"system\nA: service\nB: service\nA ---> B":                     "4:3: " + apart,
		"system\nA: service\nstep \"s\" { mark A } ---\nstep \"t\" {}": "3:21: " + apart,
	} {
		_, err := Parse(src)
		if err == nil {
			t.Errorf("no error for:\n%s", src)
			continue
		}
		got, wanted := strings.Split(err.Error(), "\n"), strings.Split(want, "\n")
		if !slices.EqualFunc(got, wanted, strings.HasPrefix) {
			t.Errorf("%s\ngot  %v\nwant %s", src, err, want)
		}
	}
}

func TestDocumentsAreDrawnApart(t *testing.T) {
	d := mustParseAll(t, threeParts)
	svg := d.Render()
	checkSVG(t, svg)
	checkIDs(t, string(svg))
	for what, want := range map[string]int{
		`<g class="document"`: 3, `<g class="scenario"`: 2, `class="marker tall"`: 3, `class="marker"`: 1, `<script>`: 1, `class="track"`: 1,
		`data-step="0" role="button" tabindex="0" aria-label="Logging in: It works"`:                           1,
		`data-step="2" role="button" tabindex="0" aria-label="It fails"`:                                       1,
		`data-step="4" role="button" tabindex="0" aria-label="Part 2"`:                                         1,
		`data-step="7" role="button" tabindex="0" aria-label="Sort &amp; search"`:                              1,
		`<title>Logging in, Part 2, Sort &amp; search</title>`:                                                 1,
		`<desc>Logging in: It works: ask. It fails: ask again. Part 2: go; on. Sort &amp; search: swap</desc>`: 1,
	} {
		if n := strings.Count(string(svg), what); n != want {
			t.Errorf("found %s %d times, want %d", what, n, want)
		}
	}
	// As large as the largest.
	size := regexp.MustCompile(` width="([\d.]+)" height="([\d.]+)" viewBox`)
	var width, height float64
	for _, s := range d.Documents {
		l := newLayout(s)
		width, height = max(width, l.width, s.textW()), max(height, l.height+footerH)
	}
	if m := size.FindSubmatch(svg); string(m[1]) != num(width) || string(m[2]) != num(height) {
		t.Errorf("it is %s by %s, want %s by %s", m[1], m[2], num(width), num(height))
	}
}

// Every document moves at the pace of its own mode, and starts once the one before has been held.
func TestDocumentsKeepTheirPace(t *testing.T) {
	d := mustParseAll(t, threeParts)
	times := d.timings()
	end := 0.0
	for i, s := range d.Documents {
		if times[i].transition != s.pace() {
			t.Errorf("document %d moves for %v, want %v", i+1, times[i].transition, s.pace())
		}
		for k := range s.Frames {
			if start := times[i].startOf(k); (i > 0 || k > 0) && num(start) != num(end) {
				t.Errorf("document %d, step %d starts at %v, want %v", i+1, k, start, end)
			}
			end = times[i].settleOf(k) + s.holdOf(k)
		}
		if times[i].duration != times[0].duration {
			t.Errorf("document %d thinks the drawing lasts %v, not %v", i+1, times[i].duration, times[0].duration)
		}
	}
}

func TestOnlyOneDocumentCanBeChecked(t *testing.T) {
	file := filepath.Join(t.TempDir(), "two.kgf")
	if err := os.WriteFile(file, []byte("algorithm\na: array = [1]\n---\nalgorithm\na: array = [1]"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewAlgorithm("")
	NewArray(r, "a", []int{1})
	if err := runMain(r.Scene(), "", file); err == nil || !strings.Contains(err.Error(), "has 2 documents") {
		t.Errorf("got %v", err)
	}
}

// One document can be compiled alone. Its errors count lines from its own start, and those in
// the others do not matter.
func TestParseDocument(t *testing.T) {
	for _, c := range []struct {
		src  string
		n    int
		want string
	}{
		{"algorithm\na: arry\n---\nalgorithm\na: array = [1]\n", 1, ""},
		{"algorithm\na: array = [1]\n---\nalgorithm\na: arry\n", 1, "2:4: "},
		{"algorithm\na: array = [1]\n--- # no\nalgorithm\na: array = [1]\n", 0, "3:5: "},
		{"algorithm\na: array = [1]\n--- # no\nalgorithm\na: array = [1]\n", 1, ""},
		{"algorithm\na: array = [1]\n--- algorithm\na: array = [1]\n", 1, "1:5: "},
		{"algorithm\na: array = [1]\n---", 1, "1:4: start with"},
		{"algorithm\na: array = [1]\n", 1, "there is no document 1, only document 0"},
	} {
		d, err := ParseDocument(c.src, c.n)
		if c.want == "" {
			if err != nil || len(d.Documents) != 1 {
				t.Errorf("document %d of %q: %v", c.n, c.src, err)
			}
		} else if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("document %d of %q: got %v, want %q", c.n, c.src, err, c.want)
		}
	}
}
