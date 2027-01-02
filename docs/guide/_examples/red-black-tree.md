---
title: Red-black tree insert
section: Algorithms
order: 150
---
Adds two values to a red-black tree. New colors are enough for the first, but the second also needs a rotation.

```kgf
algorithm "Red-black tree insert"

t: tree = {n20: 20, n10: 10, n30: 30}
mark t{n20} black
mark t{n10}, t{n30} red

step "Insert 5, which starts red" {
  new t{n5} = 5
  set t{n10}.left = t{n5}
  mark t{n5} red
  highlight t{n5}
}

step "Its parent and uncle are red: turn them black" {
  mark t{n10}, t{n30} black
}

step "Insert 2" {
  new t{n2} = 2
  set t{n5}.left = t{n2}
  mark t{n2} red
  highlight t{n2}
}

step "Red parent, but no uncle: rotate 10 right" {
  set t{n10}.left = _
  set t{n5}.right = t{n10}
  set t{n20}.left = t{n5}
}

step "5 and 10 trade colors" {
  mark t{n5} black
  mark t{n10} red
}

step "No red node has a red child" {}
```
