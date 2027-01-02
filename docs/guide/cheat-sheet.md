# Cheat sheet

## Contents

- **[How to read this page][ki4]**
- **[Basics][N3z]**
- **[Any structure][2ct]**: [highlight][4gV] · [mark][ZS5] · [mark
  in a color][R3u] · [mark everything][5hu] · [swap][s4b] · [set a value][Uf1] · [copy a value][M7g] · [move
  a pointer][4fg]
- **[Arrays and matrices][C8J]**: [ranges][kb5] · [empty cells][H1T]
  · [matrix][An6] · [ranges in a matrix][Me9]
- **[Stacks, queues and heaps][1xM]**: [stack][37L] · [queue][1z2] · [queue, in the
  middle][M3m] · [heap][Rw2]
- **[Lists and trees][5T5]**: [add to a list][v3J] · [remove from a list][Y7m]
  · [change a tree][Vb1] · [label anything][J59]
- **[Hash tables][6oL]**: [add to a bucket][j39] · [keys with values][8rc]
- **[Graphs][WP9]**: [nodes and weights][2Gj] · [add and remove edges][32X] ·
  [label a graph's nodes][GM2] · [rearrange a graph][3Ln]
- **[Systems][J8n]**: [parts and lines][Kx5] · [style a
  line][3sd] · [send a message][Jb7] · [send several at
  once][39Y] · [mark a part or a line][i8X] · [look
  inside][7D8] · [group properties into sections][VH1] · [group parts][q1x] ·
  [arrange a system][X5C]
- **[Flowcharts][qw2]**: [boxes and lines][55R] · [visit a box][KE3] · [go round a
  loop][X4G] · [share a line][j7J]
- **[Scenarios][E5n]**: [show more than one path][S1L]
- **[Documents][4fS]**: [show several drawings in a row][9Tg]
- **[Naming parts][T4r]**

## How to read this page

Every action, with the notation beside what it draws. If koreograf is new to you, start by
drawing [an algorithm][Q3y], [a system diagram][a9h] or [a flowchart][1Fx].

Each snippet is a whole file, so you can paste it into
[the playground][2xs] or save it and run the command below.
On [the website][3ky], press play to start a drawing.

```sh
go run ./cmd/koreograf draw --in steps.kgf --out out.svg
```

## Basics

- Save notation in a file that ends in `.kgf`.
- The first line is `algorithm`, `system` for a [system][J8n], or `flowchart` for a [flowchart][qw2]. Add a title to show it, as in `algorithm "Sorting"`.
- Declare structures and pointers first, then write the steps.
- A step is `step "Caption" { actions }`. Its actions apply in order, then animate together, so a step cannot
  copy from a cell that it has already changed.
- Put each action on its own line, or put `;` between them. A line that ends in a comma goes on in the next.
- A list in brackets can take several lines. Then its last item may have a comma too.
- `koreograf format` lays notation out for you, as [the style guide][sG7] describes.
- Everything is declared as `name: type`. A name is one word that starts with a letter, without hyphens, such as `order_api`.
- Values are numbers or `"text in quotes"`. A word without quotes is always a name. `_` means nothing is there, and `""` leaves a value blank.
- `[ ]` holds positions, and `{ }` holds names.
- `#` starts a comment.

## Any structure

### Highlight, for one step

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

step "Look at two cells" {
  highlight a[0], a[1]
}

step "The highlight is gone" {}
```

![The 5 and the 2 light up for one step, then go back to normal.](cheat-sheet/highlight.svg)

</div>

### Mark, until you unmark

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

step "Mark the 5" { mark a[0] }

step "Still marked" {
  highlight a[2]
}

step "Unmark it" { unmark a[0] }
```

![The 5 is marked, stays marked while the 8 lights up, and is then unmarked.](cheat-sheet/mark.svg)

</div>

Highlights and marks belong to the value, so they follow it through swaps. They also work on nodes, and on the edges of a graph.

### Mark in a color

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8, 1]
mark a[0] blue

step "Red" { mark a[1], a[2] red }

step "A new color" {
  mark a[1] purple
}

step "Unmark both" {
  unmark a[1], a[2]
}
```

![The 5 starts out blue. The 2 and the 8 turn red, the 2 changes to purple, and then both marks are removed.](cheat-sheet/mark-color.svg)

</div>

The colors are `red`, `blue`, `purple`, `black` and `teal`, which a plain `mark` uses. A mark can also come before the first
step.

### A whole structure

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

g: graph = {
  A-B,
  B-C,
}

step "All of both" { mark a; mark g blue }

step "One structure" { unmark g }

step "Whatever is left" { unmark }
```

![Every cell of the array is marked, and every node and edge of the graph in blue. The graph is unmarked, and then the array.](cheat-sheet/whole.svg)

</div>

A name alone means everything in the structure: `highlight a`, `mark a red`, `unmark a`. In a graph that includes the edges. `unmark` by
itself clears every mark in the drawing, in systems and flowcharts too.

### Swap

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

step "Swap" { swap a[0], a[2] }
```

![The 5 and the 8 trade places, one passing above and the other below.](cheat-sheet/swap.svg)

</div>

In lists and trees, `swap` exchanges the values and leaves the links alone.

### Set a value

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

step "Write 7" { set a[1] = 7 }
```

![The 2 is replaced by a 7 in the same cell.](cheat-sheet/set.svg)

</div>

### Copy a value

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]

step "Copy" { set a[2] = a[0] }
```

![A copy of the 5 slides from the first cell to the last, replacing the 8.](cheat-sheet/copy.svg)

</div>

### Move a pointer

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [5, 2, 8]
i: pointer at a[0]

step "Next" { point i at a[1] }

step "Past the end" {
  point i at a[3]
}
```

![Pointer i starts under the 5, moves to the 2, then to just past the last cell.](cheat-sheet/move.svg)

</div>

A pointer may sit one cell before or after a row, as in `a[-1]`, but cannot leave a matrix. In lists, trees, graphs and hash tables, `point p at _` points it at
nothing, which is drawn as a box marked `null`.

## Arrays and matrices

### Highlight or mark a range

<div class="pair" markdown="1">

```kgf
algorithm

a: array = [1, 3, 4, 7, 9]

step "Cells 1 to 3" {
  highlight a[1..3]
}

step "The last two" {
  mark a[3..4] red
}
```

![The 3, 4 and 7 light up for one step. Then the 7 and the 9 are marked in red.](cheat-sheet/range.svg)

</div>

`a[1..3]` includes both ends. Ranges work in `highlight`, `mark` and `unmark`, on arrays, matrices, stacks, queues and heaps.
A mark follows its value, so it leaves the range if that value is swapped out.

### Empty cells

<div class="pair" markdown="1">

```kgf
algorithm

t: array = [_, 6, 11]

step "Fill one" { set t[0] = 4 }

step "Empty one" { set t[1] = _ }
```

![A 4 appears in the empty first cell, then the 6 disappears and leaves its cell empty.](cheat-sheet/empty.svg)

</div>

`buf: array[8]` makes 8 empty cells. Only arrays have them. They can be highlighted, marked, pointed at and swapped, but not copied
from. For an underscore, write `"_"` in quotes.

### Matrix

<div class="pair" markdown="1">

```kgf
algorithm

m: matrix = [[1, 2], [3, 4]]

step "Row 0, column 1" {
  highlight m[0][1]
}

step "Copy it down" {
  set m[1][1] = m[0][1]
}
```

![The 2 in the top right lights up, then a copy slides down over the 4.](cheat-sheet/matrix.svg)

</div>

`d: matrix[4][4]` is blank, and `z: matrix[2][3] = 0` starts filled. Write `""` to leave one cell blank. A pointer
can start at `m[0][2]`.

### Range in a matrix

<div class="pair" markdown="1">

```kgf
algorithm

m: matrix = [[1, 2, 3], [4, 5, 6]]

step "Row 0" { highlight m[0][0..2] }

step "Column 1" {
  highlight m[0..1][1]
}

step "A block" {
  mark m[0..1][1..2] blue
}
```

![The top row lights up, then the middle column. Then the four cells on the right are marked in blue.](cheat-sheet/range-matrix.svg)

</div>

## Stacks, queues and heaps

### Stack

<div class="pair" markdown="1">

```kgf
algorithm

s: stack = [1, 2]

step "Push" { push s 3 }

step "Look" { highlight s[top] }

step "Pop" { pop s }
```

![A 3 is added at the top of the stack, lights up, and is removed.](cheat-sheet/stack.svg)

</div>

`push` takes a value, or a cell to copy one from, as in `push s a[0]`.

### Queue

<div class="pair" markdown="1">

```kgf
algorithm

q: queue = [1, 2]

step "Join the back" { push q 3 }

step "Leave the front" { pop q }
```

![A 3 joins the back of the queue, then the 1 leaves from the front.](cheat-sheet/queue.svg)

</div>

The ends are `q[front]` and `q[back]`. A pointer into a stack or queue follows its element as others come and go. Move it away before
removing that element.

### Queue, in the middle

<div class="pair" markdown="1">

```kgf
algorithm

q: queue = [1, 2, 4]

step "Insert" { insert q[2] 3 }

step "Remove" { remove q[1] }
```

![A 3 is inserted before the 4, then the 2 is removed and the gap closes.](cheat-sheet/queue-middle.svg)

</div>

`insert q[2] 3` puts the 3 before the element at 2.

### Heap

<div class="pair" markdown="1">

```kgf
algorithm

h: heap = [1, 3, 2]

step "Add at the end" { push h 4 }

step "Swap the ends" {
  swap h[0], h[last]
}

step "Drop the last" { pop h }
```

![A 4 joins the end of the heap, trades places with the 1 at the root, and then the 1 is removed. The heap is drawn both as a row and as a tree.](cheat-sheet/heap.svg)

</div>

A heap is an array, drawn as a row and as a tree. `pop` removes the last cell. Keeping the heap in order is up to you.

## Lists and trees

### Add to a list

<div class="pair" markdown="1">

```kgf
algorithm

l: list = {n3: 3, n9: 9}

step "New node" { new l{n7} = 7 }

step "Link it in" {
  set l{n7}.next = l{n9}
  set l{n3}.next = l{n7}
}

step "Line them up" { tidy l }
```

![A node holding 7 appears to the right of the list. Links change to run from 3 to 7 to 9, and then the nodes line up in that order.](cheat-sheet/list-add.svg)

</div>

You make up the names of nodes, and they are never shown. A name stays the same when the value changes.
List nodes stay where they are until `tidy` lines them up in link order.

### Remove from a list

<div class="pair" markdown="1">

```kgf
algorithm

l: list = {n3: 3, n7: 7, n9: 9}

step "Go around 7" {
  set l{n3}.next = l{n9}
}

step "Remove it" { remove l{n7} }

step "Close the gap" { tidy l }
```

![The link from 3 bends around the 7 to reach the 9. The 7 disappears, and the 9 moves up to close the gap.](cheat-sheet/list-remove.svg)

</div>

Remove a node only once no link or pointer leads to it.

### Change a tree

<div class="pair" markdown="1">

```kgf
algorithm

t: tree = {n8: 8, n3: 3, n10: 10}

step "New node" { new t{n6} = 6 }

step "Link it" {
  set t{n3}.right = t{n6}
}

step "Unlink 10" {
  set t{n8}.right = _
}

step "Remove it" { remove t{n10} }
```

![A node holding 6 appears and becomes the right child of 3. The 10 is then unlinked from the 8 and removed.](cheat-sheet/tree.svg)

</div>

List a tree level by level, with `_` for a missing child. Trees arrange themselves. Children are `.left` and `.right`.

### Label anything

<div class="pair" markdown="1">

```kgf
algorithm

l "Orders": list = {a "oldest": 3, b: 7}
next "up next": pointer at l{a}

step "Add" { new l{c "newest"} = 9 }

step "Link it in" { set l{b}.next = l{c} }

step "Serve 3" { point next at l{b} }
```

![A list called Orders holds a 3 labelled oldest and a 7. A 9 labelled newest appears and is linked in, and the pointer called up next moves from the 3 to the 7.](cheat-sheet/label-nodes.svg)

</div>

A label in quotes after a name is for readers, and steps still use the name. Every structure and pointer can have one, and so can the
nodes of lists, trees, hash tables and graphs. A label stays with its node when values are swapped, and cannot change during steps.

The label of a structure or pointer is shown instead of its name. Nodes have theirs above them in small text, except in
[a graph][GM2], where it is inside until the node shows a value.

## Hash tables

### Add to a bucket

<div class="pair" markdown="1">

```kgf
algorithm

h: hash[3] = [0: {6}, 1: {4}]

step "7 mod 3 = 1" {
  highlight h[1]
}

step "Put 7 at the front" {
  new h{7}
  set h{7}.next = h{4}
  set h[1] = h{7}
}
```

![Bucket 1 lights up, then a node holding 7 joins the front of its chain, before the 4.](cheat-sheet/hash.svg)

</div>

You work out the bucket yourself. `set h[1] = _` empties one. Chains arrange themselves when links change, and a node that no bucket leads
to waits in a row below.

### Keys with values

<div class="pair" markdown="1">

```kgf
algorithm

ages: hash[3] = [0: {ann: 41}, 2: {bob: 7}]

step "Ann has a birthday" {
  set ages{ann} = 42
}

step "Bob is as old as Ann" {
  set ages{bob} = ages{ann}
}

step "Look at Bob" { mark ages{bob} }
```

![Two nodes read ann: 41 and bob: 7. The 41 becomes 42, and then a copy of the 42 slides from Ann to Bob and replaces the 7. The keys stay. Bob's node is marked.](cheat-sheet/hash-map.svg)

</div>

Name a node by its key, which can be a name, a number or `"text in quotes"`. Setting a value replaces only the value. Add a node with `new ages{cat} = 3`. A table in which every key
is the same as its value shows only the keys, as in the drawing before this one.

## Graphs

### Nodes and weights

<div class="pair" markdown="1">

```kgf
algorithm

g: graph = {
   A-B: 4,
  B->C: 1,
}

step "Follow an edge" {
  highlight g{from A to B}, g{B}
}

step "Label a node" {
  set g{B} = 4
}

step "New weight" {
  set g{from A to B} = 3
}
```

![The edge from A to B and node B light up. B then shows a 4, and the weight of the edge changes from 4 to 3.](cheat-sheet/graph.svg)

</div>

`A-B` goes both ways, and `B->C` goes one way. A node without edges is listed by itself, and `A: 0` starts one with a value. In steps, `from` and `to` name an edge, whichever it is. Edges can also be [thick, dashed,
dotted or moving][3sd], but only a system has lines that go both ways.

### Add and remove edges

<div class="pair" markdown="1">

```kgf
algorithm

g: graph = {
  A-B,
  B-C,
  D,
}

step "Add" { new g{C-D} }

step "Remove" { remove g{from A to B} }
```

![An edge appears between C and D, then the edge between A and B disappears.](cheat-sheet/graph-edges.svg)

</div>

A new edge can have a weight, as in `new g{C-D} = 1`. `new g{E}` adds a node, and the graph is then laid out again. Otherwise nodes stay
put.

### Label a graph's nodes

<div class="pair" markdown="1">

```kgf
algorithm

g: graph = {
  api "Order API",
  db "Postgres",
  api->db,
}

step "Steps use the name" {
  highlight g{api}
}

step "A value moves the label up" {
  set g{api} = 3
}
```

![Two nodes read Order API and Postgres. The first lights up, and then shows a 3, with Order API in small text above it.](cheat-sheet/label-graph.svg)

</div>

### Rearrange a graph

<div class="pair" markdown="1">

```kgf
algorithm

g: graph = {
  A-B,
  A-C,
  B-D,
  C-D,
}

step "By distance from A" {
  layout g layers from A
}
```

![Four nodes in a ring glide into columns by their distance from A: first A, then B and C, then D.](cheat-sheet/layout.svg)

</div>

Choose a layout before the first step, or inside a step to rearrange the graph:

| Layout | Places nodes |
|---|---|
| `layout g circle` | evenly around a ring (the default) |
| `layout g layers from A` | in columns by distance from a node |
| `layout g force` | by treating edges as springs |
| `layout g at {A: 0 0, B: 1.5 1}` | at a column and row |
| `layout g map { ... }` | where you type them, one row per line; `.` is an empty space |

## Systems

A system shows services and the messages between them. It cannot share a file with the structures above. Declare the parts
first, then the lines between them.

### Parts and lines

<div class="pair" markdown="1">

```kgf
system

User: person
API "Order API": service
DB: database
Jobs: queue

User <-> API: "HTTPS"
API - DB
API -> Jobs

step "Find the way in" {
  highlight from User to API, API
}
```

![A person, a service, a database and a queue, joined by three lines. The line labelled HTTPS has an arrowhead at each end, and lights up with the service it leads to.](cheat-sheet/system-parts.svg)

</div>

The shapes are `service`, `database`, `queue` and `person`. The label in quotes is optional, and is shown instead of the name.
A line goes one way with `->`, both ways with `<->`, or has no arrows with `-`. Its label is optional too.

### Style a line

<div class="pair" markdown="1">

```kgf
system

App: person
API: service
Feed: service
Log: database
DB: database

App <-> API
API => DB
API --> Log
Feed ..>> API: "prices"

step "Prices keep coming" {
  highlight from Feed to API
}

step "They are saved" {
  mark from API to Log blue
}
```

![A solid line joins the app and the API. From there, a thick line leads to the database and a dashed one to the log. The line from the feed is made of dots that keep moving towards the API. It lights up, and then the dashed line turns blue. Both stay broken.](cheat-sheet/system-lines.svg)

</div>

| | Solid | Thick | Dashed | Dotted |
|---|---|---|---|---|
| One way | `->` | `=>` | `-->` | `..>` |
| One way, moving | | | `-->>` | `..>>` |
| Both ways | `<->` | `<=>` | `<-->` | `<..>` |
| No arrows | `-` | `==` | `--` | `..` |

A second `>` makes the dashes or dots move along the line. Only a line that goes one way can move, and a solid or thick one
would not show it. These work in graphs and flowcharts too, for the kinds of line that each allows.

Arrows only draw lines. In steps, name one with `from` and `to`, whatever it looks like.

### Send a message

<div class="pair" markdown="1">

```kgf
system

API: service
DB: database

API <-> DB

step "Ask" {
  send "SELECT" from API to DB
}

step "Reply" {
  send "3 rows" from DB to API
}
```

![A message reading SELECT travels down from the API to the database, lighting the line behind it. In the next step, 3 rows travels back up.](cheat-sheet/system-send.svg)

</div>

A message needs a line between the two parts, and follows its arrow: `->` lets it go one way, and `<->` or `-` either way. It is gone
after its step. Steps last longer when there is more to read. In one step, a line carries only one message each way.

The message can also come last, as in `send from API to DB "SELECT * FROM orders"`, which suits longer ones.

### Send several at once

<div class="pair" markdown="1">

```kgf
system

API: service
Mail: queue
Log: database

API -> Mail
API -> Log

step "Tell both" {
  send "welcome" from API to Mail
  send "sign-up" from API to Log
}
```

![Two messages leave the API at the same time, one for a queue and one for a database.](cheat-sheet/system-together.svg)

</div>

Messages in one step travel together. If one has to wait for another, put it in a later step.

### Mark a part or a line

<div class="pair" markdown="1">

```kgf
system

API: service
DB: database

API -> DB

step "The database fails" {
  mark DB red
}

step "So does the line to it" {
  mark from API to DB red
}

step "Fixed" {
  unmark DB, from API to DB
}
```

![The database turns red, then the line to it does too. Both marks are then removed.](cheat-sheet/system-mark.svg)

</div>

`highlight`, `mark` and `unmark` work as they do for [any structure][2ct]. Name a line with `from` and `to`, in the direction it goes.

### Look inside

<div class="pair" markdown="1">

```kgf
system

API: service

DB: database {
  rows: 41
}

Order "INSERT": message {
    item: "Lamp"
  status: "new"
}

Lens: inspector

API -> DB

step "Look inside a message" {
  send Order from API to DB
  inspect Order via Lens
}

step "Change it" {
  set Order.status = "saved"
  highlight Order.status
}

step "Look inside the database" {
  inspect DB via Lens
  set DB.rows = 42
}

step "Done" {
  close Lens
}
```

![A window opens beside the system and lists what is in the message, joined to it by a dashed line that follows it. The status changes from new to saved, the window then shows the database's rows, and it closes.](cheat-sheet/system-inspect.svg)

</div>

A part or a message can have properties: numbers, or text in quotes. An inspector shows them until you `close` it or point it at
something else. Its line to a message is there only while the message travels. Declare several inspectors to compare things,
or to look at the top and the bottom of a wide system: each window goes above or below it, nearer to what it shows.
Each keeps its place free while it is closed. Send a message before you inspect it, or in the same step.

A message with a name can be sent more than once. Write one property as `Order.status`, or `Order."Content-Type"` if its name
needs quotes. A name and its value can have 40 letters together. Parts, messages, inspectors and groups share one set of names. `highlight`, `mark` and `unmark` work on properties too.

### Group properties into sections

<div class="pair" markdown="1">

```kgf
system

User: person
API: service

Request "POST /orders": message {
  headers {
    Accept: "text/html"
     Token: "abc"
  }
  body {
    item: "Lamp"
  }
}

Lens: inspector

User -> API

step "Look at the headers" {
  send Request from User to API
  inspect Request via Lens
  highlight Request.headers
}

step "Change one" {
  set Request.headers.Token = "hidden"
}

step "Look at the body" {
  highlight Request.body
}
```

![A window lists a request's properties under two headings, headers and body. The headers light up together, then the token in them changes, and then the body lights up.](cheat-sheet/system-sections.svg)

</div>

A section is a group with a name you choose, and has no colon. It can hold properties, but not another section. Properties outside
sections come before them.

Write one property as `Request.headers.Accept`. `highlight`, `mark` and `unmark` also take a whole section, as in `Request.headers`.

### Group parts

<div class="pair" markdown="1">

```kgf
system

Web: service
Api1 "API 1": service
Api2 "API 2": service
Main "Primary": database
Copy "Replica": database

Api "APIs": group { Api1, Api2 }
Data: group { Main, Copy }

layout map {
  .    Web  .
  Api1 .    Api2
  .    Main Copy
}

Web -> Api1
Web -> Api2
Api1 -> Main
Api2 -> Main
Main --> Copy

step "Either server can answer" {
  send "GET" from Web to Api2
}

step "Both use one database" {
  send "SELECT" from Api2 to Main
}
```

![Two API servers stand close together in a box labelled APIs, and a primary database and its replica in another labelled Data. A request goes to the second server, which asks the primary.](cheat-sheet/system-group.svg)

</div>

A group draws a box round some parts, to show that they belong together, and moves them closer to each other. It is only for
looks: lines, messages and marks go to the parts in it. Declare the parts first.

A part can be in one group, and a group cannot be in another. If the box would go round a part that is not in the group, it is
an error, and a `layout map` can move that part away.

### Arrange a system

<div class="pair" markdown="1">

```kgf
system

User: person
API: service
DB: database

layout map { User API DB }

User -> API
API -> DB

step "Side by side" {
  send "GET" from User to API
}
```

![The person, the service and the database stand in one row, and a message travels right from the person to the service.](cheat-sheet/system-layout.svg)

</div>

Without a layout, a system goes from top to bottom along its lines. The [layouts of a graph][3Ln] work here
too, without the `g`, but only before the first step.

## Flowcharts

A flowchart shows boxes and one way through them at a time. Like a system, it has a file of its own. Declare the boxes
first, then the lines between them.

### Boxes and lines

<div class="pair" markdown="1">

```kgf
flowchart

Start: terminal
Read "Read a number": input
Even "Is it even?": decision
Halve "Halve it": process
Show "Show it": output

Start -> Read
Read -> Even
Even -> Halve: "yes"
Even -> Show: "no"
Halve -> Show

step "Where the way divides" {
  highlight Even
}
```

![A flowchart from top to bottom: a pill for the start, slanted boxes for input and output, a diamond for the decision, which lights up, and a rectangle for the process. The line labelled no goes round the side of the process.](cheat-sheet/flowchart-shapes.svg)

</div>

The shapes are `terminal` for a start or an end, `process`, `decision`, `input` and `output`. The text after one is optional,
and is shown instead of the name. Lines only go one way, with `->` or a [thick, dashed, dotted or moving][3sd] arrow, and a label is optional.

### Visit a box

<div class="pair" markdown="1">

```kgf
flowchart

Start "Ring the bell": terminal
Home "Anyone in?": decision
Leave "Leave a note": process

Start -> Home
Home -> Leave: "no"

step "Begin here" {
  visit Start
}

step "The line lights up" {
  visit Home
}

step "The way here stays tinted" {
  visit Leave
}
```

![The pill at the top is filled in. The line down to the diamond lights up, and then the diamond is filled in instead. The same happens on the way to the last box, and the boxes and lines behind keep a tint.](cheat-sheet/flowchart-visit.svg)

</div>

The first `visit` can start anywhere. After that, a line must lead from the last box to the next. A step can visit one box,
and a step without a `visit` stays where it is.

### Go round a loop

<div class="pair" markdown="1">

```kgf
flowchart

Try "Try the key": process
Open "Open?": decision
Enter "Go in": terminal

Try -> Open
Open -> Try: "no"
Open -> Enter: "yes"

step "Try once" { visit Try }

step "It is stuck" { visit Open }

step "So try again" { visit Try }

step "Now it turns" { visit Open }

step "Done" { visit Enter; mark Enter }
```

![The way goes from the first box down to a diamond, back up a line that curves round the side, down again, and on to the last box, which is marked.](cheat-sheet/flowchart-loop.svg)

</div>

A line that leads back up, or that has a box in its way, goes round the side by itself. `highlight`, `mark` and `unmark` take
boxes and lines, as in `mark from Open to Try red`. A [layout][3Ln] works as in a system.

### Share a line

<div class="pair" markdown="1">

```kgf
flowchart

Ask "Is it done?": decision
Ship "Ship it": terminal
Fix "Work on it": process

Ask -> Ship: "yes"
Ask -> Fix: "no"
Ask -> Fix: "maybe"
Ask -> Ask: "no reply"
Fix -> Ask

step "Ask" { visit Ask }

step "Ask again" { visit Ask }

step "Not sure" { visit Fix: "maybe" }

step "Ask once more" { visit Ask }

step "It is done" { visit Ship }
```

![A decision asks whether something is done. A small loop labelled no reply lights up beside it. Then the line labelled no or maybe lights up, and only the word maybe is picked out. In the end the way leads to the last box.](cheat-sheet/flowchart-answers.svg)

</div>

Lines from one box to the same other box are drawn as one, with all their labels. `visit Fix: "maybe"` says which to take, and
that part of the label stands out. You need the label only where there is a choice. A line can also lead from a box to itself.

## Scenarios

Every kind of drawing can have them.

### Show more than one path

A `scenario` is a heading for the steps after it, up to the next one. Each starts from what was declared, as if the others had never
happened, and shows its name under the title. They play one after another. Lines in the progress bar show where each starts: on a web page,
point at one to see its name, or press it to go there.

<div class="pair" markdown="1">

```kgf
system "Loading a profile"

API: service
Cache: database
DB: database

API <-> Cache
API <-> DB

scenario "It is in the cache"

step "The API asks the cache" { send "GET 42" from API to Cache }

step "The cache has it" { send "Ann" from Cache to API }

scenario "It is not in the cache"

step "The API asks the cache" { send "GET 42" from API to Cache }

step "The cache has nothing" { send "nothing" from Cache to API }

step "So it asks the database" { send "SELECT" from API to DB }

step "The database always knows" { send "Ann" from DB to API }
```

![The API finds the profile in the cache. Then everything starts again, and this time the cache is empty, so it asks the database.](cheat-sheet/scenarios.svg)

</div>

- Declare everything before the first scenario, even what only one of them uses. All of it shows in each.
- If there are any scenarios, every step belongs to one.
- Two scenarios can each make a new node with the same name.
- In a flowchart, a scenario can start at any box, so it need not repeat the way there.

## Documents

One file can hold several drawings, of any kind, which become one SVG.

### Show several drawings in a row

A `---` on a line of its own, without even a comment, ends one document and starts the next. Each is written like a file of its own, with a mode, a title and
its own names, so a system can lead into a flowchart of what happens inside one of its parts. They play one after another. Taller lines in the progress
bar show where each starts: on a web page, point at one to see its title, or press it to go there.

<div class="pair" markdown="1">

```kgf
system "Logging in"

Browser: person
API: service

Browser -> API

step "They send a password" { send "password" from Browser to API }

---

flowchart "Inside the API"

Check "Correct?": decision
In "Logged in": terminal

Check -> In: "yes"

step "The API checks the password" { visit Check }

step "It is right, so they are in" { visit In }
```

![A browser sends a password to an API. That drawing fades, and a flowchart takes its place, in which the check lights up, and then the box for being logged in.](cheat-sheet/documents.svg)

</div>

- Nothing is shared: declare a part again in each document that needs it.
- The SVG is as large as the largest document needs.
- Use [scenarios][E5n] instead for several paths through the same drawing. Each document can have its own.

## Naming parts

Square brackets hold a position, counting from 0. Braces hold a node's name, or its key in a hash table.

| Write | For |
|---|---|
| `a[0]` | a cell of an array or heap, counting from 0 |
| `a[last]`, `m[last][0]` | the last cell, or a matrix's last row or column |
| `a[1..3]`, `a[1..last]` | cells 1, 2 and 3, or all from 1 on, to highlight, mark or unmark |
| `a` | everything in a structure, to highlight, mark or unmark |
| `m[0][2]` | row 0, column 2 of a matrix |
| `s[top]`, `q[front]`, `q[back]` | the ends of a stack or queue |
| `l{b}` | the node called b in a list or tree |
| `h{7}` | the node with key 7 in a hash table |
| `l{b}.next`, `t{b}.left`, `t{b}.right` | a node's links |
| `h[1]` | bucket 1 of a hash table, counting from 0 |
| `g{A}`, `g{from A to B}` | a node or edge of a graph; a `new` edge is drawn, as in `g{A-B}` or `g{A->B}` |
| `API`, `from API to DB` | a part or line of a system |
| `Check`, `from Check to Count` | a box or line of a flowchart |
| `Order.status` | a property of a part or message in a system |
| `Order.headers.Accept` | a property in a section |
| `Order.headers` | everything in a section, to highlight, mark or unmark |

<!-- Links -->

[ki4]: #how-to-read-this-page
[N3z]: #basics
[2ct]: #any-structure
[4gV]: #highlight-for-one-step
[ZS5]: #mark-until-you-unmark
[R3u]: #mark-in-a-color
[5hu]: #a-whole-structure
[s4b]: #swap
[Uf1]: #set-a-value
[M7g]: #copy-a-value
[4fg]: #move-a-pointer
[C8J]: #arrays-and-matrices
[kb5]: #highlight-or-mark-a-range
[H1T]: #empty-cells
[An6]: #matrix
[Me9]: #range-in-a-matrix
[1xM]: #stacks-queues-and-heaps
[37L]: #stack
[1z2]: #queue
[M3m]: #queue-in-the-middle
[Rw2]: #heap
[5T5]: #lists-and-trees
[v3J]: #add-to-a-list
[Y7m]: #remove-from-a-list
[Vb1]: #change-a-tree
[J59]: #label-anything
[6oL]: #hash-tables
[j39]: #add-to-a-bucket
[8rc]: #keys-with-values
[WP9]: #graphs
[2Gj]: #nodes-and-weights
[32X]: #add-and-remove-edges
[GM2]: #label-a-graphs-nodes
[3Ln]: #rearrange-a-graph
[J8n]: #systems
[Kx5]: #parts-and-lines
[3sd]: #style-a-line
[Jb7]: #send-a-message
[39Y]: #send-several-at-once
[i8X]: #mark-a-part-or-a-line
[7D8]: #look-inside
[VH1]: #group-properties-into-sections
[q1x]: #group-parts
[X5C]: #arrange-a-system
[qw2]: #flowcharts
[55R]: #boxes-and-lines
[KE3]: #visit-a-box
[X4G]: #go-round-a-loop
[j7J]: #share-a-line
[E5n]: #scenarios
[S1L]: #show-more-than-one-path
[4fS]: #documents
[9Tg]: #show-several-drawings-in-a-row
[T4r]: #naming-parts
[Q3y]: draw-an-algorithm.md
[a9h]: draw-a-system-diagram.md
[1Fx]: draw-a-flowchart.md
[2xs]: https://jwarner112.github.io/koreograf/playground.html
[3ky]: https://jwarner112.github.io/koreograf/cheat-sheet.html
[sG7]: style-guide.md
