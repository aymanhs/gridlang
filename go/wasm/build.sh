#!/bin/sh
# Build the browser bundle: gridlang.wasm + wasm_exec.js (next to index.html / worker.js).
set -e
cd "$(dirname "$0")"
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -ldflags='-s -w' -o gridlang.wasm ..
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" .
ls -la gridlang.wasm
