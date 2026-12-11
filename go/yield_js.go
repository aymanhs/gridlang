//go:build js

package main

import "time"

// In the browser a script that never sleeps would starve the worker's event loop, so Stop, Pause, Step and the
// camera could not be heard. The VM calls yield every few thousand jumps/calls; it sleeps for a moment (which hands
// control back to the browser) at most every 25 ms of compute, and ends the script if Stop was requested.
const yieldChecks = true

func (in *Interp) yield() {
	if now := time.Now(); now.Sub(in.lastYield) > 25*time.Millisecond {
		time.Sleep(time.Millisecond)
		in.lastYield = time.Now()
	}
	if in.stop.Load() {
		panic(&GridLangError{Msg: "Stopped", Type: "Stopped"})
	}
}
