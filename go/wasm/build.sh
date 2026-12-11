#!/bin/sh
# Build the browser bundle into ../../js/: gridlang.wasm + wasm_exec.js + gridlang.wasm.stamp.
# All three are committed (Pages serves them); the pre-commit hook (.githooks/pre-commit) refuses a commit whose
# wasm was not built from the Go sources being committed.
set -e
cd "$(dirname "$0")"
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -ldflags='-s -w' -o ../../js/gridlang.wasm ..
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ../../js/wasm_exec.js
printf 'src %s\nwasm %s\n' "$(./srchash.sh)" "$(sha256sum ../../js/gridlang.wasm | cut -d' ' -f1)" > ../../js/gridlang.wasm.stamp
ls -la ../../js/gridlang.wasm
