#!/bin/sh
# Prints a hash of the Go sources that go into js/gridlang.wasm (non-test .go files, go.mod, go.sum).
#   srchash.sh           hash of the working tree (what build.sh stamps)
#   srchash.sh --index   hash of what is staged (what the pre-commit hook checks)
set -e
cd "$(git rev-parse --show-toplevel)"
paths="go/*.go go/go.mod go/go.sum"
if [ "$1" = "--index" ]; then
  git ls-files -s -- $paths | grep -v '_test\.go$' | awk -F'\t' '{split($1, a, " "); print a[2], $2}'
else
  git ls-files -- $paths | grep -v '_test\.go$' | while read -r f; do echo "$(git hash-object "$f") $f"; done
fi | sort | sha256sum | cut -d' ' -f1
