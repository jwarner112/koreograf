package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jwarner112/koreograf"
)

const twoDocuments = "algorithm \"One\"\na: array = [1]\n---\nalgorithm \"Two\"\nb: array = [2]\n"

// try runs the command as a shell would.
func try(stdin string, args ...string) (stdout, stderr string, code int) {
	var out, errOut bytes.Buffer
	cmd := command()
	cmd.Reader, cmd.Writer, cmd.ErrWriter = strings.NewReader(stdin), &out, &errOut
	code = start(cmd, append([]string{"koreograf"}, args...))
	return out.String(), errOut.String(), code
}

func write(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func render(t *testing.T, src string) string {
	t.Helper()
	d, err := koreograf.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	return string(d.Render())
}

func TestDraw(t *testing.T) {
	in := write(t, "steps.kgf", twoDocuments)
	first, second, _ := strings.Cut(twoDocuments, "---\n")
	for _, c := range []struct {
		name, stdin, want string
		args              []string
	}{
		{"every document", "", twoDocuments, []string{"draw", "--in", in}},
		{"short", "", twoDocuments, []string{"d", "-i", in}},
		{"piped in", twoDocuments, twoDocuments, []string{"draw"}},
		{"the first", "", first, []string{"draw", "--in", in + "#0"}},
		{"the second", "", second, []string{"draw", "--in", in + "#1"}},
		{"the second, piped in", twoDocuments, second, []string{"draw", "--in", "-#1"}},
	} {
		out, errOut, code := try(c.stdin, c.args...)
		if code != 0 || errOut != "" || out != render(t, c.want) {
			t.Errorf("%s: wrong drawing, or exit code %d and %q", c.name, code, errOut)
		}
	}
}

func TestDrawToFiles(t *testing.T) {
	in, bad := write(t, "steps.kgf", twoDocuments), write(t, "bad.kgf", "algorithm\na: arry\n")
	svg, report := filepath.Join(t.TempDir(), "out.svg"), filepath.Join(t.TempDir(), "err.txt")
	read := func(path string) string {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	out, errOut, code := try("", "draw", "-i", bad, "-o", svg, "-e", report)
	if got := read(report); code != 1 || out+errOut != "" || !strings.HasPrefix(got, bad+":2:4: ") {
		t.Errorf("a mistake: got exit code %d, %q and the report %q", code, out+errOut, got)
	}
	if _, err := os.Stat(svg); err == nil {
		t.Error("a file with a mistake was drawn")
	}
	out, errOut, code = try("", "draw", "-i", in, "-o", svg, "-e", report)
	if code != 0 || out+errOut != "" || read(svg) != render(t, twoDocuments) || read(report) != "" {
		t.Errorf("without mistakes: got exit code %d, %q and the report %q", code, out+errOut, read(report))
	}
	if _, errOut, code = try("", "draw", "-i", in+"#0", "-o", in); code != 2 || read(in) != twoDocuments {
		t.Errorf("drawing over the notation: got exit code %d and %q", code, errOut)
	}
}

func TestLint(t *testing.T) {
	bad := write(t, "bad.kgf", "algorithm\na: array = [1]\n---\n\nalgorithm\nb: arry\n")
	for _, c := range []struct {
		in, want string
		code     int
	}{
		{bad, bad + ":6:4: ", 1},
		{bad + "#0", "", 0},
		{bad + "#1", bad + "#1:3:4: ", 1},
		{bad + "#2", bad + ": there is no document 2, only 0 to 1\n", 1},
		{bad + "x", "open " + bad + "x", 1},
	} {
		out, errOut, code := try("", "lint", "--in", c.in)
		if out != "" || code != c.code || !strings.HasPrefix(errOut, c.want) || c.want == "" && errOut != "" {
			t.Errorf("%s: got exit code %d and %q, want %d and %q", c.in, code, out+errOut, c.code, c.want)
		}
	}
}

func TestBadUsage(t *testing.T) {
	for _, c := range []struct{ args, want, help string }{
		{"steps.kgf", "write koreograf draw --in steps.kgf", "COMMANDS:"},
		{"drwa", "did you mean draw?", "COMMANDS:"},
		{"draw steps.kgf", "name the file with --in", "koreograf draw --in"},
		{"lint steps.kgf", "name the file with --in", "koreograf lint --in"},
		{"draw --bad", "not defined: -bad", "koreograf draw --in"},
		{"help nope", "No help topic", ""},
	} {
		out, errOut, code := try("", strings.Fields(c.args)...)
		if code != 2 || out != "" || !strings.Contains(errOut, c.want) || !strings.Contains(errOut, c.help) {
			t.Errorf("%s: got exit code %d, %q and %q", c.args, code, out, errOut)
		}
	}
}

// Nobody is typing notation, so waiting for it would look as if the command hangs.
func TestNothingToRead(t *testing.T) {
	null, err := os.Open(os.DevNull) // like a terminal, not a file or a pipe
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	for _, name := range []string{"draw", "lint"} {
		var out, errOut bytes.Buffer
		cmd := command()
		cmd.Reader, cmd.Writer, cmd.ErrWriter = null, &out, &errOut
		if code := start(cmd, []string{"koreograf", name}); code != 2 || !strings.Contains(errOut.String(), "koreograf "+name+" --in") {
			t.Errorf("%s: got exit code %d and %q", name, code, errOut.String())
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for args, want := range map[string]string{
		"": "draw, d", "help": "draw, d", "help draw": "--out FILE", "version": "koreograf ", "--version": "koreograf ",
		"completions fish": "fish",
	} {
		if out, errOut, code := try("", strings.Fields(args)...); code != 0 || errOut != "" || !strings.Contains(out, want) {
			t.Errorf("%q: got exit code %d, %q and %q", args, code, out, errOut)
		}
	}
}
