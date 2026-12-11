package main

import (
	"bufio"
	"bytes"
	"image/gif"
	"os"
	"path/filepath"
	"testing"
)

// Grid.play / playPath / playFlood / viewing / --gif: headless = no-op, gifOut = fixed-step export.
// Frame count = floor(last + 2*hold*sps) + 1 (the first and last frame are held for `hold` seconds).
func TestPlayGIF(t *testing.T) {
	pre := `var g = Grid([["#", "."], [".", "."]])
g.colorMap = {"#": "black", ".": "white"}
g.cellSize = 4
`
	cases := []struct {
		name, src string
		frames    int
	}{
		{"play", `var frames = []
if ui.viewing() { for i in range(3) { frames.push([[Point(i % 2, 0), "red"]]) } }
g.play(frames, {"sps": 2, "hold": 1})`, 7},
		{"playGrids", `var a = g.copy()
a[Point(0, 0)] = "."
g.colorMap = "height"
g.play([g, a, g.copy()], {"sps": 2, "hold": 0})`, 3},
		{"playPath", `g.playPath([Point(0, 0), Point(1, 0), Point(1, 1)], {"sps": 2, "hold": 0})`, 3},
		{"playPath stride", `var r = range(1300).map(func(i) { return Point(i % 2, i // 650) })
g.playPath(r, {"sps": 2, "hold": 0})`, 434}, // GIF export caps long routes at ~600 frames (every 3rd step here)
		{"playFlood", `g.playFlood(Map([[Point(0, 0), 0], [Point(1, 0), 1], [Point(1, 1), 5]]), {"step": 2, "sps": 2, "hold": 0})`, 3},
	}
	run := func(src, gifOut string) (string, error) {
		var buf bytes.Buffer
		in := NewInterp(NewSurface())
		in.out = bufio.NewWriter(&buf)
		in.inputLoaded = true
		in.gifOut = gifOut
		prog, err := Parse(pre + src + "\nprint(ui.viewing(), ui.exporting())")
		if err == nil {
			err = in.Run(prog)
		}
		in.out.Flush()
		return buf.String(), err
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if out, err := run(c.src, ""); err != nil || out != "false false\n" {
				t.Fatalf("headless: %q %v", out, err)
			}
			f := filepath.Join(t.TempDir(), "p.gif")
			if _, err := run(c.src, f); err != nil {
				t.Fatal(err)
			}
			fh, _ := os.Open(f)
			defer fh.Close()
			g, err := gif.DecodeAll(fh)
			if err != nil {
				t.Fatal(err)
			}
			if len(g.Image) != c.frames {
				t.Fatalf("frames = %d, want %d", len(g.Image), c.frames)
			}
		})
	}
}
