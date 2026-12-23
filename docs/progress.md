# Progress

Last updated 2026-12-23.

## Pick up here

The user is working through the data structures, and picks each one.

1. **`_` instead of `nil`** in the notation is finished on the branch `underscore-for-nil`, which starts from
   `empty-cells`. Neither is merged into `main`.
2. Then doubly linked lists, trees with any number of children, and skip lists.
3. The diagram modes and styling are planned below, and wait until the user returns to them.

Done on 2026-12-23, in order: modes, with everything existing moved under `algorithm`; hash tables with
chaining; breaks in lines that pass under shapes; matrices; `Step` split into `Step` and `Stepf`. `git log`
has the details, and [design.md](design.md) the reasons.

## Working

| Area | State |
|---|---|
| Modes | `algorithm`, which holds everything below |
| Structures | arrays (with empty cells), matrices, linked lists, binary trees, stacks, queues, heaps, graphs, hash tables with chaining |
| Actions | `highlight`, `mark`, `unmark`, `swap`, `set`, `move`, `push`, `pop`, `insert`, `new`, `remove`, `tidy`, `layout` |
| Graph layouts | `circle`, `map`, `at`, `layers`, `force`, or a Go function |
| Go recorder | covers all of the above |
| Checker | covers everything except emphasis and layout, which it ignores on purpose |

All tests pass, and all 11 recorded examples match their hand-written steps.

| Example | Notation | Go |
|---|---|---|
| Insertion sort, merge sort | `insertion-sort`, `merge-sort` | `insertionsort`, `mergesort` |
| Reverse a list | `reverse-list` | `reverselist` |
| Search tree insert, tree traversal | `bst-insert`, `bfs` | `bstinsert`, `bfs` |
| Min-heap, sorted priority queue | `min-heap`, `sorted-queue` | `minheap`, `sortedqueue` |
| Edit distance | `edit-distance` | `editdistance` |
| Hash table with chaining | `hash-table` | `hashtable` |
| Hash table with linear probing | `linear-probing` | `linearprobing` |
| Dijkstra | `dijkstra` | `dijkstra` |
| Circular buffer, array reversal, tree rotation, brackets, tiered queues, graph BFS, all layouts | `circular-buffer`, `reverse`, `tree-rotation`, `brackets`, `tiered-queues`, `graph-bfs`, `layouts` | none |

## Browser checks

`go run ./cmd/browsercheck` checks SVGs in Firefox and the real Safari app, and `-browsers ios` in
Safari on an iOS simulator.

On 2026-12-23 all 29 example SVGs passed in Firefox. Safari ran only the seven new ones (`hash-table`,
`edit-distance`, `linear-probing`, their recorded versions, and `circular-buffer`), since the rest had changed only
in their generated IDs. The iOS simulator has not run any of the seven.

On 2026-12-22 all 22 example SVGs of the time passed in Firefox 162, in Safari 27.3.1
on macOS, and on a simulated iPhone 18 Pro with iOS 27.3. Deliberately broken SVGs were confirmed to
fail in each. It is separate from `go test`, because it needs the browsers and takes over the screen.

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

Agreed in outline with the user; the notation is a sketch. Planned order, with 1 and 2 as separate commits:

1. Shared base
   - [ ] Node and edge lines without brackets: `DB: database "Postgres"`, `API -> DB: "INSERT"`
   - [ ] A size per node. `cellW` is shared by the whole drawing, so this touches layout, edge ends and highlights
   - [ ] Room for edge labels, which long ones now lose behind the nodes (`graphGap` is fixed)
2. `system`: messages travel along edges, several at once
   - [ ] `send A->B "label"`, also backwards along an edge for replies. It lasts one step, like `Highlight`
   - [ ] Travel along an edge, perhaps with `animateMotion`; teach `probe.js` to read it
   - [ ] Shapes: service, database, queue, person. Left to right by default
   - [ ] Perhaps longer steps, so that message labels can be read
   - [ ] An example, and a Go constructor such as `NewSystem`
3. `flowchart`: one current box moves and leaves a trail
   - [ ] `go box`, which is an error if no edge leads there, and lights the edge on the way
   - [ ] Shapes: process, decision, terminal, input/output
   - [ ] A top-to-bottom layout by longest path, ignoring loops back. `layers` uses the shortest, so
         boxes where branches rejoin can land too early
   - [ ] An example, and a Go constructor such as `NewFlowchart`
4. Later
   - [ ] Curved edges that leave and enter at chosen sides
   - [ ] Groups, such as a box around several services
   - [ ] Data structures inside a system diagram, such as a queue that fills up

When `system` arrives, widen "studying algorithms" in `CLAUDE.md` to cover diagrams.

## TODO: styling options

Asked for by the user. Must be available both in the notation and in the Go API, there probably as
an optional struct such as `StylingOptions`. The syntax and names are not designed yet.

- [ ] Shapes (cells, nodes, slots): fill, outline colour and width, opacity, corner radius
- [ ] Lines (links, edges, arrowheads): colour, width, opacity, dashes
- [ ] Background: colour, partly or fully transparent
- [ ] Text: colour, size, font
- [ ] Emphasis: highlight and mark colours, with more than one mark colour
- [ ] Other visible parts: pointers, captions, title, progress bar and buttons

To settle first:

- [ ] What a style can apply to: the whole drawing, one structure, one element, or all of these
- [ ] Whether a style can change during a step, and so animate
- [ ] How a chosen colour behaves in dark mode
- [ ] What the text outlines that hide lines behind them (`--bg`) do on a transparent background

## TODO: Go API

Noticed while listing the API; the user has not asked for changes. Breaking changes are acceptable for now.

- [ ] `Highlight` takes indexes on arrays, nothing on stacks and queues (which have `HighlightAt`), and one
      cell on matrices
- [ ] Copying has four names: `Copy`, `CopyFrom`, `CopyValue` and `PushFrom`
- [ ] A `MatrixPointer` cannot move to another structure, though the notation allows it
- [ ] `Scene`, `Frame` and the other model types are exported, but recording code never needs their fields

## TODO: data structures

- [x] Hash table with chaining
- [x] Hash table with probing: empty cells in an array, as in `array t = [_, 6, 11, _]`
- [ ] Resizing a hash table: nodes cannot move between two tables yet
- [x] Matrix (2D array)
- [ ] Names for a matrix's rows and columns, such as the letters being compared (an idea, not agreed)
- [ ] Doubly linked list
- [x] Circular buffer: an example that uses empty array cells
- [ ] Skip list

## Known limits

- Lists are singly linked and trees are binary.
- Stacks are drawn sideways. Text widths are estimates, so very wide characters may not fit.
- Lines can pass under unrelated nodes. They break on either side, but a weight can still be hidden there.
- Weights can overlap.
- `swap` works only within one structure. There is one mark colour.
- Image embeds cannot respect a viewer's reduced-motion setting, because that needs the script.

## Ideas, none agreed

- Trees with any number of children, for tries, union-find and B-trees.
- Examples that need nothing new: union-find as an array of parents, topological sort, spanning trees, AVL trees.
  Red-black trees need a second mark colour first.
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
