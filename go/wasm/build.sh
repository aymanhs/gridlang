#!/bin/sh
# Build the browser bundle into ../../js/: gridlang.wasm + wasm_exec.js + gridlang.wasm.stamp.
# js/names.js and go/vscode/builtins.json come from `gridlang --names`. All of these are committed (Pages serves them); the pre-commit hook (.githooks/pre-commit) refuses a commit whose
# wasm was not built from the Go sources being committed.
set -e
cd "$(dirname "$0")"
GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags='-s -w' -o ../../js/gridlang.wasm ..
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" ../../js/wasm_exec.js
# builtin names for the editors (a Go test fails when these are stale)
(cd .. && go run . --names > vscode/builtins.json)
printf 'window.GRIDLANG_NAMES = %s;\n' "$(cat ../vscode/builtins.json)" > ../../js/names.js
printf 'src %s\nwasm %s\n' "$(./srchash.sh)" "$(sha256sum ../../js/gridlang.wasm | cut -d' ' -f1)" > ../../js/gridlang.wasm.stamp
ls -la ../../js/gridlang.wasm
