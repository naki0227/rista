package interp

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A map (ADR 0015) is a set (set.go) of its keys whose tree keeps the
// values in one more column, vals (tree.go): an array of the value type,
// the value of the key of slot n at index n. A map of a million keys is
// then a few large arrays, as a set is, and the functions of sets but add
// work on its keys unchanged. A value is stored as an array stores an
// element: an array, heap or set value is a reference, so m[k] = a shares
// a, and copy(m) copies the values as copy copies the rows of an array.

// mapKeyCost is what a new key of a map counts against the element limit
// (arrays.MapKeyCost). Replacing the value of a key that is there counts
// nothing; an array or other object stored as a value was counted when it
// was made.
const mapKeyCost = arrays.MapKeyCost

// newCollection returns an empty set or map of type t of the program
// whose table is tb.
func newCollection(t ast.Type, tb *ast.Table) *array {
	k := t.SetElem()
	if t.IsMap() {
		k = t.MapKey(tb)
	}
	leaves := ""
	if k.IsRecord() {
		leaves = k.Record(tb).Leaves
	}
	a := newSet(k, leaves)
	if t.IsMap() {
		a.tree.vals = newArray(t.MapVal(tb))
	}
	return a
}

// mapOp runs m[k], m[k] = v, get(m᛫ k᛫ d) and m[k].f = v; the map is lowest on the
// stack, then the key, then the value. Neither m[k] nor get adds a key. It
// returns the diagnostic of a failure, or "", and adds to *read what the
// String comparisons may read.
func (m *machine) mapOp(in instr, read *int) string {
	s, sp := m.stack, m.sp
	switch in.op {
	case opMapIndex:
		m.sp = sp - 1
		a := s[sp-2].a
		n := a.find(s[sp-1], read)
		if n < 0 {
			return missingKey(a.elem, s[sp-1])
		}
		s[sp-2] = a.tree.vals.get(int(n))
	case opMapGet: // the value for no key is on top
		m.sp = sp - 2
		a := s[sp-3].a
		if n := a.find(s[sp-2], read); n >= 0 {
			s[sp-3] = a.tree.vals.get(int(n))
		} else {
			s[sp-3] = s[sp-1]
		}
	case opMapWith: // a field of the record m[k] (record.go)
		m.sp = sp - 3
		a := s[sp-3].a
		n := int(a.find(s[sp-2], read))
		if n < 0 {
			return missingKey(a.elem, s[sp-2])
		}
		v := a.tree.vals
		v.set(n, value{a: m.with(v.get(n).a, m.prog.fields[in.a], s[sp-1])})
	default: // opMapStore
		m.sp = sp - 3
		a := s[sp-3].a
		m.pacer.Step() // the columns may grow
		if a.add(s[sp-2], read) {
			if msg := m.count(mapKeyCost); msg != "" {
				return msg
			}
		}
		v, n := a.tree.vals, int(a.tree.last)
		if n == v.len() { // a new slot at the end of the columns
			v.push(s[sp-1])
		} else {
			v.set(n, s[sp-1])
		}
	}
	return ""
}

// missingKey is the diagnostic for m[k] of a key k of type t that is not
// in the map.
func missingKey(t ast.Type, k value) string {
	switch {
	case t == ast.String || t.IsRecord():
		return arrays.MapKeyHidden
	case t == ast.Float:
		return arrays.MapFloatKeyMessage(k.float())
	}
	return arrays.MapKeyMessage(k.i)
}
