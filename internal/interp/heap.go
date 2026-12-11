package interp

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A heap (ADR 0015) is an array (array.go) of its element type kept as a
// binary min-heap: every element is at most the two at 2i+1 and 2i+2, so
// the smallest is at 0. len and copy are those of arrays. Ints and Floats
// are in ints, a Float in its ordered form (float.go), so one integer
// comparison orders both; Strings are in strs and compare by code point,
// like sort and <. Equal values cannot be told apart, so the generated C++,
// whose std::push_heap may place them otherwise, prints the same.
//
// push and pop take O(log n) steps, and the element limit bounds n, so for
// Ints and Floats their time is bounded by what the run makes. A String
// comparison reads up to the length of the shorter String, which nothing
// else bounds: as for sort and the String comparison operators, every
// workUnit bytes that the comparisons of one push or pop may read count as
// one call against the call limit (ADR 0005, ADR 0012).

// heapOp runs push(h ᛫ v), pop(h) and top(h); the arguments are on top of
// the stack. It returns the diagnostic of a failure, or "".
func (m *machine) heapOp(op opcode) string {
	s, sp := m.stack, m.sp
	switch op {
	case opHeapPush:
		m.sp = sp - 2
		// One more element and no new array, as push of an array counts.
		if msg := m.alloc(1 - arrayCost); msg != "" {
			return msg
		}
		return m.heapPush(s[sp-2].a, s[sp-1])
	case opHeapTop:
		h := s[sp-1].a
		if h.len() == 0 {
			return arrays.HeapEmptyMessage
		}
		s[sp-1] = h.get(0)
		return ""
	}
	h := s[sp-1].a
	if h.len() == 0 {
		return arrays.HeapEmptyMessage
	}
	s[sp-1] = h.get(0)
	return m.heapPop(h)
}

// heapPush adds v at the end and moves it up past every larger parent.
// The parents move down into the hole instead of swapping, which makes
// less code in the WASM build.
func (m *machine) heapPush(h *array, v value) string {
	if stored(h.elem) {
		return m.recordHeapPush(h, v.a)
	}
	if h.elem != ast.String {
		h.ints = append(h.ints, v.i)
		a := h.ints
		i := len(a) - 1
		for i > 0 {
			parent := (i - 1) / 2
			if a[parent] <= v.i {
				break
			}
			a[i] = a[parent]
			i = parent
		}
		a[i] = v.i
		return ""
	}
	h.strs = append(h.strs, v.s)
	a := h.strs
	read := 0
	i := len(a) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !lessText(v.s, a[parent], &read) {
			break
		}
		a[i] = a[parent]
		i = parent
	}
	a[i] = v.s
	return m.work(read / workUnit)
}

// heapPop removes the smallest element, which the caller has read: the
// last element leaves its slot and sinks from the top to where it belongs.
// The emptied slot of a String heap is cleared, so that the collector can
// free the String (as array.truncate does).
func (m *machine) heapPop(h *array) string {
	if stored(h.elem) {
		return m.recordHeapPop(h)
	}
	if h.elem != ast.String {
		a := h.ints
		n := len(a) - 1
		x := a[n]
		a = a[:n]
		h.ints = a
		i := 0
		for {
			child := 2*i + 1
			if child >= n {
				break
			}
			if child+1 < n && a[child+1] < a[child] {
				child++
			}
			if x <= a[child] {
				break
			}
			a[i] = a[child]
			i = child
		}
		if n > 0 {
			a[i] = x
		}
		return ""
	}
	a := h.strs
	n := len(a) - 1
	x := a[n]
	a[n] = nil
	a = a[:n]
	h.strs = a
	read := 0
	i := 0
	for {
		child := 2*i + 1
		if child >= n {
			break
		}
		if child+1 < n && lessText(a[child+1], a[child], &read) {
			child++
		}
		if !lessText(a[child], x, &read) {
			break
		}
		a[i] = a[child]
		i = child
	}
	if n > 0 {
		a[i] = x
	}
	return m.work(read / workUnit)
}

// lessText reports whether x comes before y, by code point, and adds to
// *read the bytes that the comparison may read.
func lessText(x, y *str, read *int) bool {
	a, b := x.get(), y.get()
	*read += min(len(a), len(b))
	return a < b
}
