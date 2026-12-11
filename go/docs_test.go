//go:build !js

package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The docs are tested: every fenced block in README.md and docs/*.md that is tagged `grid` is run, so an example
// that stops working fails `go test`. Fence tags:
//
//	```grid              parsed and run headless; must succeed
//	```grid norun        parsed only (needs a window, input data or is a fragment that still parses)
//	```grid error TEXT   must fail, and the error message must contain TEXT
//
// Anything else (text, bash, ...) is ignored. TestDocsCoverage checks the reverse direction: every builtin appears
// somewhere in the docs.

type docBlock struct {
	file string
	line int
	mode string // run | norun | error
	want string
	src  string
}

func docFiles(t *testing.T) []string {
	files := []string{"../README.md"}
	more, _ := filepath.Glob("../docs/*.md")
	files = append(files, more...)
	for _, f := range files {
		if _, err := os.Stat(f); err != nil {
			t.Skip("docs not present")
		}
	}
	return files
}

func docBlocks(t *testing.T, file string) []docBlock {
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out []docBlock
	lines := strings.Split(string(b), "\n")
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if !strings.HasPrefix(l, "```") {
			continue
		}
		info := strings.Fields(strings.TrimPrefix(l, "```"))
		j := i + 1
		for j < len(lines) && !strings.HasPrefix(lines[j], "```") {
			j++
		}
		if len(info) > 0 && info[0] == "grid" {
			blk := docBlock{file: filepath.Base(file), line: i + 1, mode: "run", src: strings.Join(lines[i+1:j], "\n") + "\n"}
			if len(info) > 1 {
				switch info[1] {
				case "norun":
					blk.mode = "norun"
				case "error":
					blk.mode, blk.want = "error", strings.Join(info[2:], " ")
				default:
					t.Errorf("%s:%d: unknown fence tag %q", blk.file, blk.line, l)
				}
			}
			out = append(out, blk)
		}
		i = j
	}
	return out
}

func TestDocsExamples(t *testing.T) {
	for _, f := range docFiles(t) {
		for _, blk := range docBlocks(t, f) {
			t.Run(blk.file+":"+strconv.Itoa(blk.line), func(t *testing.T) {
				prog, err := Parse(blk.src)
				if blk.mode == "norun" {
					if err != nil {
						t.Fatalf("does not parse: %v", err)
					}
					return
				}
				var buf bytes.Buffer
				done := make(chan error, 1)
				go func() {
					if err != nil {
						done <- err
						return
					}
					in := NewInterp(NewSurface())
					in.out = bufio.NewWriter(&buf)
					in.inputLoaded = true
					done <- in.Run(prog)
				}()
				select {
				case err = <-done:
				case <-time.After(10 * time.Second):
					t.Fatal("timed out")
				}
				switch {
				case blk.mode == "error" && err == nil:
					t.Fatalf("expected an error containing %q, but it ran", blk.want)
				case blk.mode == "error" && !strings.Contains(err.Error(), blk.want):
					t.Fatalf("expected an error containing %q, got: %v", blk.want, err)
				case blk.mode == "run" && err != nil:
					t.Fatalf("%v", err)
				}
			})
		}
	}
}

func itoa(n int) string {
	return strings.TrimSpace(strings.Repeat(" ", 0) + string(rune('0'+0)) + "")[:0] + func() string { return fmtInt(n) }()
}

func fmtInt(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for ; n > 0; n /= 10 {
		d = append([]byte{byte('0' + n%10)}, d...)
	}
	return string(d)
}

func TestEditorNamesFresh(t *testing.T) {
	got, err := os.ReadFile("vscode/builtins.json")
	if err != nil {
		t.Skip("no vscode/builtins.json")
	}
	if strings.TrimSpace(string(got)) != namesJSON() {
		t.Fatal("vscode/builtins.json is stale: run go/wasm/build.sh")
	}
	js, err := os.ReadFile("../js/names.js")
	if err != nil {
		t.Fatal("js/names.js is missing: run go/wasm/build.sh")
	}
	if strings.TrimSpace(string(js)) != "window.GRIDLANG_NAMES = "+namesJSON()+";" {
		t.Fatal("js/names.js is stale: run go/wasm/build.sh")
	}
}

func TestDocsCoverage(t *testing.T) {
	var all strings.Builder
	for _, f := range docFiles(t) {
		b, _ := os.ReadFile(f)
		all.Write(b)
	}
	docs := all.String()
	members, methods, globals := builtinNames()
	word := func(name string) bool {
		return regexp.MustCompile(`(^|[^A-Za-z0-9_])` + regexp.QuoteMeta(name) + `([^A-Za-z0-9_]|$)`).MatchString(docs)
	}
	for _, n := range members {
		if !word(n) {
			t.Errorf("undocumented: %s", n)
		}
	}
	for _, n := range globals {
		if !word(n) {
			t.Errorf("undocumented global: %s", n)
		}
	}
	for _, n := range methods {
		if !strings.Contains(docs, "."+n+"(") && !word(n+"(") {
			t.Errorf("undocumented method: %s", n)
		}
	}
}

// One naming rule: no underscores in builtin names (lowerCamel members, PascalCase types).
func TestNoUnderscoreNames(t *testing.T) {
	members, methods, globals := builtinNames()
	for _, n := range append(append(members, methods...), globals...) {
		if strings.Contains(n, "_") {
			t.Errorf("builtin %q has an underscore", n)
		}
	}
}

// The browser's help panel (js/ui.js) must know every builtin too.
func TestHelpPanelCoverage(t *testing.T) {
	b, err := os.ReadFile("../js/ui.js")
	if err != nil {
		t.Skip("no js/ui.js")
	}
	ui := string(b)
	members, methods, globals := builtinNames()
	for _, n := range members {
		if !strings.Contains(ui, n+"(") {
			t.Errorf("js/ui.js help has no entry for %s", n)
		}
	}
	for _, n := range globals {
		if !strings.Contains(ui, n+"(") {
			t.Errorf("js/ui.js help has no entry for %s", n)
		}
	}
	for _, n := range methods {
		if !strings.Contains(ui, "."+n+"(") {
			t.Errorf("js/ui.js help has no entry for .%s()", n)
		}
	}
}

// Relative links between the docs (and their #anchors) must resolve.
func TestDocsLinks(t *testing.T) {
	slug := func(h string) string {
		h = strings.ToLower(strings.TrimSpace(strings.TrimLeft(h, "# ")))
		var b strings.Builder
		for _, r := range h {
			switch {
			case r == ' ':
				b.WriteByte('-')
			case r == '-' || r == '_' || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r > 127:
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	anchors := map[string]map[string]bool{}
	load := func(path string) map[string]bool {
		if a, ok := anchors[path]; ok {
			return a
		}
		a := map[string]bool{}
		anchors[path] = a
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		inFence := false
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "```") {
				inFence = !inFence
			}
			if !inFence && strings.HasPrefix(l, "#") {
				a[slug(l)] = true
			}
		}
		return a
	}
	link := regexp.MustCompile(`\[[^\]]*\]\(([^)\s]+)\)`)
	for _, f := range docFiles(t) {
		b, _ := os.ReadFile(f)
		for _, m := range link.FindAllStringSubmatch(string(b), -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			path, frag, _ := strings.Cut(target, "#")
			if path == "" {
				path = f
			} else {
				path = filepath.Join(filepath.Dir(f), path)
			}
			a := load(path)
			if a == nil {
				t.Errorf("%s: broken link %s (no such file)", filepath.Base(f), target)
			} else if frag != "" && strings.HasSuffix(path, ".md") && !a[frag] {
				t.Errorf("%s: broken anchor %s", filepath.Base(f), target)
			}
		}
	}
}
