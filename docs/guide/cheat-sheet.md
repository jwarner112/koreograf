# Cheat sheet

## Contents

- **[How to read this page](#how-to-read-this-page)**
- **[Basics](#basics)**
- **[Any structure](#any-structure)**: [highlight](#highlight-for-one-step) · [mark](#mark-until-you-unmark) · [mark
  in a color](#mark-in-a-color) · [swap](#swap) · [set a value](#set-a-value) · [copy a value](#copy-a-value) · [move
  a pointer](#move-a-pointer)
- **[Arrays and matrices](#arrays-and-matrices)**: [ranges](#highlight-or-mark-a-range) · [empty cells](#empty-cells)
  · [matrix](#matrix) · [ranges in a matrix](#range-in-a-matrix)
- **[Stacks, queues and heaps](#stacks-queues-and-heaps)**: [stack](#stack) · [queue](#queue) · [queue, in the
  middle](#queue-in-the-middle) · [heap](#heap)
- **[Lists and trees](#lists-and-trees)**: [add to a list](#add-to-a-list) · [remove from a list](#remove-from-a-list)
  · [change a tree](#change-a-tree)
- **[Hash tables](#hash-tables)**: [add to a bucket](#add-to-a-bucket)
- **[Graphs](#graphs)**: [nodes and weights](#nodes-and-weights) · [add and remove edges](#add-and-remove-edges) ·
  [rearrange a graph](#rearrange-a-graph)
- **[Naming parts](#naming-parts)**

## How to read this page

Every action, with the notation beside what it draws. If koreograf is new to you, start with
[the tutorial](tutorial.md).

Each snippet leaves out the first line of its file, which is `algorithm`, or `algorithm "A title"` to show a title.
On [the website](https://jwarner112.github.io/koreograf/cheat-sheet.html), press play to start a drawing.

```sh
go run ./cmd/koreograf -o out.svg steps.kgf
```

## Basics

- Declare structures and pointers first, then write the steps.
- A step is `step "Caption" { actions }`. Its actions apply in order, then animate together.
- Put each action on its own line, or put `;` between them.
- Values are numbers, words or `"quoted strings"`. `_` means nothing is there.
- `#` starts a comment.

## Any structure

### Highlight, for one step

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]

step "Look at two cells" {
  highlight a[0], a[1]
}
step "The highlight is gone" { }
```

![The 5 and the 2 light up for one step, then go back to normal.](cheat-sheet/highlight.svg)

</div>

### Mark, until you unmark

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]

step "Mark the 5" { mark a[0] }
step "Still marked" {
  highlight a[2]
}
step "Unmark it" { unmark a[0] }
```

![The 5 is marked, stays marked while the 8 lights up, and is then unmarked.](cheat-sheet/mark.svg)

</div>

### Mark in a color

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8, 1]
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

### Swap

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]

step "Swap" { swap a[0], a[2] }
```

![The 5 and the 8 trade places, one passing above and the other below.](cheat-sheet/swap.svg)

</div>

In lists and trees, `swap` exchanges the values and leaves the links alone.

### Set a value

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]

step "Write 7" { set a[1] = 7 }
```

![The 2 is replaced by a 7 in the same cell.](cheat-sheet/set.svg)

</div>

### Copy a value

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]

step "Copy" { set a[2] = a[0] }
```

![A copy of the 5 slides from the first cell to the last, replacing the 8.](cheat-sheet/copy.svg)

</div>

### Move a pointer

<div class="pair" markdown="1">

```kgf
array a = [5, 2, 8]
pointer i -> a[0]

step "Next" { move i -> a[1] }
step "Past the end" {
  move i -> a[3]
}
```

![Pointer i starts under the 5, moves to the 2, then to just past the last cell.](cheat-sheet/move.svg)

</div>

A pointer may sit one cell before or after a row. In lists, trees, graphs and hash tables, `move p -> _` points it at
nothing.

## Arrays and matrices

### Highlight or mark a range

<div class="pair" markdown="1">

```kgf
array a = [1, 3, 4, 7, 9]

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
array t = [_, 6, 11]

step "Fill one" { set t[0] = 4 }
step "Empty one" { set t[1] = _ }
```

![A 4 appears in the empty first cell, then the 6 disappears and leaves its cell empty.](cheat-sheet/empty.svg)

</div>

`array buf[8]` makes 8 empty cells.

### Matrix

<div class="pair" markdown="1">

```kgf
matrix m = [[1, 2], [3, 4]]

step "Row 0, column 1" {
  highlight m[0][1]
}
step "Copy it down" {
  set m[1][1] = m[0][1]
}
```

![The 2 in the top right lights up, then a copy slides down over the 4.](cheat-sheet/matrix.svg)

</div>

`matrix d[4][4]` is blank, and `matrix z[2][3] = 0` starts filled.

### Range in a matrix

<div class="pair" markdown="1">

```kgf
matrix m = [[1, 2, 3], [4, 5, 6]]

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
stack s = [1, 2]

step "Push" { push s 3 }
step "Look" { highlight s[top] }
step "Pop" { pop s }
```

![A 3 is added at the top of the stack, lights up, and is removed.](cheat-sheet/stack.svg)

</div>

### Queue

<div class="pair" markdown="1">

```kgf
queue q = [1, 2]

step "Join the back" { push q 3 }
step "Leave the front" { pop q }
```

![A 3 joins the back of the queue, then the 1 leaves from the front.](cheat-sheet/queue.svg)

</div>

The ends are `q[front]` and `q[back]`.

### Queue, in the middle

<div class="pair" markdown="1">

```kgf
queue q = [1, 2, 4]

step "Insert" { insert q[2] 3 }
step "Remove" { remove q[1] }
```

![A 3 is inserted before the 4, then the 2 is removed and the gap closes.](cheat-sheet/queue-middle.svg)

</div>

`insert q[2] 3` puts the 3 before the element at 2.

### Heap

<div class="pair" markdown="1">

```kgf
heap h = [1, 3, 2]

step "Add at the end" { push h 4 }
step "Swap the ends" {
  swap h[0], h[last]
}
step "Drop the last" { pop h }
```

![A 4 joins the end of the heap, trades places with the 1 at the root, and then the 1 is removed. The heap is drawn both as a row and as a tree.](cheat-sheet/heap.svg)

</div>

`pop` removes the last cell. Keeping the heap in order is up to you.

## Lists and trees

### Add to a list

<div class="pair" markdown="1">

```kgf
list l = [3, 9]

step "New node" { new l[7] }
step "Link it in" {
  set l[7].next = l[9]
  set l[3].next = l[7]
}
step "Line them up" { tidy l }
```

![A node holding 7 appears to the right of the list. Links change to run from 3 to 7 to 9, and then the nodes line up in that order.](cheat-sheet/list-add.svg)

</div>

### Remove from a list

<div class="pair" markdown="1">

```kgf
list l = [3, 7, 9]

step "Go around 7" {
  set l[3].next = l[9]
}
step "Remove it" { remove l[7] }
step "Close the gap" { tidy l }
```

![The link from 3 bends around the 7 to reach the 9. The 7 disappears, and the 9 moves up to close the gap.](cheat-sheet/list-remove.svg)

</div>

Remove a node only once no link or pointer leads to it.

### Change a tree

<div class="pair" markdown="1">

```kgf
tree t = [8, 3, 10]

step "New node" { new t[6] }
step "Link it" {
  set t[3].right = t[6]
}
step "Unlink 10" {
  set t[8].right = _
}
step "Remove it" { remove t[10] }
```

![A node holding 6 appears and becomes the right child of 3. The 10 is then unlinked from the 8 and removed.](cheat-sheet/tree.svg)

</div>

Trees arrange themselves. Children are `.left` and `.right`.

## Hash tables

### Add to a bucket

<div class="pair" markdown="1">

```kgf
hash h[3] = [0: [6], 1: [4]]

step "7 mod 3 = 1" {
  highlight h[bucket 1]
}
step "Put 7 at the front" {
  new h[7]
  set h[7].next = h[4]
  set h[bucket 1] = h[7]
}
```

![Bucket 1 lights up, then a node holding 7 joins the front of its chain, before the 4.](cheat-sheet/hash.svg)

</div>

For a map, write `hash ages[3] = [0: [ann: 41]]` and `new ages[bob] = 7`.

## Graphs

### Nodes and weights

<div class="pair" markdown="1">

```kgf
graph g = [A-B: 4, B->C: 1]

step "Follow an edge" {
  highlight g[A-B], g[B]
}
step "Label a node" {
  set g[B] = 4
}
step "New weight" {
  set g[A-B] = 3
}
```

![The edge from A to B and node B light up. B then shows a 4, and the weight of the edge changes from 4 to 3.](cheat-sheet/graph.svg)

</div>

`A-B` goes both ways, and `B->C` goes one way.

### Add and remove edges

<div class="pair" markdown="1">

```kgf
graph g = [A-B, B-C, D]

step "Add" { new g[C-D] }
step "Remove" { remove g[A-B] }
```

![An edge appears between C and D, then the edge between A and B disappears.](cheat-sheet/graph-edges.svg)

</div>

### Rearrange a graph

<div class="pair" markdown="1">

```kgf
graph g = [A-B, A-C, B-D, C-D]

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
| `layout g at [A: 0 0, B: 1.5 1]` | at a column and row |
| `layout g map { ... }` | where you type them, one row per line; `.` is an empty space |

## Naming parts

| Write | For |
|---|---|
| `a[0]` | a cell of an array or heap, counting from 0 |
| `h[last]` | the last cell of a heap |
| `a[1..3]` | cells 1, 2 and 3, to highlight, mark or unmark |
| `m[0][2]` | row 0, column 2 of a matrix |
| `s[top]`, `q[front]`, `q[back]` | the ends of a stack or queue |
| `l[7]` | the node holding 7 in a list or tree, or with key 7 in a hash table |
| `l[7].next`, `t[8].left`, `t[8].right` | a node's links |
| `h[bucket 1]` | a bucket of a hash table |
| `g[A]`, `g[A-B]`, `g[B->C]` | a node or edge of a graph |

If two nodes hold the same value, name them: `list m = [a: 1, b: 1]` makes `m[a]` and `m[b]`.
