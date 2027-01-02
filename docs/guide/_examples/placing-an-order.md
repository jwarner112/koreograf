---
title: Placing an order
section: Systems
order: 10
---
Saves an order and answers the customer before the receipt is emailed. A queue keeps the slow part apart, so the order is safe when the email provider is down.

```kgf
system "Placing an order"

User: person
API "Order API": service
DB "Postgres": database
Jobs: queue
Worker: service
Email "Email provider": service

User <-> API
API <-> DB
API -> Jobs
Jobs -> Worker
Worker <-> Email

step "A customer places an order" { send "POST /orders" from User to API }

step "The API saves it" { send "INSERT" from API to DB }

step "Once it is saved, the receipt can wait in a queue" {
  send "ok" from DB to API
  send "receipt" from API to Jobs
}

step "The customer is not kept waiting for the email" {
  send "201 Created" from API to User
  send "receipt" from Jobs to Worker
}

step "The email provider is down" { mark Email red; send "receipt" from Worker to Email }

step "The order is safe, and the receipt can be retried" {
  mark DB
  send "503" from Email to Worker
}
```
