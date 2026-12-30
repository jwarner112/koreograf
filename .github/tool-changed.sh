#!/bin/sh
# Prints true if anything that the koreograf command is compiled from has changed since the last version before this commit,
# and false if not. Go itself says which files those are, so there is no list to keep up to date. Tests do not count.
#
# It compares with the last version, and not with the last push, so that a change still gets out if its own run failed.
set -e
cd "$(dirname "$0")/.."
# From the parent, because a second try may find that this commit already has its tag.
if ! last=$(git describe --tags --abbrev=0 --match 'v[0-9]*' HEAD^ 2> /dev/null); then
	echo "There is no version yet." >&2
	echo true
	exit
fi
root=$(go list -m -f '{{.Dir}}')
# Whole folders of Go files, so that a deleted one counts, and those for other systems.
files=$(go list -deps -f '{{if and .Module .Module.Main}}{{$dir := .Dir}}{{$dir}}/*.go{{range .EmbedFiles}}
{{$dir}}/{{.}}{{end}}{{end}}' ./cmd/koreograf)
set -f
set -- go.mod go.sum ':(exclude)*_test.go'
IFS='
'
for file in $files; do
	set -- "$@" ":(glob)${file#"$root"/}"
done
changed=$(git diff --name-only "$last" HEAD -- "$@")
if [ -n "$changed" ]; then
	printf 'Changed since %s:\n%s\n' "$last" "$changed" >&2
	echo true
else
	echo "Nothing in the command has changed since $last." >&2
	echo false
fi
