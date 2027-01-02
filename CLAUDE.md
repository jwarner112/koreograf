# koreograf

Compiles a small step notation, or a recorded Go algorithm, into one self-contained
animated SVG. Its purpose is **explaining how things work, step by step**: algorithms and data structures, and
whole systems.

Read next: [README.md][9cz] for an overview, [docs/guide/cheat-sheet.md][wJ4] for the notation,
[docs/recording.md][n5e] for the Go API, [docs/development.md][2VQ] for building and browser checks,
[docs/progress.md][gW2] for status and what is left, and
[docs/design.md][zE1] before changing how anything works. The guides for users are in `docs/guide`, which
`.github/workflows/pages.yml` publishes to GitHub Pages. `TestGuides` checks that their `kgf` blocks, and those of the
README, match their drawings. The README stays short: details of the notation go in the cheat sheet, and of the Go API in `docs/recording.md`.
`.github/workflows/binaries.yml` compiles the command, with the release and the commit as its version.

## Rules from the user

- Go, with libraries imported "deliberately and sparingly". The only one is `urfave/cli/v3`, for the command line, and only `cmd/koreograf` imports it; ask before adding another.
- **The grammar in `grammar/` is the source of truth for the notation's syntax.** The parser obeys it. To change the syntax, agree on
  it with the user, change the grammar, and then the parser. Never change the grammar only to match the parser.
- The notation is only for creating SVGs. Do not turn it into a programming language: no loops, conditions or variables.
- The recorder is for writing the real algorithm in Go. The checker compares hand-written steps with a recorded run.
- Graph layouts are the animator's choice per graph. No Graphviz.
- **Notation has one style, which [the style guide][sG7] describes** and `koreograf format` writes. `build.sh` fails if a `.kgf` file differs. To change the style, agree on it with the user, then change the guide and `format.go` together.
- **No inline links in Markdown.** Write `[words][4kT]`, and put the address at the bottom of the file under `<!-- Links -->`, as `[4kT]: address`. Each has an ID of three random base58 digits. See "Writing Markdown" in `docs/development.md`.

## Commands

```sh
sh build.sh                                                         # after any change: draw everything again, build the playground, run every test
go vet ./... && go test ./...                                       # quicker, while working
go run ./cmd/koreograf draw --in examples/dijkstra/dijkstra.kgf --out out.svg    # notation to SVG
go run ./examples/dijkstra -check examples/dijkstra/dijkstra.kgf    # check steps against the algorithm
sh examples/build.sh                                                # only the example and guide SVGs, and the checks against recorded runs
go run ./cmd/browsercheck                                           # check the example SVGs in Firefox and Safari
sh cmd/playground/build.sh                                          # only the playground; needs npm
```

**Finish every change with `sh build.sh`.** The SVGs and the playground are generated, and publishing runs the same script. It
fails if the playground draws anything differently from the command line. A new word in the notation also goes in
`docs/guide/playground/suggest.js` and in the skill that teaches AIs the notation, `.claude/skills/koreograf/SKILL.md`. Tests check both. After a change to rendering, also run `browsercheck`. **Ask the user first, every time**: it takes over the Safari window for about 40 seconds. If you animate a new
attribute, teach `cmd/browsercheck/probe.js` to read it.

## How it fits together

```
notation ── syntax*.go ─▶ tree ─▶ parse*.go ───────┐
                                                   ├─▶ Scene ─▶ layout.go ─▶ render*.go ─▶ SVG
Go code ─── record.go, rows.go, nodes.go, ─────────┘     │
            record_graph.go                              └─▶ check.go (compares two Scenes)
```

- `scene.go`: the shared model, with a full snapshot (`Frame`) per step. All state changes belong here.
- `drawing.go`, `render_documents.go`: a `Drawing` is a file's documents, each a `Scene` of its own, on one timeline, and the lines in the progress bar.
- `scenario.go`, `render_scenarios.go`: scenarios, which are several runs of frames in one `Scene`, each drawn by itself in a shared layout.
- `record_labels.go`: `SetLabel` for everything recorded.
- `hash.go`, `matrix.go`: recorded hash tables and matrices. `graph.go`: graph edges and the five layouts.
- `player.js`, `style.css`: embedded in every SVG. `main.go`: the `-o` and `-check` flags for recorded programs.
- `grammar/`: the notation's syntax in EBNF, with a file per mode. `grammar_test.go` reads it, and checks that the reader accepts
  exactly what it describes.
- `syntax.go`, and `syntax_algorithm.go` or `syntax_system.go` or `syntax_flowchart.go` for each mode: read tokens into a syntax tree, without checking
  what it means. `parse.go`, and `parse_algorithm.go`, `parse_graph.go`, `parse_system.go` or `parse_flowchart.go`, build the `Scene` from the tree.
- `format.go`: the formatter, which works on tokens, and keeps every comment.
- `system.go`, `parse_system.go`, `render_system.go`: the `system` mode, which is a graph with shapes and messages.
  `render_labels.go` places the labels of an algorithm's nodes. `render_inspector.go` draws the windows that show properties. `render_groups.go` places and draws the boxes of groups.
- `flowchart.go`, `parse_flowchart.go`, `render_flowchart.go`: the `flowchart` mode, which shares most of `system`. `goRound` takes
  lines round what is in their way.

A file holds one or more documents, separated by `---`. Every document starts with a mode. `algorithm` holds every structure; in Go it is `NewAlgorithm`. `system` and `flowchart` have no Go API yet.

## Adding a structure or action

1. Put the state change in `scene.go`, so the parser and the recorder share it.
2. Expose it in the grammar, the reader (`syntax*.go`), the parser and the recorder.
3. Draw it, and teach `check.go` to compare it and describe it in the notation's own words.
4. Test that the recorder and the notation build an identical `Scene` (`reflect.DeepEqual`), as the existing `TestRecorded...` tests do.
5. Add an example in its own folder, `examples/name/name.kgf`, with any Go version in `main.go` beside it.
   To show it on the website, add `docs/guide/_examples/name.md`, with the same notation in a code fence.
   Add any new words to `docs/guide/playground/suggest.js`, update the cheat sheet and `docs/recording.md`, run `build.sh`, and look at the result in a browser.

## Things that are easy to break

- Playback must work without the script: `<img>` and README embeds block it. Never compute anything in `player.js`.
- Browsers silently ignore invalid SMIL. `checkSVG` in the tests catches bad `keyTimes`; call it on new output.
- Scope every CSS rule with `ROOT`, and every ID with the SVG's class. Inline SVGs share the page's styles and IDs.
- A path that animates must keep the same commands. All list, tree and graph edges are a single cubic curve for this reason.
- An error that an earlier mistake could cause goes through `unless` in `parse.go`, or one mistake is reported many times.
- An element's text never changes. Writing a value replaces the element, which is what makes copies slide.

<!-- Links -->

[9cz]: README.md
[wJ4]: docs/guide/cheat-sheet.md
[n5e]: docs/recording.md
[2VQ]: docs/development.md
[gW2]: docs/progress.md
[zE1]: docs/design.md
[sG7]: docs/guide/style-guide.md
