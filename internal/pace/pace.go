// Package pace keeps the garbage collector of the TinyGo build from
// running at every allocation (docs/adr/0014-collector-pacing.md).
//
// That collector runs when an allocation finds no free range that is long
// enough, and it makes the heap larger only when less than half of the
// heap is free afterwards, or when the allocation still does not fit. Free
// memory can be plentiful and in small pieces, between small objects that
// are alive. A loop that makes and drops objects longer than the pieces
// then finds, after every collection, only the few ranges that its own
// last objects left: the collector runs at every allocation or two, each
// time over everything that is alive, and the heap never grows. 20,000
// arrays of 100 elements took six to seven and a half minutes that way.
//
// A Pacer looks at how much was allocated between one collection and the
// next. A program is meant to allocate about half the heap between
// collections; after two collections in a row that came after less than a
// sixteenth, the Pacer makes the heap twice as large, and the new half is
// one long free range.
//
// The collector of the standard Go runtime paces itself by what was
// allocated since the last collection; in that build, and with any other
// collector, a Pacer does nothing.
package pace

// Pacer watches the collections during one run. The zero value is ready.
type Pacer struct {
	primed      bool   // allocated is known
	collections uint32 // collections of the instance when last looked
	allocated   uint64 // bytes allocated in the life of the instance, at that time
	short       uint32 // collections in a row that came too soon
	steps       int    // calls of Step, counted in the builds in which it does nothing else
}

const (
	// shortCycle: a collection came too soon when less than heap/shortCycle
	// bytes were allocated since the one before. With a long free range the
	// collector would not have run that soon, so there is none.
	shortCycle = 16
	// maxPacedHeap: a heap is not made larger when twice its size would be
	// more than this, so the largest memory that a Pacer makes is 256 MB.
	// growHeap doubles the WASM memory, and the heap that ReadMemStats
	// reports is a few MB less than the memory (static data, stack, block
	// metadata): with 256 MB of memory it is about 252 MB, which is why the
	// heap is compared after doubling. A program that fills the element
	// limit with Ints uses 256 MB anyway; more than that, for free space
	// alone, is more than a page should take.
	maxPacedHeap = 256 << 20
)

// collected is called when the number of collections has changed, with
// that number, the bytes allocated so far and the size of the heap. It
// reports whether the heap is to be made larger.
func (p *Pacer) collected(collections uint32, allocated, heap uint64) bool {
	cycles := collections - p.collections
	since := allocated - p.allocated
	wasPrimed := p.primed
	p.primed, p.collections, p.allocated = true, collections, allocated
	if !wasPrimed || since >= heap/shortCycle {
		p.short = 0
		return false
	}
	if p.short += cycles; p.short < 2 || 2*heap > maxPacedHeap {
		return false
	}
	p.short = 0
	return true
}
