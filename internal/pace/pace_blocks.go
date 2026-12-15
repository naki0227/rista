//go:build tinygo.wasm && tinygo.unicore && (gc.conservative || gc.precise)

package pace

import (
	"runtime"
	_ "unsafe" // for go:linkname
)

// collections returns the number of collections of the instance so far.
// The runtime offers no other cheap way to see that a collection has run
// (runtime.ReadMemStats walks the whole heap); the sync package of TinyGo
// reads the number the same way.
//
//go:linkname collections runtime.poolGCCount
func collections() uint32

// growHeap makes the heap twice as large, or returns false when the
// instance cannot have more memory. It is the function of the runtime that
// the allocator calls when an object does not fit after a collection; the
// runtime does not offer it to programs. The allocator holds its lock when
// it calls it. That lock does nothing in a build with one thread, and this
// file is for such builds only (tinygo.unicore).
//
//go:linkname growHeap runtime.growHeap
func growHeap() bool

// Collections returns the number of collections of the instance so far,
// for the checks of the WASM (scripts/check-wasm-nodes.mjs).
func Collections() uint32 { return collections() }

// Start is called before the run: collections before it are not its own.
func (p *Pacer) Start() { p.collections = collections() }

// Step is called before the run allocates for the program.
func (p *Pacer) Step() {
	if n := collections(); n != p.collections {
		p.look(n)
	}
}

// look is the part of Step that runs once for a collection. It is a
// function of its own so that the part that runs every time stays small
// where it is called.
//
//go:noinline
func (p *Pacer) look(n uint32) {
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	if p.collected(n, s.TotalAlloc, s.HeapSys) {
		// When the instance cannot have more memory, the run goes on as
		// it was.
		growHeap()
	}
}
