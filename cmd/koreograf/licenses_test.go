package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func runCommand(args ...string) (stdout string, err error) {
	var out, errOut bytes.Buffer
	cmd := command()
	cmd.Writer, cmd.ErrWriter = &out, &errOut
	err = cmd.Run(context.Background(), append([]string{"koreograf"}, args...))
	return out.String(), err
}

// The names and their order must not change. New ones go at the end.
func TestLicensesList(t *testing.T) {
	const want = `LICENSE                NAME            DESCRIPTION
GPL3+ with exceptions  koreograf-bin   terms for the koreograf CLI itself
GPL3+ with exceptions  koreograf-lib   details on the exceptions listed in the koreograf-bin license
the creator's choice   generated-svgs  applies to generated SVGs, including the embedded script and styles
BSD-3-Clause           golang          the Go runtime and standard library
MIT                    urfave-cli      applies to use of github.com/urfave/cli/v3
`
	got, err := runCommand("licenses")
	if err != nil || got != want {
		t.Errorf("got %v and\n%s\nwant\n%s", err, got, want)
	}
}

// Each text is whole, and the same as where it comes from. The one for the Go package is
// a guide to the exceptions, so it only has to point to them.
func TestLicensesShow(t *testing.T) {
	read := func(path ...string) string {
		text, err := os.ReadFile(filepath.Join(path...))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	_, notice, ok := strings.Cut(read("../../README.md"), "\n## License\n\n")
	if !ok || !strings.Contains(notice, "### Exception for generated SVGs") || !strings.Contains(notice, "### Exception for programs that record algorithms") {
		t.Fatal("the README's last section should be its license, with both exceptions")
	}
	// The README's links would mean nothing in plain text.
	notice, _, _ = strings.Cut(notice, "\n<!-- Links -->\n")
	notice = regexp.MustCompile(`\[([^\]]*)\]\[\w{3}\]`).ReplaceAllString(notice, "$1")
	const svgHeading = "### Exception for generated SVGs\n"
	_, svgs, _ := strings.Cut(notice, svgHeading)
	svgs, _, _ = strings.Cut(svgs, "\n###")
	svgs = svgHeading + svgs
	own := notice + "\n---\n\n" + read("../../LICENSE")
	texts := map[string]string{
		"koreograf-bin":  own,
		"generated-svgs": svgs,
		"golang":         read(goOutput(t, "env", "GOROOT"), "LICENSE"),
		"urfave-cli":     read(goOutput(t, "list", "-m", "-f", "{{.Dir}}", "github.com/urfave/cli/v3"), "LICENSE"),
	}
	for _, l := range licenses {
		name, want := l.name, texts[l.name]
		got, err := runCommand("licenses", "--show", name)
		if name == "koreograf-lib" {
			if err != nil || !strings.HasPrefix(got, "All terms for koreograf-bin apply") || !strings.Contains(got, "koreograf licenses --show koreograf-bin\n") {
				t.Errorf("%s: should start by pointing to koreograf-bin, got %v and %q", name, err, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
		} else if got != want {
			t.Errorf("%s: differs from its source: run sh cmd/koreograf/licenses.sh", name)
		}
	}
}

// Every library in the command has a license in the list, and the list has nothing else.
func TestLicensesCoverEveryLibrary(t *testing.T) {
	modules := strings.Fields(goOutput(t, "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "."))
	slices.Sort(modules)
	modules = slices.Compact(modules)
	var listed []string
	for _, l := range licenses {
		if l.module != "" {
			listed = append(listed, l.module)
		}
	}
	slices.Sort(listed)
	if !slices.Equal(modules, listed) {
		t.Errorf("the command contains %v, but its licenses cover %v", modules, listed)
	}
}

func TestLicensesErrors(t *testing.T) {
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"licenses", "--show", "mit"}, `there is no license called "mit" (want koreograf-bin, koreograf-lib, generated-svgs, golang, urfave-cli)`},
		{[]string{"licenses", "--show", ""}, `there is no license called ""`},
		{[]string{"licenses", "go"}, `unexpected "go": name a license with --show`},
		{[]string{"licenses", "-o", "x.svg"}, "flag provided but not defined: -o"},
	} {
		out, err := runCommand(c.args...)
		var usage usageError
		if !errors.As(err, &usage) || !strings.Contains(err.Error(), c.want) || out != "" {
			t.Errorf("%q: got %q and error %v, want %q", c.args, out, err, c.want)
		}
	}
}

func goOutput(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go %v: %v", args, err)
	}
	return strings.TrimSpace(string(out))
}
