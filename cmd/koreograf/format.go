package main

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jwarner112/koreograf"
	"github.com/urfave/cli/v3"
)

func formatCommand() *cli.Command {
	return &cli.Command{
		Name:      "format",
		Aliases:   []string{"fmt", "f"},
		Usage:     "rewrite notation in one style",
		UsageText: "koreograf format --in steps.kgf --out steps.kgf\nkoreograf format --in a.kgf --in b.kgf --out both.kgf\nkoreograf format -l --in steps.kgf",
		Flags: []cli.Flag{
			inFlag(),
			outFlag("notation"),
			&cli.BoolFlag{Name: "list", Aliases: []string{"l"}, Usage: "only list the files that would change, and exit with 1 if there are any"},
			&cli.BoolFlag{Name: "diff", Aliases: []string{"d"}, Usage: "only show what would change, and exit with 1 if anything would"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if err := checkInput(cmd); err != nil {
				return err
			}
			ins, out := cmd.StringSlice("in"), cmd.String("out")
			list, diff := cmd.Bool("list"), cmd.Bool("diff")
			if (list || diff) && cmd.IsSet("out") {
				return badUsage(cmd, "-l and -d write no notation, so they take no --out")
			}
			for _, in := range ins {
				file, _, one := cutDocument(in)
				if one && (list || diff) {
					return badUsage(cmd, "-l and -d compare whole files, so leave out the # in %s", in)
				}
				if sameFile(file, out) && (one || len(ins) > 1) {
					return badUsage(cmd, "--out would replace all of %s with something else: choose another file", file)
				}
			}
			sources, err := read(cmd)
			errs := []error{err}
			var all []string
			var changes strings.Builder
			for _, s := range sources {
				var text string
				if s.one {
					text, err = koreograf.FormatDocument(s.text, s.document)
				} else {
					text, err = koreograf.Format(s.text)
				}
				if err != nil {
					errs = append(errs, s.explain(err))
					continue
				}
				all = append(all, text)
				if text == s.text {
					continue
				}
				if list {
					fmt.Fprintln(&changes, s.name)
				}
				if diff {
					changes.WriteString(difference(s.name, s.text, text))
				}
			}
			err = errors.Join(errs...)
			if list || diff {
				if failed := writeTo(cmd, standard, []byte(changes.String())); failed != nil {
					return errors.Join(err, failed)
				}
				if err == nil && changes.Len() > 0 {
					return reportedError{errors.New("some files would change")}
				}
				return err
			}
			if err != nil {
				return err
			}
			return writeTo(cmd, out, []byte(koreograf.JoinDocuments(all)))
		},
	}
}

// difference shows the lines that change in a file, as "diff -u" does.
func difference(name, before, after string) string {
	const around = 3 // lines that stay the same, to show where the others are
	a, b := strings.SplitAfter(before, "\n"), strings.SplitAfter(after, "\n")
	// common[i][j] is how many lines a[i:] and b[j:] can share.
	common := make([][]int, len(a)+1)
	for i := range common {
		common[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	type line struct {
		sign byte
		text string
		i, j int // the lines before it in each file
	}
	var lines []line
	for i, j := 0, 0; i < len(a) || j < len(b); {
		switch {
		case i < len(a) && j < len(b) && a[i] == b[j]:
			lines = append(lines, line{' ', a[i], i, j})
			i, j = i+1, j+1
		case j == len(b) || i < len(a) && common[i+1][j] >= common[i][j+1]:
			lines = append(lines, line{'-', a[i], i, j})
			i++
		default:
			lines = append(lines, line{'+', b[j], i, j})
			j++
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "--- %s\n+++ %s (formatted)\n", name, name)
	for at := 0; at < len(lines); {
		if lines[at].sign == ' ' {
			at++
			continue
		}
		start, end := max(0, at-around), at
		for next := at; next < len(lines) && next <= end+2*around; next++ {
			if lines[next].sign != ' ' {
				end = next
			}
		}
		hunk := lines[start:min(len(lines), end+around+1)]
		removed, added := 0, 0
		var text strings.Builder
		for _, l := range hunk {
			if l.text == "" {
				continue // after the last line break
			}
			if l.sign != '+' {
				removed++
			}
			if l.sign != '-' {
				added++
			}
			text.WriteByte(l.sign)
			text.WriteString(l.text)
			if !strings.HasSuffix(l.text, "\n") {
				text.WriteString("\n\\ No newline at end of file\n")
			}
		}
		fmt.Fprintf(&out, "@@ -%d,%d +%d,%d @@\n%s", hunk[0].i+1, removed, hunk[0].j+1, added, text.String())
		at = start + len(hunk)
	}
	return out.String()
}
