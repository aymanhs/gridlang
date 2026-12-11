package main

import (
	"bufio"
	"bytes"
	"fmt"
	"math/big"
	"runtime"
	"sync"
)

// Tasks: `t = spawn f(args)` runs the top-level function f on its own Interp (shared bytecode, own globals, stack
// and output), in parallel on a goroutine; `t.join()` returns f's result. Isolation is the whole design:
//   - arguments and the result are deep-copied across the boundary (no shared mutable state);
//   - the task sees builtins and top-level functions only; reading a data global is a NameError;
//   - its prints are buffered and written to the parent's output at join (in join order), so output is deterministic;
//   - an error in the task is raised again by join() as a TaskError; tasks never joined are awaited at exit.
// The JS port runs the same calls serially (same results, no parallelism).

type Task struct {
	done     chan struct{}
	res      Value
	err      *GridLangError
	out      bytes.Buffer
	joined   bool
	errSeen  bool // join() already raised the error
	finished bool // set under the group lock when the goroutine ends
}

var taskSem = make(chan struct{}, max(runtime.NumCPU(), 1))

const maxCopyDepth = 10000

// copyValue deep-copies v for another Interp (dst owns Grids). Functions, iterators and tasks cannot cross.
func copyValue(dst *Interp, v Value, depth int) Value {
	if depth > maxCopyDepth {
		throwf("cannot pass a self-referencing value to a task")
	}
	switch x := v.(type) {
	case nil, bool, float64, string, *big.Int, *Point, *Regex, *Chan:
		return v // a channel crosses by identity: it is how tasks talk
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
		if f, ok := s.value().(*Func); ok && !isUnset(s.v) && f.Scope == nil {
			c.gtab[id] = s
		}
	}
	c.tg, c.isTask = in.group(), true
	c.out = bufio.NewWriter(buf)
	c.inputData, c.inputLoaded, c.inputFile, c.inputs, c.args, c.debug = in.inputData, in.inputLoaded, in.inputFile, in.inputs, in.args, in.debug
	c.frames = append(c.frames[:0], frame{proto: &Proto{code: []instr{{op: opNull}, {op: opReturn}}}})
	return c
}

// ---- channels ----
// A Chan is an unbounded FIFO queue shared by identity between main and its tasks. send() copies the value and
// never blocks; recv() blocks until a value arrives, and returns null once the channel is closed and empty.
// All channels of a program share one lock; when every live goroutine (main and running tasks) is blocked in
// recv, the blocked recv raises a DeadlockError. A task blocked in recv gives its CPU slot back to taskSem.

type taskGroup struct {
	mu      sync.Mutex
	cond    *sync.Cond
	live    int // main + tasks not yet finished
	blocked int // goroutines waiting in recv
}

type Chan struct {
	q      []Value
	closed bool
}

func (in *Interp) group() *taskGroup {
	if in.tg == nil {
		g := &taskGroup{live: 1}
		g.cond = sync.NewCond(&g.mu)
		in.tg = g
	}
	return in.tg
}

func (c *Chan) member(name string) Value {
	switch name {
	case "send":
		return method(name, func(in *Interp, a []Value) Value {
			g := in.group()
			v := copyValue(in, arg(a, 0), 0)
			g.mu.Lock()
			defer g.mu.Unlock()
			if c.closed {
				throwf("send on a closed channel")
			}
			c.q = append(c.q, v)
			g.wake()
			return nil
		})
	case "recv":
		return method(name, func(in *Interp, a []Value) Value { return c.recv(in) })
	case "close":
		return method(name, func(in *Interp, a []Value) Value {
			g := in.group()
			g.mu.Lock()
			c.closed = true
			g.wake()
			g.mu.Unlock()
			return nil
		})
	case "len":
		return method(name, func(in *Interp, a []Value) Value {
			g := in.group()
			g.mu.Lock()
			defer g.mu.Unlock()
			return float64(len(c.q))
		})
	}
	return nil
}

// wake releases every waiter; it resets the blocked count so a goroutine that has been woken but has not run yet
// is not mistaken for a blocked one (that would report false deadlocks).
func (g *taskGroup) wake() {
	g.blocked = 0
	g.cond.Broadcast()
}

// block waits for a broadcast with g.mu held (it is held again on return). If every live goroutine would then be
// blocked, nothing can ever wake them: raise a DeadlockError instead.
func (g *taskGroup) block(in *Interp) {
	if g.blocked+1 >= g.live {
		g.mu.Unlock()
		panic(&GridLangError{Msg: "all tasks are blocked waiting on channels or joins", Type: "DeadlockError"})
	}
	g.blocked++
	if in.isTask {
		<-taskSem // a blocked task gives its CPU slot back
	}
	g.cond.Wait() // wake() zeroes g.blocked: woken goroutines re-count themselves if they have to block again
	if in.isTask {
		g.mu.Unlock()
		taskSem <- struct{}{}
		g.mu.Lock()
	}
}

func (c *Chan) recv(in *Interp) Value {
	g := in.group()
	g.mu.Lock()
	for len(c.q) == 0 && !c.closed {
		g.block(in)
	}
	var v Value
	if len(c.q) > 0 {
		v = c.q[0]
		c.q[0] = nil
		c.q = c.q[1:]
	}
	g.mu.Unlock()
	if gr, ok := v.(*Grid); ok {
		gr.in = in
	}
	return v
}

func (in *Interp) setupTasks() {
	in.def("Chan", func(in *Interp, a []Value) Value { return &Chan{} })
	in.def("task.spawn", func(in *Interp, a []Value) Value {
		fn, ok := arg(a, 0).(*Func)
		if !ok || fn.Scope != nil {
			throwf("task.spawn requires a top-level function: task.spawn(f, args...)")
		}
		args := make([]Value, len(a)-1)
		for i, v := range a[1:] {
			args[i] = copyValue(in, v, 0)
		}
		t := &Task{done: make(chan struct{})}
		in.tasks = append(in.tasks, t)
		c := in.newTaskInterp(&t.out)
		grp := in.group()
		grp.mu.Lock()
		grp.live++
		grp.mu.Unlock()
		go func() {
			taskSem <- struct{}{}
			defer func() {
				<-taskSem
				grp.mu.Lock()
				t.finished = true
				grp.live--
				grp.wake()
				grp.mu.Unlock()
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
	g := in.group()
	g.mu.Lock()
	for !t.finished {
		g.block(in)
	}
	g.mu.Unlock()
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
