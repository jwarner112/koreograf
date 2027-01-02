# koreograf

koreograf turns a short list of steps into an animated drawing. Its goal is to make it easy to explain how something works, one
step at a time.

![A request for a profile goes to the API, which asks the database and saves a copy in a cache. A window shows what is in the request, then in the record. The second request is answered from the cache.](draw-a-system-diagram/3-finished.svg)

You write what happens, and koreograf does the arranging and animating. It draws algorithms and data structures, system diagrams,
and flowcharts. Each drawing is a single SVG file that plays in any modern browser.

The SVG contains a small script that adds playback controls, on pages that let it run, as on koreograf's site. Elsewhere, such
as in a GitHub README, the same file is an image that plays by itself and loops.

**[Open the playground][W8r]** to try it. There is nothing to install.

**Using an AI?** If it can use a browser, give it [the koreograf skill][5KV],
then describe what you want to show. If you are an AI, read the skill before you draw: it has the whole notation, and how to use the playground.

## Use cases

- [I want to draw an algorithm][X3b]
- [I want to draw a system diagram][W2z]
- [I want to draw a flowchart][9nq]

To see what others look like, browse [the examples][U4i].

To look something up, [the cheat sheet][59x] shows every action beside what it draws. [The style guide][sG7] says how to lay notation out.

<!-- Links -->

[W8r]: https://jwarner112.github.io/koreograf/playground.html
[5KV]: https://raw.githubusercontent.com/jwarner112/koreograf/main/.claude/skills/koreograf/SKILL.md
[X3b]: draw-an-algorithm.md
[W2z]: draw-a-system-diagram.md
[9nq]: draw-a-flowchart.md
[U4i]: https://jwarner112.github.io/koreograf/examples.html
[59x]: cheat-sheet.md
[sG7]: style-guide.md
