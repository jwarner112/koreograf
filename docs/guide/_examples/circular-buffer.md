---
title: Circular buffer
section: Algorithms
order: 70
---
Adds and removes values in a row of fixed size. The head and tail wrap round to the start, so cells are used again.

```kgf
algorithm "Circular buffer"

buf: array = [_, _, "c", "d", _]
head: pointer at buf[2]
tail: pointer at buf[4]

step "Add e at the tail, which wraps round to cell 0" { set buf[4] = "e"; point tail at buf[0] }

step "Add f, reusing a cell from the start" { set buf[0] = "f"; point tail at buf[1] }

step "The oldest value is at the head" { highlight buf[2] }

step "Take out c, and move the head along" { set buf[2] = _; point head at buf[3] }

step "Take out d" { set buf[3] = _; point head at buf[4] }

step "Take out e: the head wraps round too" { set buf[4] = _; point head at buf[0] }

step "Take out f: head and tail meet, so it is empty" { set buf[0] = _; point head at buf[1] }
```
