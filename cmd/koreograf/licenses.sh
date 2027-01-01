#!/bin/sh
# Collects the licenses that "koreograf licenses" prints, because Go can only embed files from the command's own folder.
# koreograf-lib.txt is written by hand, and explains the exceptions: change it with them. build.sh runs this. After adding a library, add it here and in licenses.go: a test fails until then.
set -e
cd "$(dirname "$0")/../.."
out=cmd/koreograf/licenses
mkdir -p "$out"
# The exceptions to the GPL are only in the README, where they are its last section.
{
	sed '1,/^## License$/d' README.md | sed '1{/^$/d;}'
	printf '\n---\n\n'
	cat LICENSE
} > "$out/koreograf-bin.txt"
sed -n '/^### Exception for generated SVGs$/,/^### Exception for programs/p' README.md | sed '$d' | sed '$d' > "$out/generated-svgs.txt"
cat "$(go env GOROOT)/LICENSE" > "$out/golang.txt"
go mod download github.com/urfave/cli/v3 # or it has no folder yet on a new machine, such as GitHub's
cat "$(go list -m -f '{{.Dir}}' github.com/urfave/cli/v3)/LICENSE" > "$out/urfave-cli.txt"
