---
title: Checking who is asking
section: Systems
order: 30
---
Checks a customer's token at the gateway, so that the services behind it do not have to. A good token becomes a customer, and an old one gets no further.

```kgf
system "Checking who is asking"

User "Customer": person
Gateway: service
Auth "Sign-in service": service
API "Order API": service

Request "POST /orders": message {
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
Gateway <-> Auth
Gateway <-> API

scenario "The token is good"

step "An order comes with a token that says who sent it" {
  send Request from User to Gateway
  inspect Request via Lens
  highlight Request.headers.Authorization
}

step "The gateway asks whose token it is" { send "Bearer abc" from Gateway to Auth }

step "It belongs to customer 7" { send "customer 7" from Auth to Gateway }

step "The gateway swaps the token for the customer" {
  set Request.headers.Authorization = "customer 7"
  highlight Gateway, Request.headers.Authorization
}

step "So the API never sees the token" { send Request from Gateway to API }

step "It knows who is asking, and only has to read the order" { highlight API, Request.body }

step "The customer hears that it worked" {
  close Lens
  send "201 Created" from API to Gateway
  send "201 Created" from Gateway to User
}

scenario "The token has expired"

step "The same order comes a day later" {
  send Request from User to Gateway
  inspect Request via Lens
  highlight Request.headers.Authorization
}

step "The gateway asks whose token it is" { send "Bearer abc" from Gateway to Auth }

step "It is too old to trust" {
  send "expired" from Auth to Gateway
  mark Request.headers.Authorization red
}

step "The customer has to sign in again, and the API is never bothered" {
  close Lens
  send "401 Unauthorized" from Gateway to User
}
```
