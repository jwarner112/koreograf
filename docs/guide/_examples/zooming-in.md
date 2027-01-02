---
title: Looking up a price
section: Systems
order: 50
---
Explains a cache three times, each closer up: what it saves the system, how the API decides, and how a hash table finds the price.

```kgf
# Three documents in one drawing, each closer up than the last. They share nothing, not even a mode.
system "Looking up a price"

Shop: person
API "Price API": service
DB: database

layout map { Shop API DB }

Shop <-> API
API <-> DB

step "The shop asks for the price of a pear" { send "pear?" from Shop to API }

step "The API has to ask the database" { send "pear?" from API to DB }

step "It keeps a copy of the answer" { send "30" from DB to API }

step "The shop gets its price" { send "30" from API to Shop }

step "Later, the shop asks again" { send "pear?" from Shop to API }

step "This time, the database is not asked at all" { send "30" from API to Shop }

---

flowchart "Inside the price API"

Ask "Price wanted": terminal
Cached "In the cache?": decision
Query "Ask the database": process
Save "Keep a copy": process
Reply "Send the price": terminal

Ask -> Cached
Cached -> Query: "no"
Cached -> Reply: "yes"
Query -> Save
Save -> Reply

scenario "The first time"

step "Someone wants a price" { visit Ask }

step "The API looks in its cache first" { visit Cached }

step "The price is not there, so the database has to find it" { visit Query }

step "A copy goes in the cache, for the next time" { visit Save }

step "Only then is there a price to send" { visit Reply }

scenario "The next time"

step "Someone wants the same price" { visit Ask }

step "The API looks in its cache first" { visit Cached }

step "The price is there, which saves two steps" { visit Reply }

---

algorithm "Inside the cache"

prices: hash[3] = [0: {"fig": 45}, 1: {"plum": 20, "pear": 30}]
p: pointer at _

step "The key pear belongs in bucket 1" { highlight prices[1] }

step "The first key there is plum, so go on" { point p at prices{"plum"} }

step "The next one is pear, with its price" { point p at prices{"pear"}; mark prices{"pear"} }
```
