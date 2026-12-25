package koreograf

import (
	"flag"
	"fmt"
	"os"
)

// Main gives a program that records an algorithm its command line:
//
//	-o file.svg        write the animation (default: standard output)
//	-check mine.kgf    compare hand-written steps with the recorded run
func Main(r *Recorder) {
	out := flag.String("o", "", "write the animation to this file (default stdout)")
	check := flag.String("check", "", "compare these hand-written steps with the recorded run")
	flag.Parse()
	if err := runMain(r.Scene(), *out, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runMain(s *Scene, out, check string) error {
	if out != "" {
		if err := os.WriteFile(out, Render(s), 0o644); err != nil {
			return err
		}
	}
	if check != "" {
		src, err := os.ReadFile(check)
		if err != nil {
			return err
		}
		hand, err := Parse(string(src))
		if err != nil {
			return fmt.Errorf("%s:%w", check, err)
		}
		if err := Check(hand, s); err != nil {
			return fmt.Errorf("%s: %w", check, err)
		}
		fmt.Printf("%s: matches the algorithm\n", check)
	} else if out == "" {
		_, err := os.Stdout.Write(Render(s))
		return err
	}
	return nil
}
