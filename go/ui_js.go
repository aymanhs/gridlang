//go:build js

package main

import "errors"

// RunUI is the native-window entry point; in the browser the page draws the Surface itself (wasm.go).
func RunUI(s *Surface, title string, ctl *controls, done <-chan struct{}, onClose func()) error {
	return errors.New("native window not available in the browser build")
}
