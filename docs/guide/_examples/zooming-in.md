---
title: Looking up a price
section: Systems
order: 50
---
Starts with a whole system, then looks closer: first at how its API decides, then at the hash table inside its cache.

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
step "The database is not asked at all" { send "30" from API to Shop }

---

flowchart "Inside the price API"

Ask "Price wanted": terminal
Cached "In the cache?": decision
Query "Ask the database": process
Reply "Send the price": terminal

Ask -> Cached
Cached -> Query: "no"
Cached -> Reply: "yes"
Query -> Reply

scenario "A price that it knows"
step "Someone wants a price" { visit Ask }
step "The API looks in its cache first" { visit Cached }
step "The price is there" { visit Reply }

scenario "A price that is new"
step "Someone wants another price" { visit Ask }
step "This one is not in the cache" { visit Cached }
step "So the database has to find it" { visit Query }
step "Only then is there a price to send" { visit Reply }

---

algorithm "Inside the cache"

prices: hash[3] = [0: {"fig": 45}, 1: {"plum": 20, "pear": 30}]
p: pointer at _

step "The key pear belongs in bucket 1" { highlight prices[1] }
step "The first key there is plum, so go on" { point p at prices{"plum"} }
step "The next one is pear" { point p at prices{"pear"}; mark prices{"pear"} }
```
