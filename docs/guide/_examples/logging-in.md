---
title: Logging in
section: Flowcharts
order: 10
---
Follows someone who gets their password wrong, goes round to try again, and gets in.

```kgf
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

step "Someone wants to log in" { visit Start }

step "They type a password" { visit Enter }

step "It is wrong" { visit Check }

step "So the attempt is counted" { visit Count }

step "Was that the third?" { visit Many }

step "No, so they may try again" { visit Enter }

step "This time it is right" { visit Check }

step "They are in" { visit In }
```
