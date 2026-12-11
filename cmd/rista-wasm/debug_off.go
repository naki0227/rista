//go:build js && wasm && !ristadebug

package main

// registerDebug registers nothing: the step debugger is only in the build
// with the tag ristadebug (debug.go, dist/rista-debug.wasm; ADR 0018).
func registerDebug() {}
