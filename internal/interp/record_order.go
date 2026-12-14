package interp

import (
	"slices"
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// Records are ordered by their fields in the order of the STRUCT, a field
// that is a record by its own fields in place (ADR 0015, stage 3): the
// first field that differs decides, as for Strings the first character
// that differs does. Int, Bool and Float leaves compare as stored (FALSE
// before TRUE, a Float in its ordered form, float.go), and String leaves by
// code point, as < compares them. The generated C++ orders its structs the
// same way, with a defaulted operator<=>.
//
// Comparing two records reads their Strings up to the first difference:
// as for heaps, sets and sort of Strings, every workUnit bytes that the
// comparisons of one operation may read count as one call against the call
// limit.

// compareRecord compares two records of one type, whose leaves are in the
// order leaves (ast.Record.Leaves): negative if x comes first, zero if they
// are equal. It adds to *read the bytes that the String comparisons may
// read.
func compareRecord(x, y *array, leaves string, read *int) int {
	if len(x.strs) == 0 { // the leaves are all in ints, in order
		return slices.Compare(x.ints, y.ints)
	}
	i, s := 0, 0
	for _, leaf := range []byte(leaves) {
		c := 0
		if leaf == 's' {
			a, b := x.strs[s].get(), y.strs[s].get()
			*read += min(len(a), len(b))
			c = strings.Compare(a, b)
			s++
		} else {
			c = cmpInt(x.ints[i], y.ints[i])
			i++
		}
		if c != 0 {
			return c
		}
	}
	return 0
}

func cmpInt(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// leaves returns the order of the leaves of the record type t of the
// program (compareRecord).
func (m *machine) leaves(t ast.Type) string { return t.Record(m.prog.table).Leaves }

// orderRecords runs < > <= >= of two records, on top of the stack.
func (m *machine) orderRecords(op opcode) string {
	s, sp := m.stack, m.sp
	read := 0
	c := compareRecord(s[sp-2].a, s[sp-1].a, m.leaves(s[sp-2].a.elem), &read)
	var r bool
	switch op {
	case opLtRecord:
		r = c < 0
	case opGtRecord:
		r = c > 0
	case opLeRecord:
		r = c <= 0
	default:
		r = c >= 0
	}
	m.sp = sp - 1
	s[sp-2] = boolean(r)
	s[sp-1] = value{}
	return m.work(read / workUnit)
}

// recordHeapPush and recordHeapPop are heapPush and heapPop (heap.go) for
// a heap of records, whose elements are in arrs.
func (m *machine) recordHeapPush(h *array, v *array) string {
	h.arrs = append(h.arrs, v)
	a := h.arrs
	read, leaves := 0, m.leaves(v.elem)
	i := len(a) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if compareRecord(v, a[parent], leaves, &read) >= 0 {
			break
		}
		a[i] = a[parent]
		i = parent
	}
	a[i] = v
	return m.work(read / workUnit)
}

func (m *machine) recordHeapPop(h *array) string {
	a := h.arrs
	n := len(a) - 1
	x := a[n]
	a[n] = nil // let the collector free the record
	a = a[:n]
	h.arrs = a
	read, leaves := 0, m.leaves(x.elem)
	i := 0
	for {
		child := 2*i + 1
		if child >= n {
			break
		}
		if child+1 < n && compareRecord(a[child+1], a[child], leaves, &read) < 0 {
			child++
		}
		if compareRecord(a[child], x, leaves, &read) >= 0 {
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

// sortRecords is sort (math.go) for an array of records; the caller has
// counted the elements.
func (m *machine) sortRecords(a *array) {
	pending, leaves := 0, m.leaves(a.elem)
	slices.SortFunc(a.arrs, func(p, q *array) int {
		if m.calls > m.limits.Calls {
			return 0 // over the limit: finish without reading the strings
		}
		c := compareRecord(p, q, leaves, &pending)
		m.calls += pending / workUnit
		pending %= workUnit
		return c
	})
}
