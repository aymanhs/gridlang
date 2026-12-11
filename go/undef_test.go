package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"sort"
	"strings"
	"testing"
)

// TestNoUndefLeaks throws a matrix of odd arguments (missing, null, wrong type, a callback that returns Undef)
// at every builtin, method and collection member, and fails if Undef (the internal "absent" marker) shows up in a
// result, an argument, or anything reachable from them.

func hasUndef(v Value, depth int) bool {
	if depth > 6 {
		return false
	}
	switch x := v.(type) {
	case undefinedT:
		return true
	case *Array:
		for _, e := range x.A {
			if hasUndef(e, depth+1) {
				return true
			}
		}
	case *Map:
		for _, e := range x.ents {
			if !e.dead && (hasUndef(e.k, depth+1) || hasUndef(e.v, depth+1)) {
				return true
			}
		}
		return hasUndef(x.Def, depth+1)
	case *Set:
		return hasUndef(x.m, depth+1)
	case *Counter:
		return hasUndef(x.m, depth+1)
	case *Stack:
		return hasUndef(newArr(x.a), depth+1)
	case *Queue:
		return hasUndef(newArr(x.a[x.head:]), depth+1)
	case *PQ:
		for _, it := range x.h {
			if hasUndef(it.v, depth+1) {
				return true
			}
		}
	case *Grid:
		return hasUndef(newArr(x.Data), depth+1)
	}
	return false
}

func TestNoUndefLeaks(t *testing.T) {
	in := NewInterp(NewSurface())
	in.out = bufio.NewWriter(io.Discard)
	in.inputLoaded = true
	cbUndef := &Builtin{Name: "cbUndef", Fn: func(in *Interp, a []Value) Value { return Undef }}
	cbEcho := &Builtin{Name: "cbEcho", Fn: func(in *Interp, a []Value) Value {
		if len(a) > 0 {
			return a[0]
		}
		return nil
	}}
	g := func(name string) Value { v, _ := in.globalLookup(name); return v }
	ctor := func(name string, a ...Value) Value { return in.call(g(name), a) }
	pool := func() []Value {
		return []Value{
			nil, 0.0, 2.0, -1.0, "ab", true,
			newArr([]Value{1.0, 2.0, 3.0}), newArr(nil),
			ctor("Map", newArr([]Value{newArr([]Value{"a", 1.0}), newArr([]Value{"b", 2.0})})),
			ctor("Point", 1.0, 2.0), ctor("Set", newArr([]Value{1.0, 2.0})), ctor("Counter"),
			ctor("Stack"), ctor("Queue"), ctor("Deque"), ctor("PriorityQueue"),
			ctor("Grid", newArr([]Value{newArr([]Value{1.0, 2.0}), newArr([]Value{3.0, 4.0})})),
			cbUndef, cbEcho,
		}
	}
	skip := func(name string) bool {
		for _, p := range []string{"input.", "file.", "gfx.canvas.", "gfx.voxel.", "gfx.anim.", "task.", "time.bench", "print", "assert", "range", "iterate", "debug.", "ui.select", "ui.step"} {
			if strings.HasPrefix(name, p) {
				return true
			}
		}
		return name == "repeat" || name == "cycle" || name == "Chan"
	}
	n0 := len(pool())
	// candidate callables: (label, receiver-or-nil, fn)
	type target struct {
		label string
		recv  func() []Value // fresh leading args
		fn    func(in *Interp, a []Value) Value
	}
	var targets []target
	var walk func(prefix string, v Value)
	walk = func(prefix string, v Value) {
		switch x := v.(type) {
		case *Map:
			for _, e := range x.ents {
				walk(prefix+fmt.Sprint(e.k)+".", e.v)
			}
		case *Builtin:
			name := strings.TrimSuffix(prefix, ".")
			if !skip(name) {
				targets = append(targets, target{name, func() []Value { return nil }, x.Fn})
			}
		}
	}
	for name, id := range in.nameIDs {
		if v := in.gtab[id].v; !isUnset(v) {
			if m, ok := v.(*Map); ok {
				walk(name+".", m)
			} else if b, ok := v.(*Builtin); ok && !skip(name) {
				targets = append(targets, target{name, func() []Value { return nil }, b.Fn})
			}
		}
	}
	for name, b := range in.methods {
		if !skip(name) {
			targets = append(targets, target{"method " + name, nil, b.Fn}) // receiver comes from the pool
		}
	}
	memberNames := strings.Fields(`add all any cellSize chain chunks clear close colorMap columns concat contains copy count diags diff distance draw entries
		enumerate every filter find find_all first forEach get groups has height inBounds inRect insert intersect isEmpty join last leastCommon len length
		manhattan map match max min mostCommon n4 n8 neighbors neighbors4 neighbors8 peek peekBack peekFront points pop popBack popFront push pushBack pushFront
		recv reduce remove removeAt replace reverse rotateCCW rotateCW rows send set size skip skipWhile some sort split sum take takeWhile test toArray toString
		transpose union values visit width windows x y z zip indexOf slice keys flat unique fill`)
	for k := 0; k < n0; k++ {
		for _, name := range memberNames {
			k, name := k, name
			targets = append(targets, target{fmt.Sprintf("member %T.%s", pool()[k], name), func() []Value { return nil }, func(in *Interp, a []Value) Value {
				obj := pool()[k]
				b, ok := in.memberGet(obj, name).(*Builtin)
				if !ok {
					return nil
				}
				res := b.Fn(in, a)
				if hasUndef(obj, 0) {
					return newArr([]Value{Undef}) // receiver was corrupted: report through the result
				}
				return res
			}})
		}
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].label < targets[j].label })

	rng := rand.New(rand.NewSource(1))
	leaks := map[string]string{}
	panics := map[string]string{}
	try := func(label string, fn func(in *Interp, a []Value) Value, args []Value) {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(*GridLangError); !ok {
					if _, seen := panics[label]; !seen {
						panics[label] = fmt.Sprint(r)
					}
				}
			}
		}()
		res := fn(in, args)
		if it, ok := res.(*Iter); ok { // drain a few
			var items []Value
			for i := 0; i < 8; i++ {
				v, ok := it.next()
				if !ok {
					break
				}
				items = append(items, v)
			}
			res = newArr(items)
		}
		if _, seen := leaks[label]; seen {
			return
		}
		for i, a := range args {
			if hasUndef(a, 0) {
				leaks[label] = fmt.Sprintf("argument %d mutated to contain Undef", i)
				return
			}
		}
		if res == Undef {
			return // builtins may return Undef; the VM turns it into null (see TestBuiltinCallbackUndef)
		}
		if hasUndef(res, 0) {
			leaks[label] = fmt.Sprintf("result %T contains Undef", res)
		}
	}
	n := len(pool())
	for _, tg := range targets {
		if testing.Verbose() {
			fmt.Println("target", tg.label)
		}
		for arity := 0; arity <= 3; arity++ {
			combos := 1
			for i := 0; i < arity; i++ {
				combos *= n
			}
			count := combos
			if combos > 60 {
				count = 60
			}
			for c := 0; c < count; c++ {
				idx := make([]int, arity)
				if combos <= 60 {
					x := c
					for i := range idx {
						idx[i] = x % n
						x /= n
					}
				} else {
					for i := range idx {
						idx[i] = rng.Intn(n)
					}
				}
				p := pool()
				args := make([]Value, 0, arity+1)
				if tg.recv == nil { // method: receiver first, drawn from the pool too
					args = append(args, pool()[rng.Intn(n)])
				}
				for _, i := range idx {
					args = append(args, p[i])
				}
				try(tg.label, tg.fn, args)
			}
		}
	}
	var keys []string
	for k := range leaks {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		t.Errorf("%s: %s", k, leaks[k])
	}
	var pk []string
	for k := range panics {
		pk = append(pk, k+": "+panics[k])
	}
	sort.Strings(pk)
	if len(pk) > 0 {
		t.Logf("%d targets hit a non-GridLang Go panic (separate from Undef):\n%s", len(pk), strings.Join(pk, "\n"))
	}
}
