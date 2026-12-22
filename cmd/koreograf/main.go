// Command koreograf compiles step notation to an animated SVG.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jwarner112/koreograf"
)

func main() {
	out := flag.String("o", "", "output file (default stdout)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: koreograf [-o out.svg] [file.steps]\nReads standard input when no file is given.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() > 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(flag.Arg(0), *out); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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
		return fmt.Errorf("%s:%w", in, err)
	}
	svg := koreograf.Render(scene)
	if out == "" {
		_, err = os.Stdout.Write(svg)
		return err
	}
	return os.WriteFile(out, svg, 0o644)
}
