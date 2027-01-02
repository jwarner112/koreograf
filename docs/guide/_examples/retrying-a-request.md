---
title: Retrying a request
section: Flowcharts
order: 20
---
Decides whether to send a failed request again. A busy server is worth another try, a mistake in the request is not, and three tries are enough.

```kgf
flowchart "Retrying a request"

Send "Send the request": process
Worked "Did it work?": decision
Done "Use the answer": terminal
Worth "Could a retry help?": decision
Many "Third try?": decision
Wait "Wait, longer each time": process
Fail "Report the error": terminal

Send -> Worked
Worked -> Done: "yes"
Worked -> Worth: "no"
Worth -> Many: "yes"
Worth -> Fail: "no"
Many -> Wait: "no"
Many -> Fail: "yes"
Wait -> Send

scenario "The server is busy for a moment"

step "Send the request" { visit Send }

step "The server says it is too busy" { visit Worked }

step "It may not be busy for long, so a retry could help" { visit Worth }

step "This was only the first try" { visit Many }

step "Wait, so that the server can catch up" { visit Wait }

step "Try again" { visit Send }

step "Now it works" { visit Worked }

step "One retry was enough" { visit Done }

scenario "The request has a mistake in it"

step "Send the request" { visit Send }

step "The server says that it makes no sense" { visit Worked }

step "It would say the same again, so a retry cannot help" { visit Worth }

step "Report it at once, without waiting" { visit Fail }

scenario "The server stays down"

step "Two tries have failed, so this is the third" { visit Send }

step "Still no answer" { visit Worked }

step "The server might come back" { visit Worth }

step "But three tries are enough" { visit Many }

step "Give up, so that nobody waits for ever" { visit Fail }
```
