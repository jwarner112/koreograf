#!/bin/sh
# Builds the compiler for the playground page in docs/guide, and copies in its editor, CodeMirror.
# Needs npm. Git ignores everything this makes.
set -e
cd "$(dirname "$0")/../.."
out=docs/guide/playground
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/koreograf.wasm" ./cmd/playground
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
chmod 644 "$out/wasm_exec.js"

# Each package is one JavaScript module, which the import map in playground.html finds by name.
npm ci --prefix cmd/playground --ignore-scripts --no-audit --no-fund --silent
node cmd/playground/copy-editor.mjs
