# Your first animation

In this tutorial you animate insertion sort, starting from an empty file. It takes about 10 minutes, and ends with
koreograf checking your steps against the real algorithm.

You need a terminal, a text editor, [Git](https://git-scm.com) and [Go](https://go.dev/dl/) 1.27 or later. Go only runs
the tool: you will not write any.

## Get koreograf

```sh
git clone https://github.com/jwarner112/koreograf
cd koreograf
```

Run every command below from this folder.

## 1. Draw an array

Create a file named `sort.kgf` in the `koreograf` folder, containing:

```kgf
algorithm "Insertion sort"

array a = [5, 2, 8, 1]
```

The first line says what kind of drawing this is, and gives it a title. The other makes an array named `a`.

Turn it into an SVG:

```sh
go run ./cmd/koreograf -o sort.svg sort.kgf
```

Open `sort.svg` in your browser. Nothing moves yet, because nothing happens yet:

![A row of four cells holding 5, 2, 8 and 1, numbered 0 to 3.](tutorial/1-array.svg)

The small numbers are the positions of the cells. They start at 0, so `a[0]` is the 5.

## 2. Add a step

Insertion sort takes each number in turn, and moves it left past every larger one. It starts by comparing the
second number with the first. Add this to the end of the file:

```kgf
step "Is 2 smaller than 5? Yes" { highlight a[0], a[1] }
```

A step has a caption in quotes, then the actions that happen during it. `highlight` picks out cells for that one step.

Run the same command again, and reload the page:

![The 5 and the 2 light up while the caption asks whether 2 is smaller than 5.](tutorial/2-compare.svg)

The buttons below the drawing go back a step, play or pause, and go forward a step. You can also drag the bar.

## 3. Swap two values

2 is smaller, so it has to move left. Add another step:

```kgf
step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
}
```

A step can hold several actions, one per line. They apply in order, then animate together.

![The 5 and the 2 trade places, so the row reads 2, 5, 8, 1. The 2 stays lit as it moves.](tutorial/3-swap.svg)

The order matters here. When `highlight a[1]` runs, the 2 is still in `a[1]`, and the highlight then follows
it to `a[0]`.

## 4. Point at things

Algorithms keep track of their place with variables, which you can draw as pointers. Here `i` is the number being
inserted, and `j` is where it has got to. Add both below the array, before the first step:

```kgf
pointer i -> a[1]
pointer j -> a[1]
```

When the 2 moves, `j` should go with it. Add a `move` to the swap:

```kgf
step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
  move j -> a[0]
}
```

Then add a step that sends both pointers on to the next number:

```kgf
step "Next: insert 8" {
  move i -> a[2]
  move j -> a[2]
}
```

![Pointers i and j start under the 2. After the swap j follows it left, then both move under the 8.](tutorial/4-pointers.svg)

## 5. Finish the sort yourself

The row now reads 2, 5, 8, 1. Two numbers are left to insert:

- **8** is not smaller than the 5 to its left, so it stays where it is.
- **1** is smaller than everything, so it swaps left three times. Give each swap its own step, and move `j` along with it.

You already know every action you need. Try it before opening the answer.

<details markdown="1">
<summary>Show the finished file</summary>

```kgf
algorithm "Insertion sort"

array a = [5, 2, 8, 1]
pointer i -> a[1]
pointer j -> a[1]

step "Is 2 smaller than 5? Yes" { highlight a[0], a[1] }
step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
  move j -> a[0]
}
step "Next: insert 8" {
  move i -> a[2]
  move j -> a[2]
}
step "Is 8 smaller than 5? No, leave it" { highlight a[1], a[2] }
step "Next: insert 1" { move i -> a[3]; move j -> a[3] }
step "1 is smaller than 8: swap" {
  highlight a[3]
  swap a[2], a[3]
  move j -> a[2]
}
step "1 is smaller than 5: swap" {
  highlight a[2]
  swap a[1], a[2]
  move j -> a[1]
}
step "1 is smaller than 2: swap" {
  highlight a[1]
  swap a[0], a[1]
  move j -> a[0]
}
step "Sorted" { highlight a[0], a[1], a[2], a[3] }
```

To write short actions on one line, put `;` between them, as in "Next: insert 1".

![The whole sort. The 2 passes the 5, the 8 stays, and the 1 passes the 8, the 5 and the 2. The row ends as 1, 2, 5, 8.](tutorial/5-finished.svg)

</details>

## 6. Check your steps

The project includes insertion sort written in Go, which records what it does to the same four numbers. Compare your steps
with it:

```sh
go run ./examples/insertion-sort -check sort.kgf
```

If you agree with the algorithm, it says:

```text
sort.kgf: matches the algorithm
```

If not, it shows the first place where you differ. This is what you would see after swapping the wrong pair:

```text
sort.kgf: first difference
  you, step 6 "1 is smaller than 8: swap": swap a[1], a[3]; move j -> a[2]
  algorithm, step 5 "1 is smaller than 8: swap": swap a[2], a[3]; move j -> a[2]
```

The step numbers can differ, because your captions, highlights and extra comparing steps are your own and are not
checked. What has to match is every swap and pointer move, and which of them share a step.

## When something goes wrong

A mistake in the notation is reported with its line and column:

```text
sort.kgf:5:53: index 4 is out of range: a has cells 0 to 3
```

Here, line 5 names `a[4]`, but the last cell of a four-cell array is `a[3]`.

## Where to go next

- **Change the numbers** in your file and work through the sort again. The check only works for 5, 2, 8, 1,
  unless you also change them in `examples/insertion-sort/main.go`.
- **Draw something else.** [The notation](https://github.com/jwarner112/koreograf#notation) also has lists, trees,
  stacks, queues, heaps, hash tables, matrices and graphs.
- **Share it.** The SVG is one file with nothing else to install.
  [Embedding](https://github.com/jwarner112/koreograf#embedding) explains how to put it in a page.
