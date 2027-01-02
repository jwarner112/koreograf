# I want to draw a flowchart

In this tutorial you draw how to fix a lamp in the playground, and follow one way through it. It takes about 10 minutes, and there
is nothing to install.

## 1. Start with the starter

[Open the playground with the flowchart starter][9CQ], or press **Flowchart** beside "Get started" if
you are already there. Then press **Draw**.

```kgf
flowchart "My first flowchart"

# The boxes
Start "The lamp is off": terminal
Plugged "Plugged in?": decision
Plug "Plug it in": process
Bulb "Change the bulb": process

# The lines between them
Start -> Plugged
Plugged -> Plug: "no"
Plugged -> Bulb: "yes"

# Each step has a caption, then the box to visit
step "The lamp does not work" { visit Start }

step "Is it plugged in?" { visit Plugged }

step "No, so plug it in" { visit Plug }
```

![A pill leads down to a diamond asking whether the lamp is plugged in, and two boxes follow it. The way goes along the line labelled no, to the box that says to plug it in.](draw-a-flowchart/1-starter.svg)

- The first line says what kind of drawing this is, and gives it a title.
- Next come the boxes. Each has a name, the text to show and a shape. A `terminal` is a start or an end, a `decision` asks a
  question, and a `process` is something to do.
- `Plugged -> Plug: "no"` draws a line with a label. You never say where anything goes: koreograf arranges it.
- `#` starts a comment, which is only for people reading the steps.
- A `step` has a caption in quotes, then the actions that happen during it. `visit` moves on to a box, and lights up the line on
  the way.

The buttons below the drawing go back a step, play or pause, and go forward a step. You can also drag the bar.

## 2. Bring the ways back together

To see changes as you make them, tick **Auto-render**. Otherwise, press **Draw** after each one.

Whichever way you go, the next question is whether the lamp works. Change the title to `"Fixing a lamp"`, and add two boxes below
the others:

```kgf
Works "Working?": decision
Done "Enjoy the light": terminal
```

Add their lines below the other lines:

```kgf
Plug -> Works
Bulb -> Works
Works -> Done: "yes"
```

Then add a step at the end:

```kgf
step "Does it work now?" { visit Works }
```

![Both boxes now lead to a second diamond, which asks whether the lamp is working, and then to the end. The way stops at the second diamond.](draw-a-flowchart/2-rejoin.svg)

A line must lead from each box you visit to the next. If none does, the playground marks the place and says where you can go
instead.

## 3. Go round again

If the lamp is still dark, start again from the first question. Add a line that leads back up:

```kgf
Works -> Plugged: "no"
```

And a step that takes it:

```kgf
step "Still dark, so start again" { visit Plugged }
```

![A new line curves round the side, from the second diamond back up to the first. The way follows it.](draw-a-flowchart/3-loop.svg)

## 4. Finish it yourself

This time the lamp is plugged in, so the bulb needs changing, and then it works. Add the steps that lead to `Done`. To make the
end stand out, add `mark Done` to the last one.

Try it before opening the answer.

<details markdown="1">
<summary>Show the finished steps</summary>

```kgf
flowchart "Fixing a lamp"

# The boxes
Start "The lamp is off": terminal
Plugged "Plugged in?": decision
Plug "Plug it in": process
Bulb "Change the bulb": process
Works "Working?": decision
Done "Enjoy the light": terminal

# The lines between them
Start -> Plugged
Plugged -> Plug: "no"
Plugged -> Bulb: "yes"
Plug -> Works
Bulb -> Works
Works -> Done: "yes"
Works -> Plugged: "no"

# Each step has a caption, then the box to visit
step "The lamp does not work" { visit Start }

step "Is it plugged in?" { visit Plugged }

step "No, so plug it in" { visit Plug }

step "Does it work now?" { visit Works }

step "Still dark, so start again" { visit Plugged }

step "It is plugged in, so change the bulb" { visit Bulb }

step "Does it work this time?" { visit Works }

step "Yes" { visit Done; mark Done }
```

To write short actions on one line, put `;` between them, as in the last step.

![The whole way: plug the lamp in, find it still dark, go back to the first question, change the bulb, and reach the end, which is marked.](draw-a-flowchart/4-finished.svg)

</details>

## Where to go next

- **Use other shapes.** [The cheat sheet][4pH] also has `input` and `output`, and shows how
  [several answers can share a line][u2a].
- **Draw your own.** Pick a decision you make often, and follow one way through it.
- **Keep it.** Press **Download SVG** to save the drawing. The playground forgets your steps when you
  close it, so press **Share** too, and keep the link: it opens with your steps.
- **Draw another kind of thing:** [an algorithm][D7o] or [a system diagram][H8r].
- **See more:** browse [the flowchart examples][y6E], and open any of them in the playground.

<!-- Links -->

[9CQ]: https://jwarner112.github.io/koreograf/playground.html#flowchart
[4pH]: cheat-sheet.md#boxes-and-lines
[u2a]: cheat-sheet.md#share-a-line
[D7o]: draw-an-algorithm.md
[H8r]: draw-a-system-diagram.md
[y6E]: https://jwarner112.github.io/koreograf/examples.html#flowcharts
