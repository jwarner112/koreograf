---
title: Reverse a linked list
section: Algorithms
order: 110
---
Turns each link round in one pass, with three pointers to keep hold of the rest of the list.

```kgf
algorithm "Reverse a linked list"

l: list = {n1: 1, n2: 2, n3: 3, n4: 4}
prev: pointer at _
cur: pointer at l{n1}
next: pointer at l{n1}

step "Remember what follows 1" { point next at l{n2} }

step "Point 1 backwards" { highlight l{n1}; set l{n1}.next = _ }

step "Advance" { point prev at l{n1}; point cur at l{n2} }

step "Remember what follows 2" { point next at l{n3} }

step "Point 2 backwards" { highlight l{n2}; set l{n2}.next = l{n1} }

step "Advance" { point prev at l{n2}; point cur at l{n3} }

step "Remember what follows 3" { point next at l{n4} }

step "Point 3 backwards" { highlight l{n3}; set l{n3}.next = l{n2} }

step "Advance" { point prev at l{n3}; point cur at l{n4} }

step "Nothing follows 4" { point next at _ }

step "Point 4 backwards" { highlight l{n4}; set l{n4}.next = l{n3} }

step "Advance: cur has run off the end, so stop" { point prev at l{n4}; point cur at _ }

step "Tidy up: prev is the new head" { tidy l }
```
