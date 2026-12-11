# gridlang-go

Interpreter for GridLang, Go only; one binary, headless by default, optional native window (MyGo), and the same code as
wasm in the browser. Architecture: `../docs/internals.md`. Language and library docs: `../docs/`.

- Build: `CGO_ENABLED=0 go build -o gridlang .` Test: `go test ./...` (unit + `../tests/conformance` goldens + the docs examples).
- Before committing Go changes: `gofmt -l .`, `go vet .`, `GOOS=js GOARCH=wasm go vet .`, and `./wasm/build.sh` then
  `git add ../js/gridlang.wasm ../js/wasm_exec.js ../js/gridlang.wasm.stamp` (the pre-commit hook and `../check.sh` refuse a stale wasm).
- Changing the language: add a golden in `../tests/conformance` (`N.grid` + `N.out`; `.out` ending `ERROR` = must fail),
  update the docs (the doc tests fail on undocumented builtins or broken examples) and `../CHANGELOG.md`.
- Naming: no underscores anywhere, lowerCamel for members/variables, PascalCase types; `-ed` returns a copy, the bare verb mutates.
- Tiny tool, stdlib-first (only dependency: mygo). Newlines work like Go's semicolon insertion; `var` declares.
