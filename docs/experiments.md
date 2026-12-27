# Experiments

Drawings made to find out what the notation can and cannot do. They are not examples: nothing builds or tests them.

## Two kinds of system, 2026-12-25

The user wanted to test how flexible koreograf is by naming kinds of systems for Claude to draw, and perhaps to add those that
work well as examples. Two have been drawn so far, with the notation as it stood and no changes to the code. Each was
looked at in the built-in browser only.

| Prompt | Result |
| --- | --- |
| The lifecycle of a payment as a deterministic finite automaton, without animation | Readable, but a line runs through one label |
| "Build Twitter", as in a system design interview | Works well: 12 parts, 19 steps, 73 seconds, no crossing lines |

### What strained

Seen in the payment:

- **Labels on opposite lines collide.** With `A -> B: "x"` and `B -> A: "y"`, the labels overlap when one part is above the
  other. Side by side, one label sits on the other line. Moving the parts further apart did not help. This is the one plain
  drawing fault found, and would affect other systems too.
- There is no sign for a start state or an accepting state. Purple and teal marks stood in for them, explained in the title.
- Every state has to be declared as a `service`.
- `system` refuses a line from a part to itself, which automata often need. This one did not.
- The progress bar runs even when there are no steps.
- An `algorithm` graph was tried first. Its columns do not widen for labels on edges, so "authorize" was cut off.

Seen in Twitter:

- **The layout was placed by hand**, with `layout at` and coordinates planned so that no lines crossed. The automatic layout was
  not tried, so how well it copes with 12 parts is still unknown. It matters for dictating a system to an AI.
- **Each hop needs its own step**, which makes a long drawing. One message travelling along several lines in one step would
  shorten it.
- Nothing separates the posting path from the reading path, or our own services from the CDN. Groups would.
- Fan-out to many looks like any other message: "42, 500 times" is text in one bubble.

### Suggestions, none agreed

- Fix the colliding labels before making the payment an example.
- Twitter could become an example as it is, or as two shorter ones, for posting and for reading.
- Start states, accepting states and lines from a part to itself could go in `flowchart`, or in a mode of their own.
- Try the automatic layout on Twitter.

### The payment

```text
system "Lifecycle of a payment (purple: start, teal: accepting)"

Created: service
Authorized: service
Captured: service
Settled: service
Disputed: service
Declined: service
Voided: service
Refunded: service
ChargedBack: service "Charged back"

Created -> Authorized: "authorize"
Created -> Declined: "decline"
Authorized -> Captured: "capture"
Authorized -> Voided: "void"
Captured -> Settled: "settle"
Settled -> Refunded: "refund"
Settled -> Disputed: "dispute"
Disputed -> Settled: "win"
Disputed -> ChargedBack: "lose"

layout map {
  Created Authorized Captured Settled Disputed
  Declined Voided . Refunded ChargedBack
}
mark Created purple
mark Settled, Declined, Voided, Refunded, ChargedBack teal
```

### Twitter

```text
system "Designing Twitter"

User: person
CDN: service
Media: database "Media storage"
Gateway: service "API gateway"
Search: service "Search index"
Tweets: service "Tweet service"
Timelines: service "Timeline service"
Events: queue "New tweets"
TweetDB: database "Tweets"
Fanout: service "Fan-out workers"
Cache: database "Timeline cache"
Follows: database "Follows"

User <-> CDN
User -> Media
CDN <-> Media
User <-> Gateway
Gateway <-> Search
Gateway <-> Tweets
Gateway <-> Timelines
Tweets <-> TweetDB
Tweets -> Events
Events -> Search
Events -> Fanout
Fanout <-> Follows
Fanout -> Cache
Timelines <-> Cache
Timelines <-> Follows
Timelines <-> TweetDB

layout at [
  User: 1 0, CDN: 2 0, Media: 3 1,
  Gateway: 1 1,
  Search: 0 2, Tweets: 1 2, Timelines: 3 2,
  Events: 0 3, TweetDB: 1 3,
  Fanout: 0 4, Cache: 2 4,
  Follows: 3 5
]

step "Posting: a photo goes straight to storage, past our services" { send "photo" from User to Media }
step "The tweet itself is tiny" { send "POST /tweets" from User to Gateway }
step "The gateway checks who is asking, then passes it on" { send "tweet" from Gateway to Tweets }
step "Save it first, so that it cannot be lost" { send "INSERT 42" from Tweets to TweetDB }
step "The author is done; everything else can wait in a queue" {
  send "201" from Tweets to Gateway
  send "42" from Tweets to Events
}
step "Search and timelines each read the queue at their own pace" {
  send "201" from Gateway to User
  send "42" from Events to Search
  send "42" from Events to Fanout
}
step "Who should see it?" { send "followers?" from Fanout to Follows }
step "An ordinary author has a few hundred" { send "500 users" from Follows to Fanout }
step "Fan-out on write: add its ID to every follower's timeline" { send "42, 500 times" from Fanout to Cache }
step "But a celebrity has 100 million followers" { mark from Fanout to Cache red }
step "So their tweets skip the fan-out, and are merged in on reading" {
  unmark from Fanout to Cache
  highlight Timelines, TweetDB, Follows
}
step "Reading is far more common than posting, so it must be fast" { send "GET /home" from User to Gateway }
step "The gateway passes it on" { send "home" from Gateway to Timelines }
step "Most of the timeline is ready; only celebrities are missing" {
  send "timeline?" from Timelines to Cache
  send "celebrities?" from Timelines to Follows
}
step "Both answer with IDs" {
  send "tweet IDs" from Cache to Timelines
  send "@star" from Follows to Timelines
}
step "Fetch those tweets, and the latest from each celebrity" { send "IDs, @star" from Timelines to TweetDB }
step "Merge them, newest first" { send "tweets" from TweetDB to Timelines }
step "The timeline goes back" { send "timeline" from Timelines to Gateway }
step "Photos come from a CDN near the reader" {
  send "timeline" from Gateway to User
  send "photo" from CDN to User
}
```
