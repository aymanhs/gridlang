//go:build !js

package main

import (
	"encoding/json"
	"sort"
)

// builtinNames lists every documented-by-name builtin: namespace members (dotted), methods and global functions.
func builtinNames() (members, methods, globals []string) {
	in := NewInterp(NewSurface())
	var walk func(prefix string, m *Map)
	walk = func(prefix string, m *Map) {
		m.Each(func(k, v Value) bool {
			name := prefix + k.(string)
			if sub, ok := v.(*Map); ok {
				walk(name+".", sub)
			} else {
				members = append(members, name)
			}
			return true
		})
	}
	for name := range in.nameIDs {
		v, ok := in.globalLookup(name)
		if !ok {
			continue
		}
		switch x := v.(type) {
		case *Map:
			walk(name+".", x)
		case *Builtin:
			globals = append(globals, name)
		}
	}
	for name := range in.methods {
		methods = append(methods, name)
	}
	sort.Strings(members)
	sort.Strings(methods)
	sort.Strings(globals)
	return
}

// namesJSON lists every builtin for editor integrations (go/vscode/builtins.json is generated from it).
func namesJSON() string {
	members, methods, globals := builtinNames()
	b, _ := json.MarshalIndent(map[string][]string{"globals": globals, "methods": methods, "members": members}, "", " ")
	return string(b)
}
