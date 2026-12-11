package main

import (
	"fmt"
	"sort"
	"testing"
)

func TestZZInv(t *testing.T) {
	in := NewInterp(NewSurface())
	var g []string
	for name, id := range in.nameIDs {
		v := in.gtab[id]
		if isUnset(v.v) {
			continue
		}
		switch x := v.v.(type) {
		case *Map:
			var ks []string
			for _, k := range x.Keys() {
				ks = append(ks, fmt.Sprint(k))
			}
			sort.Strings(ks)
			fmt.Printf("NS %s: %v\n", name, ks)
		default:
			g = append(g, name)
		}
	}
	sort.Strings(g)
	fmt.Println("GLOBALS", len(g), g)
	var m []string
	for n := range in.methods {
		m = append(m, n)
	}
	sort.Strings(m)
	fmt.Println("METHODS", len(m), m)
}
