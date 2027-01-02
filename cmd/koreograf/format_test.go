package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const (
	untidy = "algorithm\na: array = [1,2]\n"
	tidy   = "algorithm\n\na: array = [1, 2]\n"
)

func TestFormat(t *testing.T) {
	bad, good, broken := write(t, "bad.kgf", untidy), write(t, "good.kgf", tidy), write(t, "broken.kgf", "algorithm\na: arry\n")
	two := write(t, "two.kgf", untidy+"---\nsystem\nA: service\n")
	both := tidy + "\n---\n\n"
	for _, c := range []struct {
		args, out, err string
		code           int
	}{
		{"format --in " + bad, tidy, "", 0},
		{"fmt -i " + bad + " -i " + good, both + tidy, "", 0},
		{"f -i " + two + "#1", "system\n\nA: service\n", "", 0},
		{"fmt -l -i " + bad + " -i " + good, bad + "\n", "", 1},
		{"fmt -l -i " + good, "", "", 0},
		{"fmt -l -i " + broken + " -i " + bad, bad + "\n", broken + ":2:4: ", 1},
		{"fmt -i " + broken + " -i " + bad, "", broken + ":2:4: ", 1},
		{"fmt -l -i " + two + "#1", "", "leave out the #", 2},
		{"fmt -l -i " + bad + " -o x.kgf", "", "take no --out", 2},
		{"fmt -i " + bad + " -i " + good + " -o " + good, "", "choose another file", 2},
		{"fmt -i " + two + "#1 -o " + two, "", "choose another file", 2},
		{"fmt -i - -i -", "", "only be read once", 2},
	} {
		out, errOut, code := try("", strings.Fields(c.args)...)
		if out != c.out || code != c.code || !strings.HasPrefix(errOut, c.err) && !strings.Contains(errOut, c.err) || c.err == "" && errOut != "" {
			t.Errorf("%s: got exit code %d, %q and %q", c.args, code, out, errOut)
		}
	}
	if out, _, code := try(untidy, "fmt"); code != 0 || out != tidy {
		t.Errorf("piped in: got exit code %d and %q", code, out)
	}
	if _, errOut, code := try("", "fmt", "-i", bad, "-o", bad); code != 0 {
		t.Errorf("over itself: got exit code %d and %q", code, errOut)
	}
	if text, _ := os.ReadFile(bad); string(text) != tidy {
		t.Errorf("over itself: wrote %q", text)
	}
}

// What -d shows is what patch needs to make the same change.
func TestDifference(t *testing.T) {
	if _, err := exec.LookPath("patch"); err != nil {
		t.Skip("there is no patch here")
	}
	lines := strings.Repeat("same\n", 20)
	for _, c := range []struct{ before, after string }{
		{untidy, tidy},
		{"a\n" + lines + "b\n" + lines + "c", "x\n" + lines + "b\nnew\n" + lines + "c\n"},
		{"a\nb\n" + lines[:30] + "c\n", "b\n" + lines[:30] + "c\nd\n"},
	} {
		file := write(t, "file", c.before)
		cmd := exec.Command("patch", "-s", file)
		cmd.Stdin = strings.NewReader(difference("file", c.before, c.after))
		out, err := cmd.CombinedOutput()
		if got, _ := os.ReadFile(file); err != nil || string(got) != c.after {
			t.Errorf("patch made %q of %q, want %q: %v %s", got, c.before, c.after, err, out)
		}
	}
}

// Several files make one drawing, and each mistake names its own file.
func TestSeveralFiles(t *testing.T) {
	one, two := write(t, "one,1.kgf", untidy), write(t, "two.kgf", "system\nA: service\n")
	out, errOut, code := try("", "draw", "--in", one, "--in", two)
	if code != 0 || out != render(t, untidy+"---\nsystem\nA: service\n") {
		t.Errorf("got exit code %d and %q, or the wrong drawing", code, errOut)
	}
	x, y := write(t, "x.kgf", "algorithm\na: arry\n"), write(t, "y.kgf", "system\nA: servic\n")
	_, errOut, code = try("", "lint", "--in", x, "--in", two, "--in", y)
	if code != 1 || !strings.HasPrefix(errOut, x+":2:4: ") || !strings.Contains(errOut, "\n"+y+":2:4: ") {
		t.Errorf("got exit code %d and %q", code, errOut)
	}
}
