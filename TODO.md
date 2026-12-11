# GridLang TODO

GridLang is a tiny scripting language with two ports that must behave identically: JS (`js/`, bytecode compiler + VM,
runs in the browser and the Node CLI) and Go (`go/`, bytecode compiler + VM, headless CLI with an optional window).
Shared golden tests live in `tests/conformance`. The AoC stress-test set (29 puzzles / 58 parts, 2016-2024) lives in
`aoc/`; every answer is cross-checked against an independent Python reference and between the two ports with
`./aoc.sh check`. Timings are in `aoc/BENCH.md`.

## Next in line

- Feedback loops in JS: a task that blocks in `recv` while its caller waits (Intcode amplifier ring, 2019 d7 p2) needs real suspension there (a generator copy of `execute`, or Node worker_threads); Go already handles it. Evidence: 2019/d07 p2 (`aoc/2019/d07`, machine in `aoc/lib/icmachine.grid`) runs in Go only, `check` shows JS FAIL (p1, a chain, is fine in both). 2019/d23 does not fit channels (input never blocks: an empty queue reads -1, and the puzzle is defined by lockstep round-robin), the resumable-machine style stays right for it.
- Commit the pending stress-test work once signed off, in split commits: language features, AoC ports, docs and goldens.

## Ideas

- Performance (`aoc/BENCH.md`: total Go 66 s / JS 140 s, JS about 2x slower, up to 3.4x on 2019/d18 p2):
  - Array-state hashing dominates `reach`/`dijkstra`/`path`: 2018/d22 p2 takes about 22 s with `[x,y,tool]` states vs
    about 9 s with int-encoded states (Python heapq about 3 s). A cheaper hash for small number arrays would help.
  - Builtin `g.dijkstra` on a 500x500 grid (2021/d15 p2) shows almost no Go advantage (1.0 s vs 1.5 s).
  - Interpreted hot loops: 2018/d06 p2 7.3 s, 2024/d20 p2 about 2 s for about 8M iterations; 2023/d16 p2 (440 BFS runs) 7 s.
  - Typed `[]float64` backing for all-number arrays in Go (see Deferred: full unboxing).
- A shared-opcode disassembler to diff the Go and JS bytecode.
- `combinations_with_replacement`, and further iterator builders as puzzles ask for them.
- Destructuring into non-name targets: `[a[0], b] = ...` is a syntax error today (names only).

### Viz ideas (wait for a third puzzle that needs each)
- `trail.add(p)`: collect a path while solving, a no-op when headless (replaces `if viewing() { walk.push(p) }`; 2017/d19).
- `playFlood` over several maps / one color per map, for multi-source floods and basins (2024/d10, 2021/d09).
- `playPath(route, {fill: true})`: draw the straight line between consecutive points, for jump-style routes
  (2023/d17 runs, 2019/d18 key tours).
- `Chan` ergonomics seen in d07: a tee/relay task was needed to both feed a loop and keep the last value; `null` as the end-of-channel sentinel cannot carry a real null.
- Remaining port candidates: 2024/d10, 2021/d09, 2018/d15, 2022/d24.

## Deferred

- f-string format specs (`{x:5}`): `:` is a syntax error today; use `.padStart()` etc. inside the expression.
- Full unboxing in the Go port. The VM stack/locals/globals already hold numbers unboxed (`slot{v,f}`), but arrays,
  maps and builtin args still box floats (`Value = any`). A tagged `Value` would touch about 4k lines and mainly helps
  numeric array code (sieve, DP tables). A small-integer box cache (0..65535) already removed much of the cost.

## Decided against

- A cube-folding helper (2022/d22 p2 hardcodes the wrap table): single puzzle, a geometry algorithm rather than
  a language feature. A generic folder would fit as an example script if ever wanted.
- `yield` / user-defined generators: lazy sequences come from builtin iterator builders instead (coroutines are a separate item under Next in line).
- Lazy `map`/`filter`/`range` on plain arrays: existing code indexes and prints their results. Use the iterator
  builders (`windows`, `enumerate`, `iterate`, `permutations`, ...) when laziness matters.
- A lowercase `set()` constructor: constructors are capitalised (`Set()`, `Counter()`, `Grid()`).

## Completed

### `spawn` / `join` (2026-12-10)

- JS task suspension: `executeGen` (execute() regenerated as a generator), tasks yield in recv/join, per-task stacks and captured prints; feedback loops (2019/d07 p2) now OK in both ports.
- Isolated, deep-copying tasks: parallel goroutines in Go, generators in JS, goldens 447-449, race-clean; channels `Chan()` send/recv/close/len with deadlock detection (goldens 450-452). Follow-ups: JS feedback loops (see Next in line), apply to heavy AoC days (2023/d16 p2 7 s -> 1.2 s as a scratch test).

### `Grid.play` / `--gif` (2026-12-10)
- `g.draw(overlay)`, `g.play(frames)`, `g.playPath(route)`, `g.playFlood(dist)`, `viewing()`, `exporting()`, CLI `--gif FILE` (Go); `animate` honours `--gif` and `{fps}`. `search.trace` / `Grid.trace`, named color maps (`"default"`, `"height"`; assigning an object merges), `g.play` with Grid snapshot frames, `aoc new -g`. AoC ports: 2021/d11, 2022/d12, 2023/d10, 2024/d16, 2024/d18. Follow-ups: more ports, GIF export in the JS CLI.

### `import` (2026-12-10)
- `import "file.grid"` splices another file's top level into the importer (CLI, both ports, goldens 443-444). Follow-ups: `import "f" as u` namespacing, browser resolution, file name in errors from imported code.

### `undefined` removed (2026-12-10)
- The keyword is gone; out-of-range index reads/writes, unknown members (Point/Grid/collections), `int("zz")`, `float("zz")`,
  `max([])`/`min([])` are errors in both ports; JS `arr.at()` removed; destructuring a short array still gives `null`.

### AoC stress test (2026-12-08 / 12-09), goldens 415-438
- Silent wrong results: `input_grid("int")` on digit rows is an error (use `"digit"`); `g[p]` / `g[p] = v`; `c[k]`;
  array `==`/`!=` element-wise and `<`/`>` lexicographic; `sort()`/`sorted()` without a comparator order naturally
  (numbers numerically, arrays/Points element-wise).
- Operators and syntax: bitwise `& | ^ ~ << >>` + compound forms, `0x`/`0b` literals, `;` separator, `??` / `??=`,
  optional chaining `?.` (`a?.b`, `a?.f()`, `a?.[i]`, the whole chain short-circuits), multi-assignment
  `[a, b] = arr`, `a, b = 2, 3`, `a, b = b, a`.
- Statement boundaries: a newline before `(`, `[` or binary `-` at statement level ends the statement instead of
  continuing the previous expression; leading `.`, `+`, `and`/`or` and anything inside brackets still continue.
- f-strings: `{}` takes full expressions, sub-parsed at compile time (goldens 434-440); names bound nowhere are an
  immediate NameError even in unreached code; unknown string/array members are a runtime error in Go too (JS parity).
- Library: `hash.md5()` (2016/d17 p2: 38 s -> 0.3 s in Go), `input_grid()` returns a Grid, `g.map` / `g.copy()` /
  `Grid(g)`, `input_grid("digit")`, `m.get(k, default)`, `m.set(k, default)` (setdefault), `arr.get`,
  `padStart`/`padEnd`, `arr.popFront()`, `null.len()` = 0, global `abs()` (plus `x.abs()`).
- Lazy iterators: `a.permutations(r)`, `a.combinations(k)`, `a.product(b, ...)`, `windows`, `chunks`, `enumerate`,
  `cycle`, `iterate(seed, f)`, with `map`/`filter`/`take`/`skip`/`takeWhile`/`skipWhile`/`zip`/`chain`/`reduce`/`find`/
  `first`/`last`/`any`/`all`/`count`/`sum`/`min`/`max`/`toArray`; `min/max/sum(it)` and `Set(it)` accept them.
- JS bugs: `arr.max()`/`min()` no longer overflow the stack on large arrays; array callbacks receive only the element,
  so `arr.map(int)` matches Go; `[].pop()` on empty is null in Go too (was undefined).

### Earlier
- URL code, basic regex, template strings, `elif` alias for `elsif`, string and array methods, lambdas,
  `for i, v in array` / `for k, v in map`, higher-order array methods, `animate` stop option, save animation.
- Go bytecode VM (`go/compile.go`, `go/vm.go`; tree-walker removed), with unboxed numbers on the VM stack, a range
  iterator, scope recycling and `GOGC=400`. Before/after numbers in `bench/results/`.

## Build and test

- JS: `node js/conformance.js` (shared goldens) and, from `js/`, `node test.js`.
- Go: `go test -count=1 ./...` in `go/`; build with `CGO_ENABLED=0 go build -o gridlang .`.
- AoC set: `./aoc.sh check [-y YEAR] [-w] DAY...` (OK / DIFF / FAIL / NOANS / WRONG). Puzzle text, inputs and answers are
  git-ignored (not ours to redistribute).
- A change to semantics needs a golden in `tests/conformance` (generate `.out` with the JS CLI), a version bump in
  `js/version.js`, and docs in `README.md` and `go/CLAUDE.md`.
