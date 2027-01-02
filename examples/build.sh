#!/bin/sh
# Rebuilds every example SVG and checks each recorded algorithm against its
# hand-written steps. An example's folder and .kgf file have the same name, and
# main.go beside them records it in Go. Also rebuilds the drawings in the guides, and
# what the website's Examples page needs.
set -e
cd "$(dirname "$0")/.."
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
