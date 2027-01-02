---
title: Ordering only once
section: Systems
order: 20
---
Sends the same order twice, after a connection drops, and still sells only one lamp. A key in the order tells the database that it has seen it before.

```kgf
system "Ordering only once"

User "Customer": person
API "Order API": service
DB "Orders": database { orders: 41 }

Order "POST /orders": message {
  item: "Lamp"
   key: "7f3a"
}

Lens: inspector

User <-> API
API <-> DB

step "The app gives each order a key of its own" {
  send Order from User to API
  inspect Order via Lens
  highlight Order.key
}

step "The API saves the order under that key" {
  send "INSERT 7f3a" from API to DB
  inspect DB via Lens
  set DB.orders = 42
  highlight DB.orders
}

step "The connection drops before the API can reply" {
  send "saved" from DB to API
  mark from User to API red
}

step "The app cannot tell if it worked, so it sends the same order again" {
  unmark from User to API
  send Order from User to API
  inspect Order via Lens
  highlight Order.key
}

step "The API tries to save it, as before" { send "INSERT 7f3a" from API to DB }

step "The key is taken, so there is no second lamp" {
  send "already saved" from DB to API
  inspect DB via Lens
  highlight DB.orders
}

step "The customer hears that it worked, and pays for one" {
  close Lens
  mark DB
  send "201 Created" from API to User
}
```
