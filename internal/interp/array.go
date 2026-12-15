package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/text"
)

// array is a Rista array (ADR 0008). Values of array type are pointers to
// it, so assignment and calls share the array. Elements are stored by
// type, so an []Int costs 8 bytes per element and not a whole value. A heap
// (ADR 0015) is an array too, kept in heap order (heap.go); an array of
// arrays, heaps or sets keeps its elements in arrs. A set (set.go) is an
// array of its keys with a tree that orders them (tree.go). The field tree
// costs no memory in the WASM build: TinyGo allocates in blocks of 16
// bytes, and with the word in which its collector keeps the layout an array
// takes 60 bytes of a 64-byte allocation, and 56 without the field.
type array struct {
	elem  ast.Type
	ints  []int64
	bools []bool
	strs  []*str
	arrs  []*array
	tree  *tree
}

func newArray(elem ast.Type) *array { return &array{elem: elem} }

func (a *array) len() int {
	switch {
	case stored(a.elem):
		return len(a.arrs)
	case a.elem == ast.Bool:
		return len(a.bools)
	case a.elem == ast.String:
		return len(a.strs)
	}
	return len(a.ints)
}

func (a *array) get(i int) value {
	switch {
	case stored(a.elem):
		return value{a: a.arrs[i]}
	case a.elem == ast.Bool:
		return boolean(a.bools[i])
	case a.elem == ast.String:
		return value{s: a.strs[i]}
	}
	return value{i: a.ints[i]}
}

func (a *array) set(i int, v value) {
	switch {
	case stored(a.elem):
		a.arrs[i] = v.a
	case a.elem == ast.Bool:
		a.bools[i] = v.truth()
	case a.elem == ast.String:
		a.strs[i] = v.s
	default:
		a.ints[i] = v.i
	}
}

func (a *array) push(v value) {
	switch {
	case stored(a.elem):
		a.arrs = append(a.arrs, v.a)
	case a.elem == ast.Bool:
		a.bools = append(a.bools, v.truth())
	case a.elem == ast.String:
		a.strs = append(a.strs, v.s)
	default:
		a.ints = append(a.ints, v.i)
	}
}

// truncate drops the last element.
func (a *array) truncate() {
	n := a.len() - 1
	switch {
	case stored(a.elem):
		a.arrs[n] = nil // let the GC free it
		a.arrs = a.arrs[:n]
	case a.elem == ast.Bool:
		a.bools = a.bools[:n]
	case a.elem == ast.String:
		a.strs[n] = nil
		a.strs = a.strs[:n]
	default:
		a.ints = a.ints[:n]
	}
}

// arrayCost is what making one array counts against the element budget,
// besides its elements: an array takes about 64 bytes in the WASM build,
// the size of 8 Ints, even when it is empty (ADR 0008).
const arrayCost = 8

// alloc counts a new array of n elements against the run's budget and
// returns the diagnostic when the budget is spent, or "".
func (m *machine) alloc(n int) string {
	m.pacer.Step()
	return m.count(n + arrayCost)
}

// count counts n elements against the budget; the caller has called the
// pacer.
func (m *machine) count(n int) string {
	m.elements += n
	if m.elements > m.limits.Elements {
		return arrays.ElementLimitMessage(m.limits.Elements)
	}
	return ""
}

// deepCopy copies a and every array, heap, set or map inside it. Records
// are shared: they never change (record.go). Objects are shared too: copy
// never copies an object (ADR 0024, 3), so it stops on a cycle of them.
func (m *machine) deepCopy(a *array) (*array, string) {
	if a.tree != nil {
		return m.copySet(a)
	}
	n := a.len()
	if msg := m.alloc(n); msg != "" {
		return nil, msg
	}
	c := &array{elem: a.elem}
	switch {
	case a.elem.IsRecord() || a.elem.IsClass(): // records never change (record.go); objects are shared (object.go)
		c.arrs = append([]*array(nil), a.arrs...)
	case a.elem.IsRef():
		c.arrs = make([]*array, n)
		for i, x := range a.arrs {
			y, msg := m.deepCopy(x)
			if msg != "" {
				return nil, msg
			}
			c.arrs[i] = y
		}
	case a.elem == ast.Bool:
		c.bools = append([]bool(nil), a.bools...)
	case a.elem == ast.String:
		c.strs = append([]*str(nil), a.strs...)
	default:
		c.ints = append([]int64(nil), a.ints...)
	}
	return c, ""
}

// fill makes an array of n copies of v; an array, a heap, a set or a map v is copied
// deeply for every element, so fill(h ᛫ fill(w ᛫ 0)) makes h separate rows.
func (m *machine) fill(n int64, v value, elem ast.Type) (*array, string) {
	if n < 0 {
		return nil, arrays.FillMessage(n)
	}
	if n > int64(m.limits.Elements) {
		return nil, m.alloc(m.limits.Elements + 1)
	}
	if msg := m.alloc(int(n)); msg != "" {
		return nil, msg
	}
	a := &array{elem: elem}
	switch {
	case elem.IsRecord() || elem.IsClass(): // fill(n ᛫ obj) shares one object n times (ADR 0024, 3)
		a.arrs = make([]*array, n)
		for i := range a.arrs {
			a.arrs[i] = v.a
		}
	case elem.IsRef():
		a.arrs = make([]*array, n)
		for i := range a.arrs {
			c, msg := m.deepCopy(v.a)
			if msg != "" {
				return nil, msg
			}
			a.arrs[i] = c
		}
	case elem == ast.Bool:
		a.bools = make([]bool, n)
		for i := range a.bools {
			a.bools[i] = v.truth()
		}
	case elem == ast.String:
		a.strs = make([]*str, n)
		for i := range a.strs {
			a.strs[i] = v.s
		}
	default:
		a.ints = make([]int64, n)
		for i := range a.ints {
			a.ints[i] = v.i
		}
	}
	return a, ""
}

// scalar returns the printed form of a value that is not an array, in
// UTF-8.
func scalar(t ast.Type, v value) string {
	switch t {
	case ast.Bool:
		return strconv.FormatBool(v.truth())
	case ast.String:
		return text.Decode(v.s.get())
	case ast.Float:
		return floats.Format(v.float())
	}
	return strconv.FormatInt(v.i, 10)
}
