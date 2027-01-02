# Style guide

Notation has one style, and `koreograf format` writes it for you:

```sh
koreograf format --in steps.kgf                      # print it
koreograf format --in steps.kgf --out steps.kgf      # rewrite the file
koreograf format --in a.kgf --in b.kgf --out all.kgf # join files, with --- between them
koreograf format -l --in steps.kgf                   # name the file if it would change
koreograf format -d --in steps.kgf                   # show what would change
```

With `-l` or `-d` it exits with 1 if anything would change, so a script can check the style. A file with a mistake is reported, and not changed.

This page is the whole style. Every example in it is exactly what the command writes.

## What it never changes

- Names, captions, labels and numbers stay as you wrote them.
- Steps, and the actions in them, keep their order.
- Comments are never wrapped, however long they are.

It does move some declarations: see [the order of declarations][wT5].

## Spaces

- Indent with two spaces for each level. There are no tabs, and no spaces at the end of a line.
- Put one space after `,`, `:` and `;`, and none before. No line ends with `;`.
- Put spaces inside braces that come after a word or a caption, as in `step "Done" { mark a }`, `map { A B }` and `group { A, B }`.
- Put none inside braces after a name, a `=` or a `:`, as in `g{A}`, `{n1: 1}` and `1: {6, 11}`.
- Empty braces are `{}`.
- Put spaces around a line in a system or flowchart, as in `API -> DB`. An edge in a graph has none, as in `A->B`.

## Steps

A step may be on one line if it has **three actions or fewer** and the line is **under 100 characters**. Otherwise each action has its own line.
If you spread out a step that would fit on one line, it stays that way.

```
algorithm

a: array = [5, 2, 8, 1]

step "Short enough for one line" { highlight a[0], a[1]; swap a[0], a[1]; mark a[0] }

step "Spread out by choice" {
  swap a[2], a[3]
}

step "Too many actions for one line" {
  unmark
  highlight a[1], a[2]
  swap a[1], a[2]
  mark a
}
```

A `highlight`, `mark`, `unmark` or `swap` that is too long for its line has one part on each line, under the first. If it fits, it is on one line.

```
algorithm

from: array = ["c", "a", "t"]
to: array = ["c", "u", "t"]

step "Everything that this step is about" {
  highlight from[0],
            from[1],
            from[2],
            to[0],
            to[1],
            to[2],
            from[0..1],
            from[1..2],
            to[0..1],
            to[1..2]
}
```

## Lists in brackets

These rules are for everything with commas in brackets: arrays, stacks, queues, heaps, matrices, lists, trees, hash tables, graphs, groups and `at`.

- A list may be on one line if the line is under 100 characters. If you break it anywhere, it takes several.
- Over several lines, the brackets have lines of their own, and **every line ends with a comma, even the last**. On one line, a comma after the last item is a mistake.
- **A graph always takes several lines**, with each node and edge on its own, however small it is.
- Arrays, stacks, queues and heaps fill each line with as many values as fit.
- A matrix has a row on each line, with its columns lined up on the right.
- Everything else has one item on each line.

```
algorithm

t: tree = {n8: 8, n3: 3, n10: 10}

a: array = [
  101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119,
  120, 121, 122,
]

m: matrix = [
  [ 1, 20,   3],
  [14,  5, 160],
]
```

## Lining up colons

Over several lines, items in braces line up at their colons, so names end in one column and values start in another.

- An item without a value ends where the colons are.
- A blank line starts a new group, which lines up by itself.
- If nothing in a group has a value, its items start at the normal indent.
- This goes for nodes, edges, places and properties. Declarations outside braces never line up.

```
algorithm

g: graph = {
  start "Start": 0,
            mid: "∞",
            end,

  start-mid: 4,
    mid-end: 12,
}
```

## Properties

Properties follow the rules of a step: up to three may be on one line under 100 characters. If there is a section among them, they always take several
lines. The section itself may be on one line.

```
system

API: service

Record "1 row": message { name: "Ada"; id: 7 }

Reply "200 OK": message {
    name: "Ada"
  status: "new"
  headers { Accept: "text/html" }
}
```

## Maps

Columns line up on the left. `..` becomes two dots with a space between them.

```
system

Web: service
Api1: service
Api2: service

layout map {
  .    Web .
  Api1 .   Api2
}
```

## Blank lines

- There is exactly one blank line between steps, and around the title, each `scenario` and each `---`.
- Declarations that belong together have none between them, as the next section says.
- Inside braces you may separate things with one blank line. More become one, and there are none next to the braces.

## The order of declarations

In an algorithm, each structure comes with whatever is only about it: its layout, its pointers and its marks. Those keep your order. A pointer at `_` stays with
the pointers or the structure that you wrote it after. Marks of several structures come last.

There is a blank line between structures, except that neighbors which take one line each, and have nothing of their own, stay together.

```
algorithm "Kinds of neighbors"

a: array = [5, 2, 8, 1]
b: array = [3, 9]

g: graph = {
  A-B: 1,
}
layout g map { A B }
here: pointer at g{A}
before: pointer at _

done: queue = []

mark a[0], b[0]
```

**After a mark of several structures, every later mark stays after it**, in your order, even if it is only about one. The last mark of a cell wins, so moving one up could
change a color. Here `a[0]` is blue, and it would be red if its mark were moved up to `a`:

```
algorithm

a: array = [1, 2]
mark a[1] blue

b: array = [3, 4]

mark a, b red
mark a[0] blue
```

A system or flowchart declares everything that has a name first, and then how it is connected. Each of these is a block, with a blank line between blocks:

1. components, or boxes
2. messages and inspectors
3. groups
4. the layout
5. lines
6. marks

Your order is kept within each block. A declaration that takes several lines has blank lines around it.

```
system "Looking up a price"

Shop: person
API "Price API": service
DB: database

Order: message { id: 7 }
Lens: inspector

Back: group { API, DB }

layout map { Shop API DB }

Shop <-> API
API <-> DB

mark DB

step "The shop asks" { send "pear?" from Shop to API }
```

## Comments

- There is a space after the `#`. Only a word and a colon with no space after either, as in `#kgf:ignore`, stays as it is. That form is kept for instructions to programs.
  Nothing uses it yet.
- Comments at the ends of neighboring lines line up.
- A comment moves with the declaration that it is above or beside.
- Something with a comment inside always takes several lines.
- A matrix's row and a hash table's bucket always take one line, so **a comment from inside one moves to the line above it**. A comment after the whole row
  or bucket stays there.

```
# This is the longest comment here, and it goes on past the hundredth character, but it still stays on its one line.
algorithm

done: queue = []     # nodes that are final
next: array = [1, 2] # what is left

step "Begin" { # beside the caption
  # about the action below
  mark next[0]
}
```

```
algorithm

m: matrix = [
  [  1, 20], # beside the row
  # this was after the 300
  [300,  4],
]
```

<!-- Links -->

[wT5]: #the-order-of-declarations
