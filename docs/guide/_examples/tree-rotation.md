---
title: Tree rotation
section: Algorithms
order: 140
---
Rotates a small tree right, then back again. Its shape changes, but the order of its values does not.

```kgf
algorithm "Rotate right around y"

t: tree = {y: "y", x: "x", C: "C", A: "A", B: "B"}

step "x moves above y" { highlight t{x}, t{y} }

step "B changes parent, order is unchanged" {
  highlight t{x}, t{y}
  set t{y}.left = t{B}
  set t{x}.right = t{y}
}

step "Rotate back the other way" {
  highlight t{x}, t{y}
  set t{x}.right = t{B}
  set t{y}.left = t{x}
}
```
