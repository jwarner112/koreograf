# Recording Go code

> [!WARNING]
> The Go recorder is an early alpha, and is not intended for use.

Instead of writing the steps by hand, you can write the real algorithm in Go against recorded structures. Each run then produces its
own steps. Recorded runs can also [check steps that you wrote yourself][9aQ].

The recorder covers everything in the `algorithm` mode. `system` and `flowchart` have no Go API yet.

**Your program can have any license** if the algorithms it records are its own. koreograf itself stays under the GPL, so still provide its
source. If your program contains koreograf and draws what its users write or describe, the whole program is under the GPL. The README has
[a summary][YN5] and [the exact terms][K1v].

## Contents

- [A first recording][1Kx]
- [Steps and captions][5hL]
- [Names and labels][JE2]
- [Highlights and marks][U7Y]
- [Structures][3DP]: [arrays][Db8] · [matrices][vB2] · [lists and trees][11v] · [stacks, queues and
  heaps][34N] · [hash tables][4Xu] · [graphs][R2V]
- [Checking your understanding][9aQ]

## A first recording

```go
package main

import "github.com/jwarner112/koreograf"

func main() {
	rec := koreograf.NewAlgorithm("Insertion sort")
	a := koreograf.NewArray(rec, "a", []int{5, 2, 8, 1})
	j := a.Pointer("j", 1)

	rec.Stepf("%d is smaller than %d: swap", a.At(1), a.At(0))
	a.Swap(0, 1)
	j.PointAt(0)

	koreograf.Main(rec) // adds the -o and -check flags
}
```

Run it with `-o` to write the drawing:

```sh
go run . -o out.svg
```

Misuse, such as an index that is out of range, panics, as it does for a slice.

Many of the [examples][F3y] have a `main.go` that records a whole algorithm.

## Steps and captions

`Step` shows its caption exactly as written, and `Stepf` formats it like `fmt.Sprintf`. Everything after one belongs to that step, until
the next. What you do before the first step decides how the drawing starts.

## Names and labels

The name you give a structure or pointer is what [`-check`][9aQ] matches it by. Any of them can be called `""`, to have a
name made up, as in `a1`.

`a.SetLabel("Numbers")` shows a label instead of a name. Nodes and pointers have it too. Label a new node in the step that adds it. See
[getting-dressed][V1J].

## Highlights and marks

As in the notation, a highlight lasts for one step, and a mark until it is unmarked:

- `a.Highlight(0, 1)`, `a.Mark(0)` and `a.Unmark(0)` take indexes.
- `a.MarkAs(koreograf.Red, 0)` chooses a color.
- `a.HighlightRange(1, 3)`, `a.MarkRange`, `a.MarkRangeAs` and `a.UnmarkRange` include both ends. See
  [binary-search][3nb].

## Structures

### Arrays

To write a cell, use `a.Set(i, v)`, or `a.Copy(i, b, j)` to show `b[j]` sliding into place.

`NewEmptyArray[int](rec, "t", 7)` makes an array of empty cells. `a.Clear(i)` empties a cell, and `a.IsEmpty(i)` asks about one. Reading
an empty cell gives the zero value. Before the first step, `Set` and `Clear` choose what the array starts with. See
[linear-probing][y1r].

### Matrices

`NewMatrix(rec, "m", rows)` takes a slice of rows, and `NewBlankMatrix[int](rec, "d", 4, 4)` a size. Their methods take a row and a
column: `d.Set(i, j, v)`, or `d.Copy(i, j, d, i-1, j-1)` to slide a value over. See [edit-distance][Q1W].

### Lists and trees

`NewList` and `NewTree` give you real linked nodes, with `Next`, `SetNext`, `Left`, `SetLeft` and so on. For whole algorithms, see
[merge-sort][uZ2], [reverse-list][3Bi] and
[bst-insert][8eY].

### Stacks, queues and heaps

`NewStack`, `NewQueue` and `NewHeap` have `Push` and `Pop`. A queue also has `Insert` and `Remove`, and a heap has every array method.
`Pointer.MoveTo` moves a pointer to another row.

A stack or queue can hold the nodes themselves, as in [bfs][Zp5]. A pushed node slides over from its place in the tree.

### Hash tables

`NewHash[int, string](rec, "h", 5)` makes a hash table of 5 buckets, with int keys and string values. You write the hash function, and
link its nodes with `Bucket`, `SetBucket`, `Next` and `SetNext`. See [hash-table][i6N].

### Graphs

`NewGraph` takes the same list of edges as the notation, and `g.Layout` takes `Map`, `At`, `Circle`, `Layers`, `Force` or your own
function:

```go
g := koreograf.NewGraph(rec, "g", "A-B: 4, B->C")
g.Layout(koreograf.Layers("A"))
for _, e := range g.Node("A").Edges() {
	e.Highlight()
	e.Other(g.Node("A")).Show(e.Weight())
}
```

See [dijkstra][3pY].

## Checking your understanding

Write the steps by hand, then compare them with a recorded run on the same input:

```sh
go run ./examples/insertion-sort -check examples/insertion-sort/insertion-sort.kgf
```

It reports the first step where you and the algorithm differ.

- It compares swaps, writes, pushes, pops, inserts, removals, links, new nodes and pointer moves.
- It ignores captions, highlights, marks, `tidy`, layouts, steps that change nothing, and any pointers or structures you left out.
- Changes must be grouped into steps the same way.
- The Go API has no [scenarios][s8s] yet, so steps that use them cannot be checked.
- Nor can a file with several [documents][6Zu].

<!-- Links -->

[9aQ]: #checking-your-understanding
[YN5]: ../README.md#in-short
[K1v]: ../README.md#exception-for-programs-that-record-algorithms
[1Kx]: #a-first-recording
[5hL]: #steps-and-captions
[JE2]: #names-and-labels
[U7Y]: #highlights-and-marks
[3DP]: #structures
[Db8]: #arrays
[vB2]: #matrices
[11v]: #lists-and-trees
[34N]: #stacks-queues-and-heaps
[4Xu]: #hash-tables
[R2V]: #graphs
[F3y]: ../examples
[V1J]: ../examples/getting-dressed/main.go
[3nb]: ../examples/binary-search/main.go
[y1r]: ../examples/linear-probing/main.go
[Q1W]: ../examples/edit-distance/main.go
[uZ2]: ../examples/merge-sort/main.go
[3Bi]: ../examples/reverse-list/main.go
[8eY]: ../examples/bst-insert/main.go
[Zp5]: ../examples/bfs/main.go
[i6N]: ../examples/hash-table/main.go
[3pY]: ../examples/dijkstra/main.go
[s8s]: guide/cheat-sheet.md#scenarios
[6Zu]: guide/cheat-sheet.md#documents
