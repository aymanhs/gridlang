#!/bin/sh
# Local checks (there is no CI): formatting, vet (native + wasm), tests (unit, conformance, docs), race on tasks,
# page scripts parse, committed wasm matches the Go sources. Run before committing.
set -e
cd "$(dirname "$0")"
export CGO_ENABLED=0
echo "gofmt";  test -z "$(gofmt -l go)" || { gofmt -l go; exit 1; }
echo "vet";    (cd go && go vet ./... && GOOS=js GOARCH=wasm go vet .)
echo "test";   (cd go && go test -count=1 ./...)
echo "race";   (cd go && CGO_ENABLED=1 go test -race -count=1 -run 'TestConformance/(447|448|449|450|451|452)$' .)
echo "js";     for f in js/*.js go/vscode/*.js; do node --check "$f"; done
echo "wasm";   [ "$(go/wasm/srchash.sh)" = "$(awk '$1=="src"{print $2}' js/gridlang.wasm.stamp)" ] || { echo "js/gridlang.wasm is stale: run go/wasm/build.sh"; exit 1; }
[ "$(sha256sum js/gridlang.wasm | cut -d' ' -f1)" = "$(awk '$1=="wasm"{print $2}' js/gridlang.wasm.stamp)" ] || { echo "js/gridlang.wasm does not match its stamp"; exit 1; }
echo ok
