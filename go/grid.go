package main

import (
	"image/color"
	"math"
	"sort"
)

type Grid struct {
	Data     []Value // rows (each *Array)
	W, H     int
	Diags    bool
	CellSize int
	ColorMap *Map
	in       *Interp
}

func newGrid(in *Interp, data Value) *Grid {
	arr, ok := data.(*Array)
	if !ok || len(arr.A) == 0 {
		throwAt(in.lastLine, in.lastCol, "TypeError", "Grid requires a 2D array")
	}
	first, ok := arr.A[0].(*Array)
	if !ok {
		throwAt(in.lastLine, in.lastCol, "TypeError", "Grid requires a 2D array")
	}
	cm := namedColorMap("default")
	return &Grid{Data: arr.A, W: len(first.A), H: len(arr.A), CellSize: 10, ColorMap: cm, in: in}
}

func (g *Grid) row(y int) *Array { return g.Data[y].(*Array) }

func (g *Grid) inBounds(x, y float64) bool {
	return x >= 0 && x < float64(g.W) && y >= 0 && y < float64(g.H)
}

func (g *Grid) cell(x, y float64) Value {
	if x != float64(int(x)) || y != float64(int(y)) {
		return nil
	}
	r := g.Data[int(y)].(*Array)
	if int(x) < len(r.A) {
		return r.A[int(x)]
	}
	return nil
}

// xy unpacks (x, y, rest...) or (Point, rest...).
func gridXY(a []Value) (x, y float64, rest []Value) {
	if p, ok := arg(a, 0).(*Point); ok {
		return p.X, p.Y, a[1:]
	}
	return toNum(arg(a, 0)), toNum(arg(a, 1)), safeTail(a, 2)
}

func safeTail(a []Value, n int) []Value {
	if len(a) <= n {
		return nil
	}
	return a[n:]
}

func (g *Grid) prop(name string) Value {
	switch name {
	case "width":
		return float64(g.W)
	case "height":
		return float64(g.H)
	case "diags":
		return g.Diags
	case "cellSize":
		return float64(g.CellSize)
	case "colorMap":
		return g.ColorMap
	}
	return Undef // internal "no such property" marker, never a user value
}

// copied returns a deep copy of the cells (settings are copied too).
func (g *Grid) copied() *Grid {
	g.validateRows()
	rows := make([][]Value, g.H)
	for y := range rows {
		rows[y] = append([]Value(nil), g.row(y).A...)
	}
	return g.transformed(rows)
}

func (g *Grid) validateRows() {
	for _, r := range g.Data {
		ra, ok := r.(*Array)
		if !ok || len(ra.A) != g.W {
			throwAt(g.in.lastLine, g.in.lastCol, "TypeError", "Grid operation requires rectangular rows")
		}
	}
}

func (g *Grid) columns() [][]Value {
	g.validateRows()
	cols := make([][]Value, g.W)
	for x := range cols {
		cols[x] = make([]Value, g.H)
		for y := 0; y < g.H; y++ {
			cols[x][y] = g.row(y).A[x]
		}
	}
	return cols
}

func (g *Grid) transformed(rows [][]Value) *Grid {
	if len(rows) == 0 {
		throwAt(g.in.lastLine, g.in.lastCol, "TypeError", "Cannot transform a grid with no columns")
	}
	data := make([]Value, len(rows))
	for i, r := range rows {
		data[i] = newArr(r)
	}
	ng := newGrid(g.in, newArr(data))
	ng.Diags, ng.CellSize = g.Diags, g.CellSize
	cm := NewMap()
	g.ColorMap.Each(func(k, v Value) bool { cm.Set(k, v); return true })
	ng.ColorMap = cm
	return ng
}

func (g *Grid) member(name string) Value {
	if v := g.prop(name); !isUndef(v) {
		return v
	}
	if v := g.searchMember(name); v != nil {
		return v
	}
	m := func(fn func(in *Interp, a []Value) Value) Value { return method(name, fn) }
	switch name {
	case "get":
		return m(func(in *Interp, a []Value) Value {
			x, y, _ := gridXY(a)
			if !g.inBounds(x, y) {
				return nil
			}
			return g.cell(x, y)
		})
	case "set":
		return m(func(in *Interp, a []Value) Value {
			x, y, rest := gridXY(a)
			if !g.inBounds(x, y) {
				throwAt(in.lastLine, in.lastCol, "IndexError", "Grid index out of bounds: (%s, %s)", numStr(x), numStr(y))
			}
			if x == float64(int(x)) && y == float64(int(y)) {
				if len(rest) > 0 {
					g.row(int(y)).A[int(x)] = rest[0]
				} else {
					g.row(int(y)).A[int(x)] = nil
				}
			}
			return nil
		})
	case "inBounds":
		return m(func(in *Interp, a []Value) Value { x, y, _ := gridXY(a); return g.inBounds(x, y) })
	case "neighbors":
		return m(func(in *Interp, a []Value) Value {
			x, y, rest := gridXY(a)
			cb := arg(rest, 0)
			dirs := [][2]float64{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}
			if g.Diags {
				dirs = [][2]float64{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}
			}
			for _, d := range dirs {
				nx, ny := x+d[0], y+d[1]
				if g.inBounds(nx, ny) {
					in.call(cb, []Value{nx, ny, g.cell(nx, ny)})
				}
			}
			return nil
		})
	case "n4", "n8":
		diag := name == "n8"
		return m(func(in *Interp, a []Value) Value {
			x, y, _ := gridXY(a)
			dirs := [][2]float64{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}
			if diag {
				dirs = [][2]float64{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}
			}
			var out []Value
			for _, d := range dirs {
				if nx, ny := x+d[0], y+d[1]; g.inBounds(nx, ny) {
					out = append(out, newPoint([]Value{nx, ny}))
				}
			}
			return newArr(out)
		})
	case "points": // points(value or predicate) -> every matching cell as a Point
		return m(func(in *Interp, a []Value) Value {
			var out []Value
			for y := 0; y < g.H; y++ {
				for x := 0; x < g.W; x++ {
					c := g.cell(float64(x), float64(y))
					var hit bool
					if isCallable(arg(a, 0)) {
						hit = truthy(in.call(arg(a, 0), []Value{c}))
					} else {
						hit = equalValues(c, arg(a, 0))
					}
					if hit {
						out = append(out, newPoint([]Value{float64(x), float64(y)}))
					}
				}
			}
			return newArr(out)
		})
	case "visit":
		return m(func(in *Interp, a []Value) Value {
			for y := 0; y < g.H; y++ {
				for x := 0; x < g.W; x++ {
					in.call(arg(a, 0), []Value{float64(x), float64(y), g.cell(float64(x), float64(y))})
				}
			}
			return nil
		})
	case "find":
		return m(func(in *Interp, a []Value) Value {
			for y := 0; y < g.H; y++ {
				for x := 0; x < g.W; x++ {
					if truthy(in.call(arg(a, 0), []Value{g.cell(float64(x), float64(y))})) {
						return newArr([]Value{float64(x), float64(y)})
					}
				}
			}
			return nil
		})
	case "count":
		return m(func(in *Interp, a []Value) Value {
			n := 0
			for y := 0; y < g.H; y++ {
				for x := 0; x < g.W; x++ {
					if equalValues(g.cell(float64(x), float64(y)), arg(a, 0)) {
						n++
					}
				}
			}
			return float64(n)
		})
	case "rows":
		return m(func(in *Interp, a []Value) Value {
			g.validateRows()
			out := make([]Value, g.H)
			for y := range out {
				out[y] = newArr(append([]Value(nil), g.row(y).A...))
			}
			return newArr(out)
		})
	case "columns":
		return m(func(in *Interp, a []Value) Value {
			cols := g.columns()
			out := make([]Value, len(cols))
			for i, c := range cols {
				out[i] = newArr(c)
			}
			return newArr(out)
		})
	case "len":
		return m(func(in *Interp, a []Value) Value { return float64(g.H) })
	case "copy":
		return m(func(in *Interp, a []Value) Value { return g.copied() })
	case "map": // g.map(func(cell, p)) -> new Grid of the results
		return m(func(in *Interp, a []Value) Value {
			fn := arg(a, 0)
			if !isCallable(fn) {
				throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.map() requires a function")
			}
			g.validateRows()
			rows := make([][]Value, g.H)
			for y := range rows {
				rows[y] = make([]Value, g.W)
				for x := 0; x < g.W; x++ {
					rows[y][x] = in.call(fn, []Value{g.row(y).A[x], &Point{X: float64(x), Y: float64(y)}})
				}
			}
			return g.transformed(rows)
		})
	case "transpose":
		return m(func(in *Interp, a []Value) Value { return g.transformed(g.columns()) })
	case "rotateCW":
		return m(func(in *Interp, a []Value) Value {
			cols := g.columns()
			for _, c := range cols {
				for i, j := 0, len(c)-1; i < j; i, j = i+1, j-1 {
					c[i], c[j] = c[j], c[i]
				}
			}
			return g.transformed(cols)
		})
	case "rotateCCW":
		return m(func(in *Interp, a []Value) Value {
			cols := g.columns()
			for i, j := 0, len(cols)-1; i < j; i, j = i+1, j-1 {
				cols[i], cols[j] = cols[j], cols[i]
			}
			return g.transformed(cols)
		})
	case "draw":
		return m(func(in *Interp, a []Value) Value {
			g.paintCells(in, parseOverlay(in, arg(a, 0)))
			return nil
		})
	case "play": // g.play(frames[, {sps, hold}]): frames = array of draw() overlays, shown in order
		return m(func(in *Interp, a []Value) Value {
			frames, ok := arg(a, 0).(*Array)
			if !ok {
				throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.play() requires an array of frames (each a draw() overlay)")
			}
			sps, hold := playOpts(in, arg(a, 1))
			g.startPlay(in, len(frames.A), sps, hold, func(k int) (*Grid, []cellOv) {
				if fg, ok := frames.A[k].(*Grid); ok { // a Grid snapshot paints itself
					return fg, nil
				}
				return g, parseOverlay(in, frames.A[k])
			})
			return nil
		})
	case "playPath": // g.playPath(route[, {trail, head, sps, hold}]): the route grows one cell per frame
		return m(func(in *Interp, a []Value) Value {
			route, ok := seqValues(arg(a, 0))
			if !ok {
				throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.playPath() requires an array of points")
			}
			o, _ := arg(a, 1).(*Map)
			trail, head := optColor(in, o, "trail", "#e9c46a"), optColor(in, o, "head", "#ffffff")
			sps, hold := playOpts(in, o)
			pts := make([]cellOv, len(route))
			for i, p := range route {
				pts[i].x, pts[i].y = overlayXY(in, p)
			}
			// a GIF of a very long route is capped at ~600 frames by showing every stride-th step (the last always)
			stride := 1
			if in.gifOut != "" && len(pts) > 600 {
				stride = (len(pts) + 599) / 600
			}
			nf := (len(pts)-1)/stride + 1
			if (nf-1)*stride < len(pts)-1 {
				nf++
			}
			g.startPlay(in, nf, sps, hold, func(k int) (*Grid, []cellOv) {
				k = min(k*stride, len(pts)-1)
				out := make([]cellOv, 0, k+1)
				for _, p := range pts[:k] {
					out = append(out, cellOv{p.x, p.y, trail})
				}
				return g, append(out, cellOv{pts[k].x, pts[k].y, head})
			})
			return nil
		})
	case "playFlood": // g.playFlood(dist[, {color, step, sps, hold}]): dist = Map point -> distance; frame k shows distance <= k*step
		return m(func(in *Interp, a []Value) Value {
			dist, ok := arg(a, 0).(*Map)
			if !ok {
				throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.playFlood() requires a Map of point -> distance")
			}
			o, _ := arg(a, 1).(*Map)
			col := optColor(in, o, "color", "#e9c46a")
			step := 1.0
			if o != nil {
				if v, ok := o.Lookup("step"); ok {
					step = toNum(v)
				}
			}
			if step < 1 {
				throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.playFlood() step must be >= 1")
			}
			sps, hold := playOpts(in, o)
			var items []cellOv
			var lvl []int
			far := 0
			dist.Each(func(k, v Value) bool {
				l := int(math.Floor(toNum(v) / step))
				far = max(far, l)
				var c cellOv
				c.x, c.y = overlayXY(in, k)
				c.c = col
				items, lvl = append(items, c), append(lvl, l)
				return true
			})
			// items grouped by level, so frame k = the first cnt[k] of them
			order := make([]int, len(items))
			for i := range order {
				order[i] = i
			}
			sort.SliceStable(order, func(i, j int) bool { return lvl[order[i]] < lvl[order[j]] })
			sorted := make([]cellOv, len(items))
			cnt := make([]int, far+2)
			for i, o := range order {
				sorted[i] = items[o]
				cnt[lvl[o]+1]++
			}
			for i := 1; i < len(cnt); i++ {
				cnt[i] += cnt[i-1]
			}
			g.startPlay(in, far+1, sps, hold, func(k int) (*Grid, []cellOv) { return g, sorted[:cnt[k+1]] })
			return nil
		})
	}
	return nil
}

// cellOv is one overlay cell: a grid position and the color painted over it.
type cellOv struct {
	x, y int
	c    color.RGBA
}

// overlayXY reads a Point or [x, y].
func overlayXY(in *Interp, v Value) (int, int) {
	switch pt := v.(type) {
	case *Point:
		return int(math.Floor(pt.X)), int(math.Floor(pt.Y))
	case *Array:
		return int(math.Floor(toNum(arg(pt.A, 0)))), int(math.Floor(toNum(arg(pt.A, 1))))
	}
	throwAt(in.lastLine, in.lastCol, "TypeError", "overlay point must be a Point or [x, y]")
	return 0, 0
}

// parseOverlay turns an array of [point, color] pairs (or null) into cells.
func parseOverlay(in *Interp, overlay Value) []cellOv {
	ov, ok := overlay.(*Array)
	if !ok {
		if overlay != nil && !isUndef(overlay) {
			throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.draw() overlay must be an array of [point, color] pairs")
		}
		return nil
	}
	out := make([]cellOv, 0, len(ov.A))
	for _, e := range ov.A {
		pr, ok := e.(*Array)
		if !ok || len(pr.A) != 2 {
			throwAt(in.lastLine, in.lastCol, "TypeError", "Grid.draw() overlay must be an array of [point, color] pairs")
		}
		x, y := overlayXY(in, pr.A[0])
		if c, ok := ParseColor(jsString(pr.A[1])); ok {
			out = append(out, cellOv{x, y, c})
		}
	}
	return out
}

func optColor(in *Interp, o *Map, key, def string) color.RGBA {
	s := def
	if o != nil {
		if v, ok := o.Lookup(key); ok {
			s = jsString(v)
		}
	}
	c, ok := ParseColor(s)
	if !ok {
		throwAt(in.lastLine, in.lastCol, "TypeError", "bad color %q for %s", s, key)
	}
	return c
}

// playOpts reads sps (frames per second, default 8) and hold (seconds on the first/last frame when exporting).
func playOpts(in *Interp, o Value) (sps, hold float64) {
	sps, hold = 8, 1
	if m, ok := o.(*Map); ok {
		if v, ok := m.Lookup("sps"); ok {
			sps = toNum(v)
		}
		if v, ok := m.Lookup("hold"); ok {
			hold = toNum(v)
		}
	}
	if sps <= 0 {
		throwAt(in.lastLine, in.lastCol, "TypeError", "play: sps must be positive")
	}
	return
}

// startPlay installs the animation behind play/playPath/playFlood: n frames, frameAt(k) gives frame k's grid
// (a snapshot Grid frame paints itself) and overlay.
// A no-op unless a window (--ui) or a GIF export (--gif) is active.
func (g *Grid) startPlay(in *Interp, n int, sps, hold float64, frameAt func(k int) (*Grid, []cellOv)) {
	if !in.ui && in.gifOut == "" || n == 0 {
		return
	}
	last := n - 1
	exporting := in.gifOut != ""
	if exporting {
		in.gifStep = 1 / sps
	}
	in.anim = &animation{batch3d: true, cb: &Builtin{Name: "play", Fn: func(in *Interp, b []Value) Value {
		t := toNum(arg(b, 0)) * sps
		if exporting && t > float64(last)+2*hold*sps {
			return false
		}
		k := min(max(int(math.Floor(t+1e-6)-hold*sps), 0), last)
		fg, ovs := frameAt(k)
		fg.paintCells(in, ovs)
		return nil
	}}}
}

// paintCells draws the grid on the 2D surface with ovs painted over the cells (off-grid cells are skipped).
func (g *Grid) paintCells(in *Interp, ovs []cellOv) {
	cells := make([][]color.RGBA, g.H)
	for y := range cells {
		cells[y] = make([]color.RGBA, g.W)
		for x := range cells[y] {
			cell := g.cell(float64(x), float64(y))
			cv, found := g.ColorMap.Lookup(cell)
			if _, isNum := cell.(float64); !found && isNum { // digit grids hold numbers; the maps key them as "5"
				cv, _ = g.ColorMap.Lookup(jsString(cell))
			}
			cs := colorMapFallback
			if truthy(cv) {
				cs = jsString(cv)
			}
			c, ok := ParseColor(cs)
			if !ok {
				c = color.RGBA{0xc0, 0xc0, 0xd0, 255}
			}
			cells[y][x] = c
		}
	}
	for _, o := range ovs {
		if o.x >= 0 && o.y >= 0 && o.x < g.W && o.y < g.H {
			cells[o.y][o.x] = o.c
		}
	}
	cs := g.CellSize
	if in.gifOut != "" { // keep exported GIFs under ~800px on the long side
		cs = min(cs, max(1, 800/max(g.W, g.H)))
	}
	in.surf.DrawGrid(cells, cs)
}
