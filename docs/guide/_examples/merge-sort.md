---
title: Merge sort
section: Algorithms
order: 20
---
Sorts pairs first, then merges them into one sorted row. A second row holds each merged part until it is copied back.

```kgf
algorithm "Merge sort"

a: array = [5, 2, 8, 1]
out: array = [0, 0, 0, 0]

step "Merge 5 and 2: take 2" { highlight a[1]; set out[0] = a[1] }

step "Then 5" { highlight a[0]; set out[1] = a[0] }

step "Copy back" { set a[0] = out[0]; set a[1] = out[1] }

step "Merge 8 and 1: take 1" { highlight a[3]; set out[2] = a[3] }

step "Then 8" { highlight a[2]; set out[3] = a[2] }

step "Copy back" { set a[2] = out[2]; set a[3] = out[3] }

step "Merge the halves: 1 beats 2" { highlight a[2]; set out[0] = a[2] }

step "2 beats 8" { highlight a[0]; set out[1] = a[0] }

step "5 beats 8" { highlight a[1]; set out[2] = a[1] }

step "Only 8 is left" { highlight a[3]; set out[3] = a[3] }

step "Copy back: sorted" {
  set a[0] = out[0]
  set a[1] = out[1]
  set a[2] = out[2]
  set a[3] = out[3]
}
```
