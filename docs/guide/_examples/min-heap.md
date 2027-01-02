---
title: Min-heap
section: Algorithms
order: 100
---
Adds a value to a heap, then removes the smallest. Each time, swaps along one path put the heap back in order.

```kgf
algorithm "Min-heap: add 1, then remove the minimum"

h: heap = [2, 4, 3, 9, 7]

step "Add 1 in the last place" { push h 1 }

step "1 is smaller than its parent 3: swap" { highlight h[5]; swap h[5], h[2] }

step "1 is smaller than its parent 2: swap" { highlight h[2]; swap h[2], h[0] }

step "To remove 1, swap it with the last cell" { highlight h[0]; swap h[0], h[last] }

step "Remove it" { pop h }

step "3 is bigger than its smaller child 2: swap" { highlight h[0]; swap h[0], h[2] }
```
