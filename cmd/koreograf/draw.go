package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/jwarner112/koreograf"
	"github.com/urfave/cli/v3"
)

// standard is what a flag for a file says for standard input, output or error, which is also its default.
const standard = "-"

// reportedError has been written where --err says, so it is not printed again.
type reportedError struct{ error }

func inFlag() cli.Flag {
	return &cli.StringFlag{Name: "in", Aliases: []string{"i"}, Value: standard, HideDefault: true, TakesFile: true,
		Usage: "read the notation from `FILE`, or only its first document with FILE#0 (default: standard input)"}
}

func drawCommand() *cli.Command {
	return &cli.Command{
		Name:      "draw",
		Aliases:   []string{"d"},
		Usage:     "turn notation into an SVG",
		UsageText: "koreograf draw --in steps.kgf --out steps.svg\nkoreograf draw < steps.kgf > steps.svg",
		Flags: []cli.Flag{
			inFlag(),
			&cli.StringFlag{Name: "out", Aliases: []string{"o"}, Value: standard, HideDefault: true, TakesFile: true,
				Usage: "write the SVG to `FILE` (default: standard output)"},
			&cli.StringFlag{Name: "err", Aliases: []string{"e"}, Value: standard, HideDefault: true, TakesFile: true,
				Usage: "write what is wrong to `FILE`, which is empty if nothing is (default: standard error)"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if err := checkInput(cmd); err != nil {
				return err
			}
			in, out, report := cmd.String("in"), cmd.String("out"), cmd.String("err")
			file, _, _ := cutDocument(in)
			if sameFile(file, out) || sameFile(file, report) || sameFile(out, report) {
				return badUsage(cmd, "--in, --out and --err need different files")
			}
			err := draw(cmd, in, out)
			if report == standard {
				return err
			}
			text := ""
			if err != nil {
				text = err.Error() + "\n"
			}
			if failed := os.WriteFile(report, []byte(text), 0o644); failed != nil {
				return errors.Join(err, failed)
			}
			if err != nil {
				return reportedError{err}
			}
			return nil
		},
	}
}

func lintCommand() *cli.Command {
	return &cli.Command{
		Name:      "lint",
		Aliases:   []string{"l"},
		Usage:     "report what is wrong with notation, without drawing it",
		UsageText: "koreograf lint --in steps.kgf\nkoreograf lint < steps.kgf",
		Flags:     []cli.Flag{inFlag()},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if err := checkInput(cmd); err != nil {
				return err
			}
			_, err := parse(cmd, cmd.String("in"))
			return err
		},
	}
}

// checkInput makes sure that there is something to read, instead of waiting for someone to type it.
func checkInput(cmd *cli.Command) error {
	if cmd.Args().Present() {
		return badUsage(cmd, "unexpected %q: name the file with --in", cmd.Args().First())
	}
	if name, _, _ := cutDocument(cmd.String("in")); name != standard {
		return nil
	}
	if f, ok := cmd.Root().Reader.(*os.File); ok {
		if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return badUsage(cmd, "nothing to read: name a file with --in, or pipe one in")
		}
	}
	return nil
}

func draw(cmd *cli.Command, in, out string) error {
	drawing, err := parse(cmd, in)
	if err != nil {
		return err
	}
	svg := drawing.Render()
	if out == standard {
		_, err = cmd.Root().Writer.Write(svg)
		return err
	}
	return os.WriteFile(out, svg, 0o644)
}

// parse reads a file, or the one document of it that the name ends with. Mistakes are at
// file:line:column, or at file#document:line:column, which counts lines from the document's start.
func parse(cmd *cli.Command, in string) (*koreograf.Drawing, error) {
	name, document, one := cutDocument(in)
	var src []byte
	var err error
	if name == standard {
		name = "<stdin>"
		src, err = io.ReadAll(cmd.Root().Reader)
	} else {
		src, err = os.ReadFile(name)
	}
	if err != nil {
		return nil, err
	}
	var drawing *koreograf.Drawing
	where := name
	if one {
		where = fmt.Sprintf("%s#%d", name, document)
		drawing, err = koreograf.ParseDocument(string(src), document)
	} else {
		drawing, err = koreograf.Parse(string(src))
	}
	var mistakes koreograf.Errors
	if errors.As(err, &mistakes) {
		return nil, mistakes.In(where)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return drawing, nil
}

var documentSuffix = regexp.MustCompile(`^(.+)#(\d+)$`)

// cutDocument splits steps.kgf#1 into the file and the document, which counts from 0. For a file whose own
// name ends like that, add the document: steps#1#0.
func cutDocument(in string) (name string, document int, ok bool) {
	if m := documentSuffix.FindStringSubmatch(in); m != nil {
		if n, err := strconv.Atoi(m[2]); err == nil {
			return m[1], n, true
		}
	}
	return in, 0, false
}

func sameFile(a, b string) bool {
	if a == standard || b == standard {
		return false
	}
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}
