// Command koreograf compiles step notation to an animated SVG.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/urfave/cli/v3"
)

// version is the release that this is, or the commit if it is not one. .github/workflows/binaries.yml sets it
// with -ldflags "-X main.version=...".
var version string

func main() {
	os.Exit(start(command(), os.Args))
}

// start runs the command, and returns its exit code: 1 for a mistake in a file, or 2 for one in the
// command line itself, which also shows the help.
func start(cmd *cli.Command, args []string) int {
	err := cmd.Run(context.Background(), args)
	if err == nil {
		return 0
	}
	if errors.As(err, new(reportedError)) {
		return 1
	}
	fmt.Fprintln(cmd.ErrWriter, err)
	if errors.As(err, new(cli.ExitCoder)) { // no help on what was asked for
		return 2
	}
	var usage usageError
	if !errors.As(err, &usage) {
		return 1
	}
	fmt.Fprintln(cmd.ErrWriter)
	cmd.Writer = cmd.ErrWriter // where help goes
	if usage.cmd == cmd {
		cli.ShowRootCommandHelp(cmd)
	} else {
		cli.ShowSubcommandHelp(usage.cmd)
	}
	return 2
}

// usageError is a mistake in the command line itself, rather than in a file.
type usageError struct {
	error
	cmd *cli.Command // whose help to show
}

func badUsage(cmd *cli.Command, format string, args ...any) error {
	return usageError{fmt.Errorf(format, args...), cmd}
}

// command describes the whole command line. Short flags and aliases have one dash, and long flags two.
func command() *cli.Command {
	cli.VersionPrinter = printVersion
	root := &cli.Command{
		Name:                       "koreograf",
		Usage:                      "turn step notation into animated SVGs",
		UsageText:                  "koreograf command [options]",
		Version:                    currentVersion(),
		Writer:                     os.Stdout,
		ErrWriter:                  os.Stderr,
		ExitErrHandler:             func(context.Context, *cli.Command, error) {}, // start chooses the code
		EnableShellCompletion:      true,
		ShellCompletionCommandName: "completions",
		ConfigureShellCompletionCommand: func(cmd *cli.Command) {
			cmd.Hidden = false
			cmd.Usage = "print a script that completes commands in bash, zsh, fish or pwsh"
		},
		Commands: []*cli.Command{
			drawCommand(),
			lintCommand(),
			// Planned, but without anything to do yet:
			// {Name: "format", Aliases: []string{"fmt", "f"}, Usage: "rewrite files in one style"}, // with -l and -d
			// {Name: "algorithms", Aliases: []string{"algo"}, Usage: "commands for algorithms only"},
			// {Name: "systems", Aliases: []string{"sys"}, Usage: "commands for system diagrams only"},
			// {Name: "flowcharts", Aliases: []string{"flow"}, Usage: "commands for flowcharts only"},
			// {Name: "lsp", Usage: "run the language server"},
			licensesCommand(),
			{
				Name:  "version",
				Usage: "print the version",
				Action: func(_ context.Context, cmd *cli.Command) error {
					if cmd.Args().Present() {
						return badUsage(cmd, "unexpected %q", cmd.Args().First())
					}
					printVersion(cmd)
					return nil
				},
			},
		},
		Action: func(_ context.Context, cmd *cli.Command) error {
			name := cmd.Args().First()
			switch {
			case !cmd.Args().Present():
				return cli.ShowRootCommandHelp(cmd)
			case strings.HasSuffix(name, ".kgf"):
				return badUsage(cmd, "%q is not a command: to draw it, write koreograf draw --in %s", name, name)
			}
			if similar := cli.SuggestCommand(cmd.Commands, name); similar != "" {
				return badUsage(cmd, "%q is not a command: did you mean %s?", name, similar)
			}
			return badUsage(cmd, "%q is not a command", name)
		},
	}
	root.OnUsageError = func(_ context.Context, cmd *cli.Command, err error, _ bool) error {
		return badUsage(cmd, "%w", err)
	}
	for _, sub := range root.Commands {
		sub.OnUsageError = root.OnUsageError
	}
	return root
}

func printVersion(cmd *cli.Command) {
	fmt.Fprintln(cmd.Root().Writer, "koreograf", cmd.Root().Version)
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
