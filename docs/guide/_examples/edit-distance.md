---
title: Edit distance
section: Algorithms
order: 50
---
Counts the fewest edits that turn "cat" into "cut", by filling in a table where each cell builds on its neighbors.

```kgf
algorithm "Edit distance: turn cat into cut"

from: array = ["c", "a", "t"]
to: array = ["c", "u", "t"]
d: matrix[4][4]              # d[i][j]: edits from the first i letters to the first j

step "No letters to j letters: add all j" { set d[0][0] = 0; set d[0][1] = 1; set d[0][2] = 2; set d[0][3] = 3 }
step "i letters to no letters: remove all i" { set d[1][0] = 1; set d[2][0] = 2; set d[3][0] = 3 }

step "c and c match: copy the diagonal" { highlight from[0], to[0]; set d[1][1] = d[0][0] }
step "c and u differ: 1 + the smallest of 1, 2 and 0" {
  highlight from[0], to[1], d[0][1], d[0][2], d[1][1]
  set d[1][2] = 1
}
step "c and t differ: 1 + the smallest of 2, 3 and 1" {
  highlight from[0], to[2], d[0][2], d[0][3], d[1][2]
  set d[1][3] = 2
}

step "a and c differ: 1 + the smallest of 1, 0 and 2" {
  highlight from[1], to[0], d[1][0], d[1][1], d[2][0]
  set d[2][1] = 1
}
step "a and u differ: 1 + the smallest of 0, 1 and 1" {
  highlight from[1], to[1], d[1][1], d[1][2], d[2][1]
  set d[2][2] = 1
}
step "a and t differ: 1 + the smallest of 1, 2 and 1" {
  highlight from[1], to[2], d[1][2], d[1][3], d[2][2]
  set d[2][3] = 2
}

step "t and c differ: 1 + the smallest of 2, 1 and 3" {
  highlight from[2], to[0], d[2][0], d[2][1], d[3][0]
  set d[3][1] = 2
}
step "t and u differ: 1 + the smallest of 1, 1 and 2" {
  highlight from[2], to[1], d[2][1], d[2][2], d[3][1]
  set d[3][2] = 2
}
step "t and t match: copy the diagonal" { highlight from[2], to[2]; set d[3][3] = d[2][2] }

step "The last cell is the answer: 1" { mark d[3][3] }
```
