//go:build js

package main

import (
	"bufio"
	"fmt"
	"syscall/js"
	"time"
)

// Browser entry point (GOOS=js GOARCH=wasm). Meant to run inside a Web Worker (go/wasm/worker.js):
//
//	gridlang.run(src, {input, debug, args}, onOut(string), onFrame(mode, w, h, rgba)) -> error string ("" = ok)
//	gridlang.stop()
//
// The script runs on the worker's one thread; a poller goroutine pushes a frame to onFrame whenever the
// Surface version changed (it gets to run whenever the script sleeps, e.g. between animate() frames).

type jsWriter struct{ f js.Value }

func (w jsWriter) Write(p []byte) (int, error) { w.f.Invoke(string(p)); return len(p), nil }

var current *Interp

func main() {
	api := js.Global().Get("Object").New()
	api.Set("run", js.FuncOf(jsRun))
	api.Set("stop", js.FuncOf(func(this js.Value, a []js.Value) any {
		if current != nil {
			current.stop.Store(true)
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

const version = "wasm-spike"

func jsRun(this js.Value, a []js.Value) (ret any) {
	src, opts, onOut, onFrame := a[0].String(), a[1], a[2], a[3]
	defer func() {
		if r := recover(); r != nil {
			ret = fmt.Sprint("internal error: ", r)
		}
	}()
	prog, err := Parse(src)
	if err != nil {
		return err.Error()
	}
	surf := NewSurface()
	in := NewInterp(surf)
	current = in
	in.out = bufio.NewWriterSize(jsWriter{onOut}, 4096)
	in.ui = true // animate()/play() run in real time; the page shows the Surface
	in.debug = opts.Get("debug").Truthy()
	in.inputs = map[string]string{}
	in.args = map[string]string{}
	in.inputLoaded = true // never touch os.Stdin in the browser
	if v := opts.Get("input"); v.Type() == js.TypeString {
		in.inputData = v.String()
	}

	stop := make(chan struct{})
	pollDone := make(chan struct{})
	push := func() {
		mode := surf.Mode()
		var img []byte
		var w, h int
		switch mode {
		case "2d":
			m := surf.Snapshot2D()
			if m == nil {
				return
			}
			w, h, img = m.Bounds().Dx(), m.Bounds().Dy(), m.Pix
		case "3d":
			cam := NewCamera()
			cam.FitTo(surf)
			m := surf.Render3D(800, 600, cam)
			w, h, img = 800, 600, m.Pix
		default:
			return
		}
		buf := js.Global().Get("Uint8Array").New(len(img))
		js.CopyBytesToJS(buf, img)
		onFrame.Invoke(mode, w, h, buf)
	}
	go func() {
		defer close(pollDone)
		t := time.NewTicker(33 * time.Millisecond)
		defer t.Stop()
		last := ^uint64(0)
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				if v := surf.Version(); v != last {
					last = v
					push()
				}
			}
		}
	}()

	runErr := in.Run(prog)
	in.flush()
	close(stop)
	<-pollDone
	push()
	if runErr != nil {
		return runErr.Error()
	}
	return ""
}
