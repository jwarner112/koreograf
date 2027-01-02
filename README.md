# koreograf

![koreograf: make your charts dance. Dashed arrows flow from a square to a cylinder to a lightbulb, and letters of the name wiggle.](docs/guide/intro.svg)

koreograf turns a short list of steps into an animated drawing that explains how something works. You write what happens, and it does the arranging and animating. Each drawing is one self-contained SVG file. Its animation uses only [SMIL][M9X], which is part of SVG, so it plays without any JavaScript. The one small script in it is only for interactivity, such as the playback controls.

The name means "choreographer" in several languages, from the Greek for "dance-writing".

> [!NOTE]
> koreograf is an early alpha. The notation and the Go API still change, and old files may need editing after an update.

## Contents

- [What it draws][7d9]
- [Try it][t1h]
- [Write a drawing][12o]
- [Run it yourself][to4] <!-- - [Record Go code][7fs] -->
- [Share a drawing][3YU]
- [Documentation][4go]
- [License][J1x]

## What it draws

**Algorithms and data structures**: arrays, matrices, lists, trees, stacks, queues, heaps, hash tables and graphs.

![Insertion sort: each number moves left past the larger ones, until the row is in order.](examples/insertion-sort/insertion-sort.svg)

**Systems**: services, databases, queues and people, and the messages between them.

![Placing an order: the API saves it, then a queue holds the receipt, so that the order survives when the email provider is down.](examples/placing-an-order/placing-an-order.svg)

**Flowcharts**: one way at a time through decisions and loops.

![Logging in: a wrong password leads back to try again, and the right one leads in.](examples/logging-in/logging-in.svg)

There are more on [the website][5my], and in [examples][k7a], each with its notation beside it.

## Try it

**[Open the playground][13m]**: type steps, and see them drawn. There is nothing to install, and nothing you type is sent anywhere.

**With an AI**: if it can use a browser, give it [the koreograf skill][N57], then describe what you want to show. Claude Code finds the skill by itself in this repository.

## Write a drawing

A file starts with its mode: `algorithm`, `system` or `flowchart`. Then it declares what there is, and lists the steps:

```kgf
algorithm "My first algorithm"

# A row of cells: the first is a[0]
a: array = [5, 2, 8, 1]

# Each step has a caption, then what happens
step "Is 2 smaller than 5? Yes" { highlight a[0], a[1] }

step "Swap them" {
  highlight a[1]
  swap a[0], a[1]
}
```

![The 5 and the 2 light up, then trade places, so the row reads 2, 5, 8, 1.](docs/guide/draw-an-algorithm/1-starter.svg)

To learn the rest, follow a tutorial, for [an algorithm][gU5], [a system diagram][Rx5] or [a flowchart][4ei]. To look something up, use [the cheat sheet][31r], which has every action. One file can also hold [several drawings][n1k], which play one after another.

## Run it yourself

Download the file for your system from [the releases][v5E]. On macOS and Linux, make it executable with `chmod +x`. The binaries are not signed, so your system may warn you about them.

Or, with the Go version in [go.mod][H8r] or later, install the command:

```sh
go install github.com/jwarner112/koreograf/cmd/koreograf@latest
```

Then save your steps in a file, and draw them:

```sh
koreograf draw --in steps.kgf --out out.svg
```

Without `--in` it reads standard input, and without `--out` it writes to standard output. `--in steps.kgf#0` draws only the first of several drawings in a file. `koreograf lint --in steps.kgf` looks for mistakes without drawing, `koreograf format --in steps.kgf --out steps.kgf` rewrites a file in [the one style][sG7], and `koreograf help` lists every command. Repeat `--in` to join several files.

`koreograf version` says which release and commit it is. `koreograf licenses` lists the licenses of everything in it, and `koreograf licenses --show golang` prints one in full.

**As WebAssembly**, the `.wasm` file in a release runs in any WASI runtime, such as [wasmtime][My6]:

```sh
wasmtime koreograf-wasip1-wasm.wasm draw < steps.kgf > out.svg
```

**In a copy of this repository**, `go run ./cmd/koreograf` does the same as `koreograf`.

<!-- Hidden while the Go recorder is an early alpha that is not intended for use. Its line in the contents is hidden too.

## Record Go code

You can also write the real algorithm in Go, and let each run produce its own steps:

```go
rec := koreograf.NewAlgorithm("Insertion sort")
a := koreograf.NewArray(rec, "a", []int{5, 2, 8, 1})

rec.Stepf("%d is smaller than %d: swap", a.At(1), a.At(0))
a.Swap(0, 1)

koreograf.Main(rec) // adds the -o and -check flags
```

A recorded run can check steps that you wrote by hand, to test your understanding of an algorithm: it reports the first step where you differ. [Recording Go code][Q2k] explains both. Only the `algorithm` mode can be recorded so far.

-->

## Share a drawing

An SVG contains a small script that adds playback controls. Browsers disable scripts in images, so what you get depends on how you embed it:

| How | Animates | Controls |
|---|---|---|
| Opened directly, `<object>`, `<iframe>`, inline `<svg>` | yes | yes |
| `<img>`, Markdown image, such as those above | yes, in a loop | no |

The playground can also share a link that opens with your steps.

## Documentation

| Read | For |
|---|---|
| [The website][u12] | the tutorials, cheat sheet and playground, with controls on every drawing |
| [Cheat sheet][31r] | every action, beside what it draws |
| [Recording Go code][Q2k] | the Go API, and checking steps against an algorithm. An early alpha, not intended for use |
| [Grammar][u1o] | the exact syntax of the notation |
| [Developing koreograf][vf6] | building, testing, and how the code fits together |
| [Design notes][cJ7] | why things are the way they are |
| [Progress][K3N] | what is done, what is left, and known limits |

## License

Copyright (C) 2026 Jessie Warner

koreograf is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

It is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See [LICENSE][y3s] for the full text.

### In short

If your program contains koreograf, such as by importing the Go package, ask whose algorithms it draws. If they are its own, it can have any license. If they come from its users, it is under the GPL. A program that only runs the `koreograf` command does not contain it.

| What you do | The license |
|---|---|
| Share or sell drawings that you made | your choice |
| Run the `koreograf` command, by hand or from a script | no effect on your own code |
| Share a Go program that records its own algorithms | your choice for your program; koreograf inside it stays under the GPL, so still provide koreograf's source |
| Share a program that contains koreograf and draws what its users write or describe in KGF notation | the GPL, for the whole program |
| Share a changed koreograf, or any other program that contains it | the GPL |

This is only a summary. The terms are the GPL and the two exceptions below.

### Exception for generated SVGs

Every SVG that koreograf generates contains parts of koreograf itself, such as `player.js` and `style.css`. As an additional permission under section 7 of the GNU General Public License, version 3, you may copy, modify and distribute those parts as included in a generated SVG, under terms of your choice.

This applies to SVGs generated by koreograf or by a modified version of it. It does not apply if you use those parts in a program that generates animations; that remains under the GPL. If you modify koreograf, you may extend this exception to your version, but you do not have to.

### Exception for programs that record algorithms

As an additional permission under section 7 of the GNU General Public License, version 3, you may combine koreograf with a program that uses its Go API to record that program's own algorithms, and convey the resulting work under terms of your choice. koreograf itself, including any changes you make to it, remains under the GPL: you must still provide its source as the GPL requires.

This does not apply to a program that lets its users make drawings from koreograf's notation, or from algorithms or descriptions that they supply. Such a program remains under the GPL as a whole. The flags that `koreograf.Main` adds do not count as this. If you modify koreograf, you may extend this exception to your version, but you do not have to.

<!-- Links -->

[M9X]: https://developer.mozilla.org/en-US/docs/Web/SVG/Guides/SVG_animation_with_SMIL
[7d9]: #what-it-draws
[t1h]: #try-it
[12o]: #write-a-drawing
[to4]: #run-it-yourself
[7fs]: #record-go-code
[3YU]: #share-a-drawing
[4go]: #documentation
[J1x]: #license
[5my]: https://jwarner112.github.io/koreograf/examples.html
[k7a]: examples
[13m]: https://jwarner112.github.io/koreograf/playground.html
[N57]: .claude/skills/koreograf/SKILL.md
[gU5]: docs/guide/draw-an-algorithm.md
[Rx5]: docs/guide/draw-a-system-diagram.md
[4ei]: docs/guide/draw-a-flowchart.md
[31r]: docs/guide/cheat-sheet.md
[n1k]: docs/guide/cheat-sheet.md#documents
[v5E]: https://github.com/jwarner112/koreograf/releases
[H8r]: go.mod
[My6]: https://wasmtime.dev
[Q2k]: docs/recording.md
[u12]: https://jwarner112.github.io/koreograf/
[u1o]: grammar
[vf6]: docs/development.md
[cJ7]: docs/design.md
[K3N]: docs/progress.md
[y3s]: LICENSE
[sG7]: docs/guide/style-guide.md
