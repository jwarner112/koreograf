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
	return &cli.StringSliceFlag{Name: "in", Aliases: []string{"i"}, Value: []string{standard}, HideDefault: true, TakesFile: true,
		Usage: "read the notation from `FILE`, or only its first document with FILE#0; repeat it to join several (default: standard input)"}
}

func outFlag(what string) cli.Flag {
	return &cli.StringFlag{Name: "out", Aliases: []string{"o"}, Value: standard, HideDefault: true, TakesFile: true,
		Usage: "write the " + what + " to `FILE` (default: standard output)"}
}

func drawCommand() *cli.Command {
	return &cli.Command{
		Name:      "draw",
		Aliases:   []string{"d"},
		Usage:     "turn notation into an SVG",
		UsageText: "koreograf draw --in steps.kgf --out steps.svg\nkoreograf draw < steps.kgf > steps.svg",
		Flags: []cli.Flag{
			inFlag(),
			outFlag("SVG"),
			&cli.StringFlag{Name: "err", Aliases: []string{"e"}, Value: standard, HideDefault: true, TakesFile: true,
				Usage: "write what is wrong to `FILE`, which is empty if nothing is (default: standard error)"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if err := checkInput(cmd); err != nil {
				return err
			}
			out, report := cmd.String("out"), cmd.String("err")
			clash := sameFile(out, report)
			for _, in := range cmd.StringSlice("in") {
				file, _, _ := cutDocument(in)
				clash = clash || sameFile(file, out) || sameFile(file, report)
			}
			if clash {
				return badUsage(cmd, "--in, --out and --err need different files")
			}
			err := draw(cmd, out)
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
			_, err := parse(cmd)
			return err
		},
	}
}

// checkInput makes sure that there is something to read, instead of waiting for someone to type it.
func checkInput(cmd *cli.Command) error {
	if cmd.Args().Present() {
		return badUsage(cmd, "unexpected %q: name the file with --in", cmd.Args().First())
	}
	piped := 0
	for _, in := range cmd.StringSlice("in") {
		if name, _, _ := cutDocument(in); name == standard {
			piped++
		}
	}
	if piped > 1 {
		return badUsage(cmd, "standard input can only be read once")
	}
	if f, ok := cmd.Root().Reader.(*os.File); ok && piped > 0 {
		if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return badUsage(cmd, "nothing to read: name a file with --in, or pipe one in")
		}
	}
	return nil
}

func draw(cmd *cli.Command, out string) error {
	drawing, err := parse(cmd)
	if err != nil {
		return err
	}
	return writeTo(cmd, out, drawing.Render())
}

func writeTo(cmd *cli.Command, out string, data []byte) error {
	if out == standard {
		_, err := cmd.Root().Writer.Write(data)
		return err
	}
	return os.WriteFile(out, data, 0o644)
}

// source is what one --in names.
type source struct {
	name     string // for people
	text     string
	document int
	one      bool // whether only that document counts
}

// read reads the file of every --in, in order.
func read(cmd *cli.Command) ([]source, error) {
	var all []source
	var errs []error
	for _, in := range cmd.StringSlice("in") {
		s := source{}
		s.name, s.document, s.one = cutDocument(in)
		var text []byte
		var err error
		if s.name == standard {
			s.name = "<stdin>"
			text, err = io.ReadAll(cmd.Root().Reader)
		} else {
			text, err = os.ReadFile(s.name)
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		s.text = string(text)
		all = append(all, s)
	}
	return all, errors.Join(errs...)
}

// explain says where mistakes are: at file:line:column, or at file#document:line:column, which counts lines from the
// document's start.
func (s source) explain(err error) error {
	var mistakes koreograf.Errors
	switch {
	case err == nil:
		return nil
	case !errors.As(err, &mistakes):
		return fmt.Errorf("%s: %w", s.name, err)
	case s.one:
		return mistakes.In(fmt.Sprintf("%s#%d", s.name, s.document))
	}
	return mistakes.In(s.name)
}

// parse makes one drawing of everything that is read, or reports every mistake in it.
func parse(cmd *cli.Command) (*koreograf.Drawing, error) {
	sources, err := read(cmd)
	errs := []error{err}
	all := &koreograf.Drawing{}
	for _, s := range sources {
		var d *koreograf.Drawing
		if s.one {
			d, err = koreograf.ParseDocument(s.text, s.document)
		} else {
			d, err = koreograf.Parse(s.text)
		}
		if err != nil {
			errs = append(errs, s.explain(err))
			continue
		}
		all.Documents = append(all.Documents, d.Documents...)
	}
	return all, errors.Join(errs...)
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
