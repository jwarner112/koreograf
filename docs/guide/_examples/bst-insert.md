---
title: Insert into a binary search tree
section: Algorithms
order: 120
---
Goes left for smaller and right for bigger, until there is a gap for the new value.

```kgf
algorithm "Binary search tree: insert 4"

t: tree = {n8: 8, n3: 3, n10: 10, n1: 1, n6: 6}
cur: pointer at t{n8}

step "4 is smaller than 8: go left" { highlight t{n8}; point cur at t{n3} }

step "4 is bigger than 3: go right" { highlight t{n3}; point cur at t{n6} }

step "4 is smaller than 6: go left" { highlight t{n6} }

step "There is a gap, so add 4" { new t{n4} = 4; set t{n6}.left = t{n4} }
```
