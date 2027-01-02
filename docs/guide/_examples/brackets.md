---
title: Balanced brackets
section: Algorithms
order: 60
---
Checks that every bracket closes in the right order, with a stack of the ones that are still open.

```kgf
algorithm "Are the brackets balanced?"

text: array = ["(", "[", "]", ")"]
i: pointer at text[0]

open: stack = []

step "( opens: push it" { push open text[0] }

step "[ opens: push it" { point i at text[1]; push open text[1] }

step "] closes: the top is [, so they match" { point i at text[2]; highlight text[2], open[top] }

step "Pop it" { pop open }

step ") closes: the top is (, so they match" { point i at text[3]; highlight text[3], open[top] }

step "Pop it" { pop open }

step "Nothing is left open: balanced" { point i at text[4] }
```
