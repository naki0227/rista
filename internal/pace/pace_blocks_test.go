//go:build tinygo.wasm && tinygo.unicore && (gc.conservative || gc.precise)

package pace

import (
	"runtime"
	"testing"
)

// small takes one block of the heap with its header, array as many as an
// array of 100 Ints.
type small struct{ a, b uint32 }

type array [100]int64

// The allocations of the test go through functions that are not inlined, so
// that each one happens.

//go:noinline
func newSmall() *small { return new(small) }

//go:noinline
func newArray() *array { return new(array) }

var (
	droppedSmall *small    // the last small object that was made to be dropped
	lastArray    *array    // the last array; the one before it is garbage
	early        [3]*array // arrays made before the small objects
)

// makeEarly is a function of its own because the caller of an allocation
// keeps the new object alive until it returns (TinyGo records the pointer
// in the frame); the test must be able to drop these three.
//
//go:noinline
func makeEarly() {
	for i := range early {
		early[i] = newArray()
	}
}

// heapSize is a function of its own for a like reason: the numbers that the
// runtime reports would stay in the frame of the test, and the collector
// takes every word there for a pointer.
//
//go:noinline
func heapSize() uint64 {
	var s runtime.MemStats
	runtime.ReadMemStats(&s)
	return s.HeapSys
}

// TestFragmentedHeap makes the heap that this package is for, checks that
// the collector alone runs at every few allocations in it, and that a Pacer
// stops that by making the heap larger once.
//
// Run it with: tinygo test -target wasm -opt z -stack-size 2MB ./internal/pace
func TestFragmentedHeap(t *testing.T) {
	// Three arrays that are dropped later: the only free ranges of their
	// length that the heap will have.
	makeEarly()

	// Small objects, one kept for seven dropped. The collector runs when a
	// small object finds no free block at all, so after a collection that
	// did not make the heap larger, what is free is what was dropped since
	// the collection before: pieces of at most seven blocks between objects
	// that are kept, more than half of the heap in all. The kept ones are
	// in a slice of full size from the start; one that grows would leave
	// its old elements behind as long free ranges.
	kept := make([]*small, 0, 1<<20)
	seen := collections()
	size := heapSize()
	for fragmented := false; !fragmented; {
		if len(kept) == cap(kept) {
			t.Fatalf("no collection left the heap as large as it was (%d MB, %d collections)", size>>20, collections())
		}
		for i := 0; i < 7; i++ {
			droppedSmall = newSmall()
		}
		kept = append(kept, newSmall())
		if n := collections(); n != seen {
			was := size
			seen = n
			size = heapSize()
			fragmented = size == was
		}
	}
	early = [3]*array{}

	// Without a Pacer: after every collection the arrays find the ranges of
	// the last ones and nothing else, and the heap stays as it is.
	before := collections()
	for i := 0; i < 60; i++ {
		lastArray = newArray()
	}
	alone := collections() - before
	if now := heapSize(); alone < 15 || now != size {
		t.Fatalf("60 arrays in the fragmented heap: %d collections, heap %d bytes (was %d): the collector no longer runs at every few allocations, so this test checks nothing", alone, now, size)
	}

	// With a Pacer: the first collection it sees, two that come too soon,
	// then the heap is made larger and the arrays fit in its new half.
	var p Pacer
	p.Start()
	before = collections()
	for i := 0; i < 20000; i++ {
		p.Step()
		lastArray = newArray()
		if n := collections() - before; n > 8 {
			t.Fatalf("%d arrays with a Pacer: %d collections (60 arrays without one: %d)", i+1, n, alone)
		}
	}
	paced := collections() - before
	grown := heapSize()
	if grown < 2*size || grown >= 3*size {
		t.Errorf("the heap went from %d to %d bytes, want it doubled once", size, grown)
	}
	t.Logf("%d small objects kept, heap %d MB then %d MB, collections: %d for 60 arrays alone, %d for 20,000 paced", len(kept), size>>20, grown>>20, alone, paced)
}
