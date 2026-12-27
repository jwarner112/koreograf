# koreograf

Compiles a small step notation, or a recorded Go algorithm, into one self-contained
animated SVG. Its purpose is **explaining how things work, step by step**: algorithms and data structures, and
whole systems.

Read next: [README.md](README.md) for the notation and Go API,
[docs/progress.md](docs/progress.md) for status and what is left, and
[docs/design.md](docs/design.md) before changing how anything works. The guides for users are in `docs/guide`, which
`.github/workflows/pages.yml` publishes to GitHub Pages. `TestGuides` checks that their `kgf` blocks match their drawings.

## Rules from the user

- Go, with libraries imported "deliberately and sparingly". There are none so far; ask before adding one.
- The notation is only for creating SVGs. Do not turn it into a programming language: no loops, conditions or variables.
- The recorder is for writing the real algorithm in Go. The checker compares hand-written steps with a recorded run.
- Graph layouts are the animator's choice per graph. No Graphviz.

## Commands

```sh
sh build.sh                                                         # after any change: draw everything again, build the playground, run every test
go vet ./... && go test ./...                                       # quicker, while working
go run ./cmd/koreograf -o out.svg examples/dijkstra/dijkstra.kgf    # notation to SVG
go run ./examples/dijkstra -check examples/dijkstra/dijkstra.kgf    # check steps against the algorithm
sh examples/build.sh                                                # only the example and guide SVGs, and the checks against recorded runs
go run ./cmd/browsercheck                                           # check the example SVGs in Firefox and Safari
sh cmd/playground/build.sh                                          # only the playground; needs npm
```

**Finish every change with `sh build.sh`.** The SVGs and the playground are generated, and publishing runs the same script. It
fails if the playground draws anything differently from the command line. A new word in the notation also goes in
`docs/guide/playground/editor.js`, which a test checks. After a change to rendering, also run `browsercheck`. It takes over the Safari window for about 40 seconds. If you animate a new
attribute, teach `cmd/browsercheck/probe.js` to read it.

## How it fits together

```
notation ── parse.go, parse_graph.go ──────────────┐
                                                   ├─▶ Scene ─▶ layout.go ─▶ render*.go ─▶ SVG
Go code ─── record.go, rows.go, nodes.go, ─────────┘     │
            record_graph.go                              └─▶ check.go (compares two Scenes)
```

- `scene.go`: the shared model, with a full snapshot (`Frame`) per step. All state changes belong here.
- `hash.go`, `matrix.go`: recorded hash tables and matrices. `graph.go`: graph edges and the five layouts.
- `player.js`, `style.css`: embedded in every SVG. `main.go`: the `-o` and `-check` flags for recorded programs.
- `grammar/`: the notation's syntax in EBNF, with a file per mode. Change it together with the parser; nothing tests it yet.
- `syntax.go`, `syntax_system.go`: read tokens into a syntax tree, without checking what it means. Only `system` does this so
  far: `parse_system.go` then builds the `Scene` from the tree, while `parse.go` still does both at once for `algorithm`.
- `system.go`, `parse_system.go`, `render_system.go`: the `system` mode, which is a graph with shapes and messages.
  `render_inspector.go` draws the windows that show properties.

Every file starts with a mode. `algorithm` holds every structure; in Go it is `NewAlgorithm`. `system` has no Go API yet.

## Adding a structure or action

1. Put the state change in `scene.go`, so the parser and the recorder share it.
2. Expose it in the parser and the recorder.
3. Draw it, and teach `check.go` to compare it and describe it in the notation's own words.
4. Test that the recorder and the notation build an identical `Scene` (`reflect.DeepEqual`), as the existing `TestRecorded...` tests do.
5. Add an example in its own folder, `examples/name/name.kgf`, with any Go version in `main.go` beside it.
   Add any new words to `docs/guide/playground/editor.js`, update the README, run `build.sh`, and look at the result in a browser.

## Things that are easy to break

- Playback must work without the script: `<img>` and README embeds block it. Never compute anything in `player.js`.
- Browsers silently ignore invalid SMIL. `checkSVG` in the tests catches bad `keyTimes`; call it on new output.
- Scope every CSS rule with `ROOT`, and every ID with the SVG's class. Inline SVGs share the page's styles and IDs.
- A path that animates must keep the same commands. All list, tree and graph edges are a single cubic curve for this reason.
- An element's text never changes. Writing a value replaces the element, which is what makes copies slide.
