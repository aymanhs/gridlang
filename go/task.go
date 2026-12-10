package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/big"
	"runtime"
)

// Tasks: `t = spawn f(args)` runs the top-level function f on its own Interp (shared bytecode, own globals, stack
// and output), in parallel on a goroutine; `t.join()` returns f's result. Isolation is the whole design:
//   - arguments and the result are deep-copied across the boundary (no shared mutable state);
//   - the task sees builtins and top-level functions only; reading a data global is a NameError;
//   - its prints are buffered and written to the parent's output at join (in join order), so output is deterministic;
//   - an error in the task is raised again by join() as a TaskError; tasks never joined are awaited at exit.
// The JS port runs the same calls serially at spawn time (same results, no parallelism).

type Task struct {
	done    chan struct{}
	res     Value
	err     *GridLangError
	out     bytes.Buffer
	joined  bool
	errSeen bool // join() already raised the error
}

var taskSem = make(chan struct{}, max(runtime.NumCPU(), 1))

const maxCopyDepth = 10000

// copyValue deep-copies v for another Interp (dst owns Grids). Functions, iterators and tasks cannot cross.
func copyValue(dst *Interp, v Value, depth int) Value {
	if depth > maxCopyDepth {
		throwf("cannot pass a self-referencing value to a task")
	}
	switch x := v.(type) {
	case nil, bool, float64, string, *big.Int, *Point, *Regex:
		return v
	case *Array:
		out := make([]Value, len(x.A))
		for i, e := range x.A {
			out[i] = copyValue(dst, e, depth+1)
		}
		return newArr(out)
	case *Map:
		return copyMap(dst, x, depth)
	case *Set:
		return &Set{copyMap(dst, x.m, depth)}
	case *Counter:
		return &Counter{copyMap(dst, x.m, depth)}
	case *Grid:
		rows := make([][]Value, x.H)
		for y := range rows {
			rows[y] = make([]Value, x.W)
			for i, e := range x.row(y).A {
				rows[y][i] = copyValue(dst, e, depth+1)
			}
		}
		g := x.transformed(rows)
		g.in = dst
		return g
	}
	if isUndef(v) {
		return nil
	}
	throwf("cannot pass %s to or from a task (arrays, maps, sets, counters, grids, points and scalars only)", valueKind(v))
	return nil
}

func copyMap(dst *Interp, m *Map, depth int) *Map {
	out := NewMap()
	m.Each(func(k, v Value) bool { out.Set(copyValue(dst, k, depth+1), copyValue(dst, v, depth+1)); return true })
	out.HasDef = m.HasDef
	out.Def = copyValue(dst, m.Def, depth+1)
	return out
}

// newTaskInterp builds a fresh Interp for a task: same name ids as the parent, top-level functions copied over,
// no data globals, output captured in buf.
func (in *Interp) newTaskInterp(buf *bytes.Buffer) *Interp {
	c := NewInterp(NewSurface())
	for i := range c.names { // builtin names must line up with the compiled code's ids
		if i >= len(in.names) || c.names[i] != in.names[i] {
			throwf("internal error: task name table mismatch")
		}
	}
	for i := len(c.names); i < len(in.names); i++ {
		c.nameID(in.names[i])
	}
	c.growGlobals()
	for id, s := range in.gtab {
		if f, ok := s.value().(*Func); ok && s.v != unset && f.Scope == nil {
			c.gtab[id] = s
		}
	}
	c.out = bufio.NewWriter(buf)
	c.inputData, c.inputLoaded, c.inputFile, c.inputs, c.args, c.debug = in.inputData, in.inputLoaded, in.inputFile, in.inputs, in.args, in.debug
	c.frames = append(c.frames[:0], frame{proto: &Proto{code: []instr{{op: opNull}, {op: opReturn}}}})
	return c
}

func (in *Interp) setupTasks() {
	in.def("spawn", func(in *Interp, a []Value) Value {
		fn, ok := arg(a, 0).(*Func)
		if !ok || fn.Scope != nil {
			throwf("spawn requires a top-level function: spawn f(args)")
		}
		args := make([]Value, len(a)-1)
		for i, v := range a[1:] {
			args[i] = copyValue(in, v, 0)
		}
		t := &Task{done: make(chan struct{})}
		in.tasks = append(in.tasks, t)
		c := in.newTaskInterp(&t.out)
		go func() {
			taskSem <- struct{}{}
			defer func() {
				<-taskSem
				if r := recover(); r != nil {
					ge, ok := r.(*GridLangError)
					if !ok {
						panic(r)
					}
					t.err = ge
				}
				c.out.Flush()
				close(t.done)
			}()
			t.res = c.call(fn, args)
		}()
		return t
	})
}

func (t *Task) wait(in *Interp) {
	<-t.done
	if !t.joined {
		t.joined = true
		in.out.Write(t.out.Bytes())
	}
}

func (t *Task) member(name string) Value {
	switch name {
	case "join":
		return method(name, func(in *Interp, a []Value) Value {
			t.wait(in)
			if t.err != nil {
				t.errSeen = true
				panic(&GridLangError{Msg: t.err.Msg, Type: "TaskError"})
			}
			return copyValue(in, t.res, 0)
		})
	}
	return nil
}

// drainTasks waits for tasks that were never joined (their output is written in spawn order); the first task
// error is raised.
func (in *Interp) drainTasks() {
	var first *GridLangError
	for _, t := range in.tasks {
		t.wait(in)
		if t.err != nil && first == nil && !t.errSeen {
			first = t.err
		}
	}
	if first != nil {
		panic(&GridLangError{Msg: first.Msg, Type: "TaskError"})
	}
}

func valueKind(v Value) string {
	switch v.(type) {
	case *Func, *Builtin:
		return "a function"
	case *Iter:
		return "an iterator"
	case *Task:
		return "a task"
	}
	return fmt.Sprintf("%T", v)
}
