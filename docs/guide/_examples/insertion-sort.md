---
title: Insertion sort
section: Algorithms
order: 10
---
Sorts a row of four numbers by moving each one left, past every larger number before it.

```kgf
algorithm "Insertion sort"

a: array = [5, 2, 8, 1]
i: pointer at a[1]
j: pointer at a[1]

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
