//go:build tinygo.wasm

package interp

import "unsafe"

// A value takes 16 bytes in the WASM build that is distributed: an Int and
// two pointers of 4 bytes. The stack limit was chosen for that size (ADR
// 0011, ADR 0013): the stack of a recursion that reaches the limit takes
// 16 MB. If a value grows, the build stops here, so that the limit and the
// documents that give these numbers (DefaultLimits, specification/phase2.md)
// are looked at again.
var (
	_ [16 - unsafe.Sizeof(value{})]struct{}
	_ [unsafe.Sizeof(value{}) - 16]struct{}
)
