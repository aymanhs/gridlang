# gridlang-go

Go port of GridLang (original JS lives one level up in `../js`: bytecode compiler + VM `../js/bytecode.js`/`../js/vm.js`,
shared runtime `../js/runtime.js`, CLI `../js/gridlang-cli.js`). One binary, headless by default, optional native 2D/3D window via MyGo (`github.com/egoist/mygo`,
purego, no cgo). Build: `CGO_ENABLED=0 go build -o gridlang .` Test: `go test ./...`.

## Layout
- `lexer.go`, `parser.go` — tokens/AST. Newlines are dropped by the lexer (grammar is newline-insensitive). `GridLangError` lives in lexer.go.
- `compile.go` — AST → bytecode (`Proto` per function; ops listed at the top). Scoping matches the JS VM: one scope per call, loops/blocks don't scope; assigning a name that exists in an enclosing scope updates it, else defines a local. Names resolve statically where exact (param/local slot, global table) and dynamically (`opLoadName/opStoreName`) for shadow-or-update cases.
- `vm.go` — stack VM (`Interp.run`): explicit frame stack, `Scope{vals,proto,parent}` per call, global table `gtab` indexed by interned name id. Builtins re-enter via `Interp.call` → nested `run`; ops that can re-enter must sync `in.stack` and re-fetch `fr` (frames may be reallocated).
- VM perf notes: numbers are unboxed on the stack/locals/globals (`slot{v,f}`, `numTag`); `for x in range(...)` uses `opRangeIter` (no array); scopes of closure-free functions are recycled (`Proto.hasClosures`); `GOGC` is 400 (set in `NewInterp`).
- `interp.go` — `Interp` state, `Run`/`call`, name interning, plus the semantics shared by the VM (`indexGet/Set`, `memberGet/Set`, `binSlow`, UFCS). Errors are Go panics of `*GridLangError`, recovered in `Interp.Run`; plain errors (`throwf`) get location from `in.lastLine/lastCol`.
- `value.go` — `Value = any`: nil=null, `Undef` = internal "absent" marker only (no `undefined` in the language; never a user value), bool, float64, `*big.Int` (BigInt), string, `*Array`, `*Map`, `*Point`, `*Set/Counter/Stack/Queue/Deque/PQ`, `*Regex`, `*Grid`, `*Func`, `*Builtin`. JS coercion (`jsString`, `toNum`, `arith`, `cmpValues`, `equalValues`, `numStr`) mimics JS exactly.
- `collections.go` — ordered `Map` (JS PointMap semantics: Points by value, integer floats and BigInts share keys; arrays by contents via `arrayKey`, key snapshotted per entry in `mapEntry.key`), collection types.
- `builtins.go`, `mathlib.go`, `strutil.go` (string/array methods), `regex.go`, `grid.go`, `anim.go` (animate/record/GIF).
- `surface.go` + `surface2d.go`, `surface3d.go`, `render3d.go`, `color.go` — goroutine-safe `Surface` shared by interpreter (writer) and display (reader); software 2D canvas and z-buffer voxel renderer. `Version()` bumps on visible change; 3D mutations inside begin/end batch bump once.
- `ui.go` (MyGo window: `RunUI`), `png.go` (`SaveSurfacePNG`), `main.go` (CLI flags: `--ui --png --size --input --debug`).

## Conformance
`../tests/conformance/N.grid|.in|.out|.<name>.txt` are golden cases shared with the JS port (`node ../js/conformance.js`): every script from the JS `test.js` suite
was run through the JS implementation; `.out` is its output (+ `ERROR` if it threw). `conformance_test.go` replays them.
Regenerate/extend by instrumenting JS `evaluate()`/`runProgramWithEngine()` to record snippets, appending `print("@name", name)`
for each top-level assignment, and diffing Node vs Go output. Skipped: nondeterministic/drawing/animation scripts.

## Shared additions
`//` / `//=` (floor division, same as `divmod(a,b)[0]`; opFloorDiv / OpCode.FDIV), `sum`, `divmod`, `toBase`, `int(s, base)`, `ints`, `words`, `reach` (`search.go`; also the `search` namespace with `walk`/`best` (generic accumulator search with step/stop callbacks) and `path`/`dijkstra`/`astar` (goal + consistent heuristic `h`; goldens 441), and `grid.reach/path/dijkstra`; `math` and `search` are protected from assignment via `Interp.protected` / `opStoreGuard`) (`extras.go` / `numericBuiltins` in `js/runtime.js`), `any/all/zip`, `grid.n4/n8/points`, `count(str, sub)`, `min/max(array|set)`, negative indexes, slices `a[x:y]` (parser sugar for `.slice`), `x not in y`, `Set.add` returns a bool. Implemented in both ports; goldens `tests/conformance/361-364`, plus `extras_test.go`.

## Equality / indexing (both ports; goldens 415-419)
Arrays compare by contents: `==`/`!=` element-wise recursive (`equalValues`/`equalArrays`; JS `equalValues`), `< <= > >=` lexicographic (`cmpArrays`; JS `compareValues` in runtime.js, used by the VM LT/LTE/GT/GTE ops), `in`/`indexOf`/`count` follow. Cycles hit a depth guard (64).
`g[p]`/`g[p] = v` on a Grid with a Point = `get`/`set`; `c[k]` on a Counter = `get` (read-only). `input_grid("digit")` = one int per char; `"int"/"float"` rows without comma/space throw instead of parsing a row as one number.

## Bitwise / literals / Grid (both ports; goldens 420-425)
`bitops.go` / runtime.js `bitop`: `& | ^ ~ << >>` on integers, big-int two's complement; number in -> number out while safe, else BigInt. Python precedence: parser levels `bitOr > bitXor > bitAnd > shift > additive`, all tighter than comparison (Go `Parser.bitOr`..`shift`, JS `binaryLevel`). Lexer: `0x`/`0b` literals, `;` is dropped like a newline. **`tokNames` in lexer.go must match the Tok enum order.** JS opcodes BAND..BNOT = 200-205. `hash.md5(s)` = extras.go / runtime.js `md5` (pure JS, works in the browser).
`input_grid()` returns a `*Grid` (empty input -> empty array); Grid is array-like for reads (`g[y]` row, `g.len()`, iteration = rows, print/str = nested rows); `g.map(fn(cell, p))`, `g.copy()`, `Grid(grid)` copies.

## `??`, `??=`, `?.`
Tokens COALESCE/COALESCE_ASSIGN/QDOT (Go enum + `tokNames`, JS TokenType); `??` shares the Elvis level in the parser. New op `opJumpIfNotNullK` / JS `JUMP_IF_NOT_NULL` (113): keeps TOS and jumps if it is not null/undefined, else pops. `a ?? b` = `L; JNNK end; R`. `?.` builds `OptChain{Obj, Tail}` where Tail is the rest of the postfix chain over a `ChainHole` (value already on the stack), so one nullish check skips the whole chain; nullish result is `null`. `?.5` after `?` stays a ternary (digit lookahead). `x ??= v` desugars to `x = x ?? v`. Golden 431.

## Lazy iterators (golden 432)
`a.permutations(r)` / `a.combinations(k)` / `a.product(b, ..)` (`a.product(n)` = repeat; `prodGen`/`newProdIter`) return a single-use `*Iter` (Go `iter.go`, `next func() (Value, bool)`; JS `IterObject` in runtime.js over generators `permGen`/`combGen`). For loops: Go `iter.kind 4` in `opForIter` (syncs `in.stack` because `map`/`filter` call user code), JS `type: 'iter'` in GET_ITER/FOR_ITER. Builders: `permutations combinations product windows chunks enumerate cycle` (methods) and global `iterate(seed, f)`; `toIter(v)` makes any iterable lazy. Members (own, lazy): `map filter take skip takeWhile skipWhile enumerate windows chunks zip chain` + consumers `first last find contains any all count sum min max reduce forEach toArray`; any other name in `Interp.methods` (sorted, join, ...) drains to an array first. `seqValues`/`minMax`/`Set()` drain an Iter (JS: `seqOf`, `numericMinMax`, `SetObject`).

## f-strings (golden 434-440)
The lexer scans each `{...}` body to its matching `}` (nested brackets and strings of either quote are skipped; `{{`/`}}` are literals) and stores the raw source in `FPart.Src`; the parser sub-parses it with the normal expression parser (`parseFExpr` / JS `Parser.parseFExpr`), so any expression works; `{x:5}` fails as trailing tokens. Compile-time name check: identifiers inside f-string expressions are recorded (`compiler.fRefs`, JS `shared.refs`); a name bound nowhere in the program (assign, param, loop var, function) and not a builtin is a `NameError` before anything runs (Go `checkFRefs` at the end of `compileProgram`; JS `chunk.fstrFree`, verified against `vm.globals` at the start of `VM.run`). The check is whole-program, not per scope. Unknown members on strings/arrays are runtime errors in both ports.

## Statement boundaries
The lexers drop newlines but record `Token.NL` / `token.nl` ("newline or `;` right before, at statement level": bracket stack empty or top is `{`). The parser's postfix loop (`(` call, `[` index) and the additive level (binary `-`) refuse to continue across it (golden 429). Leading `.`, `+`, `and`/`or`, `?` still continue.

## Method API (both ports; JS mirrors it in vm.js `METHOD_NAMES` + `boundMethod`)
Receiver-first builtins are no longer globals: they live in `Interp.methods` (names listed in `methodNames`, builtins.go) and are reached
as `x.name(...)` on strings, arrays, numbers, BigInts, Maps (a real key of that name wins) and collections (`Interp.ufcs`; own members first for collections).
Methods: `len keys values count merge diff intersect union substr substring slice split join upper lower trim replace startsWith endsWith contains
indexOf charAt charCode repeat reversed sorted sum any all words ints abs pow sqrt floor ceil round sin cos tan sign clamp lerp toBase divmod mod gcd lcm digits`.
Still global: `print debug assert range min max bigint int float str bool fromCharCode`, constructors, I/O, drawing/3D/animation, time, `reach`, `zip`, `math`, `search`.
Editor hints (js/ui.js help, js/ace-init.js, js/gridlang-ace-mode.js) list the method names too. Naming: camelCase methods; `-ed` (`sorted`, `reversed`) return a copy, the bare verb mutates in place and returns null (`push`, `sort`, `reverse`, `insert`, `clear`).
`pop`/`removeAt` return the removed element, `remove(v)` (array) / `m.remove(k)` / `set.remove(v)` return whether something was removed.
Adding a method: register with `d("name", ...)` in builtins.go/extras.go and add the name to `methodNames`.
`sort()`/`sorted()` without a comparator use a natural order (Go `defaultCmp`, JS `defaultCompare`): numbers numerically, arrays/Points element-wise, else string value (golden 428).

## Known differences from JS
- Tasks (`spawn`): Go runs them in parallel with isolated globals (data globals are a NameError, the function must be top-level); JS runs them as generators on the one VM (only while main is blocked or at exit) and does not check isolation. Channels: feedback / ping-pong work in both; JS cannot block in recv/join inside a callback (map, sort...).
- Both ports (golden 442; the JS side is `vm.js` `arg`/`ui_select`/`clock*`, bar in `ui.js`): `--arg NAME=VALUE` + `arg(name, default)`, `ui_select(name, options[, default])` / `ui_get(name)` (dropdowns in the --ui bar, `controls.go`), and the animate clock is virtual (icon buttons in the bar; keys P play/pause, `,` `.` step by `ui_step(seconds)`, +/- speed, R restart; reset on control change). Tests in `controls_test.go`.
- Strings index/measure by code point, not UTF-16 unit. Regex is Go RE2 (no lookahead/backrefs); `(?<name>)` works.
- `animate()` runs after the script finishes (60 fps, real time) — same observable behaviour as rAF in the browser.
- Added: `save_animation_gif` writes a real GIF; `Map` printing/`str()` follow JS (`str(map)` = `[object Map]`).
- Localized sort (`arr.sort()` default) approximates `localeCompare`.

## Imports (both ports; goldens 443-444)
`import "path"` (IDENT `import` + STRING at statement level, so `import` is not a keyword; node `Import`) is spliced into the AST before compilation by `ResolveImports` (go/imports.go; JS `js/imports.js`, Node-only, called from `gridlang-cli.js`/`conformance.js`): top-level only, relative to the importing file, once per resolved path, cycle = `ImportError`. Statements land in the importer's global scope (no namespacing yet). An `Import` that reaches the compiler (browser, nested) is a compile error. Positions inside imported code are that file's own lines.

## play / viewing / --gif (Go; JS has play + viewing only)
`g.play(frames, {sps, hold})`, `g.playPath(route, {trail, head, sps, hold})` and `g.playFlood(dist, {color, step, sps, hold})` (grid.go `startPlay`; frames are generated lazily per index; `paintCells` = shared draw path) set `in.anim` to a Builtin callback that picks frame `floor(t*sps) - hold*sps`; it is a no-op unless `in.ui` (--ui) or `in.gifOut` (--gif FILE). Under --gif `runAnimation` runs with a fixed virtual step `in.gifStep` (1/30, or 1/sps from play, or `animate(f, {fps})`), no sleeping, records every frame and saves via `saveGIF` when the animation ends (callback returns false; 3600-frame cap). `viewing()` = ui || gif, `exporting()` = gif. GIF-only limits: `playPath` stride (~600 frames max, Go only) and `paintCells` shrinks `cellSize` so the image is <= ~800px. JS: `viewing()` = a canvas exists, `exporting()` false, `grid.play` = `animate` over `draw(overlay)`. Test: `play_test.go`.

## Color maps, trace, Grid frames (both ports; goldens 445-446)
`colormaps.go` / runtime.js `namedColorMap`: every Grid starts with "default"; `g.colorMap = "height"` swaps in a named map, `g.colorMap = {..}` MERGES over the current map (was: replace; golden 317 changed). Digit cells (numbers) are looked up as their string too; missing cells get `#c0c0d0`. `search.trace(costs, next, goal)` (search.go `searchTrace`: first predecessor with cost+edge == cost, walk back from the cheapest goal state) and `Grid.trace(costs, to)` (walk to the cheapest strictly-lower neighbour, valid because a grid step costs the destination's price). `g.play(frames)` accepts `Grid` elements (they paint themselves). `aoc new -g DAY` scaffolds a grid template.

## Tasks: spawn / join (both ports; goldens 447-449)
`spawn f(args)` is parser sugar (primary level, so `spawn f(x).join()` works) for the builtin `spawn(f, args...)` -> `*Task`; `t.join()`. Go (`task.go`): each task gets its own `Interp` (`newTaskInterp`: same name ids as the parent, only top-level `*Func` globals copied, output into a buffer written to the parent at join/exit, `drainTasks` at the end of `Run`), args/result deep-copied by `copyValue`, goroutine gated by `taskSem` (NumCPU). Everything shared across Interps must be read-only or atomic: the small-int box cache is filled at init and the string-rune cache is an `atomic.Pointer` (`go test -race` on the task goldens). JS (`runtime.js` `spawn`/`TaskObject`): same copy rules, runs serially and lazily at join()/exit; it does NOT hide data globals or require a top-level function (Go raises NameError / spawn error): a difference to keep in mind, goldens avoid it. Channels (goldens 450-452): `Chan` (task.go) = unbounded queue under one program-wide lock (`taskGroup`: `live` = main + unfinished tasks, `blocked` reset by `wake()` on every send/close/task end, so a woken-but-not-yet-running goroutine is never counted as blocked); `block()` raises `DeadlockError` when the last live goroutine would block and gives a blocked task's `taskSem` slot back; `join` waits through the same mechanism. send copies (`copyValue`), channels cross tasks by identity. JS (`runtime.js` `ChanObject`/`TaskObject`/`runUntil`, `vm.js` `executeGen`/`taskStep`): `executeGen` is `execute()` regenerated as a generator at load time from its own source (user-call `yield*`, native returning `WOULD_BLOCK` yields and is retried); a task has its own value stack + saved chunk/ip/globals, `taskStep` swaps them in. recv/join return `WOULD_BLOCK` inside a task (`taskState.suspendable`), and on main run `runUntil` (round robin; a pass with no send/recv/finish = DeadlockError). A task's prints are captured (`vm.capture`, print wrapper from `installTaskPrint`) and written at join/exit. In the plain `execute` a WOULD_BLOCK from a native callback is an error.

## Conventions
Tiny tool, no frameworks, stdlib-first (only dep: mygo). Keep behaviour identical to the JS VM unless noted above;
when changing semantics, add a golden case in `../tests/conformance` (generate `.out` with the JS CLI) and run both suites.

## No `undefined` (2026-12-10)
The keyword is gone (lexer/parser/compiler in both ports; it is now just an unbound name). Out-of-range array/string/Grid-row reads and array writes past the end are `IndexError`s (`indexChecked` in JS vm.js, `indexGet`/`indexSet` in Go interp.go); `arr.get(i[, d])` is the soft read; destructuring a short array still yields `null` (JS `INDEX_OR_NULL`, Go `opUnpack`; golden 303). Unknown members on Point/Grid/collections/objects throw; `at()` is gone from JS arrays. `int()`/`float()` throw on unparsable or non-numeric input, `min()/max()` of nothing throw. Go keeps `Undef` internally for absent builtin args; builtin results are normalized to `null`. Goldens 53-57 (collections rejecting undefined) were removed with the keyword.
