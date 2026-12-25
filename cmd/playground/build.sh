#!/bin/sh
# Builds the compiler for the playground page in docs/guide. Git ignores both files.
set -e
cd "$(dirname "$0")/../.."
out=docs/guide/playground
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/koreograf.wasm" ./cmd/playground
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
chmod 644 "$out/wasm_exec.js"
