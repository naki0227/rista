package interp

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A set (ADR 0015) is an array (array.go) of its keys, slot n at index n,
// with a tree (tree.go) that orders them. A value of a set type points to
// the array like a value of an array type, so assignment and calls share
// the set, and a value keeps its 16 bytes (size_tinygo.go).
//
// The tree operations take O(log n) steps, and the element limit bounds
// n, so for Ints and Floats their time is bounded by what the run makes.
// A String comparison reads up to the length of the shorter String, which
// nothing else bounds: as for heaps and sort, every workUnit bytes that the
// comparisons of one operation may read count as one call against the call
// limit (ADR 0005, ADR 0012).

// setKeyCost is what a new key of a set counts against the element limit:
// its slot takes the key and about as much again for the links of the tree.
// A delete gives nothing back, as pop does not (ADR 0008).
const setKeyCost = 2

// setOp runs the instructions of sets; the arguments are on top of the
// stack, the set lowest. It returns the diagnostic of a failure, or "".
func (m *machine) setOp(in instr) string {
	s, sp := m.stack, m.sp
	read := 0
	switch in.op {
	case opNewSet: // or a new map
		s[sp] = value{a: newCollection(ast.Type(in.a))}
		m.sp = sp + 1
		return m.alloc(0)
	case opSetAdd:
		m.sp = sp - 2
		m.pacer.Step() // the columns may grow
		if s[sp-2].a.add(s[sp-1], &read) {
			if msg := m.count(setKeyCost); msg != "" {
				return msg
			}
		}
	case opSetDelete:
		m.sp = sp - 2
		s[sp-2].a.delete(s[sp-1], &read)
	case opSetHas:
		m.sp = sp - 1
		s[sp-2] = boolean(s[sp-2].a.has(s[sp-1], &read))
	case opSetKeys:
		a := s[sp-1].a
		if msg := m.alloc(a.tree.count); msg != "" {
			return msg
		}
		k := newArray(a.elem)
		a.walk(a.tree.root, k, nil)
		s[sp-1] = value{a: k}
	case opSetFirst, opSetLast:
		a := s[sp-1].a
		n := a.tree.end(in.op == opSetLast)
		if n < 0 {
			if a.tree.vals != nil {
				return arrays.MapEmptyMessage
			}
			return arrays.SetEmptyMessage
		}
		s[sp-1] = a.get(int(n))
	case opMapIndex, opMapStore, opMapGet, opMapWith: // map.go
		if msg := m.mapOp(in, &read); msg != "" {
			return msg
		}
	default: // opSetBound; the third argument is the value for no key
		m.sp = sp - 2
		a := s[sp-3].a
		if n := a.bound(s[sp-2], in.a, &read); n >= 0 {
			s[sp-3] = a.get(int(n))
		} else {
			s[sp-3] = s[sp-1]
		}
	}
	return m.work(read / workUnit)
}

// copySet copies a set or a map, counting it as a new one with its keys.
// The copy is built from the keys in order, so it is balanced and has no
// free slot however many keys the original lost: it takes only what it
// counts. The values of a map are copied as copy copies the elements of an
// array, and what their copies make counts too.
func (m *machine) copySet(a *array) (*array, string) {
	n := a.tree.count
	cost := setKeyCost
	var vals *array
	if v := a.tree.vals; v != nil {
		cost, vals = mapKeyCost, newArray(v.elem)
	}
	if msg := m.alloc(cost * n); msg != "" {
		return nil, msg
	}
	c := &array{elem: a.elem}
	switch {
	case stored(a.elem): // records
		c.arrs = make([]*array, 0, n)
	case a.elem == ast.String:
		c.strs = make([]*str, 0, n)
	default:
		c.ints = make([]int64, 0, n)
	}
	a.walk(a.tree.root, c, vals)
	build(c)
	if vals == nil {
		return c, ""
	}
	c.tree.vals = vals
	if vals.elem.IsRef() {
		for i, x := range vals.arrs {
			y, msg := m.deepCopy(x)
			if msg != "" {
				return nil, msg
			}
			vals.arrs[i] = y
		}
	}
	return c, ""
}
