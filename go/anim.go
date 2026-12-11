package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"time"
)

type animation struct {
	cb      Value
	clear3d bool
	batch3d bool
}

type recorder struct {
	frames []*image.RGBA
	on     bool
	cam    *Camera
}

func (in *Interp) setupAnimation() {
	d := in.def
	d("gfx.anim.run", func(in *Interp, a []Value) Value {
		if !isCallable(arg(a, 0)) {
			throwf("gfx.anim.run() requires a function as first argument")
		}
		an := &animation{cb: a[0], batch3d: true}
		if m, ok := arg(a, 1).(*Map); ok {
			if v, ok := m.Lookup("clear3d"); ok {
				an.clear3d = truthy(v)
			}
			if v, ok := m.Lookup("batch3d"); ok {
				an.batch3d = truthy(v)
			}
			if v, ok := m.Lookup("fps"); ok && in.gifOut != "" && toNum(v) > 0 {
				in.gifStep = 1 / toNum(v) // --gif: seconds per exported frame
			}
		}
		in.anim = an
		return nil
	})
	d("gfx.anim.stop", func(in *Interp, a []Value) Value {
		if in.anim != nil {
			in.anim = nil
			in.logMsg("Animation stopped by gfx.anim.stop()")
		}
		return nil
	})
	d("gfx.anim.record", func(in *Interp, a []Value) Value {
		in.rec = &recorder{on: true}
		in.logMsg("Recording animation frames...")
		return nil
	})
	d("gfx.anim.stopRecording", func(in *Interp, a []Value) Value {
		if in.rec != nil && in.rec.on {
			in.rec.on = false
			in.logMsg(fmt.Sprintf("Recording stopped: %d frames captured", len(in.rec.frames)))
		}
		return nil
	})
	d("gfx.anim.clearRecording", func(in *Interp, a []Value) Value {
		in.rec = nil
		in.logMsg("Recording cleared")
		return nil
	})
	d("gfx.anim.frames", func(in *Interp, a []Value) Value {
		n, on := 0, false
		if in.rec != nil {
			n, on = len(in.rec.frames), in.rec.on
		}
		return fmt.Sprintf(`{"frameCount":%d,"isRecording":%v,"renderingMode":%q,"timestamp":%q}`,
			n, on, in.surf.Mode(), time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	})
	d("gfx.anim.saveGif", func(in *Interp, a []Value) Value {
		name := "animation.gif"
		if v := arg(a, 0); !isUndef(v) {
			name = jsString(v)
		}
		in.saveGIF(name, optNum(a, 1, 33))
		return nil
	})
	// viewing(): true when the output is being watched or exported (--ui or --gif); guard frame building with it.
	d("ui.viewing", func(in *Interp, a []Value) Value { return in.ui || in.gifOut != "" })
	// exporting(): true under --gif.
	d("ui.exporting", func(in *Interp, a []Value) Value { return in.gifOut != "" })
}

// saveGIF writes the recorded frames to name, delay ms per frame.
func (in *Interp) saveGIF(name string, delay float64) {
	if in.rec == nil || (!in.rec.on && len(in.rec.frames) == 0) {
		throwf("No animation frames recorded. Call gfx.anim.record() first and run an animation.")
	}
	in.rec.on = false
	if len(in.rec.frames) == 0 {
		in.logMsg("No frames to save")
		return
	}
	in.logMsg(fmt.Sprintf("Creating GIF from %d frames...", len(in.rec.frames)))
	g := &gif.GIF{}
	for _, f := range in.rec.frames {
		p := exactPaletted(f)
		if p == nil { // more than 256 colors: dither onto the fixed palette
			p = image.NewPaletted(f.Bounds(), palette.Plan9)
			draw.FloydSteinberg.Draw(p, f.Bounds(), f, image.Point{})
		}
		g.Image = append(g.Image, p)
		g.Delay = append(g.Delay, max(int(delay/10+0.5), 2))
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		throwf("Failed to encode GIF: %s", err.Error())
	}
	if err := in.writeOut(name, buf.Bytes()); err != nil {
		throwf("Failed to write GIF: %s", err.Error())
	}
	in.logMsg(fmt.Sprintf("GIF saved: %s (%d frames)", name, len(in.rec.frames)))
}

func (in *Interp) captureFrame() {
	r := in.rec
	if r == nil || !r.on {
		return
	}
	switch in.surf.Mode() {
	case "2d":
		if img := in.surf.Snapshot2D(); img != nil {
			r.frames = append(r.frames, img)
		}
	case "3d":
		if r.cam == nil {
			r.cam = NewCamera()
			r.cam.FitTo(in.surf)
		}
		r.frames = append(r.frames, in.surf.Render3D(640, 480, r.cam))
	}
}

// runAnimation drives a pending gfx.anim.run() callback until it returns false.
func (in *Interp) runAnimation() (err error) {
	a := in.anim
	if a == nil {
		return nil
	}
	exporting := in.gifOut != ""
	if exporting {
		if in.gifStep <= 0 {
			in.gifStep = 1.0 / 30
		}
		if in.rec == nil {
			in.rec = &recorder{on: true}
		}
		defer func() {
			if err == nil && in.rec != nil {
				in.saveGIF(in.gifOut, in.gifStep*1000)
			}
		}()
	}
	virt := 0.0
	start := time.Now()
	next := start
	prev := start
	frames := 0
	finish := func(msg string) {
		in.anim = nil
		el := time.Since(start).Seconds()
		in.logMsg(fmt.Sprintf(msg, frames, el, float64(frames)/el))
		in.flush()
	}
	defer func() {
		if r := recover(); r != nil {
			ge, ok := r.(*GridLangError)
			if !ok {
				panic(r)
			}
			in.flush()
			fmt.Fprintf(in.errOut(), "Animation error: %s\n", ge.Msg)
			in.anim = nil
			err = ge
		}
	}()
	for in.anim == a && !in.stop.Load() {
		frames++
		now := time.Now()
		var elapsed float64
		if exporting {
			elapsed = virt
			virt += in.gifStep
			if frames > 3600 {
				in.logMsg("--gif: stopped after 3600 frames (return false from the callback to end the animation)")
				in.anim = nil
				return nil
			}
		} else {
			elapsed = in.ctl.advance(now.Sub(prev).Seconds())
		}
		prev = now
		if a.batch3d {
			in.surf.BeginBatch()
		}
		if a.clear3d {
			in.surf.Clear3D()
		}
		res := in.call(a.cb, []Value{elapsed})
		if a.batch3d {
			in.surf.EndBatch()
		}
		if b, ok := res.(bool); ok && !b {
			finish("Animation stopped: %d frames in %.3fs (avg: %.1f fps)")
			return nil
		}
		in.captureFrame()
		in.depth = 0
		in.flush()
		if exporting {
			continue
		}
		next = next.Add(time.Second / 60)
		if d := time.Until(next); d > 0 {
			time.Sleep(d)
		} else if d < -100*time.Millisecond {
			next = time.Now()
		}
	}
	return nil
}

// exactPaletted converts f losslessly when it has at most 256 distinct colors (flat 2D grids always do; this
// avoids the very slow dither + nearest-color search), else returns nil.
func exactPaletted(f *image.RGBA) *image.Paletted {
	idx := map[[4]uint8]uint8{}
	var pal color.Palette
	b := f.Bounds()
	p := image.NewPaletted(b, nil)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			o := f.PixOffset(x, y)
			k := [4]uint8{f.Pix[o], f.Pix[o+1], f.Pix[o+2], f.Pix[o+3]}
			i, ok := idx[k]
			if !ok {
				if len(pal) == 256 {
					return nil
				}
				i = uint8(len(pal))
				idx[k] = i
				pal = append(pal, color.RGBA{k[0], k[1], k[2], k[3]})
			}
			p.Pix[p.PixOffset(x, y)] = i
		}
	}
	p.Palette = pal
	return p
}
