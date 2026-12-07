package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
)

// array is a Rista array (ADR 0008). Values of array type are pointers to
// it, so assignment and calls share the array. Elements are stored by
// type, so an []Int costs 8 bytes per element and not a whole value.
type array struct {
	elem  ast.Type
	ints  []int64
	bools []bool
	strs  []string
	arrs  []*array
}

func newArray(elem ast.Type) *array { return &array{elem: elem} }

func (a *array) len() int {
	switch {
	case a.elem.IsArray():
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
	case a.elem.IsArray():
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
	case a.elem.IsArray():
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
	case a.elem.IsArray():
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
	case a.elem.IsArray():
		a.arrs[n] = nil // let the GC free it
		a.arrs = a.arrs[:n]
	case a.elem == ast.Bool:
		a.bools = a.bools[:n]
	case a.elem == ast.String:
		a.strs[n] = ""
		a.strs = a.strs[:n]
	default:
		a.ints = a.ints[:n]
	}
}

// arrayCost is what making one array counts against the element budget,
// besides its elements: an array takes about 64 bytes in the WASM build,
// the size of 8 Ints, even when it is empty (ADR 0008).
const arrayCost = 8

// alloc counts a new array of n elements against the run's budget.
func (m *machine) alloc(pos ast.Pos, n int) error {
	m.elements += n + arrayCost
	if m.elements > m.limits.Elements {
		return &RuntimeError{Pos: pos, Msg: "array limit exceeded (more than " + strconv.Itoa(m.limits.Elements) + " elements made in one run)"}
	}
	return nil
}

// grow counts one element pushed onto an array.
func (m *machine) grow(pos ast.Pos) error { return m.alloc(pos, 1-arrayCost) }

// emptyArray is the zero value of an array type: a new array each time.
//
//go:noinline
func (m *machine) emptyArray(pos ast.Pos, elem ast.Type) (value, error) {
	return value{a: newArray(elem)}, m.alloc(pos, 0)
}

// deepCopy copies a and every array inside it.
func (m *machine) deepCopy(pos ast.Pos, a *array) (*array, error) {
	n := a.len()
	if err := m.alloc(pos, n); err != nil {
		return nil, err
	}
	c := &array{elem: a.elem}
	switch {
	case a.elem.IsArray():
		c.arrs = make([]*array, n)
		for i, x := range a.arrs {
			y, err := m.deepCopy(pos, x)
			if err != nil {
				return nil, err
			}
			c.arrs[i] = y
		}
	case a.elem == ast.Bool:
		c.bools = append([]bool(nil), a.bools...)
	case a.elem == ast.String:
		c.strs = append([]string(nil), a.strs...)
	default:
		c.ints = append([]int64(nil), a.ints...)
	}
	return c, nil
}

// fill makes an array of n copies of v; an array v is copied deeply for
// every element, so fill(h ᛫ fill(w ᛫ 0)) makes h separate rows.
func (m *machine) fill(pos ast.Pos, n int64, v value, elem ast.Type) (value, error) {
	if n < 0 {
		return value{}, &RuntimeError{Pos: pos, Msg: arrays.FillMessage(n)}
	}
	if n > int64(m.limits.Elements) {
		return value{}, m.alloc(pos, m.limits.Elements+1)
	}
	if err := m.alloc(pos, int(n)); err != nil {
		return value{}, err
	}
	a := &array{elem: elem}
	switch {
	case elem.IsArray():
		a.arrs = make([]*array, n)
		for i := range a.arrs {
			c, err := m.deepCopy(pos, v.a)
			if err != nil {
				return value{}, err
			}
			a.arrs[i] = c
		}
	case elem == ast.Bool:
		a.bools = make([]bool, n)
		for i := range a.bools {
			a.bools[i] = v.truth()
		}
	case elem == ast.String:
		a.strs = make([]string, n)
		for i := range a.strs {
			a.strs[i] = v.s
		}
	default:
		a.ints = make([]int64, n)
		for i := range a.ints {
			a.ints[i] = v.i
		}
	}
	return value{a: a}, nil
}

// index checks i against the length of a.
func index(pos ast.Pos, a *array, i int64) (int, error) {
	if n := a.len(); i < 0 || i >= int64(n) {
		return 0, &RuntimeError{Pos: pos, Msg: arrays.IndexMessage(i, n)}
	}
	return int(i), nil
}

func scalar(t ast.Type, v value) string {
	switch t {
	case ast.Bool:
		return strconv.FormatBool(v.truth())
	case ast.String:
		return v.s
	case ast.Float:
		return floats.Format(v.float())
	}
	return strconv.FormatInt(v.i, 10)
}

// index reads x[i]. It is kept out of eval so that eval's stack frame, on
// the path of every recursion, stays small (TinyGo's stack is fixed).
//
//go:noinline
func (m *machine) index(e *ast.Index) (value, error) {
	x, err := m.expr(e.X)
	if err != nil {
		return value{}, err
	}
	i, err := m.expr(e.Index)
	if err != nil {
		return value{}, err
	}
	k, err := index(e.Pos, x.a, i.i)
	if err != nil {
		return value{}, err
	}
	return x.a.get(k), nil
}

//go:noinline
func (m *machine) arrayLit(e *ast.ArrayLit) (value, error) {
	a := newArray(m.info.Types[e].Elem())
	for _, x := range e.Elems {
		v, err := m.expr(x)
		if err != nil {
			return value{}, err
		}
		a.push(v)
	}
	return value{a: a}, m.alloc(e.Pos, len(e.Elems))
}

// setIndex runs `a[i]... = v`: the array and the index are evaluated, then
// the value, and the index is checked when the element is stored.
//
//go:noinline
func (m *machine) setIndex(s *ast.SetIndex) error {
	x, err := m.expr(s.Target.X)
	if err != nil {
		return err
	}
	i, err := m.expr(s.Target.Index)
	if err != nil {
		return err
	}
	v, err := m.expr(s.Value)
	if err != nil {
		return err
	}
	k, err := index(s.Target.Pos, x.a, i.i)
	if err != nil {
		return err
	}
	x.a.set(k, v)
	return nil
}
