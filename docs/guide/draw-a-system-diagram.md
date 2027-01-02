# I want to draw a system diagram

In this tutorial you follow a request through a web service in the playground, look inside its messages, and show what a cache
does for it. It takes about 10 minutes, and there is nothing to install.

## 1. Start with the starter

[Open the playground with the system diagram starter][3en], or press **System diagram** beside "Get started" if
you are already there. Then press **Draw**.

```kgf
system "Loading a profile"

# The parts
User: person
API: service
DB: database
Cache: database

# Messages with something inside
Request "GET /profile": message {
  params { fields: "name, plan" }
  headers {
        Authorization: "Bearer abc"
    "Accept-Language": "en"
  }
}

Record "1 row": message {
  name: "Ada"
  plan: "free"
}

Reply "200 OK": message {
  headers {
     "Content-Type": "application/json"
    "Cache-Control": "max-age=60"
  }
  body {
    name: "Ada"
    plan: "free"
  }
}

# A window to look inside them
Lens: inspector

# The lines between the parts
User <-> API
API <-> DB
API -> Cache

# Each step has a caption, then what happens
step "Someone opens their profile" {
  send Request from User to API
  inspect Request via Lens
}

# A simple message is only a label
step "The API looks it up" { send "SELECT" from API to DB }

step "The database finds the record" {
  send Record from DB to API
  inspect Record via Lens
}

step "The API saves a copy, and replies" {
  send "response" from API to Cache
  send Reply from API to User
  inspect Reply via Lens
}
```

![A person, an API, a database and a cache, joined by lines. A request travels to the API while a window lists what is in it. The API asks the database, and the window changes to the record that comes back. Then one message goes to the cache while the reply goes to the person, and the window shows its headers and body.](draw-a-system-diagram/1-starter.svg)

- The first line says what kind of drawing this is, and gives it a title.
- Next come the parts. Each has a name and a shape: `person`, `service`, `database` or `queue`.
- `Request`, `Record` and `Reply` are messages with something inside. Each has a label in quotes after its name, and properties in braces.
- `params`, `headers` and `body` are sections, which group properties. You choose their names, and they have no colon.
- A property's name goes in quotes if it is not a single word, as in `"Content-Type"`.
- `Lens` is an inspector, a window that shows what is inside a part or a message.
- `User <-> API` draws a line with an arrowhead at both ends, and `API -> Cache` with one. You never say where anything goes:
  koreograf arranges it.
- `#` starts a comment, which is only for people reading the steps.
- A `step` has a caption in quotes, then the actions that happen during it. They animate together, so in the last step two
  messages travel at the same time.

`send` makes a message travel along a line. If all it needs is a label, write that in quotes, as in
`send "response" from API to Cache`. Declare a message only to look inside it, change it or send it again.

`inspect Request via Lens` opens the window. It stays open until you point it at something else, as the third step does, or
close it with `close Lens`.

The buttons below the drawing go back a step, play or pause, and go forward a step. You can also drag the bar.

## 2. Change what a message holds

To see changes as you make them, tick **Auto-render**. Otherwise, press **Draw** after each one.

Give the record one more property, so that it reads:

```kgf
Record "1 row": message {
    name: "Ada"
    plan: "free"
  visits: 41
}
```

Then add a step before the last one. `set` changes a property, and `highlight` lights it up for one step:

```kgf
step "The API counts the visit" {
  set Record.visits = 42
  highlight Record.visits
}
```

![After the record arrives, the visits in the window change from 41 to 42 and light up.](draw-a-system-diagram/2-change.svg)

If you misspell a name or leave out a line that a message needs, the playground marks the place and says what is wrong, as in
"no line joins API and DB".

## 3. Show the cache working

Now the same person opens their profile again, and the cache has it. Messages will come back from the cache too, so first
change its line to `API <-> Cache`.

Then add the steps for this second visit yourself. You can send `Request` and `Record` again, and two more actions help to point
things out:

- `highlight DB` lights up a part for one step.
- `mark Cache` colors a part until you `unmark` it. For another color, write `mark Cache red`.

Try it before opening the answer.

<details markdown="1">
<summary>Show the finished steps</summary>

```kgf
system "Loading a profile"

# The parts
User: person
API: service
DB: database
Cache: database

# Messages with something inside
Request "GET /profile": message {
  params { fields: "name, plan" }
  headers {
        Authorization: "Bearer abc"
    "Accept-Language": "en"
  }
}

Record "1 row": message {
    name: "Ada"
    plan: "free"
  visits: 41
}

Reply "200 OK": message {
  headers {
     "Content-Type": "application/json"
    "Cache-Control": "max-age=60"
  }
  body {
    name: "Ada"
    plan: "free"
  }
}

# A window to look inside them
Lens: inspector

# The lines between the parts
User <-> API
API <-> DB
API <-> Cache

# Each step has a caption, then what happens
step "Someone opens their profile" {
  send Request from User to API
  inspect Request via Lens
}

# A simple message is only a label
step "The API looks it up" { send "SELECT" from API to DB }

step "The database finds the record" {
  send Record from DB to API
  inspect Record via Lens
}

step "The API counts the visit" {
  set Record.visits = 42
  highlight Record.visits
}

step "The API saves a copy, and replies" {
  send "response" from API to Cache
  send Reply from API to User
  inspect Reply via Lens
}

step "They open it again" {
  send Request from User to API
  inspect Request via Lens
}

step "The API tries the cache first" { send "GET" from API to Cache }

step "This time it is there" {
  mark Cache
  send Record from Cache to API
  inspect Record via Lens
}

step "The database had nothing to do" {
  close Lens
  highlight DB
  send Reply from API to User
}
```

![The first request goes to the database, and a copy of the record is saved. The second is answered by the cache, which is marked, while the database has nothing to do.](draw-a-system-diagram/3-finished.svg)

</details>

## Where to go next

- **Look inside other things.** [The cheat sheet][W6t] shows an inspector on a database, which can have
  properties too.
- **Draw your own.** Replace the parts with those of a system you know, then tell the story of one request.
- **Keep it.** Press **Download SVG** to save the drawing. The playground forgets your steps when you
  close it, so press **Share** too, and keep the link: it opens with your steps.
- **Draw another kind of thing:** [an algorithm][r8Y] or [a flowchart][N5g].
- **See more:** browse [the system examples][8eZ], and open any of them in the playground.

<!-- Links -->

[3en]: https://jwarner112.github.io/koreograf/playground.html#system
[W6t]: cheat-sheet.md#look-inside
[r8Y]: draw-an-algorithm.md
[N5g]: draw-a-flowchart.md
[8eZ]: https://jwarner112.github.io/koreograf/examples.html#systems
