---
title: Breadth-first traversal of a tree
section: Algorithms
order: 130
---
Visits a tree level by level. A queue holds the nodes that are waiting for their turn.

```kgf
algorithm "Breadth-first traversal"

t: tree = {n1: 1, n2: 2, n3: 3, n4: 4, n5: 5, n6: 6}
queue: queue = []
order: queue = []

step "Start with the root" { push queue t{n1} }

step "Visit 1" { highlight t{n1}; push order queue[front]; pop queue }

step "Queue its children" { push queue t{n2}; push queue t{n3} }

step "Visit 2" { highlight t{n2}; push order queue[front]; pop queue }

step "Queue its children" { push queue t{n4}; push queue t{n5} }

step "Visit 3" { highlight t{n3}; push order queue[front]; pop queue }

step "Queue its only child" { push queue t{n6} }

step "Visit 4" { highlight t{n4}; push order queue[front]; pop queue }

step "Visit 5" { highlight t{n5}; push order queue[front]; pop queue }

step "Visit 6: the queue is empty, so stop" { highlight t{n6}; push order queue[front]; pop queue }
```
