# I want to draw a system diagram

In this tutorial you draw a web service in the playground, and show what a cache does for it. It takes about 10 minutes, and there
is nothing to install.

## 1. Start with the starter

[Open the playground with the system diagram starter](https://jwarner112.github.io/koreograf/playground.html#system), or press **System diagram** beside "Get started" if
you are already there. Then press **Draw**.

```kgf
system "My first system"

User: person
API: service
DB: database

User <-> API
API <-> DB

step "Someone opens their profile" { send User->API "GET /profile" }
step "The API looks it up" { send API->DB "SELECT" }
```

![A person, a service and a database, joined by two lines. A message goes from the person to the API, then another from the API to the database.](draw-a-system-diagram/1-starter.svg)

- The first line says what kind of drawing this is, and gives it a title.
- Next come the parts. Each has a name and a shape: `person`, `service`, `database` or `queue`.
- `User <-> API` draws a line with an arrowhead at both ends. You never say where anything goes: koreograf arranges it.
- A `step` has a caption in quotes, then the actions that happen during it. `send` makes a message travel along a line.

The buttons below the drawing go back a step, play or pause, and go forward a step. You can also drag the bar.

## 2. Send the replies

To see changes as you make them, tick **Auto-render**. Otherwise, press **Draw** after each one.

Messages can go either way along a line. Add two steps at the end, so that the answer comes back:

```kgf
step "The database answers" { send DB->API "1 row" }
step "The profile appears" { send API->User "200 OK" }
```

![After the two messages go down, a reply travels back up from the database to the API, and another from there to the person.](draw-a-system-diagram/2-replies.svg)

If you leave out a line that a message needs, the playground marks the place and says what is missing, as in "no line joins API
and DB".

## 3. Add a cache

Asking the database every time is slow, so the API will keep copies in a cache. Replace everything with this:

```kgf
system "Loading a profile"

User: person
API: service "Profile API"
DB: database "Postgres"
Cache: database "Redis"

User <-> API
API <-> DB
API <-> Cache

step "Someone opens their profile" { send User->API "GET /profile" }
step "The API tries the cache first" { send API->Cache "GET" }
step "It is not there" { send Cache->API "miss" }
step "So the API asks the database" { send API->DB "SELECT" }
step "The database answers" { send DB->API "1 row" }
step "The API saves a copy, and replies" {
  send API->Cache "SET"
  send API->User "200 OK"
}
```

![The cache is now beside the database. The API asks it first, gets a miss, and then asks the database. At the end, one message goes to the cache while another goes to the person.](draw-a-system-diagram/3-cache.svg)

The text after a shape is shown instead of the name. In the last step, two messages travel at the same time. If one has to
wait for another, put it in a later step.

## 4. Show the cache working

Now the same person opens their profile again, and the cache has it. Add the steps for this second visit yourself. Two more
actions help to point things out:

- `highlight DB` lights up a part for one step.
- `mark Cache` colors a part until you `unmark` it. For another color, write `mark Cache red`.

Try it before opening the answer.

<details markdown="1">
<summary>Show the finished steps</summary>

```kgf
system "Loading a profile"

User: person
API: service "Profile API"
DB: database "Postgres"
Cache: database "Redis"

User <-> API
API <-> DB
API <-> Cache

step "Someone opens their profile" { send User->API "GET /profile" }
step "The API tries the cache first" { send API->Cache "GET" }
step "It is not there" { send Cache->API "miss" }
step "So the API asks the database" { send API->DB "SELECT" }
step "The database answers" { send DB->API "1 row" }
step "The API saves a copy, and replies" {
  send API->Cache "SET"
  send API->User "200 OK"
}
step "They open it again" { send User->API "GET /profile" }
step "The API tries the cache first" { send API->Cache "GET" }
step "This time it is there" {
  mark Cache
  send Cache->API "hit"
}
step "The database had nothing to do" {
  highlight DB
  send API->User "200 OK"
}
```

![The first request misses the cache and goes to the database. The second is answered by the cache, which is marked, while the database has nothing to do.](draw-a-system-diagram/4-finished.svg)

</details>

## Where to go next

- **Look inside.** [The cheat sheet](cheat-sheet.md#look-inside) shows how to open a window on what a message or a database holds.
- **Draw your own.** Replace the parts with those of a system you know, then tell the story of one request.
- **Keep it.** Press **Download SVG** to save the drawing. Copy your steps into a text file too, since the playground forgets
  them when you close it.
- **Draw another kind of thing:** [an algorithm](draw-an-algorithm.md) or [a flowchart](draw-a-flowchart.md).
