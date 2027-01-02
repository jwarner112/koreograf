---
title: Priority queue as a sorted queue
section: Algorithms
order: 80
---
Keeps the most urgent value at the front, by inserting each new one at its place in the order.

```kgf
algorithm "Priority queue as a sorted queue"

q: queue = [1, 3, 7]
i: pointer at q[front]

step "5 goes after 1" { highlight q[0]; point i at q[1] }

step "5 goes after 3" { highlight q[1]; point i at q[2] }

step "7 is less urgent, so insert 5 here" { insert q[2] 5 }

step "Serve the most urgent: 1" { highlight q[front]; pop q }
```
