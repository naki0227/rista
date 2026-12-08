//go:build js && wasm && !(tinygo && ristastack)

package main

import "syscall/js"

// register wraps f; the TinyGo build with the tag ristastack also measures its stack (stack_on.go).
// Standard Go ignores the tag: its goroutine stacks grow.
func register(f func(js.Value, []js.Value) any) js.Func { return js.FuncOf(f) }
