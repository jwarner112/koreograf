---
title: Breadth-first search of a graph
section: Algorithms
order: 180
---
Explores a graph outwards from A, and marks what it has seen so that no node is queued twice.

```kgf
algorithm "Breadth-first search from A"

g: graph = {
  A-B,
  A-C,
  B-D,
  C-D,
  C-E,
  D-F,
  E-F,
}
layout g layers from A

queue: queue = []

step "Start at A. Marked nodes have been seen" { mark g{A}; push queue g{A} }

step "Visit A: B and C are new" {
  highlight g{A}, g{from A to B}, g{from A to C}
  pop queue
  mark g{B}, g{C}
  push queue g{B}
  push queue g{C}
}

step "Visit B: D is new" {
  highlight g{B}, g{from B to D}
  pop queue
  mark g{D}
  push queue g{D}
}

step "Visit C: D is already seen, E is new" {
  highlight g{C}, g{from C to E}
  pop queue
  mark g{E}
  push queue g{E}
}

step "Visit D: F is new" {
  highlight g{D}, g{from D to F}
  pop queue
  mark g{F}
  push queue g{F}
}

step "Visit E: nothing new" { highlight g{E}; pop queue }

step "Visit F: the queue is empty, so stop" { highlight g{F}; pop queue }
```
