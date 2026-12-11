package main

import (
	"math"
	"strconv"
	"sync"
)

// Script arguments (`--arg k=v`) and window controls (ui.select) plus the virtual
// animation clock the window drives (pause / speed / restart). All of it works
// headless: ui_get returns the --arg value or the default, the clock runs at 1x.

type control struct {
	name   string
	labels []string
	vals   []Value
	cur    int
	ver    int    // bumped when the script changes the options/selection
	sel    string // UI-thread binding for the dropdown
	synced int    // ver last copied into sel
}

type controls struct {
	mu     sync.Mutex
	list   []*control
	shape  int // bumped when a control is added or replaced
	gen    uint64
	seen   uint64
	paused bool
	speed  float64
	t      float64
	stepSz float64 // seconds per step button press (ui_step)
}

func newControls() *controls { return &controls{speed: 1, stepSz: 0.1} }

func (c *controls) find(name string) *control {
	for _, x := range c.list {
		if x.name == name {
			return x
		}
	}
	return nil
}

// restart rewinds the animation clock (called on any control change).
func (c *controls) restart() {
	c.mu.Lock()
	c.gen++
	c.mu.Unlock()
}

// set picks option idx of the named control (a dropdown change) and restarts the clock.
func (c *controls) set(name string, idx int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if x := c.find(name); x != nil && idx >= 0 && idx < len(x.labels) && idx != x.cur {
		x.cur, x.sel = idx, x.labels[idx]
		c.gen++
	}
}

func (c *controls) togglePause() { c.mu.Lock(); c.paused = !c.paused; c.mu.Unlock() }

func (c *controls) faster(up bool) {
	c.mu.Lock()
	if up {
		c.speed = min(c.speed*2, 16)
	} else {
		c.speed = max(c.speed/2, 1.0/16)
	}
	c.mu.Unlock()
}

// step pauses and moves the clock to the previous (dir < 0) or next step boundary.
func (c *controls) step(dir int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen != c.gen {
		c.seen, c.t = c.gen, 0
	}
	c.paused = true
	n := c.t/c.stepSz + 1e-6
	if dir > 0 {
		n = math.Floor(n) + 1
	} else {
		n = math.Ceil(n-2e-6) - 1
	}
	c.t = max(0, n*c.stepSz)
}

func (c *controls) state() (paused bool, speed float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.paused, c.speed
}

// advance moves the virtual clock by dt wall seconds and returns it.
func (c *controls) advance(dt float64) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.seen != c.gen {
		c.seen, c.t = c.gen, 0
	}
	if !c.paused {
		c.t += dt * c.speed
	}
	return c.t
}

func (in *Interp) setupControls() {
	d := in.def
	// arg(name[, default]): value of --arg name=..., converted to the default's type.
	d("ui.arg", func(in *Interp, a []Value) Value {
		name := jsString(arg(a, 0))
		def := arg(a, 1)
		s, ok := in.args[name]
		if !ok {
			if isUndef(def) {
				return nil
			}
			return def
		}
		switch def.(type) {
		case float64:
			f, err := strconv.ParseFloat(s, 64)
			if err != nil {
				throwf("arg(%q): %q is not a number", name, s)
			}
			return f
		case bool:
			return s == "true" || s == "1" || s == "yes"
		}
		if isUndef(def) {
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return f
			}
		}
		return s
	})
	// ui.select(name, options[, default]): dropdown in the window's bar; returns the current value.
	d("ui.select", func(in *Interp, a []Value) Value {
		name := jsString(arg(a, 0))
		opts, ok := seqValues(arg(a, 1))
		if !ok || len(opts) == 0 {
			throwf("ui.select() needs a name and a non-empty array of options")
		}
		c := in.ctl
		x := &control{name: name, vals: opts}
		for _, o := range opts {
			x.labels = append(x.labels, jsString(o))
		}
		pick := func(label string) bool {
			for i, l := range x.labels {
				if l == label {
					x.cur = i
					return true
				}
			}
			return false
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		old := c.find(name)
		switch {
		case old != nil && pick(old.labels[old.cur]): // re-registered: keep the choice
		case pick(in.args[name]):
		case !isUndef(arg(a, 2)) && pick(jsString(arg(a, 2))):
		}
		x.sel, x.synced, x.ver = x.labels[x.cur], 0, 0
		if old != nil {
			for i, y := range c.list {
				if y == old {
					c.list[i] = x
				}
			}
		} else {
			c.list = append(c.list, x)
		}
		c.shape++
		return x.vals[x.cur]
	})
	// ui_step(seconds): length of one step for the window's step buttons (default 0.1).
	d("ui.step", func(in *Interp, a []Value) Value {
		s, ok := arg(a, 0).(float64)
		if !ok || s <= 0 || math.IsInf(s, 0) || math.IsNaN(s) {
			throwf("ui.step() needs a positive number of seconds")
		}
		in.ctl.mu.Lock()
		in.ctl.stepSz = s
		in.ctl.mu.Unlock()
		return nil
	})
	// ui.get(name): current value of a ui.select (or of --arg name=... as a string if none).
	d("ui.get", func(in *Interp, a []Value) Value {
		name := jsString(arg(a, 0))
		c := in.ctl
		c.mu.Lock()
		defer c.mu.Unlock()
		if x := c.find(name); x != nil {
			return x.vals[x.cur]
		}
		throwf("ui.get(%q): no such control (declare it with ui.select first)", name)
		return nil
	})
}
