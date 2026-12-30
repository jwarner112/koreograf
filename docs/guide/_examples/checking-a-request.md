---
title: Checking a request
section: Systems
order: 30
---
Follows a request through a gateway, which reads only the headers, to an API that reads the body.

```kgf
system "Checking a request"

User: person
Gateway: service
API "Order API": service
Request "POST /orders": message {
  params { notify: "email" }
  headers {
    Authorization: "Bearer abc"
    "Content-Type": "application/json"
  }
  body {
    item: "Lamp"
    quantity: 2
  }
}
Lens: inspector

User <-> Gateway
Gateway <-> API

step "A customer places an order" { send Request from User to Gateway; inspect Request via Lens }
step "The gateway looks only at the headers" { highlight Gateway, Request.headers }
step "It swaps the token for the customer it belongs to" {
  set Request.headers.Authorization = "customer 7"
  highlight Request.headers.Authorization
}
step "Then it passes the request on" { send Request from Gateway to API }
step "The API reads the body" { highlight API, Request.body }
step "The customer hears that it worked" {
  close Lens
  send "201 Created" from API to Gateway
  send "201 Created" from Gateway to User
}
```
