package main

import (
	"context"
	"embed"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

// licenses.sh makes these files, except koreograf-lib.txt, which is written by hand.
//
//go:embed licenses/*.txt
var licenseTexts embed.FS

// licenses covers everything compiled into the command. People and scripts may rely on the names and their order, so
// add new ones at the end.
var licenses = []struct {
	name    string
	license string
	file    string // in the folder licenses
	covers  string
	module  string // its path in go.mod, if it has one
}{
	{"koreograf-bin", "GPL3+ with exceptions", "koreograf-bin.txt", "terms for the koreograf CLI itself", ""},
	{"koreograf-lib", "GPL3+ with exceptions", "koreograf-lib.txt", "details on the exceptions listed in the koreograf-bin license", "github.com/jwarner112/koreograf"},
	{"generated-svgs", "the creator's choice", "generated-svgs.txt", "applies to generated SVGs, including the embedded script and styles", ""},
	{"golang", "BSD-3-Clause", "golang.txt", "the Go runtime and standard library", ""},
	{"urfave-cli", "MIT", "urfave-cli.txt", "applies to use of github.com/urfave/cli/v3", "github.com/urfave/cli/v3"},
}

func licensesCommand() *cli.Command {
	return &cli.Command{
		Name:        "licenses",
		Usage:       "list the licenses of koreograf and what it contains, or print one",
		UsageText:   "koreograf licenses [-show name]",
		Description: "To draw a file that is called \"licenses\", write ./licenses.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "show", Usage: "print the whole text of the license with this `NAME`"},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Present() {
				return badUsage(cmd, fmt.Errorf("unexpected %q: name a license with -show", cmd.Args().First()))
			}
			if cmd.IsSet("show") {
				return showLicense(cmd, cmd.String("show"))
			}
			return listLicenses(cmd)
		},
	}
}

func listLicenses(cmd *cli.Command) error {
	w := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "LICENSE\tNAME\tDESCRIPTION")
	for _, l := range licenses {
		fmt.Fprintf(w, "%s\t%s\t%s\n", l.license, l.name, l.covers)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	// Apart from the list, so that a script reads only the list.
	_, err := fmt.Fprintln(cmd.Root().ErrWriter, "\nTo read one: koreograf licenses -show", licenses[0].name)
	return err
}

func showLicense(cmd *cli.Command, name string) error {
	var names []string
	for _, l := range licenses {
		if l.name == name {
			text, err := licenseTexts.ReadFile("licenses/" + l.file)
			if err != nil {
				return err
			}
			_, err = cmd.Root().Writer.Write(text)
			return err
		}
		names = append(names, l.name)
	}
	return badUsage(cmd, fmt.Errorf("there is no license called %q (want %s)", name, strings.Join(names, ", ")))
}
