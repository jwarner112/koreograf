---
title: Tiered queues
section: Algorithms
order: 90
---
Serves a high-priority queue before a low one, and promotes whatever has waited too long so that it is not stuck for ever.

```kgf
algorithm "Tiered queues: serve high before low"

high: queue = ["A"]
next: pointer at high[front]

low: queue = ["x", "y", "z"]
served: array = ["", "", ""]

step "Serve A from the high tier" {
  highlight high[front]
  set served[0] = high[front]
  point next at low[front]
  pop high
}

step "High is empty, so serve x from low" {
  highlight low[front]
  set served[1] = low[front]
  point next at low[1]
  pop low
}

step "y has waited too long: promote it" {
  highlight low[front]
  push high low[front]
  point next at high[front]
  pop low
}

step "High goes first again, so serve y" {
  highlight high[front]
  set served[2] = high[front]
  point next at low[front]
  pop high
}
```
