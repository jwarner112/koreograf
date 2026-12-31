// Command koreograf compiles step notation to an animated SVG.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/jwarner112/koreograf"
)

// version is the release that this is, or the commit if it is not one. .github/workflows/binaries.yml sets it
// with -ldflags "-X main.version=...".
var version string

func main() {
	out := flag.String("o", "", "output file (default stdout)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: koreograf [-o out.svg] [file.kgf]\nReads standard input when no file is given.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVersion {
		fmt.Println("koreograf", currentVersion())
		return
	}
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Arg(0), *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// currentVersion is the version and the commit, as in "v0.0.1 (7e0e340)". Without a version it falls back to what Go
// itself records, which "go run" lacks.
func currentVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		info = &debug.BuildInfo{}
	}
	v := version
	if v == "" {
		v = info.Main.Version
	}
	if v == "" {
		v = "unknown"
	}
	for _, s := range info.Settings {
		// The versions that Go makes up for untagged commits already contain the commit.
		if s.Key == "vcs.revision" && len(s.Value) >= 7 && !strings.Contains(v, s.Value[:7]) {
			v += " (" + s.Value[:7] + ")"
		}
	}
	return v
}

func run(in, out string) error {
	var src []byte
	var err error
	if in == "" {
		in = "<stdin>"
		src, err = io.ReadAll(os.Stdin)
	} else {
		src, err = os.ReadFile(in)
	}
	if err != nil {
		return err
	}
	drawing, err := koreograf.Parse(string(src))
	if err != nil {
		return err.(koreograf.Errors).In(in)
	}
	svg := drawing.Render()
	if out == "" {
		_, err = os.Stdout.Write(svg)
		return err
	}
	return os.WriteFile(out, svg, 0o644)
}
