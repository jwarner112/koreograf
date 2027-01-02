---
title: Live prices
section: Systems
order: 40
---
Answers from memory while a feed streams in new prices. Copies saved every minute bring the memory back after a restart.

```kgf
system "Live prices"

User "Shopper": person
API "Price API": service
Feed "Price feed": service
Log "Saved prices": database

User <-> API
Feed ..>> API: "prices"
API <--> Log: "every minute"

step "Prices stream in all the time, and the API remembers the latest" {
  highlight from Feed to API, API
}

step "Someone asks for one" { send "lamp?" from User to API }

step "The API answers at once, without asking anyone" { send "19.99" from API to User }

step "Every minute, it also saves what it remembers" { send "42 prices" from API to Log }

step "Then the API restarts, and forgets everything" { mark API red }

step "It starts again from the prices it saved" { send "42 prices" from Log to API }

step "They may be a minute old, but the stream soon catches up" {
  unmark API
  highlight from Feed to API
}
```
