//go:build !js

package main

import (
	"fmt"
	"image"
	"math"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// uiApp is the state behind the --ui window. All fields are touched on the
// UI thread (view/input) except finished, which is atomic.
type uiApp struct {
	s        *Surface
	cam      *Camera
	win      *mygo.Window
	title    string
	ctl      *controls // script controls + clock (may be nil)
	finished atomic.Bool
	quit     func() // test hook; defaults to closing the window

	bmp     *ui.Bitmap
	bmpVer  uint64
	bmpMode string
	bmpW    int
	bmpH    int
	camGen  uint64
	bmpGen  uint64
	fitted  bool
	size2D  image.Point
	down    bool
	panning bool
	lastX   float32
	lastY   float32

	debug    atomic.Bool // F3 overlay
	updTimes []time.Time // recent surface-update draws (for fps)
	lastVer  uint64
	frameMS  float64 // last draw cost (render + upload)
}

var (
	uiMuted = ui.RGB(140, 140, 150)
	uiBG    = ui.RGB(24, 24, 28)
	uiBar   = ui.RGB(36, 36, 42)
)

// RunUI opens the native window and blocks until it is closed. done (may be
// nil) is closed by the caller when the script finishes; onClose (may be
// nil) runs once after the user closes the window.
func RunUI(s *Surface, title string, ctl *controls, done <-chan struct{}, onClose func()) error {
	a := &uiApp{s: s, cam: NewCamera(), title: title, ctl: ctl}
	stop := make(chan struct{})
	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           title,
			Width:           900,
			Height:          700,
			MinWidth:        320,
			MinHeight:       240,
			BackgroundColor: "#18181c",
			Content:         ui.View(a.view),
		})
		a.win.OnClosed(func() {
			close(stop)
			if onClose != nil {
				onClose()
			}
			mygo.App.Quit()
		})
		go a.poll(stop, done)
	})
	return mygo.App.Run()
}

// poll wakes the UI only when the surface changed (or the script finished).
func (a *uiApp) poll(stop <-chan struct{}, done <-chan struct{}) {
	t := time.NewTicker(33 * time.Millisecond)
	defer t.Stop()
	last := ^uint64(0)
	lastMode := ""
	tick := 0
	lastShape := -1
	for {
		select {
		case <-stop:
			return
		case <-done:
			done = nil // nil channel blocks forever: fire once
			a.finished.Store(true)
			a.win.Update(func() { a.win.SetTitle(a.title + " — finished") })
		case <-t.C:
			v, m := a.s.Version(), a.s.Mode()
			tick++
			shape := a.ctlShape()
			if v != last || m != lastMode || shape != lastShape || (a.debug.Load() && tick%15 == 0) {
				last, lastMode, lastShape = v, m, shape
				a.win.Update(func() {})
			}
		}
	}
}

func (a *uiApp) close() {
	if a.quit != nil {
		a.quit()
	} else if a.win != nil {
		a.win.Close()
	}
}

func (a *uiApp) view(c *ui.Context) {
	mode := a.s.Mode()
	root := ui.Column(c).Fill().Background(uiBG)
	c.OnShortcut(0, ui.KeyEscape, a.close)
	c.OnShortcut(0, ui.KeyF3, func() { a.debug.Store(!a.debug.Load()); a.win.Update(func() {}) })
	c.OnShortcut(ui.Ctrl, ui.KeyQ, a.close)
	if a.ctl != nil {
		poke := func() { a.win.Update(func() {}) }
		c.OnShortcut(0, ui.KeyP, func() { a.ctl.togglePause(); poke() })
		c.OnShortcut(0, ui.KeyEqual, func() { a.ctl.faster(true); poke() })
		c.OnShortcut(0, ui.KeyMinus, func() { a.ctl.faster(false); poke() })
		c.OnShortcut(0, ui.KeyR, func() { a.ctl.restart(); poke() })
		c.OnShortcut(0, ui.KeyComma, func() { a.ctl.step(-1); poke() })
		c.OnShortcut(0, ui.KeyPeriod, func() { a.ctl.step(1); poke() })
	}
	root.Children(func() {
		stage := ui.Box(c).Grow(1).Background(uiBG)
		stage.Draw(func(p *ui.Painter, r ui.Rect) { a.draw(p, r, mode) })
		if mode == "3d" {
			stage.HandleInput(a.input)
			stage.Cursor(ui.CursorGrab)
		}
		bar := ui.Row(c).Padding(4, 10, 4, 10).Gap(14).Background(uiBar)
		bar.Children(func() {
			a.transport(c)
			a.controlBar(c)
			ui.Text(c, a.status(mode)).FontSize(12).TextColor(uiMuted)
		})
	})
}

func (a *uiApp) ctlShape() int {
	if a.ctl == nil {
		return 0
	}
	a.ctl.mu.Lock()
	defer a.ctl.mu.Unlock()
	return a.ctl.shape
}

const (
	svgOpen  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor">`
	svgPlay  = svgOpen + `<path d="M7 4l13 8-13 8z"/></svg>`
	svgPause = svgOpen + `<path d="M6 4h4v16H6zM14 4h4v16h-4z"/></svg>`
	svgNext  = svgOpen + `<path d="M4 4l11 8-11 8zM17 4h3v16h-3z"/></svg>`
	svgPrev  = svgOpen + `<path d="M20 4L9 12l11 8zM4 4h3v16H4z"/></svg>`
	svgRest  = svgOpen + `<path d="M12 5V1L6 6l6 5V7a6 6 0 1 1-6 6H4a8 8 0 1 0 8-8z"/></svg>`
	svgSlow  = svgOpen + `<path d="M5 11h14v2H5z"/></svg>`
	svgFast  = svgOpen + `<path d="M5 11h14v2H5zM11 5h2v14h-2z"/></svg>`
)

var icons = map[string]*ui.SVG{} // UI thread only

func icon(name, src string) *ui.SVG {
	if v, ok := icons[name]; ok {
		return v
	}
	v, err := ui.ParseSVG([]byte(src))
	if err != nil {
		panic(err)
	}
	icons[name] = v
	return v
}

// transport builds the restart / step / play-pause / speed buttons.
func (a *uiApp) transport(c *ui.Context) {
	if a.ctl == nil {
		return
	}
	paused, speed := a.ctl.state()
	poke := func() { a.win.Update(func() {}) }
	btn := func(name, src, tip string, fn func()) {
		ui.Button(c, "").Label(tip).Padding(4, 8).Children(func() {
			ui.Icon(c, icon(name, src)).FontSize(14)
		}).OnClick(func() { fn(); poke() })
	}
	btn("rest", svgRest, "Restart (R)", a.ctl.restart)
	btn("prev", svgPrev, "Step back (,)", func() { a.ctl.step(-1) })
	if paused {
		btn("play", svgPlay, "Play (P)", a.ctl.togglePause)
	} else {
		btn("pause", svgPause, "Pause (P)", a.ctl.togglePause)
	}
	btn("next", svgNext, "Step forward (.)", func() { a.ctl.step(1) })
	btn("slow", svgSlow, "Slower (-)", func() { a.ctl.faster(false) })
	ui.Text(c, fmt.Sprintf("%.2gx", speed)).FontSize(12).TextColor(uiMuted)
	btn("fast", svgFast, "Faster (+)", func() { a.ctl.faster(true) })
}

// controlBar builds one dropdown per ui_select; a change restarts the clock.
func (a *uiApp) controlBar(c *ui.Context) {
	if a.ctl == nil {
		return
	}
	a.ctl.mu.Lock()
	list := append([]*control(nil), a.ctl.list...)
	a.ctl.mu.Unlock()
	for _, x := range list {
		ui.Text(c, x.name).FontSize(12).TextColor(uiMuted)
		ui.Select(c, &x.sel, x.labels)
		a.ctl.mu.Lock()
		for i, l := range x.labels {
			if l == x.sel && i != x.cur {
				x.cur = i
				a.ctl.gen++
			}
		}
		a.ctl.mu.Unlock()
	}
}

func (a *uiApp) status(mode string) string {
	s := mode
	if a.ctl != nil {
		p, sp := a.ctl.state()
		_ = sp
		if p {
			s += " · paused"
		}
		s += " · P play/pause · , . step · +/- speed · R restart"
	}
	switch mode {
	case "2d":
		if a.size2D.X > 0 {
			s += fmt.Sprintf(" · %d×%d px", a.size2D.X, a.size2D.Y)
		}
		s += " · F3: stats"
	case "3d":
		s += " · F3: stats · drag: orbit · shift/right-drag: pan · wheel: zoom · double-click: fit"
	}
	if a.finished.Load() {
		s += " · script finished"
	}
	return s
}

// show pushes img into the (reused) bitmap.
func (a *uiApp) show(img *image.RGBA, pixelated bool) *ui.Bitmap {
	if a.bmp == nil {
		a.bmp = ui.NewBitmap(img)
		if pixelated {
			a.bmp.Pixelated()
		}
		return a.bmp
	}
	a.bmp.Update(img)
	return a.bmp
}

func (a *uiApp) draw(p *ui.Painter, r ui.Rect, mode string) {
	t0 := time.Now()
	ver := a.s.Version()
	a.drawScene(p, r, mode)
	if !a.debug.Load() {
		return
	}
	if ver != a.lastVer {
		a.lastVer = ver
		a.frameMS = float64(time.Since(t0).Microseconds()) / 1000
		a.updTimes = append(a.updTimes, t0)
	}
	cut := t0.Add(-time.Second)
	for len(a.updTimes) > 0 && a.updTimes[0].Before(cut) {
		a.updTimes = a.updTimes[1:]
	}
	lines := []string{
		fmt.Sprintf("%d fps · draw %.1f ms", len(a.updTimes), a.frameMS),
		fmt.Sprintf("mode %s · %d voxels · v%d", mode, a.s.VoxelCount(), ver),
	}
	if mode == "3d" {
		lines = append(lines, fmt.Sprintf("%d×%d · yaw %.0f° pitch %.0f° · scale %.2f", a.bmpW, a.bmpH,
			a.cam.Yaw*180/math.Pi, a.cam.Pitch*180/math.Pi, a.cam.Scale))
	}
	box := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: 330, H: float32(len(lines))*16 + 10}
	p.Fill(box, ui.RGBA(0, 0, 0, 0.7), 4)
	for i, l := range lines {
		p.Text(box.X+8, box.Y+5+float32(i)*16, l, 12, ui.RGB(120, 230, 140))
	}
}

func (a *uiApp) drawScene(p *ui.Painter, r ui.Rect, mode string) {
	switch mode {
	case "2d":
		ver := a.s.Version()
		if a.bmp == nil || a.bmpMode != "2d" || a.bmpVer != ver {
			img := a.s.Snapshot2D()
			if img == nil || img.Bounds().Empty() {
				return
			}
			a.size2D = img.Bounds().Size()
			a.bmp = nil // 2D <-> 3D switch or new size: fresh bitmap
			a.show(img, true)
			a.bmpMode, a.bmpVer = "2d", ver
		}
		p.Image(a.bmp, r, ui.Contain)
	case "3d":
		if !a.fitted {
			a.cam.FitTo(a.s)
			a.fitted = true
			a.camGen++
		}
		sc := p.Scale()
		w, h := max(1, int(r.W*sc)), max(1, int(r.H*sc))
		ver := a.s.Version()
		if a.bmp == nil || a.bmpMode != "3d" || a.bmpVer != ver || a.bmpW != w || a.bmpH != h || a.bmpGen != a.camGen {
			img := a.s.Render3D(w, h, a.cam)
			if img == nil {
				return
			}
			if a.bmpMode != "3d" || a.bmpW != w || a.bmpH != h {
				a.bmp = nil
			}
			a.show(img, false)
			a.bmpMode, a.bmpVer, a.bmpW, a.bmpH, a.bmpGen = "3d", ver, w, h, a.camGen
		}
		p.Image(a.bmp, r, ui.FillBox)
	default:
		msg := "console mode — no drawing yet"
		p.Text(r.X+r.W/2-float32(len(msg))*3.6, r.Y+r.H/2-8, msg, 14, uiMuted)
	}
}

// orbitRadPerPx converts pointer pixels to radians (Orbit takes radians).
const orbitRadPerPx = 0.008

// Camera conventions used here: Orbit(dx, dy) takes radians (pixels * orbitRadPerPx),
// Pan(dx, dy) pointer pixel deltas, Zoom(n) takes wheel notches (positive =
// zoom in).
func (a *uiApp) input(ev ui.InputEvent) bool {
	switch ev.Kind {
	case ui.InputPointerDown:
		a.down = true
		a.panning = ev.Button != 0 || ev.Mods&ui.Shift != 0
		a.lastX, a.lastY = ev.X, ev.Y
		if ev.Clicks == 2 {
			a.cam.FitTo(a.s)
			a.camGen++
			a.down = false
		}
		return true
	case ui.InputPointerMove:
		if !a.down {
			return false
		}
		dx, dy := float64(ev.X-a.lastX), float64(ev.Y-a.lastY)
		a.lastX, a.lastY = ev.X, ev.Y
		if a.panning {
			a.cam.Pan(dx, dy)
		} else {
			a.cam.Orbit(-dx*orbitRadPerPx, dy*orbitRadPerPx)
		}
		a.camGen++
		return true
	case ui.InputPointerUp:
		a.down = false
		return true
	case ui.InputScroll:
		a.cam.Zoom(-float64(ev.DY) / 100)
		a.camGen++
		return true
	}
	return false
}
