# Progress

Last updated 2026-12-28.

## Pick up here

**Documents are next**: several in one file and one SVG, separated by `---`. Nothing is built yet. The notation, a map of the code
and the open questions are under [Scenarios and documents](#scenarios-and-documents).

**Scenarios are built**, on the branch `scenarios`, which is neither merged nor pushed. Start documents on a branch from there, or from `main` once the user
has had it merged. `browsercheck` passed in Firefox and Safari on 2026-12-28, with `examples/ways-to-log-in`. It has not seen
`docs/guide/cheat-sheet/scenarios.svg`, and does not try the lines in the progress bar. Those were tried in Claude's built-in browser: hover, click
while playing and while paused, Enter, and stepping from one scenario into the next.

**The notation review is finished** ([#1](https://github.com/jwarner112/koreograf/issues/1)). The nine issues that came out of it, #2 to #10, are
solved, merged into `main` and published on 2026-12-28, together with arrowheads that stay on top of a highlight **(user)**. All passed `build.sh` and
`browsercheck`. What the review leaves open is under [possible TODOs](#todo-possible-from-the-notation-review). A comment on #1 says why each other point was not taken up.

Each push to `main` publishes the site, and a commit that says "Closes" closes its issue there.

**Chosen by Claude alone on 2026-12-27, for the user to confirm:**

- **Labels in Go** are `SetLabel` on every structure, pointer and node, as graph edges already had. It panics once the step that adds the node is over.
- **Where labels go**: columns move apart until the text above nodes is clear, and it moves aside for arrows. A graph with labels shows each one
  once, inside or above. One without still shows a name in both places, as it did before.
- **An empty label** is an error in every mode **(user)**.
- **Names made up in Go** share one count per letter, so a heap and a hash table share `h`. Structures and pointers get one only if the program passes `""`.
- **In #5**, `swap` and `new` count as changing a cell, so a step cannot copy from it afterwards. Go still can, since real code does.
- **Every old form is an error that shows the new one**, as in "the name comes first, as in b: array = [1, 2]". There is no converter for old files.

**How each one goes:** the user asked for a notification, and to be asked before the full tests, except while this machine was left alone for these. Work with
`go vet ./... && go test ./...`, then notify with `osascript -e 'display notification "..." with title "koreograf" sound name "Glass"'`, and ask for the tests
and the commit in one question. Give `browsercheck` any new or changed cheat sheet drawings after `examples/*/*.svg`, since by itself it checks only the examples.

**Thick, dashed, dotted and moving lines are built**, and steps name lines with `from` and `to` instead of arrows. `examples/live-prices` shows them.
`browsercheck` passed in Firefox and Safari on 2026-12-27, moving dots included. No example has a thick, dashed and moving, or arrowless
styled line, so it has not seen those: `docs/guide/cheat-sheet/system-lines.svg` has a thick one.

**`flowchart` is built**, passes `browsercheck`, and looks good to the user, who watched it in Safari on 2026-12-27. That includes
lines that share their ends, drawn as one (`no | maybe`), and lines from a box to itself. Ask the user before starting any browser
test, because browsers take over the focus **(user)**. See [design.md](design.md#flowcharts).

**`system` is published**, and drew correctly in the live playground on 2026-12-25. The cheat sheet has a Systems section, and
every snippet there is a whole file, which tests check **(user)**. Weights in a graph now move off
crossings by themselves **(user)**. Nothing is half finished.

**`message` and `inspect` are built**: flat properties on components and messages, and inspectors
that hold until `close`. The user agreed to the notation on 2026-12-26.

Next, in no agreed order: Go constructors for `system` and `flowchart`, and lines that avoid the components between their ends.

**Trying out `system`** began on 2026-12-25: the user names kinds of systems, and Claude draws them. A payment's lifecycle and
Twitter are done, and [experiments.md](experiments.md) has the results and their notation. Nothing has been changed because of
them yet, and the user has not chosen whether to add either as an example.

`main` was pushed in full.

The user picks each piece, and was last adding features to the wishlist, which is the TODO sections below. The first
of these is wanted soon; the others are not chosen yet:

1. **A formal grammar and a syntax tree** for the notation. Begun: the grammar is written, and both modes are parsed through a
   tree. A test keeps the grammar and the reader the same. Every error is reported. Next is keeping comments in the tree.
2. Doubly linked lists, trees with any number of children, and skip lists.
3. A speed button in the player, asked for by the user "for later".
4. Command line and editor tools, also asked for by the user "for later".
5. Instructions that let any AI write the notation, asked for on 2026-12-27. Begun: there is a skill for it.
6. An accessibility review, asked for on 2026-12-27. High contrast and colorblind modes need themes first.
7. Styling and themes. Not a top priority **(user)**, and the approach is still open.

Done on 2026-12-23, in order: modes, with everything existing moved under `algorithm`; hash tables with
chaining; breaks in lines that pass under shapes; matrices; `Step` split into `Step` and `Stepf`; empty array cells;
`_` instead of `nil`, with a box labelled `null` for pointers to nothing. `git log` has the details, and
[design.md](design.md) the reasons.

## Working

| Area | State |
|---|---|
| Modes | `algorithm`, which holds everything below, and first versions of `system` and `flowchart` |
| Structures | arrays (with empty cells), matrices, linked lists, binary trees, stacks, queues, heaps, graphs, hash tables with chaining |
| System actions | `send`, `set`, `inspect`, `close`, and `highlight`, `mark`, `unmark` |
| Flowchart actions | `visit`, and `highlight`, `mark`, `unmark` |
| Actions | `highlight`, `mark`, `unmark`, `swap`, `set`, `point`, `push`, `pop`, `insert`, `new`, `remove`, `tidy`, `layout` |
| Graph layouts | `circle`, `map`, `at`, `layers`, `force`, or a Go function |
| Go recorder | covers all of the above |
| Checker | covers everything except emphasis and layout, which it ignores on purpose |

All tests pass, and all 12 recorded examples match their hand-written steps.

Each has a folder in `examples` with its notation and SVG. Those with a Go program also have `main.go` and a recorded SVG.

| Example | Folder | Go |
|---|---|---|
| Insertion sort, merge sort | `insertion-sort`, `merge-sort` | yes |
| Reverse a list | `reverse-list` | yes |
| Search tree insert, tree traversal | `bst-insert`, `bfs` | yes |
| Min-heap, sorted priority queue | `min-heap`, `sorted-queue` | yes |
| Edit distance | `edit-distance` | yes |
| Hash table with chaining | `hash-table` | yes |
| Hash table with linear probing | `linear-probing` | yes |
| Dijkstra | `dijkstra` | yes |
| Binary search, with ranges | `binary-search` | yes |
| Red-black tree insert, with mark colours | `red-black-tree` | no |
| Circular buffer, array reversal, tree rotation, brackets, tiered queues, graph BFS, all layouts | `circular-buffer`, `reverse`, `tree-rotation`, `brackets`, `tiered-queues`, `graph-bfs`, `layouts` | no |

## Browser checks

`go run ./cmd/browsercheck` checks SVGs in Firefox and the real Safari app, and `-browsers ios` in
Safari on an iOS simulator.

On 2026-12-27 every example SVG passed in Firefox and in Safari on macOS, with `flowchart` added, and so did the cheat
sheet's four flowcharts. The iOS simulator was not run.

On 2026-12-26 every example SVG passed in Firefox and in Safari on macOS, with inspectors added, and so did the cheat sheet's
drawing of one. The iOS simulator was not run.

On 2026-12-25 every example SVG passed in Firefox and in Safari on macOS, with `system` added, and so did the cheat
sheet's five system drawings. The iOS simulator was not run.

On 2026-12-24, after mark colours changed the styles, every example SVG and the three new cheat sheet drawings passed in
Firefox and in Safari on macOS. The iOS simulator was not run.

On 2026-12-23 all 29 example SVGs passed in Firefox, after the last change to rendering. Safari ran only the seven
new ones that day (`hash-table`, `edit-distance`, `linear-probing`, their recorded versions, and `circular-buffer`) and
`reverse-list` with its recorded version. The rest had changed only in their generated IDs and an unused style rule.
The iOS simulator has not run any of these nine since they changed.

On 2026-12-22 all 22 example SVGs of the time passed in Firefox 162, in Safari 27.3.1
on macOS, and on a simulated iPhone 18 Pro with iOS 27.3. Deliberately broken SVGs were confirmed to
fail in each. It is separate from `go test`, because it needs the browsers and takes over the screen.

- About 2 seconds after a page opens, Safari slides in a bar that takes 54 pixels off its height. So the check
  finds each button just before pressing it, and presses again if the page moved meanwhile. The longer steps of `system` were the first to run into this.
- In an `<img>`, only the progress bar moves at first, so the check scales the picture to keep the bar in view.
- Run Safari by itself. Once, with Firefox checks and another browser busy at the same time, `hash-table.svg` failed with
  "gave up waiting for the page to stop moving", then passed three times alone. The cause is likely but not proven.
- Safari's driver must be at least as new as the simulator. Safari 27.0.1 refused iOS 27.3 with
  "Could not find any session hosts"; updating macOS to 27.3.1 fixed it.
- Safari 27.3.1 rejects automation if you opened it yourself: its log says "Safari was not launched for
  automation". Quit it first. The Safari that the check starts stays open, and later runs can reuse it.
- With no simulator running, `safaridriver` boots one of its own choosing, so `browsercheck` names a running
  one. The driver also brings the simulator's window to the front, so Safari and `ios` take turns.
- `safaridriver` sometimes loses instant taps on iOS, and puts held ones at the previous tap's position. So
  the check uses instant taps and asks the page whether each arrived.
- An iPhone zooms out from an SVG opened directly, and simulated touches then miss. So on iOS the
  controls are checked with the SVG inline in a page. Pause, next and dragging were tried by hand on
  `dijkstra.svg` opened directly, and work, though the buttons are small.

## Guides

In `docs/guide`, written in Markdown and published with Jekyll by GitHub Actions on each push to `main`. Agreed with the user
in this order:

- [x] A tutorial, which became the first of three on 2026-12-27: `draw-an-algorithm.md`, `draw-a-system-diagram.md` and
      `draw-a-flowchart.md`. All are followed in the playground **(user)**. `tutorial.html` sends old links on
- [x] A brief front page, a "Use cases" menu and a copyright notice **(user)**
- [x] A cheat sheet, `cheat-sheet.md`: each action's notation beside its animation
- [x] A playground, `playground.html`: type notation, press Draw, and see the drawing or where the error is. It draws
      on the button, or once a second with Auto-render ticked **(user)**, and has a starter for each mode and buttons to download the SVG and to share a link to the steps **(user)**. `cmd/playground` is the compiler as WebAssembly; `build.sh` builds it, here and in the workflow.
      The text editor is CodeMirror, chosen by the user. It suggests words and declared names, from `suggest.js`
- [x] Moving the syntax details from the README to the cheat sheet, the Go API to `docs/recording.md`, and the rest to `docs/development.md`, with
      a new README **(user)**
- [ ] A workbook, set aside by the user for later: write the steps by hand, then check them. Insertion sort first, then
      reversing a list, search tree insert, Dijkstra, and recording Go code last. Proposed, not agreed: run it in the browser
      with the playground's editor and a Check button, comparing against a stored solution that a test keeps equal to the
      recorded run. `Check` only needs two `Scene`s, so the algorithm itself need not run there. The Go lesson cannot

The site is live at <https://jwarner112.github.io/koreograf/>. Jekyll is not installed locally, so a push is what tries it.

## TODO: still to check

- [ ] A physical iPhone
- [ ] An iPad, simulated or physical
- [ ] Chrome (only the Claude app's built-in browser, which shares its engine, has been used)
- [ ] Edge
- [ ] An SVG embedded in a real GitHub README
- [ ] Reaching the controls with the Tab key
- [ ] The reduced-motion setting
- [ ] `browsercheck` telling you to quit Safari when it is already open (written, but never seen to appear)

## TODO: diagram modes

**Why this matters (user):** animated diagrams in place of slide decks and hand-made animations are what koreograf was
first thought of for, and algorithms are a focused case of that. The user wants to draw full systems, and to dictate what
a system does while an AI quickly writes the notation. So keep it short, free of coordinates, and strict, with errors
that say how to fix them.

1. `system`, the first version:
   - [x] Lines without brackets, `DB: database "Postgres"` and `API -> DB: "TLS"`, or `<->`, and boxes sized to their text
   - [x] `send "label" from A to B`, or with the message last, in the direction of the line. Those in one step travel together, and rest until the next
   - [x] Shapes: service, database, queue, person. Top to bottom by default, or any graph layout
   - [x] Steps held for as long as there is text to read
   - [x] Seeing it in a browser, and `browsercheck`
   - [x] The cheat sheet
   - [ ] A Go constructor such as `NewSystem`
2. `message` and `inspect`, built on 2026-12-26. See [design.md](design.md#systems)
   - [x] Inspectors, declared ahead, with a line that follows a message
   - [x] Declared messages, which can travel several times and change on the way
   - [x] Properties on components and messages, one level deep
   - [x] Sections of properties, such as `headers { ... }`, one level deep, agreed on 2026-12-28
   - [ ] Shorten a long value with "…" instead of rejecting it. A property's name and value can have 40 letters, which real headers exceed
   - [ ] Other contents, such as a real queue filling up inside `Jobs`. See "Ideas"
3. `flowchart`: one current box moves and leaves a trail
   - [x] `visit box`, which is an error if no edge leads there, and lights the edge on the way
   - [x] Shapes: process, decision, terminal, input, output
   - [x] Lines that go round the side, for loops and for boxes in the way
   - [x] Reuse `topToBottom` in `system.go`, a layout by longest path
   - [x] An example, and the cheat sheet
   - [x] `browsercheck`
   - [x] Seeing it in a browser
   - [x] Lines that share their ends drawn as one, and lines from a box to itself
   - [x] `browsercheck` on those two
   - [x] A look at those two
   - [ ] A Go constructor such as `NewFlowchart`
   - [ ] Left out on purpose: variables shown beside the chart, marking one answer of a shared line
4. Later
   - [ ] Curved edges that leave and enter at chosen sides, and lines that avoid the components between their ends
   - [x] Groups, such as a box around several services, in `system`
   - [x] `browsercheck` on those
   - [ ] Groups in `flowchart`

## Scenarios and documents

Asked for by a user of koreograf, and agreed on 2026-12-28.

- [x] `scenario "Name"`, in every mode, with its name under the title and lines in the progress bar. See [design.md](design.md#scenarios)
- [x] `browsercheck` on those
- [ ] Several documents in one file and one SVG, as below
- [ ] Scenarios in the Go API, and in `-check`

### Documents, for whoever builds them

**What the user asked for:** documents share an SVG but not a starting state, separated by `---` as in YAML. In the progress bar, where a scenario has a small line
inside, a document has a larger one that sits just outside the bar. Without the script these are only to look at. With it, hovering over one
shows a small tooltip with its label, and clicking goes there.

**What Claude then proposed.** The user saw this and said to start with scenarios, without commenting on it, so confirm the sketch before building:

```text
system "Logging in"
Browser: person
API: service
Browser -> API
scenario "It works"
step "They send a password" { send "password" from Browser to API }

---

flowchart "Inside the API"
Check "Correct?": decision
In "Logged in": terminal
Check -> In: "yes"
step "The password is checked" { visit Check }
step "They are in" { visit In }
```

- A document is what a whole file is now: a mode, a title, declarations, then steps or scenarios. The only new syntax is `---` on its own line.
- Nothing is shared: each has its own names, layout and mode, so a system can lead into a flowchart.
- They play in order, with a fade between them, and then loop. The SVG is as large as the largest.
- The tooltip shows the title, or "Part 2" without one. The beginning gets a line too, to go back to. Where a document opens with a scenario, one
  tall line stands for both, and shows both names.
- `-check` and the Go API stay with one document.

**What it touches:**

- **Grammar first.** `File` in `grammar/shared.ebnf` becomes one or more documents. "A file has one mode" is also said in its comments, in `CLAUDE.md`, the cheat sheet
  and the skill.
- **Tokens.** `scan` in `parse.go` reads `---` as `--` and then `-`. No statement starts with the symbol of a line, so it is free there.
- **Reader.** `read` finds the mode, and `readStatements` goes on to the end of the file. `began`, `scenarios`, `loose` and `braced` in `reader` belong to one
  document. `recover` must not skip past a `---`, or a missing bracket in one document would hide the next.
- **`Parse` returns one `*Scene`, and `Render` takes one.** Their callers are `main.go`, `cmd/koreograf`, `cmd/playground` and most tests. Errors should still be
  collected from every document, in order. What the new API looks like is open: ask, since the user cares about names.
- **Drawing.** `scenarios` in `render_scenarios.go` already draws parts one after another, each by a renderer with its own times and its own class
  for IDs, and fades between them. A document needs the same, with its own `Scene` and `layout` too. `Render` also draws the title, background and footer once,
  for one scene. A scenario can fade in over the last, because they share a layout. Documents do not, so the old one should fade out first.
- **Times.** `newTiming` gives one `transition` for the whole drawing, and `animateText` divides by one `duration`. Each mode has its own transition, so it has to
  go with the frame. `player.js` (`start`) and `cmd/browsercheck/probe.js` (`half`) both read a single `data-transition`.
- **Progress bar.** `markers` and `jumps` in `render_scenarios.go`. Give the taller line its own class, and room above the bar.
- **The playground's editor.** `suggest.js` and `highlight.js` take the mode from the first word of the file, and have to start again at each `---`.
  Declared names must not carry over.
- **Tests that help:** `TestReaderFollowsGrammar` compares the reader with the grammar on damaged files, and `TestScenariosAreDrawnApart` checks that IDs are
  unique and used. A file with one document should draw as it does now.

## TODO: possible, from the notation review

Not agreed, and in no order. The user kept them as possibilities on 2026-12-28, when #1 was closed. Agree on the notation before building any.

- [ ] Changing a system during its steps: new components and lines, or another layout, as in "now we add a cache". For now, several drawings
  can show it, one for each stage
- [ ] Changing a line's label in a system during a step, as `set g{from A to B} = 3` does in a graph. The user did not want this on 2026-12-27
- [ ] A shorter way to name a path in a graph, such as `mark g{path A, C, B}`. For now, name each line
- [ ] A message that takes several hops, such as `send "x" from A to B to C`. For now, send once for each hop

Whether marks name a color or a meaning is under styling and themes, below.

## TODO: styling and themes

**Themes (user, 2026-12-27).** The user wants them, is not sure how to go about it, and says that it is not a top priority. It may mean
steering the syntax away from explicit styling. Just something to think about, so nothing is decided.

- [ ] Themes for a whole drawing
- [ ] High contrast and colorblind themes, which the accessibility review below needs
- [ ] Decide what stays in the notation. It has two kinds of explicit styling now: mark colors, as in `mark a[0] red`, and line styles

Every color is already a CSS variable at the top of `style.css`, with a second set for dark mode, so a theme could be another set.

The list below is older. It was asked for as options in both the notation and the Go API, there probably as an optional struct such as
`StylingOptions`. Themes may replace part of it, so settle them first.

- [ ] Shapes (cells, nodes, slots): fill, outline colour and width, opacity, corner radius
- [x] Thick, dashed, dotted and moving lines, as in `A => B` and `A -->> B` **(user)**
- [ ] Lines (links, edges, arrowheads): colour, width, opacity
- [ ] Background: colour, partly or fully transparent
- [ ] Text: colour, size, font
- [x] Five mark colours, as in `mark a[0] red`
- [ ] Emphasis: the highlight colour, and other mark colours
- [ ] Other visible parts: pointers, captions, title, progress bar and buttons

To settle first:

- [ ] Whether marks name a color or a meaning, such as `visited`, which a theme would then color. Colors were chosen before, since meanings
      would need defining somewhere: see [design.md](design.md)
- [ ] Who picks the theme: the author, the page, or the viewer's own settings
- [ ] What a style can apply to: the whole drawing, one structure, one element, or all of these
- [ ] Whether a style can change during a step, and so animate
- [ ] How a chosen colour behaves in dark mode
- [ ] What the text outlines that hide lines behind them (`--bg`) do on a transparent background

## TODO: accessibility

Asked for by the user on 2026-12-27: review everything for accessibility and best practices. That means the drawings, the player, the
guides and the playground. The styling work should at least make high contrast and colorblind modes possible.

- [ ] Review it all, and list what is wrong before fixing it
- [ ] High contrast and colorblind modes, once there are themes
- [ ] The two checks still to do above: reaching the controls with the Tab key, and the reduced-motion setting

Questions for the review, none discussed with the user:

- What does a screen reader get from a drawing? It has a title and every caption as its description, and the buttons and the step slider
  have names. Nobody has listened to it, and nothing announces a new step while it plays.
- Does anything rely on color alone? Marks differ only by color, while lines now differ by style too.
- An image plays by itself, loops, and cannot be paused, since that needs the script. What should people who need it still do?

## TODO: instructions for AI

Asked for by the user on 2026-12-27: any AI that reads the docs should be able to use koreograf at once. The user imagines bringing it into a video
call that has an AI, and making diagrams by describing them. The instructions must be easy to find, and comprehensive. This is the
aim under "diagram modes", of dictating what a system does while an AI writes the notation.

- [x] A skill in the repository, `.claude/skills/koreograf`, with the whole notation and how to draw in the playground with a browser **(user)**
- [x] A test that its examples parse, and that it names every action, shape, line, layout and color
- [x] How to tell a bug from a mistake, and report it in enough detail that Claude could fix it from the report alone **(user)**
- [x] Trying its playground instructions and its fact script on the live site, in the Claude app's browser. No report has been submitted yet
- [x] A note on the home page and the playground that sends any AI to the skill. It links to the file on GitHub, so there is one copy
- [ ] Try the notation: give only the instructions to an AI that has not seen the project, describe some diagrams, and count what parses first time

Ideas, none discussed with the user:

- `llms.txt` on the site is a common place for this, with one plain file that holds everything. `grammar/` is already exact, but does not say
  what things mean or which mode to choose.
- An AI needs to correct itself, so the instructions should say how to check its notation. Errors already say where and how to fix it.
- In a call, something has to draw the notation. For now that is an AI with a browser. The playground also takes steps in a link, `#diagram=` or `?diagram=` **(user)**.
- **WebMCP, noted for later (user).** A page offers tools to an AI in the browser, so the playground could offer "draw this" and use the
  WebAssembly it already has. In May 2026 Chrome planned to try it in versions 149 to 156. The site cannot be an ordinary MCP
  server, since GitHub Pages only serves files and answers a POST with an error. That would need a small hosted server, or a local one.
- Speech corrects itself and changes its mind, so it may help to say how to change a drawing without starting again.

## TODO: player controls

Asked for by the user, for later.

- [ ] A speed button beside back, play and next. Clicking it opens a small submenu: 0.25x, 0.5x, 0.75x, 1x, 1.25x,
      1.5x, 1.75x and 2x

Notes for whoever builds it, none discussed with the user:

- SMIL has no playback rate. At 1x the browser can keep time as now; at other speeds `player.js` would pause the
  animation and call `setCurrentTime` on every frame. Playing a single step has to follow the speed too.
- Nothing can be drawn outside the SVG, so the submenu has to open upwards and fit in the shortest drawings.
- `buttonsW` in `render.go` reserves the space for the buttons beside the caption, and has to grow.
- It needs the keyboard, touch and `browsercheck` like the other buttons. Images have no controls, so they stay at 1x.

## TODO: formal grammar and syntax tree

Agreed on 2026-12-26: **EBNF files and a parser written by hand, with no libraries (user)**. See [design.md](design.md#modes-and-their-syntax). The language server needs the tree.

- [x] The grammar in `grammar/`, one file per mode **(user)**. It was compared with the parser on every example, every source in the
      tests, and hundreds of thousands of damaged ones
- [x] `system` split into syntax and meaning, with every drawing and error unchanged
- [x] `algorithm` split the same way
- [x] A test that keeps the grammar and the reader the same: `grammar_test.go`
- [x] Every error in a file, not only the first. With one token damaged in a valid file, 98.6% of files that then fail give
      exactly one error
- [ ] Comments in the tree, for the language server

The grammar is the source of truth **(user)**, so the parser no longer accepts what it had allowed by accident: `;` inside a list, as
in `[1;, 2]`; `_` as a name; and hexadecimal numbers, as in `0x1p4`.

Notes from before the decision that still apply:

- VS Code's extension needs a TextMate grammar, or highlighting sent by the language server.
- A preview while typing meets half-written files, so it should keep the last good drawing until the file is valid.
- Tree-sitter, ANTLR 4 and goyacc were compared, and none is used. The trial of tree-sitter was deleted on 2026-12-27 **(user)**.
- The syntax is context-free (type 2), and in fact regular (type 3), since nothing nests to any depth. Rules such as
  declaring a name before using it are beyond a grammar, and are checked when the `Scene` is built.
- `lex` reads `-` by looking at the character before it, to tell `A-B` from `-5`. A grammar should leave that to the
  parser instead.
- Some meaning depends on declarations: `x{a}` is a node in a list, but an error in an array. The grammar should accept
  both, and leave the difference to whatever builds the `Scene`.
- Doing this before new modes or structures saves moving their parsing over later.
- Make the mode a choice at the top of the grammar from the start, as [design.md](design.md#modes-and-their-syntax) says.
- It describes the notation as it is. It must not become a programming language (see `CLAUDE.md`).

## TODO: command line and editor tools

Asked for by the user, for later. Nothing is designed yet.

- [ ] Refine the command line with [`urfave/cli/v3`](https://github.com/urfave/cli)
- [ ] A language server, perhaps with MCP
- [ ] Syntax highlighting for the notation
- [ ] A VS Code extension that installs the language server and the syntax highlighting, and previews in real time

Notes for whoever builds them, none discussed with the user:

- `urfave/cli` would be the first library. `CLAUDE.md` and `docs/development.md` both say that there are none, so update them.
- `koreograf.Main` in `main.go` adds `-o` and `-check` to recorded programs, and is part of the package itself. Using
  the library there would pass it on to everyone who records an algorithm, so perhaps only `cmd/` should use it.
- The language server needs the syntax tree above, to report every error and to know where each name was declared.
- The extension needs the language server first. Simple syntax highlighting needs neither, but should follow the grammar.

## Binaries

`.github/workflows/binaries.yml` compiles the command for Linux, macOS, Windows and WebAssembly (WASI) on each push to `main` and each pull request, with
the commit as its version **(user)**. Each push to `main` publishes them as a public release, tagged with
the next version, and pushing a version tag by hand moves the count on from there **(user)**. The first is `v0.0.1-alpha.2`.

## TODO: Go API

Noticed while listing the API; the user has not asked for changes. Breaking changes are acceptable for now.

- [ ] `Highlight` takes indexes on arrays, nothing on stacks and queues (which have `HighlightAt`), and one
      cell on matrices
- [ ] Copying has four names: `Copy`, `CopyFrom`, `CopyValue` and `PushFrom`
- [ ] A `MatrixPointer` cannot move to another structure, though the notation allows it
- [ ] `Scene`, `Frame` and the other model types are exported, but recording code never needs their fields

## TODO: data structures

- [x] Hash table with chaining
- [x] Hash table with probing: empty cells in an array, as in `t: array = [_, 6, 11, _]`
- [ ] Resizing a hash table: nodes cannot move between two tables yet
- [x] Matrix (2D array)
- [ ] Names for a matrix's rows and columns, such as the letters being compared (an idea, not agreed)
- [ ] Doubly linked list
- [x] Circular buffer: an example that uses empty array cells
- [ ] Skip list

## Known limits

- A system with many parts at one stage is still wide, since a row never wraps. `map` can arrange it by hand.
- The automatic layout does not move components out of the way of a group's box. It is an error, and `map` can arrange them by hand.
- Lists are singly linked and trees are binary.
- Stacks are drawn sideways. Text widths are estimates, so very wide characters may not fit.
- In a system, two messages that cross on one line cover each other halfway.
- Lines can pass under unrelated nodes. They break on either side.
- In a crowded graph, a weight may find no clear place on its edge. Labels in a system do not move off crossings yet.
- `swap` works only within one structure. A range that should stay in place while values move needs `highlight` in
  each step, since marks move with their values.
- Image embeds cannot respect a viewer's reduced-motion setting, because that needs the script.

## Ideas, none agreed

- **Drawings inside drawings (user)**, thinking aloud and not expected soon: an inspector as a general viewer, for a system in
  which one service contains a flowchart, one path of that publishes to a queue, and inside the queue is another system, with
  the algorithm that stores its messages.
  - Ready for it: `inspect X via Lens` means "show what is inside X", an inspector does not declare what it shows, and a dot
    means "inside", so `push Jobs.waiting "receipt"` could follow.
  - Not ready: a file has one mode, and a system is one graph, so a `Scene` would have to hold others. All of them should share one
    timeline, driven by the outer steps. Several levels will not be readable as windows within windows.
  - Suggested first step: one algorithm structure inside a component.
- **Wavy lines**, set aside by the user. `~>` is free for them. SVG has no such stroke, so each wave would have to be part of the path.
- Trees with any number of children, for tries, union-find and B-trees.
- Examples that need nothing new: union-find as an array of parents, topological sort, spanning trees, AVL trees.
- Edges that curve around nodes in their way.

## Practical notes

- To inspect one moment of an animation, open the SVG in a browser and run
  `document.documentElement.pauseAnimations()` and then `setCurrentTime(1.8 * step)`. Steps are 1.8
  seconds apart; subtract about 0.35 to see a movement half done.
- `browsercheck` compares values, not pixels, so also look at new kinds of drawing. For several moments of one
  SVG on a page, give each copy its own `koreograf-…` class and IDs, or they share masks and markers.
- After a change that should not affect drawings, compare the SVGs with the committed ones, ignoring
  `koreograf-` and the 8 hex digits after it: any change to the `Scene` type alters those.
- Opened as a local file in the built-in browser, `examples/index.html` shows its `<object>`
  blank. That is the file preview's sandbox; it works over HTTP.
