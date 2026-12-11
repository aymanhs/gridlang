# Changelog

Newest first. Names in older entries are as they were then (see 2026-12-11 for the renames).

## 2026-12-11 - coherence overhaul: Go only, namespaces, one naming rule

### Breaking
- A second `var` for a name already declared in the same scope (parameter, `for` variable, `func` or earlier `var`) is a
  NameError instead of a silent update.
- **No implicit type conversions** (the last JS-ism). `+` is number+number, string+string or array+array;
  `- * / % // **` need numbers; `< > <= >=` compare number/number, string/string, array/array or Point/Point (Points
  compare by x, y, z). Everything else is a `TypeError`: `"5" + 1`, `null + 1`, `true + 1`, `"ab" * 2`, `-"3"`,
  `"a" < 1`, `Point + Point` (was a string), `1 in "abc"`. Builtins taking a number reject strings/null/bools
  (`abs("5")`, `range("3")`, `max(1, "2")`); `a["1"]` no longer indexes an array.
- **One spelling each:** `elif` is gone (use `elsif`), and `.length` is gone (use `.len()`).
- **`var` declarations.** `var x = 1` creates a variable; a bare `x = 2` only updates one that exists and is a
  NameError otherwise (`'totl' is not declared (use `var totl = ...` to create it)`), so a typo no longer makes a
  new variable. Parameters, `for` variables and `func` names are declared implicitly. Also `var a, b = 1, 2`,
  `var [a, b] = arr`, `var x` (null). Scope is still the function; a `var` in a function shadows an outer name, a
  plain `=` updates it. Assigning a builtin name (`max = 1`) now needs `var`. All scripts here were migrated.
- **The JS implementation is gone.** The browser runs the Go interpreter compiled to wasm in a Web Worker
  (`js/gridlang.wasm`, `js/worker.js`, `js/host.js`); there is no Node CLI. `js/` keeps only the page
  (`ui.js`, Ace glue, gist storage) and the wasm bundle (`go/wasm/build.sh` rebuilds it). Removed with it: the JS
  lexer/parser/compiler/VM/runtime, the Three.js renderer (3D is drawn by the Go software renderer; drag = orbit,
  shift/right-drag = pan, wheel = zoom, double click = fit), `gif.js`, `stats.js`, the JS test suite and benches.
  The run button is a stop button while any script runs, and a runaway loop can now be stopped.
- **Namespaces.** 68 globals became 13 functions + 10 constructors; the rest moved behind read-only namespaces and
  there are no underscores in names any more (`lowerCamel`, `PascalCase` types):
  `gfx.canvas.*` (was `init_2d clear_canvas set_pixel draw_line draw_rect draw_circle set_cell`), `gfx.voxel.*`
  (`init_3d ... end_3d_batch`), `gfx.rgb/hsl`, `gfx.anim.*` (`animate`, recording, `saveGif`), `ui.*`
  (`arg ui_select ui_get ui_step viewing exporting`), `input.*` (`input_string/lines/grid` -> `text/lines/grid`, bare
  `input()` -> `input.line()`), `file.*`, `time.now/clock/bench`, `rand.float`, `task.spawn`, `debug.log/enable`,
  `search.reach` (the global `reach` is gone). `spawn f(x)` syntax is removed: `task.spawn(f, x)`.
  `fromCharCode` -> `chr`, `s.charCode(i)` -> `s.ord(i)`. Namespaces cannot be assigned to.
- **Removed `substr`, `substring`, `charAt`**: use `s[x:y]`, `s.slice(x, y)`, `s[i]` (`s[i]` out of range is an
  IndexError, `charAt` returned `""`).
- **Newlines work like Go's semicolon insertion.** A newline ends a statement after an identifier, literal, `)` `]`
  `}`, `true/false/null` or `return/break/continue`. To continue an expression, end the line with an operator, `.` or
  `,`. Leading `.`, `+`, `and`, `or`, `?`, `(`, `[` now start a new statement (a syntax error for the first four).
- Missing value arguments are errors instead of storing an internal marker: `a.push()`, `a.insert(i)`, `a.concat()`,
  `Set.add()`, `Counter.add()`, `m.set(k)` throw "a value is required (pass null to store nothing)".

### Changed
- `docs/index.html` renders the Markdown docs in the browser on GitHub Pages (`/docs/#language`, `#stdlib/regex`, ...), and the
  editor's help window links to it.
- **Docs rewritten and tested.** `README.md` is a short front page; the reference is `docs/language.md`,
  `docs/stdlib.md`, `docs/graphics.md`, `docs/cookbook.md`, with `docs/internals.md` for implementers. The gist
  notes, `REGEX-FEATURE.md`, `CHECKLIST.md` and `go/README.md` are gone. `go test` runs every ```` ```grid ```` block in the
  docs (`norun` = parse only, `error TEXT` = must fail) and fails for any builtin the docs do not mention; builtin names
  with underscores fail too. `./check.sh` (there is no CI) runs gofmt, vet (native and wasm), the tests, a
  race run over the task goldens, `node --check` of the page scripts and a freshness check of the committed wasm.
- The regex method `find_all` is `findAll` (the last underscore name); error messages and `--help` use the namespaced names.
- `gridlang --names` prints every builtin as JSON. `go/wasm/build.sh` writes it to `go/vscode/builtins.json` and
  `js/names.js`; the VS Code extension and the browser editor's autocomplete (globals, namespace members, methods after
  a `.`) are generated from it instead of hand-written lists, and a test fails when either file is stale.
- Fixed: `s.replace("a.b", x)` treated a plain string as a regex (`.` matched everything); a string pattern is now literal
  (use `r"..."` for a regex). `print(Stack())`, `Queue`, `Deque`, `PriorityQueue` and `Counter` showed `[object Object]`; they now
  print like `Stack([2, 1])`.
- Fixed: an `import` statement inside a function overflowed the compiler's stack (now the intended SyntaxError).
- Browser: a script that only computes no longer starves the worker. The VM yields to the browser every few
  thousand jumps/calls (at most every 25 ms, wasm builds only), so Stop ends it cleanly and Pause/Step/camera answer;
  `Worker.terminate()` stays as the 400 ms fallback.
- VM speed: fused binary ops with an inline constant/local/global right operand, one shared dispatch for the
  stack-operand binops, and type assertions instead of interface compares for the number/unset tags. Native
  loops_arith 165 -> 104 ms, sieve 209 -> 162 ms, fib 46 -> 34 ms; the wasm build gained 15-35 %.
- `aoc.sh check` compares Go against the saved `.ans` files only; `--js/--both` are gone.
- A builtin used as a callback (`arr.map(gfx.canvas.clear)`) yields `null`, never the internal absent marker.

### Added
- `undef_test.go`: fuzzes every builtin, method and collection member with odd arguments and callbacks and fails if
  the internal `Undef` marker is reachable from a result or argument (it found 8 leaks, all fixed).
- Browser: output and debug text, 2D and 3D frames, the animation bar (restart/step/pause/speed and `ui.select`
  dropdowns), GIF export and `file.write` as downloads, named inputs, `?arg.name=value` URL arguments.
- `.githooks/pre-commit`: a commit is refused unless the staged `js/gridlang.wasm` was built from the staged Go sources (`go/wasm/build.sh` writes the stamp it checks).
- Goldens 453-455; `docs/proposal-namespaces.md` records the naming decisions.

## 2026-12-10

### Added
- `task.spawn` / `t.join()` (then `spawn`/`join`): isolated, deep-copying tasks, parallel goroutines in Go; channels
  `Chan()` with `send/recv/close/len` and deadlock detection (goldens 447-452).
- `Grid.play`, `playPath`, `playFlood`, `draw(overlay)`, `viewing()`/`exporting()`, CLI `--gif FILE`, `search.trace` /
  `Grid.trace`, named colour maps (goldens 445-446).
- `import "file.grid"` splices another file's top level into the importer (CLI; goldens 443-444).

### Removed
- The `undefined` keyword. Out-of-range index reads/writes, unknown members, `int("zz")`, `float("zz")`,
  `max([])`/`min([])` are errors; destructuring a short array still gives `null`.

## 2026-12-08 / 12-09 - AoC stress test (goldens 415-438)

### Fixed (silent wrong results)
- `input_grid("int")` on digit rows is an error (use `"digit"`); `g[p]` / `g[p] = v`; `c[k]`; array `==`/`!=`
  element-wise and `<`/`>` lexicographic; `sort()`/`sorted()` order naturally without a comparator.

### Added
- Operators and syntax: bitwise `& | ^ ~ << >>` and compound forms, `0x`/`0b` literals, `;` separator, `??` / `??=`,
  optional chaining `?.`, multi-assignment (`[a, b] = arr`, `a, b = b, a`).
- f-strings take full expressions (names bound nowhere are an immediate NameError).
- Library: `hash.md5`, `input_grid()` returns a Grid, `g.map` / `g.copy()`, `m.get(k, default)`, `m.set(k, default)`,
  `padStart`/`padEnd`, `arr.popFront()`, `abs()`.
- Lazy iterators: `permutations combinations product windows chunks enumerate cycle iterate` with
  `map filter take skip takeWhile skipWhile zip chain reduce find first last any all count sum min max toArray`.

## Earlier
- URL code sharing, regex, template strings, `elif`, string/array methods, lambdas, `for i, v in`, higher-order array
  methods, `animate` stop option, animation export.
- Go bytecode VM (tree-walker removed) with unboxed numbers on the stack, a range iterator, scope recycling and
  `GOGC=400`; before/after numbers in `bench/results/`.
