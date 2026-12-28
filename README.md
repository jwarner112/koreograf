# koreograf

Choreograph algorithms and data structures as animated SVGs, from a simple step notation or real Go
code. Each animation is one self-contained SVG file.

*Koreograf* means "choreographer" in several languages, from the Greek for "dance-writing".

Go standard library only.

![Insertion sort](examples/insertion-sort/insertion-sort.svg)

Each SVG contains a small script that adds playback controls, on pages that let it run. Elsewhere, such as in a GitHub README
like this one, the same file is an image that plays by itself and loops. [Embedding](#embedding) says which way gives which.

```sh
go run ./cmd/koreograf -o out.svg examples/insertion-sort/insertion-sort.kgf
```

New here? Try the [playground](https://jwarner112.github.io/koreograf/playground.html), which needs nothing installed. Its tutorials
show how to draw [an algorithm](docs/guide/draw-an-algorithm.md), [a system diagram](docs/guide/draw-a-system-diagram.md) and
[a flowchart](docs/guide/draw-a-flowchart.md), and the [cheat sheet](docs/guide/cheat-sheet.md) shows every action beside what it
draws. All of them are at <https://jwarner112.github.io/koreograf/>, where the drawings have controls.

An AI that can use a browser can draw for you: give it [the koreograf skill](.claude/skills/koreograf/SKILL.md), then describe what you want to show.
Claude Code finds the skill by itself in this repository.

## Notation

Notation files end in `.kgf`. Each starts with its mode, the type of drawing, and an optional title. `algorithm` is for
data structures, [`system`](#systems) for diagrams of services, and [`flowchart`](#flowcharts) for
decisions and loops.

```text
algorithm "Example"
a: array = [5, 2, "x y"]      # numbers, words or quoted strings
i: pointer at a[0]

step "Compare" { highlight a[0], a[1] }
step "Swap" {
  swap a[0], a[1]
  point i at a[1]
}
step "Write" { set a[2] = 7 }        # changes in place
step "Copy" { set a[0] = a[2] }      # slides over from its source
```

An array can have empty cells, for hash tables with probing and circular buffers:

```text
algorithm

t: array = [_, 6, 11, _]      # _ is empty; write "_" in quotes for an underscore
buf: array[8]                 # 8 empty cells

step "Cell 3 is free" { highlight t[3] }
step "Put 16 there" { set t[3] = 16 }
step "Take 6 out" { set t[1] = _ }
step "Move 11 back" { swap t[1], t[2] }
```

- Empty cells can be highlighted, marked, pointed at and swapped, but not copied from.
- Only arrays have them. Write `""` to leave a matrix's cell or a node blank.

![Hash table with linear probing](examples/linear-probing/linear-probing.svg)

Lists and binary trees are made of nodes, which have names, values and links. Square brackets hold positions, as in `a[0]`, and
braces hold names, as in `l{b}`:

```text
algorithm

l: list = {a: 3, b: 7, c: 9}  # from first to last: l{b} is the node that starts with 7
t: tree = {n8: 8, n3: 3, n10: 10, _, n6: 6}    # level by level; _ is a missing child
cur: pointer at t{n8}
prev: pointer at _            # at nothing, drawn as a box marked null

step "Insert 4" {
  new t{n4} = 4
  set t{n6}.left = t{n4}
}
step "Unlink 7" { set l{a}.next = l{c}; remove l{b} }
step "Close the gap" { tidy l }
```

- A node keeps its name for good, whatever its value becomes. Names are made up by you, start with a letter, and are never shown.
- `highlight`, `swap`, `set`, and `point` work on nodes too. `swap` exchanges values, not links or names.
- Trees rearrange themselves when links change. List nodes stay put until `tidy` lines
  them up in link order.
- A node can only be removed once no link or pointer refers to it.

- Actions in a step apply in order, then animate together. So a step cannot copy from a cell
  that it has already changed: use `swap`, or a later step. Separate actions with newlines or `;`. A line that ends in a comma goes
  on in the next, as in a long `highlight a[0],`.
- `highlight a[0]` picks out an element for one step. `mark a[0]` lasts until `unmark a[0]`.
  Both belong to the element, so they follow it through swaps. They work on nodes and
  graph edges too.
- `mark a[0], a[1] red` marks in a color: `red`, `blue`, `purple`, `black` or `teal`, the usual one. Marking again
  changes the color. A `mark` before the first step chooses how things start.
- `highlight a`, `mark a red` and `unmark a` cover everything in a structure, and in a graph the edges too. `unmark` by itself clears
  every mark in the drawing.
- `highlight a[1..3]` is short for `a[1], a[2], a[3]`. Ranges work in `highlight`, `mark` and `unmark`, for anything
  whose cells are numbered: in a matrix, `m[0][0..2]` is a row and `m[0..1][1..2]` a block.
- Declare structures and pointers before the first step.
- Pointers may sit one cell before or after a row, as in `a[-1]`.

Anything can have a label, which is for readers. Steps always use the name:

```text
algorithm

l "Orders": list = {a "oldest": 3, b: 7}
g: graph = {api "Order API", db "Postgres": 0, api->db}
next "up next": pointer at l{a}

step "Add" { new l{c "just added"} = 5; highlight g{api} }
```

- The label of a structure or pointer is shown instead of its name. So is that of a graph's node, until the node shows a value: then the label
  goes above it. Other nodes have theirs above in small text.
- A label belongs to the node, so it stays put when values are swapped. It cannot change during steps.

![Getting dressed, a topological sort](examples/getting-dressed/getting-dressed.svg)

A matrix is a grid. Name its cells by row, then column:

```text
algorithm

m: matrix = [[1, 2, 3], [4, 5, 6]]
d: matrix[4][4]               # 4 rows and 4 columns, left blank
zeros: matrix[2][3] = 0       # every cell starts as 0
p: pointer at m[0][2]

step "Copy the diagonal" { highlight m[0][1]; set d[1][1] = d[0][0]; point p at m[1][2] }
```

![Edit distance](examples/edit-distance/edit-distance.svg)

Stacks, queues and heaps grow and shrink:

```text
algorithm

s: stack = []
q: queue = [1, 2]             # front to back
h: heap = [2, 4, 3]           # drawn as a row and as a tree

step "Push" { push s 5; push q h[0] }
step "Pop" { highlight q[front]; pop q }
step "Remove the root" { swap h[0], h[last]; pop h }
```

- `push` takes a value, or a cell to copy one from.
- `last` is the last cell of anything with numbered cells: `a[last]`, `m[last][0]`, `a[1..last]`. The ends of stacks and queues are
  also `s[top]`, `q[front]` and `q[back]`.
- For priority queues and cancelled jobs, queues also allow `insert q[2] 5`, which puts 5
  before the element at 2, and `remove q[1]`.
- A pointer into a stack or queue follows its element as others come and go. Move it away
  before removing that element.
- A heap is an array: `pop` removes its last cell, and keeping it in order is up to you.

A hash table has numbered buckets, each leading to a chain of nodes:

```text
algorithm

h: hash[5] = [1: {6, 11}, 3: {8}]    # 5 buckets; the others are empty
ages: hash[3] = [0: {ann: 41}]       # a map, drawn as ann: 41

step "16 mod 5 = 1" { highlight h[1] }
step "Put 16 at the front" {
  new h{16}                       # or, in a map: new ages{bob} = 7
  set h{16}.next = h{6}
  set h[1] = h{16}                # or _, to empty the bucket
}
```

- Keys are data and not made-up names, so they can also be numbers or `"quoted text"`.
- A node shows `key: value`, or only the key if every key in the table equals its value. Setting or copying a value leaves the key in place.
- `h[1]` is a bucket, and `h{6}` is the node with key 6. You work out the bucket yourself.
- Chains arrange themselves when links change. A node that no bucket leads to waits in a row below.

![Hash table with chaining](examples/hash-table/hash-table.svg)

Graphs have edges, which can be one-way and can carry a weight:

```text
algorithm

g: graph = {A-B: 4, B->C, D, A: 0}   # D has no edges; A shows 0 beside its name

layout g map {
  A . C
  . B D
}

step "Follow" { highlight g{from A to B}, g{B}; set g{B} = 4 }
step "Change" { set g{from A to B} = 3; remove g{from B to C}; new g{C-D} = 1 }
step "Same graph, new shape" { layout g layers from A }
```

![Dijkstra's shortest paths](examples/dijkstra/dijkstra.svg)

Choose a layout before the first step, or inside a step to rearrange the graph:

| Layout | Places nodes |
|---|---|
| `circle` | evenly around a ring (the default) |
| `map { ... }` | where you type them; `.` is an empty space |
| `at {A: 0 0, B: 1.5 1}` | at a column and row |
| `layers from A` | in columns by distance from a node |
| `force` | by treating edges as springs |

Edges can be thick, dashed, dotted or moving, like the [lines of a system](#systems), but not both ways. Steps name one as in `g{from A to B}`, except that a
`new` edge is drawn.

Otherwise nodes stay put, unless one is added: then the current layout runs again.

![One graph, five layouts](examples/layouts/layouts.svg)

### Systems

`system` draws the parts of a system, and the messages between them:

```text
system "Saving an order"

API "Order API": service          # or database, queue, person; the label is optional
DB: database
API <-> DB: "TLS"                 # a line, which can also have a label

step "Save it" { send "INSERT" from API to DB }
step "It is safe" { send "ok" from DB to API; mark DB }    # <-> lets replies come back
```

- A message follows the arrow: `->` lets it go one way, and `<->` or `-` either way. In one step, a line carries one message each way.
- A message can come before or after its route: `send from API to DB "INSERT"` is the same.
- Lines are drawn with these. A second `>` makes the dashes or dots move, for something that never stops, such as a stream.
  In steps, `from` and `to` name a line, whatever it looks like, as in `mark from API to DB`.

  | | Solid | Thick | Dashed | Dotted |
  |---|---|---|---|---|
  | One way | `->` | `=>` | `-->` | `..>` |
  | One way, moving | | | `-->>` | `..>>` |
  | Both ways | `<->` | `<=>` | `<-->` | `<..>` |
  | No arrows | `-` | `==` | `--` | `..` |

- Messages in one step travel together, lighting the line behind them, and are gone after it. `highlight`, `mark` and `unmark` take components and lines, and `unmark` by itself clears every mark.
- Components go from top to bottom along the lines, since pages scroll that way, and side by side where lines branch. For
  a wide drawing, choose a graph layout before the first step, as in `layout map { API DB }`.
- Steps last longer when there is more to read. There is no Go API for systems yet.

![Placing an order](examples/placing-an-order/placing-an-order.svg)

![Live prices](examples/live-prices/live-prices.svg)

Components and messages can have properties, which an inspector shows in a window of its own:

```text
system "What is inside an order"

API: service
DB: database { table: "orders"; rows: 41 }           # numbers, or text in quotes
Order "INSERT": message { item: "Lamp"; status: "new" }
Lens: inspector
API -> DB

step "Save it" { send Order from API to DB; inspect Order via Lens }     # a declared message has no quotes
step "It is accepted" { set Order.status = "accepted"; highlight Order.status }
step "One more row" { inspect DB via Lens; set DB.rows = 42 }
step "Done" { close Lens }
```

- An inspector stays open until you `close` it or point it at something else. Its place is kept free while it is closed.
- A dashed line joins it to what it shows. For a message, that is only while the message travels.
- A message must be sent before it can be inspected, or in the same step. It can be sent more than once.
- Components, messages and inspectors share one set of names. Quote a property's name if it is not a single word, as in
  `Order."Content-Type"`. A property's name and value can have 40 letters together.

![What is inside an order](examples/inspecting-an-order/inspecting-an-order.svg)

Properties can be grouped into sections, such as those of an HTTP request:

```text
system "Checking a request"

User: person
API: service
Request "POST /orders": message {
  headers { Authorization: "Bearer abc"; "Content-Type": "application/json" }     # no colon: a section is not a value
  body { item: "Lamp"; quantity: 2 }
}
Lens: inspector
User -> API

step "An order arrives" { send Request from User to API; inspect Request via Lens }
step "Who is it from?" { highlight Request.headers.Authorization }              # one property
step "What do they want?" { highlight Request.body }                            # a whole section
```

- Sections can have any names, and cannot hold other sections. Properties outside them come first.

![Checking a request](examples/checking-a-request/checking-a-request.svg)

### Flowcharts

`flowchart` draws boxes, and follows one way through them:

```text
flowchart "Logging in"

Enter "Enter password": input     # or terminal, process, decision, output; the label is optional
Check "Correct?": decision
In "Logged in": terminal
Enter -> Check
Check -> In: "yes"                # a line, which always goes one way, but can be => or -->
Check -> Enter: "no"

step "They type a password" { visit Enter }           # the first visit can start anywhere
step "It is wrong" { visit Check }                    # then a line must lead there
step "So they try again" { visit Enter }
```

- `visit` goes along the line from the last box, lighting it on the way. Everything visited keeps a tint, as a trail.
- Lines that join the same two boxes are drawn as one, labelled as in `no | maybe`. Say which to take, as in
  `visit Retry: "maybe"`, and that part of the label stands out. A line can also lead from a box to itself.
- A step can visit one box. A step without a `visit` stays where it is.
- `highlight`, `mark` and `unmark` take boxes and lines, as in `mark from Check to In`.
- Boxes go from top to bottom, or as a graph layout before the first step says. A line that leads back up, or that has a box
  in its way, goes round the side. There is no Go API for flowcharts yet.

![Logging in](examples/logging-in/logging-in.svg)

## Recording Go code

Write the real algorithm against a recorded array, and each run produces its own steps:

```go
rec := koreograf.NewAlgorithm("Insertion sort")
a := koreograf.NewArray(rec, "a", []int{5, 2, 8, 1})
j := a.Pointer("j", 1)

rec.Stepf("%d is smaller than %d: swap", a.At(1), a.At(0))
a.Swap(0, 1)
j.PointAt(0)

koreograf.Main(rec) // adds the -o and -check flags
```

Anything can be called `""`, to have a name made up, as in `a1`. `a.SetLabel("Numbers")` shows a label instead of a name, and nodes and
pointers have it too. Label a new node in the step that adds it. See `examples/getting-dressed`.

`Step` shows its caption exactly as written, and `Stepf` formats it like `fmt.Sprintf`.

`a.Highlight(0, 1)` and `a.Mark(0)` work like the notation, and `a.MarkAs(koreograf.Red, 0)` chooses a color.
`a.HighlightRange(1, 3)`, `a.MarkRange`, `a.MarkRangeAs` and `a.UnmarkRange` include both ends. See `examples/binary-search`.

To write a cell, use `a.Set(i, v)`, or `a.Copy(i, b, j)` to show `b[j]` sliding into place.

`NewEmptyArray[int](rec, "t", 7)` makes an array of empty cells. `a.Clear(i)` empties a cell, and `a.IsEmpty(i)`
asks about one; reading it gives the zero value. Before the first `Step`, `Set` and `Clear` choose what the array
starts with. See `examples/linear-probing`.

`NewMatrix(rec, "m", rows)` takes a slice of rows, and `NewBlankMatrix[int](rec, "d", 4, 4)` a size. Their
methods take a row and a column: `d.Set(i, j, v)`, or `d.Copy(i, j, d, i-1, j-1)` to slide a value over.
See `examples/edit-distance`.

For nodes, `NewList` and `NewTree` give you real linked nodes with `Next`, `SetNext`,
`Left`, `SetLeft` and so on. See `insertion-sort`, `merge-sort`, `reverse-list` and
`bst-insert` in `examples` for whole algorithms.

`NewStack`, `NewQueue` and `NewHeap` have `Push` and `Pop`; a queue also has `Insert` and
`Remove`, and a heap has every array method. `Pointer.MoveTo` moves a pointer to another row.
A stack or queue can hold the nodes themselves, as in `examples/bfs`, and a pushed node
slides over from its place in the tree.

`NewHash[int, string](rec, "h", 5)` makes a hash table with int keys and string values. You write the
hash function, and link its nodes with `Bucket`, `SetBucket`, `Next` and `SetNext`. See `examples/hash-table`.

`NewGraph` takes the same list of edges as the notation, and `g.Layout` takes `Map`, `At`,
`Circle`, `Layers`, `Force` or your own function:

```go
g := koreograf.NewGraph(rec, "g", "A-B: 4, B->C")
g.Layout(koreograf.Layers("A"))
for _, e := range g.Node("A").Edges() {
	e.Highlight()
	e.Other(g.Node("A")).Show(e.Weight())
}
```

## Checking your understanding

Write the steps by hand, then compare them with a recorded run on the same input:

```sh
go run ./examples/insertion-sort -check examples/insertion-sort/insertion-sort.kgf
```

It reports the first step where you and the algorithm differ. It compares swaps, writes,
pushes, pops, inserts, removals, links, new nodes and pointer moves. It ignores captions, highlights, marks,
`tidy`, layouts, steps that change nothing, and any pointers or structures you left out. Changes must be grouped into steps the same way.

## Embedding

| How | Animates | Controls |
|---|---|---|
| Opened directly, `<object>`, `<iframe>`, inline `<svg>` | yes | yes |
| `<img>`, Markdown image | yes | no; browsers disable scripts in images |

`examples/index.html` compares the modes. Serve it over HTTP.

## Checking browsers

```sh
go run ./cmd/browsercheck                              # every example, in Firefox and Safari
go run ./cmd/browsercheck -browsers firefox my.svg     # one browser, chosen files
go run ./cmd/browsercheck -browsers ios                # Safari on an iOS simulator
```

At every step, and halfway through every movement, it compares what the browser shows with the
values in the file. It then uses the controls with a simulated mouse and keyboard, and checks `<img>` and `<object>` embeds.

Safari needs "Allow remote automation" turned on in the Developer section of its settings.
Quit Safari first, because recent versions only accept automation if the check starts them.
It opens a window that has to stay in front, so leave the Mac alone for the 40 seconds or so that each of Safari and `ios` takes.
Firefox runs without a window.

`ios` needs Xcode with an iOS simulator, and a Mac Safari at least as new as the simulator's iOS.
It uses touch instead of the mouse. Start a simulator first, and if several are running, choose one
with `-simulator "iPhone 18 Pro"`.

## Code

`parse.go` turns source into a `Scene` (`scene.go`): a full snapshot per step.
`record.go` builds the same `Scene` from running Go code, and `check.go` compares two of them.
`graph.go` holds the graph layouts, and `layout.go` places every cell in every snapshot.
`render.go` compares consecutive snapshots to produce SMIL animations.
`player.js` only controls playback.

## License

Copyright (C) 2026 Jessie Warner

koreograf is free software: you can redistribute it and/or modify it under the terms of the
GNU General Public License as published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

It is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the
implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See [LICENSE](LICENSE) for
the full text.

### Exception for generated SVGs

Every SVG that koreograf generates contains parts of koreograf itself, such as `player.js` and `style.css`.
As an additional permission under section 7 of the GNU General Public License, version 3, you may
copy, modify and distribute those parts as included in a generated SVG, under terms of your choice.

This applies to SVGs generated by koreograf or by a modified version of it. It does not apply if you use those
parts in a program that generates animations; that remains under the GPL. If you modify koreograf, you may
extend this exception to your version, but you do not have to.
