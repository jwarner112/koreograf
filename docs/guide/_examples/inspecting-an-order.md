---
title: What is inside an order
section: Systems
order: 20
---
Follows an order to the database, with a window that shows its contents, and the table's, as they change.

```kgf
system "What is inside an order"

User: person
API "Order API": service
DB "Postgres": database { table: "orders"; rows: 41 }
Order "POST /orders": message {
  item: "Lamp"
  quantity: 2
  status: "new"
}
Lens: inspector

User <-> API
API <-> DB

step "A customer places an order" { send Order from User to API; inspect Order via Lens }
step "The API accepts it" { set Order.status = "accepted"; highlight Order.status }
step "The same order goes to the database" { send Order from API to DB }
step "Now the table has one more row" { inspect DB via Lens; set DB.rows = 42; highlight DB.rows }
step "The customer hears that it worked" { close Lens; send "ok" from DB to API; send "201 Created" from API to User }
```
