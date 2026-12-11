# GridLang TODO

GridLang is a tiny scripting language implemented in Go (`go/`): bytecode compiler + VM, headless CLI with an optional
native window, and a wasm build for the browser (`js/`). Golden tests live in `tests/conformance`. The AoC stress-test
set (29 puzzles / 58 parts, 2016-2024, plus 2026) lives in `aoc/`; `./aoc.sh check` compares every answer with the saved
`.ans` files. Timings are in `aoc/BENCH.md`. History is in `CHANGELOG.md`.

## Next in line

- **Docs overhaul.** Delete GIST-*.md, REGEX-FEATURE.md, CHECKLIST.md. Split README (1800 lines) into README
  (what/why/quickstart) + `docs/language.md` + `docs/stdlib.md` (one section per namespace). `go/CLAUDE.md` -> architecture
  only (no changelog, no leftover "JS port" fragments). Sweep stale old names (`init_2d`, `input_lines`, ...) in the
  README prose, the help panel in `js/ui.js`, `go/vscode/` (extension.js, grammar, snippets: still very out of date),
  and the browser autocomplete lists (consider generating them from the interpreter instead of hand-written lists).
- **Declarations** (`:=` define, `=` update-only). Open decision. Fixes typo-creates-variable, removes
  `opLoadName/opStoreName` and the f-string-only name check (a real per-scope resolver instead). Breaking for every
  script: needs a `gridlang migrate` pass.
- **`Chan` ergonomics:** a tee/relay task was needed to both feed a loop and keep the last value; `null` as the
  end-of-channel sentinel cannot carry a real null.
- **Browser:** pure-compute scripts block the worker, so Pause/Step/camera only respond when the script sleeps (Stop
  terminates the worker); the 3D view re-renders in Go on every drag (fine for small scenes, slow for very large ones);
  `import` is not available in the page. `js/gridlang.wasm` (about 8 MB, 2 MB compressed) is committed so Pages serves straight from the branch (decided 2026-12-11): rebuild and commit it only on release, not per change; if the history gets heavy, move to a Pages deploy workflow that builds it.

## Ideas

- Performance (`aoc/BENCH.md`):
  - Array-state hashing dominates `reach`/`dijkstra`/`path`: 2018/d22 p2 takes about 22 s with `[x,y,tool]` states vs
    about 9 s with int-encoded states (Python heapq about 3 s). A cheaper hash for small number arrays would help.
  - Interpreted hot loops: 2018/d06 p2 7.3 s, 2024/d20 p2 about 2 s for about 8M iterations.
  - More superinstructions (fused `a[i]` get, local/global store of a binop result); typed `[]float64` backing for
    all-number arrays (see Deferred).
- `combinations_with_replacement`, and further iterator builders as puzzles ask for them.
- Destructuring into non-name targets: `[a[0], b] = ...` is a syntax error today (names only).
- `import "f" as u` namespacing, file name in errors from imported code.
- `gridlang.api()` from wasm to feed browser autocomplete/help.

### Viz ideas (wait for a third puzzle that needs each)
- `trail.add(p)`: collect a path while solving, a no-op when headless (replaces `if ui.viewing() { walk.push(p) }`; 2017/d19).
- `playFlood` over several maps / one color per map, for multi-source floods and basins (2024/d10, 2021/d09).
- `playPath(route, {fill: true})`: draw the straight line between consecutive points (2023/d17 runs, 2019/d18 key tours).
- Remaining port candidates: 2024/d10, 2021/d09, 2018/d15, 2022/d24.

## Deferred

- f-string format specs (`{x:5}`): `:` is a syntax error today; use `.padStart()` etc. inside the expression.
- Full unboxing in the Go port. The VM stack/locals/globals already hold numbers unboxed (`slot{v,f}`), but arrays,
  maps and builtin args still box floats (`Value = any`). A tagged `Value` would touch about 4k lines and mainly helps
  numeric array code (sieve, DP tables). A small-integer box cache (0..65535) already removed much of the cost.

## Decided against

- A cube-folding helper (2022/d22 p2 hardcodes the wrap table): single puzzle, a geometry algorithm.
- `yield` / user-defined generators: lazy sequences come from builtin iterator builders instead.
- Lazy `map`/`filter`/`range` on plain arrays: use the iterator builders when laziness matters.
- A lowercase `set()` constructor: constructors are capitalised (`Set()`, `Counter()`, `Grid()`).
- Keeping a second (JS) implementation, `spawn f(x)` sugar, JS-flavoured string methods (`substr`, `charAt`, ...).

## Build and test

- Go: `go test -count=1 ./...` in `go/`; build with `CGO_ENABLED=0 go build -o gridlang .`.
- Browser bundle: `go/wasm/build.sh` (writes `js/gridlang.wasm`, `js/wasm_exec.js`, `js/gridlang.wasm.stamp`), then serve the repo root with any static server. Once per clone: `git config core.hooksPath .githooks`; the pre-commit hook then refuses a commit whose staged wasm was not built from the staged Go sources (`--no-verify` bypasses).
- AoC set: `./aoc.sh check [-y YEAR] [-w] DAY...` (OK / FAIL / NOANS / WRONG). Puzzle text, inputs and answers are git-ignored.
- A change to semantics needs a golden in `tests/conformance` (write the `.out` by hand or from the Go CLI; `ERROR` suffix
  = must fail), a `CHANGELOG.md` line, and docs in `README.md` / `go/CLAUDE.md`. Bump `js/version.js` when `js/` changes.
