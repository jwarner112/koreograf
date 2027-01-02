#!/bin/sh
# Rebuilds every example SVG and checks each recorded algorithm against its
# hand-written steps. An example's folder and .kgf file have the same name, and
# main.go beside them records it in Go. Also rebuilds the drawings in the guides, and
# what the website's Examples page needs.
set -e
cd "$(dirname "$0")/.."
# The notation has to be in the one style. This names the files that are not.
set --
for steps in examples/*/*.kgf docs/guide/*/*.kgf; do
	set -- "$@" --in "$steps"
done
if ! go run ./cmd/koreograf format -l "$@"; then
	echo "Rewrite these with: go run ./cmd/koreograf format --in file.kgf --out file.kgf" >&2
	exit 1
fi
for dir in examples/*/; do
	name=$(basename "$dir")
	example=examples/$name/$name
	go run ./cmd/koreograf draw --in "$example.kgf" --out "$example.svg"
	if [ -f "examples/$name/main.go" ]; then
		go run "./examples/$name" -o "$example-recorded.svg" -check "$example.kgf"
	fi
done
for steps in docs/guide/*/*.kgf; do
	go run ./cmd/koreograf draw --in "$steps" --out "${steps%.kgf}.svg"
done
go run ./cmd/siteexamples
