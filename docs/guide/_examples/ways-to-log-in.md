---
title: Two ways a login can go
section: Flowcharts
order: 20
---
Takes two paths through one flowchart: right first time, and wrong for the third time.

```kgf
# One flowchart, and two paths through it. Each scenario starts afresh.
flowchart "Logging in"

Start "Log in": terminal
Enter "Enter password": input
Check "Correct?": decision
Count "Count the attempt": process
Many "Third try?": decision
In "Logged in": terminal
Locked "Account locked": terminal

Start -> Enter
Enter -> Check
Check -> Count: "no"
Check -> In: "yes"
Count -> Many
Many -> Enter: "no"
Many -> Locked: "yes"

scenario "Right first time"
step "Someone wants to log in" { visit Start }
step "They type a password" { visit Enter }
step "Is it correct?" { visit Check }
step "Yes, so they are in" { visit In }

scenario "Wrong for the third time"
step "They have already tried twice" { visit Enter }
step "It is wrong again" { visit Check }
step "So the attempt is counted" { visit Count }
step "Was that the third?" { visit Many }
step "Yes, so the account is locked" { visit Locked }
```
