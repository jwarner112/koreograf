# koreograf

koreograf turns a short list of steps into an animated drawing. Its goal is to make it easy to explain how something works, one
step at a time.

![A request for a profile goes to the API, which asks the database and saves a copy in a cache. A window shows what is in the request, then in the record. The second request is answered from the cache.](draw-a-system-diagram/3-finished.svg)

You write what happens, and koreograf does the arranging and animating. It draws algorithms and data structures, system diagrams,
and flowcharts. Each drawing is a single SVG file that plays in any modern browser.

The SVG contains a small script that adds playback controls, on pages that let it run, as on koreograf's site. Elsewhere, such
as in a GitHub README, the same file is an image that plays by itself and loops.

**[Open the playground](https://jwarner112.github.io/koreograf/playground.html)** to try it. There is nothing to install.

**Using an AI?** If it can use a browser, give it [the koreograf skill](https://raw.githubusercontent.com/jwarner112/koreograf/main/.claude/skills/koreograf/SKILL.md),
then describe what you want to show. If you are an AI, read the skill before you draw: it has the whole notation, and how to use the playground.

## Use cases

- [I want to draw an algorithm](draw-an-algorithm.md)
- [I want to draw a system diagram](draw-a-system-diagram.md)
- [I want to draw a flowchart](draw-a-flowchart.md)

To see what others look like, browse [the examples](https://jwarner112.github.io/koreograf/examples.html).

To look something up, [the cheat sheet](cheat-sheet.md) shows every action beside what it draws.
