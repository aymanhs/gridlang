# Implementation notes

One implementation, in Go (`go/`, module `aymanhs/gridlang`, package `main`): lexer, parser (AST), bytecode compiler,
stack VM, runtime, and a software 2D/3D renderer. The browser runs the same code compiled to WebAssembly. This page is
for people changing the interpreter; the language itself is in [language.md](language.md).

- [Source map](#source-map)
- [Front end](#front-end)
- [Compiler and VM](#compiler-and-vm)
- [Values](#values)
- [Builtins and namespaces](#builtins-and-namespaces)
- [Tasks and channels](#tasks-and-channels)
- [Rendering and the window](#rendering-and-the-window)
- [Browser build](#browser-build)
- [Tests and checks](#tests-and-checks)

## Source map

| File | Role |
|---|---|
| `lexer.go`, `parser.go` | tokens and AST; `GridLangError` lives in `lexer.go` |
| `compile.go` | AST to bytecode (`Proto` per function; the opcode list is at the top) |
| `vm.go` | stack VM (`Interp.run`) |
| `interp.go` | `Interp` state, `Run`/`call`, name interning, indexing/member/binary-operator semantics shared with the VM |
| `value.go`, `collections.go`, `iter.go` | `Value = any`, arithmetic/comparison, ordered `Map`, Set/Counter/Stack/Queue/Deque/PQ, lazy iterators |
| `builtins.go`, `extras.go`, `mathlib.go`, `strutil.go`, `regex.go`, `grid.go`, `search.go`, `bitops.go`, `colormaps.go` | the standard library |
| `task.go` | `task.spawn`, `Chan`, deadlock detection |
| `anim.go`, `controls.go` | animation loop, recording, GIF, `ui.*` controls |
| `surface.go`, `surface2d.go`, `surface3d.go`, `render3d.go`, `color.go`, `png.go` | goroutine-safe `Surface`, software 2D canvas, z-buffer voxel renderer, PNG export |
| `ui.go` (`!js`), `main.go` (`!js`) | native window (MyGo, purego, no cgo) and the CLI |
| `wasm.go` (`js`), `ui_js.go`, `yield_js.go` | browser entry point; `yield_other.go` is the native no-op |
| `imports.go` | `import "file"` resolution |

## Front end

- **Statement boundaries** follow Go's semicolon insertion. The lexer drops newlines but marks `Token.NL` on a token
  that follows a newline or `;` at statement level (bracket stack empty or top is `{`) when the previous token can end a
  statement (`endsStatement`: identifier, literal, `)` `]` `}`, `true/false/null`, `return/break/continue`). The parser
  never continues an expression across it (`Parser.cont` at every continuation site: binary operators, `?:`, `??`,
  `not in`, postfix `.` `?.` `(` `[`). `else`/`elsif` after `}` on a new line is fine (not a continuation site).
- **`tokNames` in `lexer.go` must match the `Tok` enum order.**
- **f-strings:** the lexer scans each `{...}` to its matching brace (nested brackets and strings skipped, `{{`/`}}`
  literal) and stores the raw source; the parser sub-parses it with the normal expression parser.
- **Declarations:** `var` sets `Assign.Var` / `MultiAssign.Var`. `Assign.Start` is the target position (where errors
  about undeclared names point).
- `a[x:y]` is parser sugar for `.slice`; `x ??= v` desugars to `x = x ?? v`; `?.` builds `OptChain{Obj, Tail}` over a
  `ChainHole` so one null check skips the rest of the chain.
- Imports are spliced into the AST by `ResolveImports` before compilation (top level only, relative to the importing
  file, once per path, a cycle is an `ImportError`). An `Import` that reaches the compiler is a compile error.

## Compiler and VM

- **Scope:** one scope per call; loops and blocks do not scope. `collectAssigned` pre-collects the names a function
  declares (`var`, params, `for` variables, `func` names; assignment alone does not declare). `store` resolves a plain
  assignment to an own local, an enclosing function's variable (`opStoreName` walks scopes), or a top-level variable,
  otherwise it is a compile-time `NameError`. Names resolve statically where exact (local slot, global table indexed by
  interned name id) and dynamically (`opLoadName/opStoreName`) for captured variables.
- **f-string names** are checked at compile time against every name bound anywhere in the program (`checkFRefs`).
- **VM:** explicit frame stack, `Scope{vals, proto, parent}` per call. Builtins re-enter through `Interp.call` (a
  nested `run`); ops that can re-enter must sync `in.stack` and re-fetch `fr` because frames may be reallocated.
- **Performance:** numbers are unboxed on the stack, in locals and in globals (`slot{v any, f float64}` with `numTag`;
  use `isNumSlot`/`isUnset`, not interface comparisons, which are slow on wasm). `for x in range(...)` uses
  `opRangeIter` (no array). Binary operators with a constant/local/global right operand are single instructions
  (`opBinK/L/G`, built by `fusedBin`/`simpleOperand`). Scopes of closure-free functions are recycled
  (`Proto.hasClosures`). `GOGC` is 400. Go has no jump tables on wasm, so the opcode switch is a binary search there:
  prefer fewer, fatter instructions over more opcodes.
- **Errors** are Go panics of `*GridLangError`, recovered in `Interp.Run`; plain `throwf` errors get their location
  from `in.lastLine/lastCol`. Messages carry their type as a prefix (`IndexError: ...`, `TypeError: ...`).

## Values

`Value = any`: nil (null), bool, float64, `*big.Int` (BigInt), string (indexed by code point), `*Array`, `*Map`,
`*Point`, `*Set/Counter/Stack/Queue/Deque/PQ`, `*Regex`, `*Grid`, `*Iter`, `*Func`, `*Builtin`, `*Chan`, `*Task`.

- **No implicit conversion.** `arith`, `cmpValues`, `toNum` accept only the types the language documents and throw a
  `TypeError` otherwise. `==` is structural: arrays compare by contents, Points by value, integer floats and BigInts
  are equal (depth guard 64 for cycles).
- **`Undef`** is an internal "absent argument" marker and must never reach user code. Builtins normalise their results
  to null (`Interp.call`, the VM call path); value-storing builtins use `requireVal`. `undef_test.go` fuzzes every
  builtin for leaks.
- **Maps** keep insertion order; keys are compared by value (`mkey`: Points by value, integer floats and BigInts share
  keys, arrays by contents through `arrayKey`, snapshotted per entry).
- **Sorting** without a comparator uses `defaultCmp`: numbers numerically, arrays/Points element-wise, else by string.
- **Lazy iterators** (`*Iter`, `next func() (Value, bool)`) back `permutations/combinations/product/windows/chunks/
  enumerate/cycle/iterate/map/filter/...`; `opForIter` handles them (it syncs `in.stack` because `map`/`filter` run user code).
- Bitwise operators (`bitops.go`) work on integers with two's-complement semantics for BigInts and follow Python's
  precedence (parser levels `bitOr > bitXor > bitAnd > shift > additive`, all tighter than comparison).

## Builtins and namespaces

- Register with `d("name", fn)` / `in.def`. A dotted name (`"gfx.canvas.pixel"`) builds nested read-only `Map`s
  (`defNS`); the top segment goes into `in.protected`, so assigning to a namespace compiles to `opStoreGuard` (an error).
- Receiver-first functions are methods only: list the name in `methodNames` (`builtins.go`) and they live in
  `Interp.methods`, reached as `x.name(...)` through `Interp.ufcs` (own members of collections win). `abs` is also a global.
- Naming: lowerCamel members, PascalCase types, no underscores; `-ed` names return copies, bare verbs mutate and return null.
- Adding a builtin means documenting it: `TestDocsCoverage` fails for a registered name that no doc mentions.

## Tasks and channels

`task.spawn(f, args...)` gives each task its own `Interp` (`newTaskInterp`: same name ids, only top-level `*Func`
globals copied, output buffered and written to the parent at join/exit), arguments and results are deep-copied
(`copyValue`), goroutines are gated by `taskSem` (NumCPU). Everything shared across interpreters must be read-only or
atomic (small-int box cache filled at init, string-rune cache behind an `atomic.Pointer`); the race detector runs over
the task goldens in `check.sh`. `Chan` is an unbounded queue under one program-wide lock (`taskGroup`: `live` counts the main
goroutine plus unfinished tasks, `blocked` is reset by `wake()` on every send/close/task end). `block()` raises
`DeadlockError` when the last live goroutine would block, and gives a blocked task's `taskSem` slot back.

## Rendering and the window

`Surface` is goroutine-safe: the interpreter writes, the display reads; `Version()` bumps on visible change and 3D
mutations inside begin/end batch bump once. `Render3D(Camera)` is a software z-buffer renderer used by the native window,
PNG export and the browser. `ui.go` (MyGo) is the native window; `--png` and `--gif` are headless. Animations run in
`anim.go`: with `--gif` a fixed virtual step, no sleeping, every frame recorded (3600-frame cap); `g.play`,
`g.playPath` and `g.playFlood` generate frames lazily per index.

## Browser build

`GOOS=js GOARCH=wasm` builds `wasm.go` into `js/gridlang.wasm` (`go/wasm/build.sh`, which also copies `wasm_exec.js`
and writes `js/gridlang.wasm.stamp`). `js/worker.js` hosts it in a Web Worker, `js/host.js` (`GoVM`) is the page's
handle on a run, `js/ui.js` is the editor.

- API (JS to Go, all non-blocking): `gridlang.start(src, opts, cb)`, `control(cmd, a, b)`, `camera(cmd, dx, dy)`,
  `stop()`. Go to JS callbacks: `out err frame ctl save done`.
- The script runs in a goroutine; messages are served when it sleeps (animation frames, task waits) and, for pure
  compute, at the VM's periodic yield (`yield_js.go`: every 0x4000 jumps/calls, sleeping 1 ms at most every 25 ms, and
  ending the run with "Stopped" if `in.stop` is set; compiled out natively through `yieldChecks`). The page falls back
  to `Worker.terminate()` 400 ms after Stop.
- Files a script writes (GIF export, `file.write`) go through `Interp.saveHook` (a browser download). `worker.js` routes
  Go's console output to the page and answers ENOENT for `/proc/*` to dodge the Go crypto FIPS probe.
- `docs/index.html` is a small Markdown viewer for GitHub Pages (which serves `.md` as plain text because of `.nojekyll`): it fetches the
  `.md` files with marked.js, rewrites links between them to `#name/anchor` routes and highlights `grid` blocks.
- `js/gridlang.wasm` (about 8 MB, 2 MB compressed) is committed so GitHub Pages serves the branch directly. A pre-commit
  hook (`.githooks/pre-commit`, enable with `git config core.hooksPath .githooks`) and `check.sh` refuse a wasm that was not
  built from the Go sources in the same commit (`go/wasm/srchash.sh` hashes the sources into the stamp). Bump
  `js/version.js` when the page changes (cache busting).

## Tests and checks

- `go test ./...` in `go/`: unit tests; `conformance_test.go` replays `tests/conformance/N.grid` against `N.out`
  (an `.out` ending in `ERROR` means the script must fail; `.in` is the input, `N.name.txt` a named input);
  `undef_test.go` (the `Undef` fuzz); `docs_test.go` (below).
- **Docs are tested.** Every fenced block in `README.md` and `docs/*.md` tagged `grid` runs headless (`grid norun` must
  only parse, `grid error TEXT` must fail with a message containing TEXT); `TestDocsCoverage` requires every namespace
  member, method and global to be mentioned in the docs.
- Changing the language: add a golden to `tests/conformance`, run `go test`, rebuild the wasm, update the docs and
  `CHANGELOG.md`. `./aoc.sh check` re-runs every Advent of Code solution against its `.ans`.
- There is no CI. `./check.sh` is the local gate: gofmt, vet (native and wasm), `go test ./...`, a race run over the task
  goldens, `node --check` of the page scripts, and the committed-wasm freshness check.
