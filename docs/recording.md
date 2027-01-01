# Recording Go code

> [!WARNING]
> The Go recorder is an early alpha, and is not intended for use.

Instead of writing the steps by hand, you can write the real algorithm in Go against recorded structures. Each run then produces its
own steps. Recorded runs can also [check steps that you wrote yourself](#checking-your-understanding).

The recorder covers everything in the `algorithm` mode. `system` and `flowchart` have no Go API yet.

**Your program can have any license** if the algorithms it records are its own. koreograf itself stays under the GPL, so still provide its
source. If your program contains koreograf and draws what its users write or describe, the whole program is under the GPL. The README has
[a summary](../README.md#in-short) and [the exact terms](../README.md#exception-for-programs-that-record-algorithms).

## Contents

- [A first recording](#a-first-recording)
- [Steps and captions](#steps-and-captions)
- [Names and labels](#names-and-labels)
- [Highlights and marks](#highlights-and-marks)
- [Structures](#structures): [arrays](#arrays) · [matrices](#matrices) · [lists and trees](#lists-and-trees) · [stacks, queues and
  heaps](#stacks-queues-and-heaps) · [hash tables](#hash-tables) · [graphs](#graphs)
- [Checking your understanding](#checking-your-understanding)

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

Many of the [examples](../examples) have a `main.go` that records a whole algorithm.

## Steps and captions

`Step` shows its caption exactly as written, and `Stepf` formats it like `fmt.Sprintf`. Everything after one belongs to that step, until
the next. What you do before the first step decides how the drawing starts.

## Names and labels

The name you give a structure or pointer is what [`-check`](#checking-your-understanding) matches it by. Any of them can be called `""`, to have a
name made up, as in `a1`.

`a.SetLabel("Numbers")` shows a label instead of a name. Nodes and pointers have it too. Label a new node in the step that adds it. See
[getting-dressed](../examples/getting-dressed/main.go).

## Highlights and marks

As in the notation, a highlight lasts for one step, and a mark until it is unmarked:

- `a.Highlight(0, 1)`, `a.Mark(0)` and `a.Unmark(0)` take indexes.
- `a.MarkAs(koreograf.Red, 0)` chooses a color.
- `a.HighlightRange(1, 3)`, `a.MarkRange`, `a.MarkRangeAs` and `a.UnmarkRange` include both ends. See
  [binary-search](../examples/binary-search/main.go).

## Structures

### Arrays

To write a cell, use `a.Set(i, v)`, or `a.Copy(i, b, j)` to show `b[j]` sliding into place.

`NewEmptyArray[int](rec, "t", 7)` makes an array of empty cells. `a.Clear(i)` empties a cell, and `a.IsEmpty(i)` asks about one. Reading
an empty cell gives the zero value. Before the first step, `Set` and `Clear` choose what the array starts with. See
[linear-probing](../examples/linear-probing/main.go).

### Matrices

`NewMatrix(rec, "m", rows)` takes a slice of rows, and `NewBlankMatrix[int](rec, "d", 4, 4)` a size. Their methods take a row and a
column: `d.Set(i, j, v)`, or `d.Copy(i, j, d, i-1, j-1)` to slide a value over. See [edit-distance](../examples/edit-distance/main.go).

### Lists and trees

`NewList` and `NewTree` give you real linked nodes, with `Next`, `SetNext`, `Left`, `SetLeft` and so on. For whole algorithms, see
[merge-sort](../examples/merge-sort/main.go), [reverse-list](../examples/reverse-list/main.go) and
[bst-insert](../examples/bst-insert/main.go).

### Stacks, queues and heaps

`NewStack`, `NewQueue` and `NewHeap` have `Push` and `Pop`. A queue also has `Insert` and `Remove`, and a heap has every array method.
`Pointer.MoveTo` moves a pointer to another row.

A stack or queue can hold the nodes themselves, as in [bfs](../examples/bfs/main.go). A pushed node slides over from its place in the tree.

### Hash tables

`NewHash[int, string](rec, "h", 5)` makes a hash table of 5 buckets, with int keys and string values. You write the hash function, and
link its nodes with `Bucket`, `SetBucket`, `Next` and `SetNext`. See [hash-table](../examples/hash-table/main.go).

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

See [dijkstra](../examples/dijkstra/main.go).

## Checking your understanding

Write the steps by hand, then compare them with a recorded run on the same input:

```sh
go run ./examples/insertion-sort -check examples/insertion-sort/insertion-sort.kgf
```

It reports the first step where you and the algorithm differ.

- It compares swaps, writes, pushes, pops, inserts, removals, links, new nodes and pointer moves.
- It ignores captions, highlights, marks, `tidy`, layouts, steps that change nothing, and any pointers or structures you left out.
- Changes must be grouped into steps the same way.
- The Go API has no [scenarios](guide/cheat-sheet.md#scenarios) yet, so steps that use them cannot be checked.
- Nor can a file with several [documents](guide/cheat-sheet.md#documents).
