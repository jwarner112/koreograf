// Command koreograf compiles step notation to an animated SVG.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/jwarner112/koreograf"
	"github.com/urfave/cli/v3"
)

// version is the release that this is, or the commit if it is not one. .github/workflows/binaries.yml sets it
// with -ldflags "-X main.version=...".
var version string

func main() {
	cli.VersionPrinter = func(cmd *cli.Command) {
		fmt.Fprintln(cmd.Root().Writer, "koreograf", cmd.Root().Version)
	}
	if err := command().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		var usage usageError
		if errors.As(err, &usage) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}

// usageError is a mistake in the command line itself, rather than in a file.
type usageError struct{ error }

func command() *cli.Command {
	return &cli.Command{
		Name:            "koreograf",
		Usage:           "compile step notation to an animated SVG",
		UsageText:       "koreograf [-o out.svg] [file.kgf]",
		Description:     "Reads standard input when no file is given.",
		Version:         currentVersion(),
		HideHelpCommand: true, // or a file could not be called "help"
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "o", Usage: "write the SVG to `FILE` (default stdout)", TakesFile: true, Local: true},
		},
		Commands: []*cli.Command{licensesCommand()},
		OnUsageError: func(_ context.Context, cmd *cli.Command, err error, _ bool) error {
			return badUsage(cmd, err)
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if n := cmd.Args().Len(); n > 1 {
				return badUsage(cmd, fmt.Errorf("expected one file, found %d", n))
			}
			return run(cmd.Args().First(), cmd.String("o"))
		},
	}
}

func badUsage(cmd *cli.Command, err error) error {
	return usageError{fmt.Errorf("%w\nusage: %s\nRun %s -h for help.", err, cmd.UsageText, cmd.FullName())}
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
