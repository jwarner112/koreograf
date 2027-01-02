# I want to draw an algorithm

In this tutorial you animate insertion sort in the playground. It takes about 10 minutes, and there is nothing to install.

## 1. Start with the starter

[Open the playground with the algorithm starter][5iY], or press **Algorithm** beside "Get started" if
you are already there. Then press **Draw**.

```kgf
algorithm "My first algorithm"

# A row of cells: the first is a[0]
a: array = [5, 2, 8, 1]

# Each step has a caption, then what happens
step "Is 2 smaller than 5? Yes" { highlight a[0], a[1] }

step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
}
```

![The 5 and the 2 light up, then trade places, so the row reads 2, 5, 8, 1.](draw-an-algorithm/1-starter.svg)

- The first line says what kind of drawing this is, and gives it a title.
- `a: array` makes a row of cells called `a`. The small numbers below are their positions, which start at 0, so `a[0]` is the 5.
- `#` starts a comment, which is only for people reading the steps.
- A `step` has a caption in quotes, then the actions that happen during it. They apply in order, then animate together.

The buttons below the drawing go back a step, play or pause, and go forward a step. You can also drag the bar.

## 2. Change something

To see changes as you make them, tick **Auto-render**. Otherwise, press **Draw** after each one.

Change the title to `"Insertion sort"`. Then try a mistake: in the first step, change `a[1]` to `a[4]`. The playground marks the
place, and says what is wrong:

```text
index 4 is out of range: a has cells 0 to 3
```

Change it back to `a[1]` before going on.

## 3. Point at things

Insertion sort takes each number in turn, and moves it left past every larger one. Pointers can show where it has got to: `i`
is the number being inserted, and `j` is where that number is now. Add both below the array:

```kgf
i: pointer at a[1]
j: pointer at a[1]
```

When the 2 moves, `j` should go with it, so point it there during the swap:

```kgf
step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
  point j at a[0]
}
```

Then add a step at the end that sends both pointers on to the next number:

```kgf
step "Next: insert 8" {
  point i at a[2]
  point j at a[2]
}
```

![Pointers i and j start under the 2. After the swap j follows it left, then both move under the 8.](draw-an-algorithm/2-pointers.svg)

## 4. Finish the sort yourself

The row now reads 2, 5, 8, 1. Two numbers are left to insert:

- **8** is not smaller than the 5 to its left, so it stays where it is.
- **1** is smaller than everything, so it swaps left three times. Give each swap its own step, and move `j` along with it.

You already know every action you need. Try it before opening the answer.

<details markdown="1">
<summary>Show the finished steps</summary>

```kgf
algorithm "Insertion sort"

# A row of cells: the first is a[0]
a: array = [5, 2, 8, 1]
i: pointer at a[1]
j: pointer at a[1]

# Each step has a caption, then what happens
step "Is 2 smaller than 5? Yes" { highlight a[0], a[1] }

step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
  point j at a[0]
}

step "Next: insert 8" {
  point i at a[2]
  point j at a[2]
}

step "Is 8 smaller than 5? No, leave it" { highlight a[1], a[2] }

step "Next: insert 1" { point i at a[3]; point j at a[3] }

step "1 is smaller than 8: swap" {
  highlight a[3]
  swap a[2], a[3]
  point j at a[2]
}

step "1 is smaller than 5: swap" {
  highlight a[2]
  swap a[1], a[2]
  point j at a[1]
}

step "1 is smaller than 2: swap" {
  highlight a[1]
  swap a[0], a[1]
  point j at a[0]
}

step "Sorted" { highlight a[0], a[1], a[2], a[3] }
```

To write short actions on one line, put `;` between them, as in "Next: insert 1".

![The whole sort. The 2 passes the 5, the 8 stays, and the 1 passes the 8, the 5 and the 2. The row ends as 1, 2, 5, 8.](draw-an-algorithm/3-finished.svg)

</details>

## Where to go next

- **Draw something else.** [The cheat sheet][43x] also has lists, trees, stacks, queues, heaps, hash tables, matrices
  and graphs.
- **Keep it.** Press **Download SVG** to save the drawing. The playground forgets your steps when you
  close it, so press **Share** too, and keep the link: it opens with your steps.
- **Draw another kind of thing:** [a system diagram][81c] or [a flowchart][3gq].
- **See more:** browse [the algorithm examples][xg2], and open any of them in the playground.

<!-- Links -->

[5iY]: https://jwarner112.github.io/koreograf/playground.html#algorithm
[43x]: cheat-sheet.md
[81c]: draw-a-system-diagram.md
[3gq]: draw-a-flowchart.md
[xg2]: https://jwarner112.github.io/koreograf/examples.html#algorithms
