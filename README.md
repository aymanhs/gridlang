# GridLang

A small, Go-flavoured scripting language for puzzles, data and visuals: exact integers, grids, Sets/Maps/queues, 2D canvas and 3D voxel graphics, animation and GIF export. One Go implementation: a fast CLI (headless, optional native window) and the same interpreter compiled to WebAssembly for the browser editor.

```grid
# Comments start with #. `var` declares a variable; plain `=` only updates one.
var name = "Ada"
var numbers = [2, 4, 6]
var person = {name: name, active: true}

func double(n) {
    return n * 2
}

var total = 0
for n in numbers {
    total += double(n)
}

if total > 20 {
    print(f"{person.name}: {total}")  # Ada: 24
} else {
    print("Small total")
}
```

## Run it

**CLI** (needs the Go version in `go/go.mod`):

```bash
cd go && CGO_ENABLED=0 go build -o gridlang .
./gridlang script.grid [input.txt]            # headless: prints to stdout
./gridlang --ui script.grid                   # native window for 2D / 3D / animation
./gridlang --png out.png script.grid          # export the final 2D or 3D frame
./gridlang --gif out.gif script.grid          # export an animation
./gridlang --arg size=12 --input name=file.txt script.grid
./gridlang --debug script.grid                # enable debug.log output
```

**Browser:** serve the repository root with any static server and open `index.html` (GitHub Pages serves it as is):

```bash
python3 -m http.server 8000     # then open http://localhost:8000/
```

Run with the play button or Ctrl+Enter; the same button becomes Stop. The editor has autocomplete (Ctrl+Space), help (F1), named input panels, an examples menu, auto-save and a Share button that puts the compressed program in the URL (no server involved). Browser limits: no `import`, no native-window options.

## Documentation

Plain Markdown (VS Code or GitHub render it); on GitHub Pages `docs/index.html` renders the same files in the browser (`/docs/#stdlib`).

| | |
|---|---|
| [docs/language.md](docs/language.md) | syntax, types, `var` and scope, functions, operators, control flow, imports |
| [docs/stdlib.md](docs/stdlib.md) | global functions, collections, strings, numbers, regex, `search`, `input`, `task` and the other namespaces |
| [docs/graphics.md](docs/graphics.md) | `gfx.canvas`, `gfx.voxel`, `gfx.anim`, `ui` controls, Grid playback, window / PNG / GIF / browser |
| [docs/cookbook.md](docs/cookbook.md) | short recipes: grids, search, counting, queues, tasks, input parsing, drawing |
| [docs/internals.md](docs/internals.md) | architecture of the implementation |
| [CHANGELOG.md](CHANGELOG.md), [TODO.md](TODO.md) | what changed, what is next |

Every ```` ```grid ```` example in these files is executed by `go test` (see `go/docs_test.go`), and every builtin must appear in them, so the docs cannot drift from the interpreter.

## Develop

```bash
./check.sh                           # gofmt, vet (native + wasm), tests, race on tasks, page scripts, wasm freshness
(cd go && ./wasm/build.sh)           # rebuild js/gridlang.wasm after changing Go sources
git config core.hooksPath .githooks  # the pre-commit hook refuses a stale wasm
```

`./aoc.sh` runs the Advent of Code puzzles under `aoc/` (inputs and answers are not in git). There is no CI; `check.sh` is the checklist.

## License

Public domain - do whatever you want with it!
