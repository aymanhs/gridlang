package main

import (
	"fmt"
	"strings"
)

// Named Grid color maps: `g.colorMap = "height"`. Every grid starts with "default". Assigning a Map merges its
// entries over the current map, so a script only overrides what it needs. The JS twin is colorMaps() in runtime.js.
//
//   default  dark theme: . floor, # wall, S start, E end, @ O X markers, ^v<> arrows, 0-9 a light ramp
//   height   digits 0-9 and letters a-z as one ramp (dark = low, light = high); S start, E end, # wall

const colorMapFallback = "#c0c0d0" // cells with no entry (and the JS twin)

func rampHex(i, n int) string { // dark blue-grey (i=0) -> pale (i=n-1)
	t := float64(i) / float64(n-1)
	lerp := func(a, b float64) int { return int(a + (b-a)*t + 0.5) }
	return fmt.Sprintf("#%02x%02x%02x", lerp(0x1c, 0xe8), lerp(0x1c, 0xee), lerp(0x2e, 0xf8))
}

func namedColorMap(name string) *Map {
	m := NewMap()
	set := func(keys, color string) {
		for _, k := range strings.Split(keys, "") {
			m.Set(k, color)
		}
	}
	set(".", "#14141f")
	set(" ", "#14141f")
	set("#", "#6c6c80")
	set("S", "#3d7a4a")
	set("E", "#d62828")
	switch name {
	case "default":
		set("@OX", "#e9c46a")
		set("X", "#d62828")
		set("^v<>", "#8ecae6")
		for d := 0; d < 10; d++ {
			set(fmt.Sprint(d), rampHex(d, 10))
		}
	case "height":
		for d := 0; d < 10; d++ {
			set(fmt.Sprint(d), rampHex(d, 10))
		}
		for i := 0; i < 26; i++ {
			set(string(rune('a'+i)), rampHex(i, 26))
		}
	default:
		return nil
	}
	return m
}

var colorMapNames = "default, height"
