#!/bin/sh
# Rebuilds every example SVG and checks each recorded algorithm against its
# hand-written steps. A Go example is named like its .kgf file, without hyphens.
set -e
cd "$(dirname "$0")/.."
for steps in examples/*.kgf; do
	name=$(basename "$steps" .kgf)
	go run ./cmd/koreograf -o "examples/$name.svg" "$steps"
	program=examples/$(echo "$name" | tr -d -)
	if [ -f "$program/main.go" ]; then
		go run "./$program" -o "examples/$name-recorded.svg" -check "$steps"
	fi
done
