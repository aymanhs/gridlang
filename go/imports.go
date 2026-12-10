package main

import (
	"os"
	"path/filepath"
)

// ResolveImports splices `import "file.grid"` statements (top level only) into prog: the imported file's
// statements replace the import in place, so its functions and globals land in the importer's global scope.
// Paths are relative to the importing file; each file is included once; a cycle is an error.
// Positions inside imported code refer to that file's own lines.
func ResolveImports(prog *Program, file string) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if ge, ok := r.(*GridLangError); ok {
				err = ge
				return
			}
			panic(r)
		}
	}()
	abs, e := filepath.Abs(file)
	if e != nil {
		return e
	}
	seen := map[string]bool{abs: true}
	prog.Body = spliceImports(prog.Body, filepath.Dir(abs), seen, map[string]bool{abs: true})
	return nil
}

func spliceImports(body []Node, dir string, seen, active map[string]bool) []Node {
	var out []Node
	for _, n := range body {
		im, ok := n.(*Import)
		if !ok {
			out = append(out, n)
			continue
		}
		path := im.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		path = filepath.Clean(path)
		if active[path] {
			throwAt(im.Line, im.Col, "ImportError", "import cycle: %s", im.Path)
		}
		if seen[path] {
			continue
		}
		src, e := os.ReadFile(path)
		if e != nil {
			throwAt(im.Line, im.Col, "ImportError", "cannot import %q: file not found", im.Path)
		}
		sub, e := Parse(string(src))
		if e != nil {
			panic(e)
		}
		seen[path] = true
		active[path] = true
		out = append(out, spliceImports(sub.Body, filepath.Dir(path), seen, active)...)
		delete(active, path)
	}
	return out
}
