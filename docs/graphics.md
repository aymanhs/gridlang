# Graphics, animation and the window

Everything visual: the 2D canvas, 3D voxels, colours, animation, window controls and Grid playback.
The language is in [language.md](language.md), the general standard library in [stdlib.md](stdlib.md).

- [Running a script](#running-a-script)
- [2D canvas](#2d-canvas)
- [3D voxels](#3d-voxels)
- [Colours](#colours)
- [Animation](#animation)
- [Controls and `ui.*`](#controls-and-ui)
- [Grid drawing and playback](#grid-drawing-and-playback)
- [Examples](#examples)

## Running a script

One script runs unchanged in every mode.

| Mode | Command | Behaviour |
|---|---|---|
| Headless | `gridlang script.grid [input.txt]` | Drawing calls work but nothing is shown; `Grid.play*` do nothing; `ui.viewing()` is false. |
| Window | `gridlang --ui script.grid` | Native window; animations run in real time at 60 fps with the transport controls. `ui.viewing()` is true. |
| PNG | `gridlang --png out.png script.grid` | Runs headless, saves the final 2D or 3D frame. `--size WxH` sets the 3D size (default `800x600`). |
| GIF | `gridlang --gif out.gif script.grid` | Runs the animation headless at a fixed step (no real-time wait) and saves it. `ui.viewing()` and `ui.exporting()` are true. |
| Browser | the web page, Run button | The interpreter is WebAssembly in a Web Worker; 3D is drawn by the same Go software renderer. `ui.viewing()` is true; `?arg.NAME=VALUE` in the page URL supplies `ui.arg` values. |

Other flags: `--arg NAME=VALUE` (repeatable, see [Controls](#controls-and-ui)), `--input NAME=FILE`, `--debug`, `--version`.

Window and browser 3D view: drag orbits, shift-drag or right-drag pans, wheel zooms, double click fits the
scene. In the browser the Run button becomes Stop while a script runs; Stop ends even a compute-bound script.
In the native window, Esc or Ctrl+Q closes it and F3 toggles stats.

## 2D canvas

```text
gfx.canvas.init(size, cellSize)            square grid of size x size cells
gfx.canvas.init([rows, cols], cellSize)    non-square; cellSize defaults to 20 (pixels per cell)
gfx.canvas.cell(row, col, color)           colour one grid cell
gfx.canvas.clear()                         clear the canvas
gfx.canvas.pixel(x, y, color)
gfx.canvas.line(x1, y1, x2, y2, color, width)    width defaults to 1
gfx.canvas.circle(x, y, radius, color, fill)     fill defaults to true
gfx.canvas.rect(x, y, width, height, color, fill)  fill defaults to true
```

`cell` takes `row, col` (row first); the pixel-level calls take `x, y`. A missing colour is black.
Cell coordinates are floored.

A `Point` can replace an x/y pair: `line` accepts a Point for either endpoint, `rect` for its origin (width and
height stay numbers). For `cell`, a Point is `(col, row)`, i.e. `Point(x, y)`. In 2D a Point's z is ignored.

```grid
gfx.canvas.init([10, 20], 16)
gfx.canvas.cell(Point(2, 1), "red")         # column 2, row 1
gfx.canvas.pixel(Point(4, 5), "blue")
gfx.canvas.line(Point(0, 0), Point(10, 5), "green", 2)
gfx.canvas.circle(Point(50, 50), 20, "orange")
gfx.canvas.rect(Point(1, 2), 5, 4, "blue", false)
```

## 3D voxels

```text
gfx.voxel.init(voxelSize, spacing)      defaults 8 and 10
gfx.voxel.set(x, y, z, color)           place a voxel (coordinates rounded to integers)
gfx.voxel.remove(x, y, z)
gfx.voxel.get(x, y, z)                  "#rrggbb" or null
gfx.voxel.clear()                       remove all voxels
gfx.voxel.begin()                       manual batching; gfx.voxel.end() flushes
gfx.voxel.end()
```

`set`, `remove` and `get` also accept a Point: `gfx.voxel.set(point, color)`. A 2D Point uses z = 0, a 3D Point
supplies all three coordinates. `begin`/`end` are optional: `gfx.anim.run` batches each frame itself (option
`batch3d`). Camera control is interactive only (see [Running a script](#running-a-script)); `--png` and GIF
export frame the whole scene automatically.

```grid
gfx.voxel.init(1, 0.1)
gfx.voxel.set(0, 0, 0, "red")
gfx.voxel.set(Point(1, 0, 0), "#4ec9b0")
print(gfx.voxel.get(0, 0, 0))     # #ff0000
gfx.voxel.remove(0, 0, 0)
print(gfx.voxel.get(0, 0, 0))     # null
```

## Colours

A colour is a string: a name (`red`, `orange`, `skyblue`, `gray`/`grey`, `transparent`, ...), hex
(`#rgb`, `#rgba`, `#rrggbb`, `#rrggbbaa`), or `rgb()`/`rgba()`/`hsl()`/`hsla()` (hue in degrees, percentages
for saturation and lightness; alpha 0 to 1).

```text
gfx.rgb(r, g, b)      "rgb(r, g, b)"       gfx.rgb(255, 0, 0)  ->  "rgb(255, 0, 0)"
gfx.hsl(h, s, l)      "hsl(h, s%, l%)"     gfx.hsl(180, 70, 50) -> "hsl(180, 70%, 50%)"
```

Both just build the string; every drawing call parses it. Grid cells are coloured through the grid's colour
map, see [Grid drawing](#grid-drawing-and-playback).

## Animation

```text
gfx.anim.run(callback[, options])
gfx.anim.stop()
gfx.anim.record()
gfx.anim.stopRecording()
gfx.anim.clearRecording()
gfx.anim.frames()
gfx.anim.saveGif(file, delayMs)
```

`gfx.anim.run(callback, options)` calls `callback(t)` about 60 times a second, `t` being the elapsed time in
seconds; the animation ends when the callback returns `false`, when `gfx.anim.stop()` is called, or when the
user stops the script. `options` is a map:

| Option | Default | Effect |
|---|---|---|
| `clear3d` | `false` | clear the voxel scene before each frame |
| `batch3d` | `true` | batch voxel updates within a frame |
| `fps` | 30 | frame rate of a `--gif` export (seconds per exported frame = 1/fps) |

In the window and browser `t` is a virtual clock driven by the transport controls (see
[Controls](#controls-and-ui)); headless it is plain wall time. Under `--gif` it advances by a fixed step
per frame with no waiting, ends after 3600 frames at the latest, and the frames are recorded and saved
automatically. A callback that never returns `false` never ends a headless run, so end test or batch scripts
explicitly.

Recording: `gfx.anim.record()` captures every frame of the running animation (2D, or 3D at 640x480);
`gfx.anim.saveGif("file.gif", 33)` writes them as an animated GIF, delay in milliseconds per frame (default
`animation.gif`, 33 ms; minimum 20 ms) and stops recording. It errors if nothing was recorded.
`gfx.anim.stopRecording()` keeps the frames, `gfx.anim.clearRecording()` discards them, and
`gfx.anim.frames()` returns a JSON string `{"frameCount", "isRecording", "renderingMode", "timestamp"}`.

```grid
gfx.canvas.init(8, 20)
var n = 0
gfx.anim.record()
gfx.anim.run(func(t) {
    gfx.canvas.clear()
    gfx.canvas.cell(4, n, "gold")
    n += 1
    if n == 8 { return false }
})
gfx.anim.stopRecording()
print(gfx.anim.frames())
gfx.anim.clearRecording()
```

## Controls and `ui.*`

```text
ui.arg(name, default)            value of --arg name=VALUE, converted to the type of default, else default
ui.select(name, options[, default])   dropdown in the window's bar; returns the current value
ui.get(name)                     current value of a ui.select control
ui.step(seconds)                 seconds per press of the step buttons (default 0.1)
ui.viewing()                     true under --ui, --gif and in the browser
ui.exporting()                   true under --gif
```

`gridlang [--ui] script.grid [input.txt] --arg NAME=VALUE ...` (repeatable). The browser reads
`?arg.NAME=VALUE` from the page URL. `ui.arg` converts to the default's type (number, bool: `true`/`1`/`yes`);
with no default a numeric string becomes a number; a non-numeric `--arg` for a numeric default is an error.

`ui.select` options may be any values (the dropdown shows their text); `ui.get` and the return value are the
option value itself, not its label. A `--arg` with the same name as the select sets its initial choice,
otherwise the `default` argument, otherwise the first option. Headless, `ui.get` returns that same value, so
PNG and GIF export still work. `ui.get` of an undeclared name is an error.

Read controls inside the animation callback and redraw from them; a change restarts the animation clock.

Transport controls (window and browser): buttons in the bar for restart, step back, play/pause, step
forward, slower, faster; keys **P** play/pause, **,** / **.** step back/forward by `ui.step` seconds (pauses),
**+** / **-** double or halve the speed, **R** restart. The same bar carries any `ui.select` dropdowns.

```grid
var scale = ui.arg("scale", 2)
var mode = ui.select("mode", ["dots", "lines"])
ui.step(0.25)
gfx.canvas.init(10, 20)
if mode == "dots" {
    gfx.canvas.cell(1, 1, "red")
} else {
    gfx.canvas.line(0, 0, 10 * scale, 10, "red")
}
print(scale, mode, ui.get("mode"), ui.viewing(), ui.exporting())
```

## Grid drawing and playback

A `Grid` (from `input.grid()` or `Grid(rows)` with an array of row arrays; see [stdlib.md](stdlib.md)) paints itself onto the 2D canvas.

```text
g.draw([overlay])                   paint the grid, overlay cells on top
g.play(frames[, options])           animate a list of overlays or Grid snapshots
g.playPath(route[, options])        the route grows one cell per frame
g.playFlood(dist[, options])        a distance Map floods outward
g.cellSize                          pixels per cell (read/write)
g.colorMap                          colour map (read; assign a name or a Map)
```

An overlay is an array of `[point, colour]` pairs painted over the cells (cells off the grid are skipped).
`play`, `playPath` and `playFlood` are no-ops unless a window or GIF export is active (`--ui`, `--gif`,
browser), so they need no `ui.viewing()` guard, and they build frames lazily.

| Method | Argument | Options (defaults) |
|---|---|---|
| `g.play(frames, o)` | array of overlays, or `Grid` snapshots (`frames.push(g.copy())`; a snapshot paints itself with its own colour map) | `sps: 8`, `hold: 1` |
| `g.playPath(route, o)` | array of points, e.g. from `search.path` or `g.path` | `trail: "#e9c46a"`, `head: "white"`, `sps`, `hold` |
| `g.playFlood(dist, o)` | Map point to distance, e.g. from `g.reach`; frame k shows distance <= k * step | `color: "#e9c46a"`, `step: 1` (>= 1), `sps`, `hold` |

`sps` is steps (frames) per second and must be positive; `hold` is seconds held on the first and last frame
when exporting. Long routes are thinned for GIF export: `playPath` shows at most about 600 steps (every
n-th, always ending on the last), and cells shrink so the GIF stays under about 800 px on its long side.

`grid.trace(costs, to)` rebuilds a cheapest route (array of Points, start to goal) from a `grid.dijkstra()`
cost map, and `search.trace(costs, next, goal)` does the same for `search.dijkstra`/`astar` (pass the same
`next`), so a weighted maze can be animated with `g.playPath(...)`.

Colour maps translate cell values to colours. Every grid starts with `"default"` (dark theme: `.` floor,
`#` wall, `S` start, `E` end, `@ O X` markers, `^v<>` arrows, digits `0`-`9` a light ramp). `g.colorMap = "height"`
selects a named map (digits and letters `a`-`z` as one dark-to-light ramp; `S`, `E`, `#` as in default).
Assigning a Map merges its entries over the current map, so a script overrides only what it needs; cells with
no entry are `#c0c0d0`. An unknown map name is a TypeError.

One script for headless, window and GIF:

```grid
var g = Grid([["S", ".", ".", "#"], [".", "#", ".", "."], [".", ".", ".", "E"]])
var route = [Point(0, 0), Point(0, 1), Point(0, 2), Point(1, 2), Point(2, 2), Point(3, 2)]
print(route.len())                       # solve, print the answer
g.colorMap = {"S": "#3d7a4a", ".": "#222233"}
g.draw([[Point(1, 0), "red"]])
g.play([[[Point(0, 0), "red"]], [[Point(1, 0), "red"]]], {sps: 4})
g.playPath(route, {trail: "#e9c46a", head: "white", sps: 20})
var dist = {}
dist[Point(0, 0)] = 0
dist[Point(1, 0)] = 1
g.playFlood(dist, {color: "skyblue", step: 1, sps: 10})
```

Run it with `--ui` to watch, or `--gif out.gif`. A plain `gfx.anim.run(f)` script also works with `--gif`
(it must return `false` to end).

## Examples

### 2D checkerboard

```grid
gfx.canvas.init(20, 20)

for i in range(20) {
    for j in range(20) {
        if (i + j) % 2 == 0 {
            gfx.canvas.cell(i, j, "#4ec9b0")
        } else {
            gfx.canvas.cell(i, j, "#ce9178")
        }
    }
}
```

### 2D wave animation

```grid
gfx.canvas.init(30, 20)
var frame = 0

func drawWave(t) {
    gfx.canvas.clear()
    for x in range(30) {
        var y = ((x * 0.3 + t * 2).sin() * 5 + 15).floor()
        for row in range(y, 30) {
            gfx.canvas.cell(row, x, gfx.hsl(200, 80, 40 + row * 2))
        }
    }
    frame += 1
    return frame < 60       # a callback returning false ends the animation
}

gfx.anim.run(drawWave)
```

### Bouncing ball

```grid
gfx.canvas.init(20, 20)

var ball = {x: 10.0, y: 5.0, vx: 0.3, vy: 0.2, gravity: 0.02}
var frame = 0

func drawFrame(t) {
    gfx.canvas.clear()
    ball.vy += ball.gravity
    ball.x += ball.vx
    ball.y += ball.vy
    if ball.x < 0 or ball.x >= 20 {
        ball.vx = -ball.vx
        ball.x = max(0, min(19, ball.x))
    }
    if ball.y >= 20 {
        ball.vy = -ball.vy * 0.8
        ball.y = 19
    }
    gfx.canvas.cell(ball.y.floor(), ball.x.floor(), "#ff6b6b")
    frame += 1
    return frame < 120
}

gfx.anim.run(drawFrame)
```

### 3D cube

```grid
gfx.voxel.init(1, 0.1)

var size = 5
for x in range(size) {
    for y in range(size) {
        for z in range(size) {
            var hue = (x + y + z) * 360 / (size * 3)
            gfx.voxel.set(x, y, z, gfx.hsl(hue, 70, 50))
        }
    }
}
```

### 3D wave

```grid
gfx.voxel.init(0.5, 0.05)
var frame = 0

func drawWave(t) {
    var size = 20
    for x in range(size) {
        for z in range(size) {
            var dist = ((x - size / 2) ** 2 + (z - size / 2) ** 2).sqrt()
            var y = ((dist * 0.5 - t * 3).sin() * 3 + 5).floor()
            gfx.voxel.set(x, y, z, gfx.hsl((y * 30 + t * 50) % 360, 70, 60))
        }
    }
    frame += 1
    return frame < 30
}

gfx.anim.run(drawWave, {clear3d: true, batch3d: true})
```
