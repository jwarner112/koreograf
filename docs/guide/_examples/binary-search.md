---
title: Binary search
section: Algorithms
order: 30
---
Finds 9 in a sorted row by looking in the middle, then dropping the half that cannot hold it.

```kgf
algorithm "Binary search for 9"

a: array = [1, 3, 4, 7, 9, 12, 15]
lo: pointer at a[0]
mid: pointer at a[3]
hi: pointer at a[6]

step "7 is in the middle" { highlight a[0..6] }

step "7 is smaller than 9: search the right half" {
  point lo at a[4]
  highlight a[4..6]
}

step "12 is in the middle" {
  point mid at a[5]
  highlight a[4..6]
}

step "12 is larger than 9: search the left half" {
  point hi at a[4]
  highlight a[4]
}

step "9 is in the middle" {
  point mid at a[4]
  highlight a[4]
}

step "Found it" { mark a[4] }
```
