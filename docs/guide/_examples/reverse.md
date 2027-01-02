---
title: Reverse an array in place
section: Algorithms
order: 40
---
Swaps the two ends of a word, then moves inwards until every pair is swapped. It needs no second array.

```kgf
algorithm "Reverse in place"

word: array = ["s", "t", "r", "e", "s", "s"]
left: pointer at word[0]
right: pointer at word[5]

step "Swap the ends" { swap word[0], word[5] }

step "Move inwards" { point left at word[1]; point right at word[4] }

step "Swap" { swap word[1], word[4] }

step "Move inwards" { point left at word[2]; point right at word[3] }

step "Swap" { swap word[2], word[3] }

step "Done" {}
```
