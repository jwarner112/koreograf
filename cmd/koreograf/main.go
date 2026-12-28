// Command koreograf compiles step notation to an animated SVG.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"

	"github.com/jwarner112/koreograf"
)

// version is the commit that this was built from. .github/workflows/binaries.yml sets it with
// -ldflags "-X main.version=...".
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

// currentVersion falls back to what Go itself records, which includes the commit for "go install" and for
// "go build" in a checkout, but not for "go run".
func currentVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "unknown"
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
	scene, err := koreograf.Parse(string(src))
	if err != nil {
		return err.(koreograf.Errors).In(in)
	}
	svg := koreograf.Render(scene)
	if out == "" {
		_, err = os.Stdout.Write(svg)
		return err
	}
	return os.WriteFile(out, svg, 0o644)
}
