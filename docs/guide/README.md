# koreograf

koreograf turns a short list of steps into an animated drawing. Its goal is to make it easy to explain how something works, one
step at a time.

![A request for a profile goes to the API, which asks the database and saves a copy in a cache. A window shows what is in the request, then in the record. The second request is answered from the cache.](draw-a-system-diagram/3-finished.svg)

You write what happens, and koreograf does the arranging and animating. It draws algorithms and data structures, system diagrams,
and flowcharts. Each drawing is a single SVG file that plays in any modern browser.

The SVG contains a small script that adds playback controls, on pages that let it run, as on koreograf's site. Elsewhere, such
as in a GitHub README, the same file is an image that plays by itself and loops.

**[Open the playground](https://jwarner112.github.io/koreograf/playground.html)** to try it. There is nothing to install.

## Use cases

- [I want to draw an algorithm](draw-an-algorithm.md)
- [I want to draw a system diagram](draw-a-system-diagram.md)
- [I want to draw a flowchart](draw-a-flowchart.md)

To look something up, [the cheat sheet](cheat-sheet.md) shows every action beside what it draws.
