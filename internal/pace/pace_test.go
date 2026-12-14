package pace

import (
	"runtime"
	"testing"
)

func TestCollected(t *testing.T) {
	const heap = 64 << 20
	const long, short = heap / 2, heap/shortCycle - 1
	type step struct {
		collections uint32 // collections since the step before
		allocated   uint64 // bytes allocated since the step before
		heap        uint64
		want        bool
	}
	for _, tt := range []struct {
		name  string
		steps []step
	}{
		{"the first collection of a run only sets the start", []step{{1, 0, heap, false}}},
		{"collections that come after enough was allocated", []step{{1, 0, heap, false}, {1, long, heap, false}, {1, heap / shortCycle, heap, false}, {1, long, heap, false}}},
		{"two in a row that come too soon", []step{{1, 0, heap, false}, {1, short, heap, false}, {1, short, heap, true}}},
		{"one that comes too soon between two that do not", []step{{1, 0, heap, false}, {1, short, heap, false}, {1, long, heap, false}, {1, short, heap, false}}},
		{"two collections seen at once", []step{{1, 0, heap, false}, {2, short, heap, true}}},
		{"it starts again after the heap was made larger", []step{{1, 0, heap, false}, {2, 0, heap, true}, {1, short, 2 * heap, false}, {1, short, 2 * heap, true}}},
		{"the new half of the heap is a long cycle", []step{{1, 0, heap, false}, {2, 0, heap, true}, {1, heap, 2 * heap, false}, {1, short, 2 * heap, false}}},
		{"a heap at the bound is left alone", []step{{1, 0, maxPacedHeap, false}, {1, 0, maxPacedHeap, false}, {1, 0, maxPacedHeap, false}, {5, 0, maxPacedHeap, false}}},
		// What ReadMemStats reports with 256 MB of WASM memory (TinyGo 0.45).
		{"the heap of 256 MB of memory is left alone", []step{{1, 0, 264240064, false}, {5, 0, 264240064, false}}},
		{"the largest heap that is made larger", []step{{1, 0, maxPacedHeap / 2, false}, {2, 0, maxPacedHeap / 2, true}}},
		{"the heap of 128 MB of memory is made larger", []step{{1, 0, 130022336, false}, {2, 0, 130022336, true}}},
		// The threshold in bytes, so that shortCycle cannot change unnoticed:
		// an eighth of the heap is a long cycle, a thirty-second is short.
		{"an eighth of the heap since the last collection", []step{{1, 0, heap, false}, {1, heap / 8, heap, false}, {1, heap / 8, heap, false}}},
		{"a thirty-second of the heap since the last collection", []step{{1, 0, heap, false}, {1, heap / 32, heap, false}, {1, heap / 32, heap, true}}},
	} {
		var p Pacer
		var collections uint32
		var allocated uint64
		for i, s := range tt.steps {
			collections += s.collections
			allocated += s.allocated
			if got := p.collected(collections, allocated, s.heap); got != s.want {
				t.Errorf("%s: step %d returned %v, want %v", tt.name, i, got, s.want)
			}
		}
	}
}

// TestCollectionsCounts runs on both paths: `go test` reads NumGC (pace_other.go), and
// `tinygo test -target wasm` in tools/check.sh reads runtime.poolGCCount (pace_blocks.go).
func TestCollectionsCounts(t *testing.T) {
	before := Collections()
	runtime.GC()
	if after := Collections(); after <= before {
		t.Fatalf("Collections() = %d after runtime.GC(), %d before", after, before)
	}
}
