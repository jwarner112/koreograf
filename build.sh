#!/bin/sh
# Builds and checks everything: draws every example and guide again, builds the
# playground, and runs the tests. Run it after any change; publishing the guides
# runs it too.
# Needs Go and npm.
set -e
cd "$(dirname "$0")"

sh cmd/koreograf/licenses.sh # first, because the command contains them

# These two do not depend on each other. Wait for both, then fail if either did.
sh cmd/playground/build.sh &
playground=$!
examples=0
sh examples/build.sh || examples=$?
wait "$playground"
[ "$examples" = 0 ]

# After drawing, because a test looks for the guides' SVGs.
go vet ./...
go test ./...
node cmd/playground/check.mjs
node cmd/playground/check-suggest.mjs
node cmd/playground/check-highlight.mjs
