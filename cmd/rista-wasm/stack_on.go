//go:build js && wasm && tinygo && ristastack

package main

import (
	"syscall/js"
	"unsafe"
)

// The build with the tag ristastack measures how much of the goroutine stack each call from the
// page uses (scripts/check-wasm-stack.mjs; docs/adr/0011-stack-machine.md, 「スタックの大きさの見直し」).
// TinyGo runs every call on a goroutine stack of a fixed size (-stack-size) and does not catch an
// overflow in time: it writes over the memory below the stack and is noticed later, if at all. So
// the size is checked by measurement, not by whether a deep program happens to give the right
// answer. The page's build never has this file.
//
// Before the call, the free part of the stack below the current stack pointer is filled with a
// pattern; after it, the lowest byte that changed is how deep the call went. The result gets the
// field stackBytes. The build must have a stack larger than painted plus what the caller holds.

// painted is how much of the stack below the stack pointer is filled; reserve is left for the
// frames of paint and lowest themselves.
const (
	painted = 3 << 20
	reserve = 2 << 10
	pattern = 0xA5
)

//export llvm.stacksave.p0
func stacksave() unsafe.Pointer

//go:noinline
func area(top uintptr) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(top-painted)), painted-reserve)
}

//go:noinline
func paint(top uintptr) {
	b := area(top)
	for i := range b {
		b[i] = pattern
	}
}

//go:noinline
func lowest(top uintptr) uintptr {
	b := area(top)
	for i := range b {
		if b[i] != pattern {
			return top - painted + uintptr(i)
		}
	}
	return top
}

func register(f func(js.Value, []js.Value) any) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		top := uintptr(stacksave())
		paint(top)
		r := f(this, args)
		if m, ok := r.(map[string]any); ok {
			m["stackBytes"] = int(top - lowest(top))
		}
		return r
	})
}
