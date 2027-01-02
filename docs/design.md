# Design notes

Why things are the way they are. Items marked **(user)** were decided by the user; the
rest were implementation choices and can be revisited.

## Output

- **SMIL, not CSS or JavaScript, drives the animation.** One file has to autoplay as an image
  and also offer controls when scripts run. `setCurrentTime` and `pauseAnimations` give the
  player seeking for free. **(user: must work both as a static embed and interactively)**
- The controls start hidden, and the script reveals them, so images never show dead buttons.
- The SVG declares `color-scheme: light dark`. Without it, browsers put white behind an embedded drawing in dark mode, which shows at its
  round corners. A page that is always light has the opposite: in dark mode the corners are dark, like the drawing.
- Everything is computed at compile time. Letting viewers type their own input would need a
  separate web player that includes the compiler. The guides' playground is that: the SVGs themselves still compute nothing.
- The playground compiles in a worker, and gives up after 5 seconds or 2 MB, because one extra digit in a size can ask
  for a drawing that would freeze the page.
- **`version` prints the release and the commit**, as in `v0.0.1 (7e0e340)`. **(user)** The workflow chooses the version before compiling, so that
  the binaries can contain it, and sets it with `-ldflags`. It pushes the tag only once everything compiles, because a tag cannot be taken back. Go records the commit.
- **The command line names everything explicitly.** **(user)** Each thing it does is a subcommand, and files are named with `--in`, `--out` and `--err`, never
  by themselves, so a file can have any name. Short flags and aliases have one dash, and long flags two. With nothing to read, a command shows its help
  instead of waiting. It exits with 1 for a mistake in a file, and 2 for one in the command line. Commands that are planned are commented out in `main.go`.
- **`steps.kgf#1` is the second document of a file, which counts from 0.** **(user)** `steps.kgf#1:3:5` is a line and column from the start of that document, and
  `steps.kgf:9:5` from the start of the file. Mistakes are reported the same way as the file was named. Shells leave `#` alone there, while zsh takes `[1]` as a
  pattern. Without a number, every document is drawn. Choosing one ignores mistakes in the others.
- **Notation has one style, without options.** **(user)** [The style guide][sG7] has every rule, and a test checks its examples with the formatter. The reasons for some:
  - Steps, and lists that could take one line, stay spread out if their author did that. A graph always takes several lines, so adding an edge changes one line. **(user)**
  - Every line of a list ends with a comma, so adding an item changes one line. The grammar allows the last comma only before a line break, since on one line it
    is more likely a forgotten item. **(user)**
  - Declarations move, so that each structure is with what is about it, and lines come after everything they could connect. Pointers keep their order, because names
    at a shared cell stack in it. So formatting never changes a drawing of this repository, which a test checks. It could only if pointers of different structures meet later. **(user)**
  - It works on tokens rather than the tree, since the author's line breaks and every comment matter, and the tree leaves most of them out.
- **Several `--in` flags make one drawing**, or one file with `format`, in their order. **(user)** `format` writes to standard output like `draw`, and rewrites a file only if `--out` names it.
- **The command contains its licenses**, and `koreograf licenses` lists or prints them, in an order that stays the same. **(user)** The binaries are
  released without any other files, so this is what puts the notices in every copy.
  The command, the Go package and the generated SVGs have an entry each. **(user)** The command and the SVGs take theirs from
  the README's license section, so they agree. The package's is a guide to the exceptions, with examples for people who are not lawyers. **(user)**
- **The license boundary, for a program that contains koreograf, is whose algorithms it draws**: its own, and it can have any license; its users', and it is under the GPL. The recorder
  stays in the one package, because a package of its own would still contain the rest of koreograf, and so change nothing. **(user)**
- **Building the playground is part of the build**, not a step of its own. **(user)** `build.sh` draws every example again,
  builds the playground, and fails unless the playground draws them all the same way. The published site is built by it too.
- Its editor is **CodeMirror**. **(user)** The site serves it, rather than another company's server, because the page says that
  nothing is sent anywhere. An import map finds each package's one module, so there is no bundler. npm is needed only for
  the build, and the versions are pinned in `cmd/playground/package-lock.json`. A plain text box remains if it fails to load.
- Its colors come from `highlight.js`, not a grammar. It knows each mode's words, and tells names, types, properties and values
  apart by where they stand.
- **It suggests words and declared names.** **(user)** `suggest.js` reads the text roughly instead of asking the parser, which
  would have to cope with half-written statements. While someone types a value it suggests nothing, and a finished word closes
  the list, so that Enter starts a new line. Tab still leaves the editor, except while filling in a new step.

- **The site leads with the playground, not the Go recorder.** **(user)** Its front page is brief, and its tutorials are use cases in
  the first person, such as "I want to draw a flowchart", followed in the playground. The recorder is described in [recording.md][bF8],
  as an early alpha that is not intended for use. The README's section about it is commented out until that changes. **(user)**
- Each tutorial begins with the playground's starter for its mode, and `playground.html#system` opens with that starter. A test
  keeps them the same.
- **`playground.html#diagram=` opens with the steps in the address**, as base64, and draws them. **(user)** It is for AIs, which can then get an
  SVG without typing into the editor. Browsers do not send what follows the "#", so nothing leaves the page and the server cannot refuse
  a long one. `?diagram=` works too **(user)**, but does send it. Both kinds of base64 work, and a "+" that was not escaped.
- **Share** makes a `#diagram=` link from the steps at that moment, **(user)** copies it, and shows it in case the browser refuses to copy.
- **Auto-render** redraws once a second while its box is ticked. **(user)** It is off at first, skips text that has not changed,
  since that would restart the animation, and leaves the last good drawing up while a step is half written.

## Model

- Every document declares a **mode** first, as Mermaid does, so that each type of drawing can have its own words.
  `algorithm` holds all the data structures. There is no default mode. **(user)**
- A `Scene` is a list of full snapshots. The renderer animates the differences between
  neighbouring ones, so any new action animates without new timing code.
- Every value is an *element* with its own ID. Moving one between cells is a swap; writing
  creates a new element, with `Origins` saying which element it slides from.
- Every structure is a set of cells holding elements. Lists, trees and graphs add named nodes,
  so `highlight`, `mark`, `swap`, `set` and `point` work everywhere without special cases.
- Highlights and marks belong to elements, and pass to the new element when a cell is written.
- **Marks have one of five named colors**, each with its own shade in light and dark mode. The names are colors, not roles such
  as `visited`, which would need their colors defined somewhere. Orange is left out because it means `highlight`. **(user)**
- **A range is only a shorter way to list cells**, so the `Scene` does not know about it. It includes both ends, since indexes
  name cells. **(user)** Nodes have none, because their names have no order.

## Modes and their syntax

The agreed direction, from before a second mode exists. **(user)**

- Each mode owns its statements, so that modes do not constrain one another. Their syntaxes should look alike, but need
  not agree on everything.
- **Modes may differ in what they offer, but a word or symbol should mean the same in each.** It may have several uses where what is around
  it makes clear which is meant: `..` is a dotted line, a range, or two gaps in a map. **(user)**

| Shared by all modes | Owned by each mode |
|---|---|
| Names, numbers, strings, `_`, comments, line endings | Declarations |
| The mode line and title, and `step "caption"` | Which actions a step allows |
| `->`, `-` and `: label` | Whether edges are bare lines or in brackets, and `<->` |
| `highlight`, `mark` and styling | Its own verbs, such as `send` in `system` and `visit` in `flowchart` |

- A word that belongs to one mode stays an ordinary name in the others.
- The modes are not fully separate parsers, because shared features such as styling would have to be added to each, and
  because a system diagram may later hold data structures, reusing their rules.
- The grammar has a file per mode, built from shared rules. **(user)** The code splits the same way.
- **The grammar is the source of truth, and the parser obeys it.** **(user)** `grammar_test.go` follows the grammar literally, and
  compares that with the reader on the examples, on sources made from the grammar, and on damaged ones. So
  everything in the grammar, such as declaring before the first step, is checked by the reader and not while building the `Scene`.
- **The grammar is EBNF, and the parser is written by hand** with only the standard library. **(user)** Mermaid 13, D2 and Go do
  the same. Generators help least with what matters most here, errors that say how to fix them.
- **Syntax and meaning are separate**: a reader makes a tree, and the parser builds the `Scene` from it. In each statement and action,
  the reader stops at its first error, but the tree keeps what came before, so whichever comes first in the source is reported.
- **Comments are kept for the language server, and change nothing else.** **(user)** A comment always ends its line, so the line break or end of file after
  it carries it, and nothing that reads tokens has to skip it. Each statement and action in the tree has the comments about it: right above it,
  between its lines and after it. `reader.comments` has all of them, including those about nothing in particular, even in a file with errors.
- **Every error is reported, but only the first in each statement or action.** **(user)** asked for every one. After a bad statement,
  the reader goes on where its brackets close, or on the next line if they never do.
- **An error that may only follow from an earlier one is held back.** A bad statement leaves things in doubt, such as what a name
  stands for or how long a queue is (`doubt` in `parse.go`), and an error that depends on one of them (`unless`) is not reported.
  Wrap a new error in `unless` if an earlier mistake could cause it. A name that was never declared is reported at every use.
- **A step cannot copy a value that it has itself put somewhere**, by `set`, `push`, `insert`, `new` or `swap`. Actions apply in order but are seen
  together, so `set a[0] = a[1]; set a[1] = a[0]` would look like an exchange and not be one. The recorder allows it, since it runs real
  code. Emphasis after a `swap` is fine, because it follows the element.
- Declarations and steps are separate rules, so that a drawing inside another could have the first without the second.
- **A cell in the tree keeps the tokens in its brackets, even wrong ones.** What may stand there, and what to say otherwise, depends
  on the structure: `top` is an index in a stack but not in an array, although `last` is one in both, and only a matrix has two indexes.
- Each mode has its own statements, in `syntax_algorithm.go` and `parse_algorithm.go` or `syntax_system.go` and
  `parse_system.go`. They share the lexer, steps, layouts and colors.

## Systems

- A system is **one graph whose nodes have shapes**, so layouts, highlights, marks and line breaks needed little new code.
- **Messages sent in one step travel together**, need a line between the two components, and last one step. **(user)**
- Without a chosen layout, a system goes **from top to bottom, and then left to right**, because pages scroll down. **(user)**
  It first went left to right, which soon got too wide. Wide drawings are still possible with `map`, `at` or `layers`.
- A message **rests on its line, just before it arrives**, so that a paused drawing still shows it. Rows and columns are
  spaced for this, and it stays clear of components and other messages when it can.
- **Arrows only draw lines, and steps name them with words.** **(user)** `mark from API to DB` finds the line whatever it looks like, so a line
  can be restyled without touching a step. It must be named in the direction it goes, or either way if it has none.
  `new g{A->B}` keeps its arrow, because it draws the edge.
- **`from` always comes with `to` when a step names a line.** **(user)** So it is `mark from A to B` and `g{from A to B}`, like `send`, `layers from A`
  and the errors. In `mark from red`, a part called `from` is marked red.
- **`point i at a[1]` moves a pointer.** **(user)** It replaced `move i to a[1]`: only pointers could move, and `to` now belongs to lines.
  Its declaration is `i: pointer at a[0]`, and in Go the method is `PointAt`.
- **`send` takes either order.** **(user)** `send "hi" from A to B` reads well when it is short, and `send from A to B "..."` when the
  message is long. Words are not reserved, so the reader looks two words ahead to tell a message called `from` from the word.
- **`-->` is dashed and `..>` dotted, and a second `>` makes either move.** **(user)** `->` stayed solid, so that existing files look
  the same. Moving is for one-way lines, and an error on a solid one, where it would not show. It is one `stroke-dashoffset`
  animation over the whole drawing, by a whole number of dashes, so that the loop does not jump. It pauses with everything else.
- **`=>` is thick.** **(user)** Its arrowhead has its own size, since one that grew with the line would be huge, so the line also stops a
  little sooner. What lights up along it is as wide.
- A mark or highlight on a line goes **under its arrowheads**. **(user)** They get a path of their own, without a stroke, only if the line is ever lit.
- Marks and highlights on a line keep its dashes, but a message lights a solid trail behind it.
- `-check` ignores styles, as it does layouts, since they do not change what an algorithm did.
- `<->` is **one line with an arrowhead at each end**, only in a system. **(user)** It says that a reply is expected. In an algorithm it is an error, since two-way edges there may have two weights.
- **A line with an arrow is only used in its own direction, and any other from either end.** **(user)** So `from B to A` means the same in
  `send` as in `mark`. Replies along `->` were allowed at first, against its arrow.
- **A line carries one message each way in a step.** **(user)** Two going the same way would travel on top of each other.
- A message **lights the line behind it** until the next step, so a still shows which way it went. **(user)** This
  recolours the line at its own width, up to any arrowhead, since a wider trail showed its square ends. **(user)**
  The message starts at its sender's edge, not behind it, because most of a short trip would then be hidden.
- The last step's messages **fade before new ones appear**, since a reply often starts where a message rested.
- Steps are **held for longer when there is more to read**, up to 4 seconds. The movement takes equally long in every
  step of a drawing, because the player works out where a step starts from that.
- Components and lines cannot change after the first step yet, so nothing moves but the messages.
- **An inspector shows what is inside something**, not only its properties, so that contents could later be a queue or another
  diagram without a new command. `inspect` and `via` are the user's words. **(user)**
- It is **declared ahead**, so that the drawing keeps room for it, sized for the largest thing it ever shows. **(user)**
- It **stays open until closed or pointed elsewhere**, like `mark`, so that a change can be watched in an open window. **(user)**
- Its line to a message is drawn **only while the message travels**, since messages last one step. The window stays.
- **Properties are names with numbers or quoted text.** In the `Scene` they are a structure (`KindProperties`) with the same name
  as its owner, so writing, highlights and marks need no special case.
- **Sections group properties, one level deep**, for things like the headers and body of a request. **(user)** Their names are free,
  rather than a type of message for each protocol, since HTTP, queues and remote calls each have their own parts. A section has no colon because it is not
  a value, which leaves `key: { ... }` free. It is only a name beside each property (`Structure.Sections`), so marking
  one marks its properties. Properties outside sections come first, or they would look like a part of the section above them.
- **A property's name with a hyphen goes in quotes**, as in `"Idempotency-Key"`. Allowing hyphens only there was considered on 2026-12-28,
  but one rule for all names is more consistent. **(user)**
- Components, messages, inspectors and groups **share one set of names**, so `Order.status` means one thing.
- **A group is only a box round some components.** **(user)** Nothing can be sent to one, and it cannot be highlighted, marked or inspected.
  Groups are one level deep, as sections are. In the `Scene` they are `Groups`, apart from the graph, so no layout has to know of them.
- **A group's components move closer together than the drawing's columns would allow**, since a long message in another row would
  otherwise push them apart. **(user)** They get columns of their own (`columnsOf`), around the middle of the space they had.
- **A box never goes round a component that is not in its group**, because that would say something untrue. It is an error, which `apart` finds
  from the finished layout, since it depends on widths. `topToBottom` keeps members in one row side by side, but cannot always avoid it.
- A group's label goes where the fewest lines and messages run over it: a corner if one is free, top left first, or else between two. If nowhere is free, it interrupts the line, as a line's own label does.
- Windows go below a system that is wider than it is tall, and otherwise beside it. With several below, those that mostly show something
  in the upper half **go above it instead** **(user)**, and one that has a side to itself goes near what it shows. So their lines pass
  behind fewer components. A single window stays below, as before.

## Scenarios

- A drawing can show several paths, as `scenario "Name"` headings. **(user)** Each starts from what was declared. This replaced the idea of
  a `rewind`, which would need names for earlier moments, and viewers to remember them.
- Everything is declared before the first scenario, including what only one uses. **(user)** So there is one layout, and nothing shifts between them.
- It is a heading and not a block, like the mode line, so that adding one to a drawing indents nothing. In a drawing with scenarios
  no step is outside them, since it would be unclear whether the others repeat it.
- They still make one playthrough that loops, so that it works as an image.
- **All frames are in one list**, and a scenario's first frame is a copy of `Frames[0]`. Each scenario's part is drawn by itself, by a renderer that sees only
  its frames. Values that appear once and trails that last to the end then need no special cases. The price is a larger file.
- A scenario fades in over the one before, which goes only once it is covered. If both faded at once, what they share would flicker.
- A line in the progress bar marks each start **(user)**, and the script makes it a button with a tooltip. The bar is thicker in these drawings, so that the
  lines show.
- The Go API has no scenarios. Recorded structures hold real Go values, which would have to go back too. So `-check` refuses them.

## Documents

- A file can hold several documents, separated by `---` as in YAML. **(user)** They share an SVG, but no names, layout or mode **(user)**, so a system can
  lead into a flowchart.
- `Parse` returns a `Drawing`, which holds a `Scene` for each document and has the `Render` method. **(user)** `Check` still compares two scenes.
- **The tokens are split at each `---` before anything is read**, and each document gets a reader and parser of its own. So a missing
  bracket cannot hide the errors in the next one, and nothing has to be reset.
- `---` must be alone on its line, without even a comment **(user)**. `A --- B` is more likely a mistyped line, and its error says so.
- Every step is on one timeline. Each document moves at the pace of its mode, so the SVG has the start of every step as well as its end, for the player.
- One document fades out before the next fades in. Their layouts differ, so fading in over the last, as scenarios do, would show a jumble.
- The SVG is as large as the largest **(user)**. The others are in the middle of it, as a small one in a corner looked lost. Titles and captions keep their places.
- A document's line in the progress bar is taller and goes past the bar, while a scenario's stays inside. **(user)** Where a document
  opens with a scenario, one line stands for both, and its tooltip has both names.
- The first document has a line too, to go back to. A document without a title is called "Part 2", for its place.

## Flowcharts

- A flowchart is **one graph whose nodes have shapes**, as a system is, and shares its layout and most of its reader and parser.
- **`visit` names only the box**, since the way there starts at the last one. **(user)** chose the word. `go` was too close to
  the language Go and its keywords, and `moveto` to `move`. A `Frame` holds the box (`At`) and the line that led there (`Via`).
- **A line must lead to the next box**, or it is an error that lists where you can go. The first visit can start anywhere.
- **Lines from one box to the same other box are drawn as one**, labelled `no | maybe`, and `visit B: "maybe"` picks out that part.
  **(user)** So the chart stays clean, and `highlight` and `mark` need no labels: they take the whole line. In the `Scene` it is one
  edge with several `Answers`, and a `Frame` holds which was taken. Each needs a label of its own, and a visit must choose.
- A line can lead **from a box to itself**. **(user)** How complex a chart gets is up to its author.
  Its small loop is placed last, on whichever side is free, and is about as high as a box, since a lower one looked crowded. **(user)**
- The taken answer is drawn over the whole label, with the rest unseen, so that it lines up in any font.
- **One visit per step**, so that each has a caption, and a snapshot can hold it.
- The trail follows from the frames before, so the `Scene` does not store it. It stays until the end, quieter than the current box.
- **A line that leads back up goes round the side**, and its label with it. **(user)** So does one with a box in its way, which
  every "if" without an "else" has. `goRound` tries both sides at many distances, and keeps the least trouble. It is
  still one cubic curve. Only flowcharts do this so far; systems and graphs are unchanged.
- Labels are placed as in a graph, clear of crossings.
- Every shape is as high as the others, so a decision is wide and flat. That keeps rows and line breaks simple.
- After a bad `visit`, the parser goes to the box all the same, so that later steps are still checked and errors do not pile up.

## Lines under boxes

- A line **breaks around a box it only passes under**, so that it does not seem to join it. **(user)**
- The breaks are cut with a mask per line. A background-coloured outline around every box would also cut off
  the arrowheads that end there, and would show on a transparent background.
- Whether a line needs a gap is decided for each step's resting position, and fades in and out between them.

## Behaviour

- **Weights move off crossings by themselves.** **(user)** A weight sits halfway along its edge, or as near to that as keeps it
  clear of other edges, weights and nodes. There is no notation for an offset, since it would have to be worked out again
  after every `layout`. All the edges there will ever be count, so weights move only when nodes do.
- **`[]` finds by number and `{}` by name.** **(user)** `a[0]` is a cell and `h[1]` a bucket, while `l{b}`, `h{7}` and
  `g{A-B}` are nodes and edges. With `[]` for both, `l[1]` looked like the second node of a list. Declarations do the same, **(user)** so a list
  is in braces although its order matters. Braces also hold steps and maps, but a lookup's brace always follows a structure's name.
- **Every declaration is `name: type`, in all modes.** **(user)** An optional label goes after the name, as in `API "Order API": service`.
- **Names are words, and text is always quoted.** **(user)** So a bare word is a name wherever it stands. The exception is a hash table's
  keys, which are data and not made up, so they can be numbers or quoted text too.
- **Nodes of lists and trees need a name and a value.** **(user)** A node used to take its starting value as its name, which then went stale: after
  `set l{7} = 4`, `l{7}` was the box that shows 4.
- **Labels are for readers, and steps use names.** **(user)** The label of a structure, pointer or graph node takes the place of its name, and the others go
  above their node in small text. `Scene` keeps names and labels apart, and only the renderer puts a label in an element, so `-check` cannot see
  them. In Go it is `SetLabel` everywhere, as graph edges already had, and it panics after the step that adds the node.
- **Text above a node makes room for itself.** The columns of its structure move apart until nothing touches, in any step. Where an arrow ends in
  the middle of a node's top, the text goes beside it: away from the parent in a tree, always to the right in a list or hash table, so that it
  does not jump as links change, and in a graph on the side that fewer edges cross.
- **A labelled graph shows each label once**: inside the node, or above it while the node shows something else.
- **The recorder makes up names**: the first letter of the type and the next number, as in `n24` or `a12`. **(user)** Each letter has one count for
  the whole drawing, which skips names in use. A structure or pointer gets one only if the program passes `""`, since `-check` matches those by
  name. It does not compare the names of list and tree nodes, but suggests them, and picks others if the hand-written steps use them already.
- **Swaps** arc: rightward movers pass above, leftward movers below.
- **Lists** keep their nodes in place until `tidy`, so relinking stays readable.
- **Trees** lay themselves out on every step, using in-order position for x, so rotations glide.
  A node detached for a whole step becomes its own root and jumps to the top.
- **Heaps** are arrays drawn twice. `pop` removes the last cell, not the minimum: sifting is the
  algorithm's job.
- **Empty cells** hold an element like any other, flagged as empty in the `Scene`, so highlights, marks and swaps need
  no special case. Only the slot behind them is drawn. They are written `_`, and only arrays have them. **(user)**
- **`_` means nothing is there** throughout the notation: an empty cell, a missing child, the end of a list, an empty
  bucket, or a pointer to no node. `nil` is an error that suggests `_`, and Go keeps its own `nil`. **(user)** The
  place where such pointers rest is labelled `null` in the colour of its outline, to show that they lead nowhere on purpose. **(user)**
- **Copying from an empty cell** is an error, since it is probably a mistake.
- **Writing before the first step** corrects the starting value instead of replacing the element, so that a recording
  set up that way equals the notation.
- **Matrices** store their cells row by row, like an array, so only positions and names differ. Pointers
  cannot leave them. The keyword is `matrix`, not "2D array". **(user)**
- **Swaps within a column** pass side by side, since arcs above and below would meet in the middle.
- **Hash tables** link explicitly, like lists, and arrange themselves, like trees. The notation does not
  hash: the caption shows the sum. A bucket is stored as a node whose `next` is the first in its chain, so
  links, arrows, highlights and pointers need no special case.
- **A map's nodes** read `key: value` **(user)**. Only the value is an element, so it alone slides when copied or swapped, while the box and the key
  belong to the node and are drawn by `render_hash.go`. A node is as wide as the longest value it ever has, so that nothing moves when it changes.
- **Queues** allow `insert` and `remove` in the middle, for priority queues. **(user)** Pointers
  into queues and stacks follow their element; elsewhere they keep their index.
- **Removing** something that a link, edge or pointer still refers to is an error, on purpose.
- **Graphs** keep their nodes in place unless laid out again or a node is added. A `Layout` is
  just a function from a graph's shape to positions, and must be repeatable.
- **`Step` takes its caption literally**, so that a `%` is safe, and `Stepf` formats. Other strings in the Go
  API are literal too; anything that formats should have a name ending in `f`. **(user)**
- The recorder panics on misuse, like slice indexing does.

## Checker

- It compares the sequence of distinct states, so highlight-only steps never matter, but
  changes must be grouped into steps in the same way on both sides.
- Anything the hand-written version does not declare is ignored.
- Rewriting the same value counts as a change. It once did not, and the checker then blamed the
  wrong step.
- Starting nodes are matched by position (trees and lists) or name (graphs), because the two
  sides may create them in different orders.

## Considered and set aside

- **Turning notation back into an algorithm.** The notation records what happened, not why, so
  this cannot be done reliably. The checker is the answer to that need.
- **Merlin, D2 and others.** None was found that combines a concise notation, built-in data
  structures and one SVG that works in both modes.
- **Graphviz layout.** Declined. **(user)**

<!-- Links -->

[bF8]: recording.md
[sG7]: guide/style-guide.md
