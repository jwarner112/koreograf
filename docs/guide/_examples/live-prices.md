---
title: Live prices
section: Systems
order: 40
---
Shows a steady stream of prices into an API, which can then answer at once. Now and then it saves them to a log.

```kgf
system "Live prices"

App: person
API: service
Feed "Price feed": service
Log "Price log": database

App <-> API
Feed ..>> API: "prices"
API --> Log: "every minute"

step "Prices stream in all the time" { highlight from Feed to API }
step "Now and then, they are saved" { send "42 prices" from API to Log }
step "Someone asks for one" { send "GET /price/lamp" from App to API }
step "The API already has the latest" { send from API to App "200 OK, 19.99, a second old" }
```
