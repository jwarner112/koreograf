---
name: koreograf
description: Draws animated diagrams that explain how something works, step by step - algorithms and data structures, systems and the messages between them, and flowcharts. Use it when someone asks to draw, diagram, animate or visualize how something works, or to change such a drawing, including while they describe it out loud. Also use it when a koreograf drawing fails or looks wrong, to find out why and report the bug.
---

# Drawing with koreograf

You write short notation. koreograf arranges and animates it, and gives back one SVG. You never give coordinates or timing.

1. Pick a mode: `system` for services, people and messages; `flowchart` for decisions and loops; `algorithm` for data structures.
2. Write the notation, using the rules below. Use nothing that is not listed here.
3. Draw it in the playground. If there are errors, fix those lines and draw again.
4. Look at every step of the result, then show it to the person.
5. If koreograf itself seems to be at fault, or the person says that the drawing looks wrong, follow [When something is wrong][s3d].

## Draw it in the playground

Open [the playground][xD1] in a browser that you control and that the person can see. Everything
runs in that page, and nothing is sent anywhere.

If the editor may hold the person's own steps, read them first, and do not replace them without asking.

**If you can run JavaScript in the page**, use this. It replaces the text, draws it, and returns `drawn` or the errors:

```js
await (async (steps) => {
  const { EditorView } = await import("@codemirror/view");
  const view = EditorView.findFromDOM(document.querySelector(".cm-editor"));
  view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: steps } });
  const draw = document.getElementById("draw");
  draw.click();
  while (draw.disabled) await new Promise((done) => setTimeout(done, 100));
  return document.getElementById("error").innerText || "drawn";
})(String.raw`system "Hello"

A: person
B: service
A -> B

step "Say hello" { send "hi" from A to B }
`)
```

To read the present steps, get `view` the same way and use `view.state.doc.toString()`.

**If you can only click and type**, click in the editor, select everything, type the notation, and press **Draw**. The editor suggests
words as you type, and Enter accepts one, so press Escape first if a list is open. Then read the text back to check it.

### Open it with a link

A link can hold the notation, as UTF-8 text in base64: `playground.html#diagram=...`. The page fills in the steps and draws them at once,
so this needs no typing. It must be opened in a real browser: fetching the address returns only the page, not the SVG. With the
notation in a file, make the link with:

```sh
echo "https://jwarner112.github.io/koreograf/playground.html#diagram=$(base64 < steps.kgf | tr -d '\n' | tr '+/' '-_')"
```

Do not work out base64 by hand. The browser does not send what follows the `#`, but the link stays in its history, and anyone who has the link can
read the steps. `?diagram=` works too, but sends them to the web server, which may refuse a long one, so use it only if something removes the `#`.
Opening a link replaces what is in the editor. **Share** makes such a link from the steps that are in the editor, and copies it.

### Get the SVG

To get the SVG as text after drawing in any of these ways, run this. It returns the errors instead if there are any:

```js
await (async () => {
  const link = document.getElementById("download"), error = document.getElementById("error");
  for (let i = 0; i < 100 && link.hidden && !error.innerText; i++) await new Promise((done) => setTimeout(done, 100));
  return error.innerText || (link.hidden ? "not drawn yet" : await (await fetch(link.href)).text());
})()
```

### Check the result

Errors appear under the button, each with its line and column, and usually say what to write instead. All of them are listed at once.

Then take a screenshot. The drawing has buttons for back, play and next: press next to see one step at a time. **Download SVG** saves
the file. On a web page the SVG has these controls. As an image, such as in a GitHub README, it plays by itself and loops.

If you have this repository and Go, you can also draw without a browser: `go run ./cmd/koreograf draw --in steps.kgf --out out.svg`.
`go run ./cmd/koreograf lint --in steps.kgf` only looks for mistakes.
`go run ./cmd/koreograf format --in steps.kgf --out steps.kgf` rewrites the file in the one style, which `docs/guide/style-guide.md` describes.

## Rules for every mode

- The first line is the mode, with an optional title: `system "Saving an order"`.
- Declare everything first, one thing on each line. Steps come after, and nothing can be declared after the first step.
- Write in the one style, as the examples here do: a blank line between steps, and two spaces for each level. A step is on one line only with three
  actions or fewer, under 100 characters. A graph has each node and edge on a line of its own.
- A list in brackets can take several lines. Then put a comma after its last item too. On one line that is a mistake.
- A step is `step "Caption" { ... }`. Put `;` or a new line between actions. The actions of one step animate together, so if one thing
  must wait for another, put it in a later step.
- To show more than one path, such as a success and a failure, put `scenario "Name"` on a line of its own before the steps of each. It is
  a heading, without braces. Each scenario starts again from what was declared, so undo nothing. Declare everything before the first
  scenario, and then have no steps outside one.
- To show several drawings one after another, such as a system and then a flowchart of what one part does, put `---` on a line of its own
  between them, without even a comment beside it. Each is a whole document, with its own mode, title and declarations, and shares nothing with the others.
- Everything is declared as `name: type`. Names are single words that start with a letter, such as `API` or `order_api`, without hyphens. For more words, add a label before
  the colon: `API "Order API": service`.
- In an algorithm, structures, pointers and nodes can have a label too, as in `l "Orders": list = {a "oldest": 3}`. Steps always use the name.
- Text is always in quotes. A word without quotes is always a name.
- `#` starts a comment. There are no loops, conditions or variables: write out every step.
- `highlight X` lasts for one step. `mark X` stays until `unmark X`, and can have a color: `teal`, `red`, `blue`, `purple` or `black`,
  as in `mark X red`. All three take a list, as in `highlight X, Y`, which can go on in the next line after a comma.
- `unmark` by itself clears every mark in the drawing.

### Lines

| | Solid | Thick | Dashed | Dotted |
|---|---|---|---|---|
| One way | `->` | `=>` | `-->` | `..>` |
| One way, moving | | | `-->>` | `..>>` |
| Both ways, only in a system | `<->` | `<=>` | `<-->` | `<..>` |
| No arrows, not in a flowchart | `-` | `==` | `--` | `..` |

These only declare lines. In a step, name a line with words, in the direction it goes: `highlight from A to B`. A moving line suits
something that never stops, such as a stream. A label goes after a colon: `A -> B: "TLS"`.

### Layouts

Leave the layout out at first: systems and flowcharts go from top to bottom, and graphs form a ring. To choose one, write it after the
lines: `layout map { A B C }` puts each name where you type it, with one row on each line and `.` for a gap. Others are `layout circle`, `layout force`,
`layout layers from A` and `layout at {A: 0 0, B: 1.5 1}`. In an algorithm, name the graph first, as in `layout g circle`.

If a line runs behind parts that it does not join, use `map` to put the parts it joins beside each other:

```kgf
system

User: person
API: service
DB: database
Mail: queue
Inbox: service

layout map {
  User Inbox
  API  Mail
  DB   .
}

User <-> API
API <-> DB
API -> Mail
Mail -> Inbox
Inbox -> User

step "The link arrives" { send "reset link" from Inbox to User }
```

## system

```kgf
system "Saving an order"

User: person
API "Order API": service
DB: database { rows: 41 }
Jobs: queue

Order "INSERT": message { item: "Lamp"; status: "new" }
Lens: inspector

User <-> API: "HTTPS"
API <-> DB
API ..>> Jobs

step "Someone orders a lamp" { send "POST /orders" from User to API }

step "The API saves it" {
  send Order from API to DB
  inspect Order via Lens
}

step "The database has one more row" {
  set Order.status = "saved"
  set DB.rows = 42
  inspect DB via Lens
}

step "The rest can wait" {
  close Lens
  send from API to User "201 Created, your lamp is on its way"
  send "receipt" from API to Jobs
}

step "The queue is stuck" { mark Jobs, from API to Jobs red }
```

- Parts are `service`, `database`, `queue` and `person`. Only these can be joined by lines.
- `send "text" from A to B` needs a line that goes from A to B: `->` carries messages one way, and `<->` or `-` either way, so use `<->`
  if B replies. The message can also come last. In one step, a line carries only one message each way.
- Usually a message is only text in quotes. Declare one with `message` if people should see inside it, or it is sent more than once.
  A declared one is sent by its name, without quotes.
- An `inspector` is a window. `inspect X via Lens` shows the properties of a part or message until `close Lens`. A message can only be
  inspected once it has been sent, or in the same step.
- A `group` draws a box round parts that belong together: `Pods "Order pods": group { Pod1, Pod2 }`, after the parts themselves. It is only
  for looks, so lines, `send`, `highlight` and `mark` take the parts and never the group. A part can be in one group, and groups cannot be
  nested. If an error says that another part would be inside the box, use `layout map` to keep the group's parts beside each other.
- In a wide system, use one inspector for the parts at the top and another for those at the bottom. Each window then goes above or below,
  near what it shows, and its line crosses less.
- Properties are numbers or text in quotes. Change one with `set Order.status = "saved"`.
- Properties can be grouped into sections, which suits an HTTP request: `message { status: "new"; headers { Accept: "text/html" }; body { item: "Lamp" } }`.
  A section has a name of your choice and no colon, cannot hold another section, and comes after any properties outside sections.
  Write one property as `Order.headers.Accept`. `highlight`, `mark` and `unmark` also take a whole section, as in `highlight Order.headers`.

## flowchart

```kgf
flowchart "Logging in"

Enter "Enter password": input
Check "Correct?": decision
Count "Third try?": decision
In "Logged in": terminal
Locked "Locked out": terminal

Enter -> Check
Check -> In: "yes"
Check -> Count: "no"
Count -> Enter: "no"
Count -> Locked: "yes"

step "They type a password" { visit Enter }

step "It is wrong" { visit Check }

step "But only the first time" { visit Count }

step "So they try again" { visit Enter }

step "This time it is right" { visit Check }

step "They are in" { visit In; mark In }
```

- Boxes are `terminal` for a start or an end, `process`, `decision`, `input` and `output`.
- `visit` moves to a box, and a line must lead there from the last one. A step visits at most one box. The first can be any box.
- Show one way through, or a few as scenarios, not every branch. Loops are fine: visit a box again.
- If two lines join the same boxes, say which to take: `visit Fix: "maybe"`.

## algorithm

Square brackets hold a position, counting from 0. Braces hold a name. `_` means nothing. Values are numbers or text in quotes.

```kgf
algorithm "Everything at once"

a: array = [5, 2, "x y", _]
i: pointer at a[0]

empty: array[3]
m: matrix = [[1, 2], [3, 4]]
s: stack = [1, 2]
q: queue = [1, 2, 4]
h: heap = [1, 3, 2]

l: list = {a: 3, b: 7, c: 9}
cur: pointer at l{a}

t: tree = {n8: 8, n3: 3, n10: 10}
ages: hash[3] = [0: {ann: 41}, 2: {bob: 7}]

g: graph = {
   A-B: 4,
  B->C,
     D,
}

step "Cells" {
  highlight a[0..last], m[last][0] # last works in anything with numbered cells
  swap a[0], a[1]
  set a[3] = 7
  set empty[0] = a[2]
  point i at a[1]
}

step "Ends" {
  push s 3
  pop q
  insert q[1] 3
  push h 4
  swap h[0], h[last]
}

step "More ends" { pop h; remove q[0]; highlight s[top], q[back] }

step "Unlink a node" { set l{a}.next = l{c}; remove l{b} }

step "Close the gap" { tidy l; point cur at _ }

step "A tree" { new t{n1} = 1; set t{n3}.left = t{n1} }

step "A hash table" { new ages{cat} = 3; set ages{cat}.next = ages{ann}; set ages[0] = ages{cat} }

step "A graph" {
  set g{from A to B} = 5
  set g{D} = 0
  new g{C-D}
  mark g{A}, g{from A to B} blue
}

step "Labels" { new l{d "just added"} = 5; new g{E "Order API"} }

step "Another shape" { remove g{from B to C}; layout g layers from A }
```

- `set a[1] = a[0]` copies, and the value slides across. `swap` exchanges two values in the same structure. A step cannot copy from a
  cell that it has already changed: use `swap`, or copy in a later step. A range such as `a[1..3]`
  includes both ends, and works only in `highlight`, `mark` and `unmark`. So does a structure's name alone, as in `mark g red`, which covers everything in it.
- `pop` takes from the top of a stack, the front of a queue, or the end of a heap. koreograf does not sort a heap or balance a tree:
  write each swap yourself.
- A new node is not linked until you `set` a link to it: `.next` in a list or hash table, `.left` and `.right` in a tree. Remove a node only
  once no link or pointer leads to it. `tidy` puts a list back in order.
- Every node of a list or tree has a name that you make up and a value, as in `a: 3`. Only the value is shown. The name stays the same when the
  value changes, so `l{b}` is always the same node.
- A label shows instead of the name of a structure, a pointer or a graph's node, and in small text above any other node. Give one to a new node
  where it is made. Labels cannot change.
- A tree is listed level by level, with `_` for a missing child.
- The nodes of a hash table go by their keys, which may also be numbers or text in quotes, as in `h{7}`. A key without a value, as in
  `[0: {6}]`, shows only the key.
- Work the algorithm out first. koreograf draws what you write, and does not check that it is right.

## Drawings that explain well

- Give each step one idea. Its caption says why, in a few plain words: "15 is in the way, so try the next cell".
- Use 3 to 7 parts and 4 to 8 steps, unless the person wants more. Leave out what the explanation does not need.
- Highlight what the caption talks about. Mark what should be remembered. Keep `red` for what goes wrong.

When someone describes a system out loud, draw a first version early, from what is clear, and say what you left out. When they correct
it, change only those lines and draw again, so that names and places stay the same. If something important is unclear, ask one short question.

For anything more, every action is shown beside its drawing in the [cheat sheet][v5M].

## When something is wrong

Most problems are in the notation, and you can fix them. Some are bugs in koreograf, and a good report gets those fixed. Whoever fixes it will
have only what you write: not this conversation, the page or the person. Work through all of these steps before you report anything.

### 1. Rule out an old copy

A browser can pair a new page with an old koreograf for about 10 minutes after an update. Then correct notation, even a starter, gives errors.
Run this in the page, reload it, and draw again:

```js
await fetch("playground/koreograf.wasm", { cache: "reload" }).then((r) => r.status)
```

If you cannot run JavaScript, try a private window.

### 2. Decide what kind of problem it is

| What you see | What it usually is |
|---|---|
| Errors with a line and column | A mistake in the notation. Fix it. It is a bug only if a rule here or in the [cheat sheet][v5M] says that your notation is right, or if the message points to the wrong place or gives advice that does not work |
| "koreograf failed on this file: ..." | Always a bug, whatever the notation says |
| "koreograf could not load" | The connection, or a browser that blocks something. A bug if it still happens after a reload, on a connection that works |
| "This is too big to draw here" | A limit: drawing took over 5 seconds, or the SVG is over 2 MB. A bug if the notation is small |
| It draws, but shows the wrong thing | Often the notation. Read it one action at a time, and compare each step with what you see. A bug if they differ |
| It draws the right thing, but looks wrong | Often a bug: something overlaps, is cut off, is missing, jumps, or points to the wrong place |
| The buttons or the slider misbehave | A bug |

If the person only says that it looks wrong, ask what they see and in which step. They may just want another arrangement, color or
caption, which is a change to the notation and not a bug. Then see it for yourself. If you cannot, say so in the report.

Check the [known limits][z1p] too. Do not report those as bugs.

### 3. Make it as small as you can

1. Keep the whole notation that went wrong, exactly as it was.
2. In a copy, take out one thing at a time, such as a step, a part, a line, a label or a title, and draw again after each. If the problem
   stays, leave that thing out. If it goes away, put it back. Go on until nothing more can go.
3. Shorten names and text the same way, but only while the problem stays. The length of a text can be the cause.
4. Draw the small one twice more, to see whether it happens every time.
5. Change one thing that should not matter, such as the order of two lines or a longer name, and note whether the problem stays. What makes
   it come and go is the best clue there is.

### 4. Collect the facts

Draw the small notation, then run this with the number of the step that is wrong. Step 0 is the drawing before the first step. It stops
the drawing at that step, and returns the version, the browser, any errors, and where each visible text is, as `[text, x, y, width, height]`.
Press Draw afterwards to play it again:

```js
await (async (step) => {
  const wasm = await fetch("playground/koreograf.wasm", { method: "HEAD" });
  const prefers = (query) => matchMedia(`(prefers-${query})`).matches;
  const facts = {
    published: wasm.headers.get("last-modified"),
    page: location.origin + location.pathname, // without any steps in the address
    browser: navigator.userAgent,
    window: [innerWidth, innerHeight, devicePixelRatio],
    dark: prefers("color-scheme: dark"),
    reducedMotion: prefers("reduced-motion: reduce"),
    errors: document.getElementById("error").innerText,
  };
  const page = document.querySelector("#drawing object")?.contentDocument;
  const svg = page?.documentElement;
  if (svg?.dataset.settle) {
    const times = svg.dataset.settle.split(" ").map(Number);
    svg.pauseAnimations();
    svg.setCurrentTime(times[step]);
    await new Promise((done) => setTimeout(done, 200));
    const box = svg.getBoundingClientRect(), scale = svg.viewBox.baseVal.width / box.width;
    const visible = (el) => !el || el === svg || (Number(page.defaultView.getComputedStyle(el).opacity) > 0.05 && visible(el.parentElement));
    facts.drawing = { size: svg.getAttribute("viewBox"), step, steps: times.length - 1, seconds: times[step] };
    facts.text = [...svg.querySelectorAll("text")].filter(visible).map((el) => {
      const r = el.getBoundingClientRect();
      return [el.textContent, r.x - box.x, r.y - box.y, r.width, r.height].map((v) => (typeof v === "number" ? Math.round(v * scale) : v));
    });
  }
  return Object.entries(facts).map(([name, fact]) =>
    `${name}: ${name === "text" ? fact.map((t) => "\n  " + JSON.stringify(t)).join("") : JSON.stringify(fact)}`).join("\n");
})(1)
```

Then find out, and write down:

- **Where it shows.** Every step, or only some? While it rests, or only while things move? In light and dark mode? If you can, try another browser.
- **What exactly is wrong.** Name the things as the notation does, and measure: "the label `TLS` covers the left 20 units of the box `DB`", not
  "it overlaps". For something that moves, say where it starts, where it goes, and where it should go.
- **What you expected, and why.** Quote the rule from this skill or the cheat sheet, with its heading. If no rule says so, say that it is your judgement.
- **A screenshot** of that step, if you can attach one. Describe it in words as well, since the reader may not see it.
- **The browser's console**, if it shows errors.
- For buttons or the slider: every click or key in order, starting from a fresh drawing, with what happened after each.
- For something slow: how many parts, lines and steps there are, and how many seconds it took.

### 5. Look for the same report

Search the [existing issues][R1k], closed ones too, for the error's own words and for the names of
the actions involved. If it is there, add what is new as a comment instead: a smaller example, another browser, or what makes it come and go.

### 6. Write it

One problem in each report. The title says what goes wrong and when, such as "Label of a two-way line covers the box below it when the box has a long
name", not "Drawing looks wrong". Use every heading, and write "not checked" where you did not check. Never guess: say what you saw,
and keep what you think the cause is apart from it.

~~~markdown
## What goes wrong
One or two sentences, with the step and the things involved.

## Smallest notation that shows it
```text
(whole, starting with the mode, so that it can be pasted and drawn)
```

## Steps to see it
1. Paste it into the playground and press Draw.
2. Go to step N, "its caption".

## What happens
The exact error text, or what is drawn where, with measurements.

## What should happen
And the rule that says so, quoted, with its heading. Or: my own judgement.

## What makes it come and go
What was taken out or changed, and whether the problem stayed. How many tries out of how many showed it.

## Where it shows
Steps: ... / At rest or moving: ... / Light and dark: ... / Other browsers: ...

## Facts
The output of the script.

## The original notation
Whole, if it differs from the smallest, or "private" if the person does not want it shared.

## Possible cause
Only if you have one, marked as a guess.

Written by an AI (its name) for a person who agreed to it.
~~~

Then read it as someone who has seen none of this. Could they paste the notation, see the problem, know when it is fixed, and turn it into a test?
If not, add what is missing. Draw the notation from the report once more, copied from the report itself.

### 7. Ask, then submit

**The report is public, and anyone can read it.** Take out names, addresses, keys, and anything about the person or their work. Notation often describes a
private system, so rename its parts, `A` and `B` if possible, and check that the problem still shows. Then show the person the title and the whole text,
say that it will be public in [koreograf's issues][U4r], and wait for a clear yes. Do not open a link that has the report in it
before that, since opening it already sends the text.

Submit it in the first of these ways that you have:

1. A GitHub tool, or the command line: `gh issue create --repo jwarner112/koreograf --title "..." --body-file report.md`.
2. The browser, if the person is already signed in to GitHub: open [a new issue][t3S], and fill in the title and text. Never
   sign in for them or create an account.
3. Give the person the title and text, with that link, so that they can post it.

Afterwards, give the person the link to the report. If you could not attach the screenshot, ask them to add it.

### 8. Still give them a drawing

Say plainly what is wrong and that it has been reported, if it has. Then work round it: another layout, shorter text, or one step split in two. Use what
you learned about what makes it come and go. Say what you changed, and do not present a drawing that you know is wrong as if it were right.

<!-- Links -->

[s3d]: #when-something-is-wrong
[xD1]: https://jwarner112.github.io/koreograf/playground.html
[v5M]: https://jwarner112.github.io/koreograf/cheat-sheet.html
[z1p]: https://github.com/jwarner112/koreograf/blob/main/docs/progress.md#known-limits
[R1k]: https://github.com/jwarner112/koreograf/issues?q=is%3Aissue
[U4r]: https://github.com/jwarner112/koreograf/issues
[t3S]: https://github.com/jwarner112/koreograf/issues/new
