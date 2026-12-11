//go:build !js

package main

// Native builds never need to hand control back to a host event loop.
const yieldChecks = false

func (in *Interp) yield() {}
