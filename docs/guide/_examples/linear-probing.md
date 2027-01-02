---
title: Hash table with linear probing
section: Algorithms
order: 170
---
Puts a key in the next empty cell when its own is taken. Removing one means closing the gap, so that no other key is hidden.

```kgf
algorithm "Hash table with linear probing"

t: array = [_, 8, _, 10, _, _, _]
i: pointer at t[0]

step "Add 15: 15 mod 7 = 1, so try cell 1" { highlight t[1]; point i at t[1] }

step "8 is in the way: try the next cell" { highlight t[2]; point i at t[2] }

step "Cell 2 is empty, so put 15 there" { set t[2] = 15 }

step "Add 22: 22 mod 7 = 1, so try cell 1" { highlight t[1]; point i at t[1] }

step "8 is in the way: try the next cell" { highlight t[2]; point i at t[2] }

step "15 is in the way: try the next cell" { highlight t[3]; point i at t[3] }

step "10 is in the way: try the next cell" { highlight t[4]; point i at t[4] }

step "Cell 4 is empty, so put 22 there" { set t[4] = 22 }

step "Remove 8: 8 mod 7 = 1, so try cell 1" { highlight t[1]; point i at t[1] }

step "Found 8: empty its cell" { set t[1] = _ }

step "15 belongs in cell 1, and the gap would hide it" { highlight t[1], t[2]; point i at t[2] }

step "Move 15 into the gap" { swap t[1], t[2] }

step "10 belongs in cell 3, so it can stay" { highlight t[2], t[3]; point i at t[3] }

step "22 belongs in cell 1, and the gap would hide it" { highlight t[2], t[4]; point i at t[4] }

step "Move 22 into the gap" { swap t[2], t[4] }

step "Cell 5 is empty, so nothing else can be hidden" { highlight t[5]; point i at t[5] }
```
