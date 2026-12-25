#!/bin/sh
# Builds the compiler for the playground page in docs/guide, and copies in its editor, CodeMirror.
# Needs npm. Git ignores everything this makes. The main build.sh runs this.
set -e
cd "$(dirname "$0")/../.."
out=docs/guide/playground
command -v npm > /dev/null || { echo "the playground needs npm: install Node.js" >&2; exit 1; }
GOOS=js GOARCH=wasm go vet ./cmd/playground
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "$out/koreograf.wasm" ./cmd/playground
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" "$out/wasm_exec.js"
chmod 644 "$out/wasm_exec.js"

# Each package is one JavaScript module, which the import map in playground.html finds by name.
# npm notes what it installed, so install again only once the lock file is newer than that.
installed=cmd/playground/node_modules/.package-lock.json
if [ ! -f "$installed" ] || [ cmd/playground/package-lock.json -nt "$installed" ]; then
	npm ci --prefix cmd/playground --ignore-scripts --no-audit --no-fund --silent
fi
node cmd/playground/copy-editor.mjs
