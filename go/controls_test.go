package main

import (
	"bufio"
	"bytes"
	"strings"
	"testing"
)

// Go-only: --arg values, ui_select/ui_get and the virtual animation clock.
func TestControls(t *testing.T) {
	run := func(args map[string]string, src string) string {
		var buf bytes.Buffer
		in := NewInterp(NewSurface())
		in.out = bufio.NewWriter(&buf)
		in.inputLoaded = true
		in.args = args
		prog, err := Parse(src)
		if err == nil {
			err = in.Run(prog)
		}
		in.out.Flush()
		if err != nil {
			return "ERR " + err.Error()
		}
		return strings.TrimSpace(buf.String())
	}
	cases := []struct {
		args map[string]string
		src  string
		want string
	}{
		{nil, `print(ui.arg("n", 5), ui.arg("s"), ui.arg("b", true))`, "5 null true"},
		{map[string]string{"n": "7", "s": "x", "b": "false", "f": "2.5"}, `print(ui.arg("n", 5) + 1, ui.arg("s"), ui.arg("b", true), ui.arg("f"), ui.arg("z", "d"))`, "8 x false 2.5 d"},
		{nil, `print(ui.select("m", ["a", "b"]), ui.get("m"))`, "a a"},
		{map[string]string{"m": "b"}, `print(ui.select("m", ["a", "b"]), ui.get("m"))`, "b b"},
		{nil, `print(ui.select("r", [1, 2, 3], 2), ui.get("r") + 1)`, "2 3"},
		{map[string]string{"r": "3"}, `ui.select("r", [1, 2, 3]); print(ui.get("r") + 1)`, "4"},
	}
	for _, c := range cases {
		if got := run(c.args, c.src); got != c.want {
			t.Errorf("%s\n want %q\n got  %q", c.src, c.want, got)
		}
	}
	for _, src := range []string{`ui.get("nope")`, `ui.select("x", [])`, `ui.arg("n", 1)`} {
		args := map[string]string(nil)
		if strings.HasPrefix(src, "ui.arg") {
			args = map[string]string{"n": "zz"}
		}
		if got := run(args, src); !strings.HasPrefix(got, "ERR") {
			t.Errorf("%s: expected an error, got %q", src, got)
		}
	}

	c := newControls()
	if got := c.advance(0.5); got != 0.5 {
		t.Errorf("clock %v", got)
	}
	c.togglePause()
	if got := c.advance(1); got != 0.5 {
		t.Errorf("paused clock moved: %v", got)
	}
	c.togglePause()
	c.faster(true)
	if got := c.advance(1); got != 2.5 {
		t.Errorf("2x clock %v", got)
	}
	c.stepSz = 0.5
	c.step(1)
	if p, _ := c.state(); !p || c.t != 3 {
		t.Errorf("step fwd: t=%v paused=%v", c.t, p)
	}
	c.step(-1)
	c.step(-1)
	if c.t != 2 {
		t.Errorf("step back: t=%v", c.t)
	}
	c.restart()
	c.togglePause()
	if got := c.advance(0.25); got != 0.5 {
		t.Errorf("restart %v", got)
	}
}
