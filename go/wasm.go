//go:build js

package main

import (
	"bufio"
	"encoding/json"
	"sync"
	"syscall/js"
	"time"
)

// Browser entry point (GOOS=js GOARCH=wasm), hosted by js/worker.js inside a Web Worker.
//
// JS -> Go (all return immediately; results arrive through the callbacks given to start):
//
//	gridlang.start(src, {input, inputs, args, debug, w3d, h3d}, cb)
//	gridlang.control(cmd, a, b)    restart | step(dir) | pause | faster(up) | set(name, idx)
//	gridlang.camera(cmd, dx, dy)   orbit | pan | zoom | fit   (3D scenes)
//	gridlang.stop()
//
// Go -> JS callbacks: out(text), err(text), frame(mode, w, h, rgba), ctl(json), save(name, bytes), done(error|"")
//
// The script runs in its own goroutine. Go's wasm scheduler hands control back to the browser whenever the script
// sleeps (animation frames, task waits), which is when control/camera/stop messages are served; a script that never
// sleeps (pure compute) gets a periodic yield from the VM (yield_js.go), and the host falls back to Worker.terminate().

const version = "wasm"

type jsWriter struct{ f js.Value }

func (w jsWriter) Write(p []byte) (int, error) { w.f.Invoke(string(p)); return len(p), nil }

type session struct {
	in       *Interp
	surf     *Surface
	cb       js.Value
	mu       sync.Mutex // guards cam
	cam      *Camera
	w3, h3   int
	lastCtl  string
	running  bool
	stopping chan struct{}
}

var cur *session

func main() {
	api := js.Global().Get("Object").New()
	api.Set("start", js.FuncOf(jsStart))
	api.Set("control", js.FuncOf(jsControl))
	api.Set("camera", js.FuncOf(jsCamera))
	api.Set("stop", js.FuncOf(func(this js.Value, a []js.Value) any {
		if cur != nil {
			cur.in.stop.Store(true)
		}
		return nil
	}))
	api.Set("version", version)
	js.Global().Set("gridlang", api)
	if ready := js.Global().Get("gridlangReady"); ready.Type() == js.TypeFunction {
		ready.Invoke()
	}
	select {}
}

func jsStart(this js.Value, a []js.Value) any {
	src, opts, cb := a[0].String(), a[1], a[2]
	prog, err := Parse(src)
	if err != nil {
		cb.Get("done").Invoke(err.Error())
		return nil
	}
	surf := NewSurface()
	in := NewInterp(surf)
	s := &session{in: in, surf: surf, cb: cb, cam: NewCamera(), w3: 800, h3: 600, stopping: make(chan struct{})}
	if v := opts.Get("w3d"); v.Type() == js.TypeNumber {
		s.w3, s.h3 = v.Int(), opts.Get("h3d").Int()
	}
	in.out = bufio.NewWriterSize(jsWriter{cb.Get("out")}, 4096)
	in.errw = jsWriter{cb.Get("err")}
	in.ui = true // gfx.anim.run()/play() run in real time and the page shows the Surface
	in.debug = opts.Get("debug").Truthy()
	in.inputLoaded = true // never touch os.Stdin in the browser
	if v := opts.Get("input"); v.Type() == js.TypeString {
		in.inputData = v.String()
	}
	if m := opts.Get("inputs"); m.Type() == js.TypeObject {
		keys := js.Global().Get("Object").Call("keys", m)
		for i := 0; i < keys.Length(); i++ {
			k := keys.Index(i).String()
			in.inputs[k] = m.Get(k).String()
		}
	}
	if m := opts.Get("args"); m.Type() == js.TypeObject {
		keys := js.Global().Get("Object").Call("keys", m)
		for i := 0; i < keys.Length(); i++ {
			k := keys.Index(i).String()
			in.args[k] = m.Get(k).String()
		}
	}
	in.saveHook = func(name string, data []byte) error {
		buf := js.Global().Get("Uint8Array").New(len(data))
		js.CopyBytesToJS(buf, data)
		cb.Get("save").Invoke(name, buf)
		return nil
	}
	cur = s
	s.running = true
	go s.poll()
	go func() {
		err := in.Run(prog)
		in.flush()
		s.running = false
		close(s.stopping)
		s.push(true)
		msg := ""
		if err != nil && !in.stop.Load() {
			msg = err.Error()
		}
		cb.Get("done").Invoke(msg)
	}()
	return nil
}

// poll pushes a frame whenever the Surface changed and the control state whenever it changed.
func (s *session) poll() {
	t := time.NewTicker(33 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.stopping:
			return
		case <-t.C:
			s.in.out.Flush()
			s.push(false)
		}
	}
}

var lastVersion uint64 = ^uint64(0)

func (s *session) push(force bool) {
	if v := s.surf.Version(); force || v != lastVersion {
		lastVersion = v
		s.frame()
	}
	s.ctl()
}

// frame renders the current Surface (2D canvas as is, 3D through the orbit camera) and hands the pixels to JS.
func (s *session) frame() {
	var pix []byte
	var w, h int
	mode := s.surf.Mode()
	switch mode {
	case "2d":
		m := s.surf.Snapshot2D()
		if m == nil {
			return
		}
		w, h, pix = m.Bounds().Dx(), m.Bounds().Dy(), m.Pix
	case "3d":
		s.mu.Lock()
		m := s.surf.Render3D(s.w3, s.h3, s.cam)
		s.mu.Unlock()
		w, h, pix = s.w3, s.h3, m.Pix
	default:
		return
	}
	buf := js.Global().Get("Uint8Array").New(len(pix))
	js.CopyBytesToJS(buf, pix)
	s.cb.Get("frame").Invoke(mode, w, h, buf)
}

type ctlJSON struct {
	Controls  []ctlItem `json:"controls"`
	Paused    bool      `json:"paused"`
	Speed     float64   `json:"speed"`
	Animating bool      `json:"animating"`
}
type ctlItem struct {
	Name   string   `json:"name"`
	Labels []string `json:"labels"`
	Cur    int      `json:"cur"`
}

func (s *session) ctl() {
	c := s.in.ctl
	c.mu.Lock()
	st := ctlJSON{Paused: c.paused, Speed: c.speed, Animating: s.in.anim != nil, Controls: []ctlItem{}}
	for _, x := range c.list {
		st.Controls = append(st.Controls, ctlItem{x.name, x.labels, x.cur})
	}
	c.mu.Unlock()
	b, _ := json.Marshal(st)
	if js := string(b); js != s.lastCtl {
		s.lastCtl = js
		s.cb.Get("ctl").Invoke(js)
	}
}

func jsControl(this js.Value, a []js.Value) any {
	if cur == nil {
		return nil
	}
	c := cur.in.ctl
	switch a[0].String() {
	case "restart":
		c.restart()
	case "step":
		c.step(a[1].Int())
	case "pause":
		c.togglePause()
	case "faster":
		c.faster(a[1].Truthy())
	case "set":
		c.set(a[1].String(), a[2].Int())
	}
	cur.ctl()
	return nil
}

func jsCamera(this js.Value, a []js.Value) any {
	if cur == nil {
		return nil
	}
	s := cur
	s.mu.Lock()
	switch a[0].String() {
	case "orbit":
		s.cam.Orbit(-a[1].Float()*orbitRadPerPx, a[2].Float()*orbitRadPerPx)
	case "pan":
		s.cam.Pan(a[1].Float(), a[2].Float())
	case "zoom":
		s.cam.Zoom(-a[1].Float() / 100)
	case "fit":
		s.cam.FitTo(s.surf)
	}
	s.mu.Unlock()
	if s.surf.Mode() == "3d" {
		s.frame()
	}
	return nil
}
