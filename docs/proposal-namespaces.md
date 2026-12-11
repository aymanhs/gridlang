# Proposal: stdlib namespaces and one naming rule (TODO items 2-4)

Status: **implemented 2026-12-11** with the decisions below (gfx is one namespace with `canvas`/`voxel`/`anim` inside; `spawn` sugar removed, `task.spawn`; `debug` is a namespace, `--debug` sets the flag; `time.now()`). Inventory taken from the live interpreter (68 globals, 60 methods, 3 namespaces).

## 1. Naming rule (one rule, no exceptions)

- **No underscores, anywhere.** Multi-word names are `lowerCamel` (`isPrime`, `startsWith`, `saveGif`).
- **Types and constructors are `PascalCase`** (`Set`, `Grid`, `PriorityQueue`).
- Prefer one word. The namespace carries the prefix: `set_pixel` -> `canvas.pixel`, not `canvas.setPixel`.
- A name that exists to mirror JS only goes (`substr`, `substring`, `charAt`).

## 2. Floating globals (what stays unqualified)

`print assert` / `range min max abs zip iterate` / `str int float bool bigint chr` / and the constructors `Set Map Grid Point Counter Stack Queue Deque PriorityQueue Chan`.
That is 13 functions + 10 types, down from 68. Everything else is a method (receiver-first, unchanged) or lives in a namespace.

## 3. Namespaces

Pre-bound, read-only, always available (no `import`): works the same in CLI and browser, and `import "f" as u` (later) makes
user modules the same kind of object. Replaces `Interp.protected` / `opStoreGuard`.

| namespace | members (old -> new) |
|---|---|
| `math` | existing: `choose factorial gcd isPrime isqrt lcm modInverse modPow primes`. Number methods (`x.sqrt()`, `x.abs()`, ...) stay methods: no duplication today, `math` holds functions with no natural receiver. Add constants `math.pi math.e math.inf`. |
| `search` | existing `walk best path dijkstra astar trace reach`. **Remove the global `reach`** (47 uses in the corpus -> `search.reach`). |
| `hash` | existing `md5`. |
| `gfx.canvas` | `init_2d`->`init`, `clear_canvas`->`clear`, `set_pixel`->`pixel`, `draw_line`->`line`, `draw_rect`->`rect`, `draw_circle`->`circle`, `set_cell`->`cell` |
| `gfx.voxel` | `init_3d`->`init`, `clear_3d`->`clear`, `set_voxel`->`set`, `get_voxel`->`get`, `remove_voxel`->`remove`, `begin_3d_batch`->`begin`, `end_3d_batch`->`end` |
| `gfx` | `rgb`, `hsl` (unchanged names) |
| `gfx.anim` | `animate`->`run`, `stop_animation`->`stop`, `record_animation`->`record`, `stop_recording`->`stopRecording`, `clear_recording`->`clearRecording`, `get_animation_frames`->`frames`, `save_animation_gif`->`saveGif` |
| `ui` | `arg`->`arg`, `ui_select`->`select`, `ui_get`->`get`, `ui_step`->`step`, `viewing`->`viewing`, `exporting`->`exporting` (script parameters and output mode: everything the host controls) |
| `input` | `input_string`->`text`, `input_lines`->`lines`, `input_grid`->`grid`; bare `input(...)` (2 uses): check meaning, probably `input.text` |
| `file` | `read_file`->`read`, `write_file`->`write`, `file_exists`->`exists` |
| `time` | `time()`->`now()` (ms epoch), `clock()`->`clock()`, `benchmark`->`bench` |
| `rand` | `random()`->`rand.float()`; room for `int(n)`, `seed(n)` |
| `task` | `spawn`->`task.spawn(f, args...)` (the `spawn f(x)` sugar is removed). `Chan` stays a global constructor. |
| `debug` | `debug(...)` -> `debug.log(...)`, `set_debug(b)` -> `debug.enable(b)` (2 uses each). Alternative: keep `debug(...)` global and drop `set_debug` in favour of `--debug`. |

Grid, Counter, Set, ... members are unchanged (already namespaced by their type).

## 4. Method renames (small)

| old | new | why |
|---|---|---|
| `substr`, `substring`, `charAt` | removed | `s[x:y]`, `s.slice(x, y)`, `s[i]` already cover them |
| `charCode(i)` / global `fromCharCode(n)` | `ord(i)` / global `chr(n)` | shorter, symmetric |
| everything else | unchanged | already `lowerCamel` |

## 5. Migration

Global renames are distinct identifiers, so a word-boundary rewrite table over the ~560 `.grid` files is safe (checked: no script assigns to `input time file color canvas rand task ui anim voxel iter hash clock`; only `search =` x4 and `math =` x2 exist and are plain locals that will start to fail and need renaming). Order: rename table + script -> regen goldens -> README/docs follow in item 5. No compatibility shim (single user, one big commit per step).

## 6. Decisions needed

1. Naming rule as written (no underscores, lowerCamel)?
2. Floating list as written? (candidates to add: `sum`, `len`, `sorted`... currently methods and I would leave them.)
3. `canvas` / `voxel` / `color` / `anim` as four small namespaces vs one `gfx`?
4. `ui` as the home of `arg` and `viewing/exporting`?
5. `debug` as a namespace vs keep `debug(...)` and drop `set_debug`?
6. `time.now()` vs keeping `time()` callable: a namespace is not callable.
