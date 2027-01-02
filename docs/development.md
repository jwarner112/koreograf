# Developing koreograf

koreograf is written in Go. Its only library is [`urfave/cli/v3`][53r], which reads the command line in
`cmd/koreograf`; the package itself uses only the standard library. [design.md][f8Z] says why things are the way they are, and
[progress.md][1L1] what is done and what is left.

## Contents

- [Building and testing][Uf1]
- [The Examples page][d1N]
- [Link previews][3HP]
- [What GitHub builds][1yK]
- [Checking browsers][yp3]
- [How the code fits together][Ly1]
- [Writing Markdown][2dx]

## Building and testing

You need the Go version in [go.mod][4ca], and npm for the playground.

```sh
sh build.sh                      # draws everything again, builds the playground, and runs every test
go vet ./... && go test ./...    # quicker, while working
```

`build.sh` fails if a `.kgf` file is not in [the one style][sG7]. It names the files, and `koreograf format` fixes them.

Finish every change with `build.sh`: the SVGs are generated, and committed with what they are drawn from.

## The Examples page

Each example on the website is one file in `docs/guide/_examples`: its title, section and place in the front matter, a paragraph about
it, then its notation in a `kgf` code fence. `examples.html` lists them. `cmd/siteexamples`, which `build.sh` runs, draws the thumbnails and
makes the playground links from the same fence, because Jekyll can do neither. Those are not committed. An example
explains something real, and the cheat sheet is the place to show what a feature does. A test checks that the
notation is the same as in `examples`.

## Link previews

Chat apps and social sites show a title, description and picture for links to the website, from the `og:` tags in
`docs/guide/_layouts/default.html`. A guide's description is in `docs/guide/_config.yml`, and an `.html` page's in its front matter.
A page without one gets the site's. Every page shares `docs/guide/preview.png`, a PNG because previews cannot show an SVG.
It is made by hand, at 1200 by 630 pixels. Some apps crop it to a square, so everything in it is within the middle 630.
`intro.svg` is a moving version of it for the README, also written by hand. Change them together.

## What GitHub builds

| Workflow | When | What |
|---|---|---|
| [Guides][d9Z] | each push to `main` | runs `build.sh`, then publishes `docs/guide` as [the website][hV7] |
| [Binaries][bh4] | each push to `main` or of a version tag, and pull requests | runs the tests. If the command has changed since the last version, compiles it for Linux, macOS, Windows and WebAssembly and, except for pull requests, publishes a release |

The binaries are kept with their run for a limited time, under "Artifacts".

A push to `main` that changes the command becomes [a release][B6T] with the binaries attached, once the
tests pass. `.github/tool-changed.sh` decides: it asks Go what the command is compiled from, and compares those files, `go.mod` and
`go.sum` with the last version. Changes to only the guides, examples, tests, playground or workflows release nothing. After a change to
how the workflow compiles, run it by hand to try it, and push a version tag to release it: both always compile.

The workflow tags it with the version after the highest one so far, which `.github/next-version.sh` works out: `v0.0.1-alpha.3` follows
`v0.0.1-alpha.2`, and `v0.0.2` follows `v0.0.1`. To choose a version yourself, push a tag such as `v0.0.1`, and the next ones go on from
there. If its commit is new to `main`, push both together, or the commit also gets an automatic version:

```sh
git tag v0.0.1 && git push --atomic origin main v0.0.1
```

The version is chosen before compiling, and its tag is pushed once every binary has compiled. If you push the same tag by hand
meanwhile, the run fails and publishes nothing: choose "Re-run all jobs" to get the next version.

A version with a hyphen is a pre-release. Never move a tag that was pushed: Go keeps the first copy it sees of each version.

The WebAssembly binary is the same command for WASI runtimes, such as wasmtime. The playground has its own, made by
`cmd/playground/build.sh` for browsers.

`koreograf version`, or `--version`, prints the release and the commit that a binary was built from, as in `koreograf v0.0.1 (7e0e340)`. The workflow
sets the version, as you can, and Go records the commit:

```sh
go build -ldflags "-X main.version=v0.0.1" ./cmd/koreograf
```

Binaries from pull requests and from running the workflow by hand have only the commit. Without `-ldflags`, it prints the version that Go
records by itself, which is the tag or contains the commit, or `(devel)` with `go run`.

`koreograf licenses` prints the licenses of everything compiled into the command. They are inside it, so every copy has them, as they ask.
`cmd/koreograf/licenses.sh`, which `build.sh` runs, collects the texts from the README, `LICENSE`, Go and each library. Only
`licenses/koreograf-lib.txt` is written by hand: it explains the exceptions in the README, so change it with them. After adding a
library, add it there and at the end of the list in `licenses.go`: a test fails until then. The names and their order never change.

## Checking browsers

```sh
go run ./cmd/browsercheck                              # every example, in Firefox and Safari
go run ./cmd/browsercheck -browsers firefox my.svg     # one browser, chosen files
go run ./cmd/browsercheck -browsers ios                # Safari on an iOS simulator
```

At every step, and halfway through every movement, it compares what the browser shows with the values in the file. It then uses the
controls with a simulated mouse and keyboard, and checks `<img>` and `<object>` embeds.

- **Firefox** runs without a window.
- **Safari** needs "Allow remote automation" turned on in the Developer section of its settings. Quit Safari first, because recent
  versions only accept automation if the check starts them. It opens a window that has to stay in front, so leave the Mac alone for the
  40 seconds or so that each of Safari and `ios` takes.
- **`ios`** needs Xcode with an iOS simulator, and a Mac Safari at least as new as the simulator's iOS. It uses touch instead of the
  mouse. Start a simulator first, and if several are running, choose one with `-simulator "iPhone 18 Pro"`.

`examples/index.html` compares the ways to embed a drawing. Serve it over HTTP.

## How the code fits together

- `syntax*.go` reads the notation into a tree, as the [grammar][2jz] describes. `parse*.go` turns the tree into a `Scene`
  (`scene.go`): a full snapshot per step.
- `record*.go`, `rows.go`, `nodes.go`, `hash.go` and `matrix.go` build the same `Scene` from running Go code, and `check.go` compares
  two of them.
- `graph.go` holds the graph layouts, and `layout.go` places every cell in every snapshot.
- `render*.go` compares consecutive snapshots to produce SMIL animations.
- `player.js` only controls playback.

## Writing Markdown

**Never put a link's address in the text.** This goes for every Markdown file here, and for links to a heading in the same file. Write
the link's words, then an ID. The addresses go at the bottom of the file, like footnotes, in a section that starts with a comment because readers do not see it:

```md
Drawings move with [SMIL][4kT], and [the cheat sheet][m7Q] has every action.

<!-- Links -->

[4kT]: https://developer.mozilla.org/en-US/docs/Web/SVG/Guides/SVG_animation_with_SMIL
[m7Q]: guide/cheat-sheet.md
```

- An ID is three random base58 digits: numbers and letters, without `0`, `O`, `I` and `l`, which look alike.
- Each address has one ID in a file, however often it is used. Markdown ignores case, so `4kT` and `4Kt` would be the same ID.
- Images stay where they are, as `![description](file.svg)`, because they are part of the page and not links.

`TestMarkdownLinks` checks all of this.

<!-- Links -->

[53r]: https://github.com/urfave/cli
[f8Z]: design.md
[1L1]: progress.md
[Uf1]: #building-and-testing
[d1N]: #the-examples-page
[3HP]: #link-previews
[1yK]: #what-github-builds
[yp3]: #checking-browsers
[Ly1]: #how-the-code-fits-together
[2dx]: #writing-markdown
[4ca]: ../go.mod
[d9Z]: ../.github/workflows/pages.yml
[hV7]: https://jwarner112.github.io/koreograf/
[bh4]: ../.github/workflows/binaries.yml
[B6T]: https://github.com/jwarner112/koreograf/releases
[2jz]: ../grammar
[sG7]: guide/style-guide.md
