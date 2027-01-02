---
title: Shortest paths with Dijkstra
section: Algorithms
order: 190
---
Finds the shortest path from A to E. The closest unfinished node is always final, and may offer shortcuts to its neighbors.

```kgf
algorithm "Dijkstra's shortest paths from A"

g: graph = {
    A: 0,
    B: "∞",
    C: "∞",
    D: "∞",
    E: "∞",
  A-B: 4,
  A-C: 1,
  C-B: 2,
  B-D: 5,
  C-D: 8,
  D-E: 3,
}
layout g map {
  . B . D .
  A . . . E
  . C . . .
}

done: queue = []

step "Start at A: its distance is 0" { mark g{A}; push done "A" }

step "B through A is 4" { highlight g{from A to B}; set g{B} = 4 }

step "C through A is 1" { highlight g{from A to C}; set g{C} = 1 }

step "C is closest, so 1 is final" { mark g{C}; push done "C" }

step "B through C is 1 + 2 = 3: better than 4" { highlight g{from C to B}; set g{B} = 3 }

step "D through C is 1 + 8 = 9" { highlight g{from C to D}; set g{D} = 9 }

step "B is closest, so 3 is final" { mark g{B}; push done "B" }

step "D through B is 3 + 5 = 8: better than 9" { highlight g{from B to D}; set g{D} = 8 }

step "D is closest, so 8 is final" { mark g{D}; push done "D" }

step "E through D is 8 + 3 = 11" { highlight g{from D to E}; set g{E} = 11 }

step "E is last, so 11 is final" { mark g{E}; push done "E" }

step "The shortest path from A to E" {
  mark g{from A to C}, g{from C to B}, g{from B to D}, g{from D to E}
}
```
