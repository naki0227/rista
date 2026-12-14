package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// index checks x[i]: x is an array (ADR 0008) or a String (ADR 0012) and
// i an Int, or x is a map and i a key (map.go). A character of a String is
// a String of length 1.
func (c *checker) index(e *ast.Index) (ast.Type, error) {
	x, err := c.expr(e.X)
	if err != nil {
		return ast.Invalid, err
	}
	if x.IsHeap() {
		return ast.Invalid, errorf(e.Pos, "a heap has no index; use top(h) or pop(h)")
	}
	if x.IsSet() {
		return ast.Invalid, errorf(e.Pos, "a set has no index; use has(s᛫ k) or keys(s)")
	}
	if x.IsMap() {
		return c.mapIndex(e, x)
	}
	if !x.IsArray() && x != ast.String {
		return ast.Invalid, errorf(e.Pos, "cannot index a %s value", x.String())
	}
	i, err := c.expr(e.Index)
	if err != nil {
		return ast.Invalid, err
	}
	if x == ast.String {
		if i != ast.Int {
			return ast.Invalid, errorf(e.Index.ExprPos(), "string index must be Int, got %s", i.String())
		}
		return ast.String, nil
	}
	if i != ast.Int {
		return ast.Invalid, errorf(e.Index.ExprPos(), "array index must be Int, got %s", i.String())
	}
	return x.Elem(), nil
}

// arrayLit checks [a ᛫ b ...]: every element has the type of the first.
// The element type is that of the first element that is not NIL or an
// array literal of only NIL (ADR 0024): [NIL ᛫ n] is an array of the class
// of n. When every element is such, the element type is hint, the type
// the place of the literal gives its elements (exprAs), if hint is a class
// or an array; ast.Invalid means that the place says nothing.
func (c *checker) arrayLit(e *ast.ArrayLit, hint ast.Type) (ast.Type, error) {
	elem := ast.Nil
	types := make([]ast.Type, len(e.Elems))
	for i, x := range e.Elems {
		if onlyNil(x) {
			continue
		}
		t, err := c.expr(x)
		if err != nil {
			return ast.Invalid, err
		}
		types[i] = t
		if elem == ast.Nil {
			elem = t
		}
	}
	if elem == ast.Nil {
		if !hint.IsClass() && !hint.IsArray() {
			return ast.Invalid, errorf(e.Pos, nilNeedsType)
		}
		elem = hint
	}
	for i, x := range e.Elems {
		if onlyNil(x) {
			t, err := c.exprAs(x, elem)
			if err != nil {
				return ast.Invalid, err
			}
			types[i] = t
		}
	}
	for i, t := range types {
		if !ast.Assignable(t, elem) {
			first := types[0]
			if first == ast.Nil {
				first = elem
			}
			return ast.Invalid, errorf(e.Elems[i].ExprPos(), "array element %s is %s, but the first element is %s", strconv.Itoa(i+1), t.String(), first.String())
		}
	}
	if dims(elem) >= maxDims {
		return ast.Invalid, errorf(e.Pos, "too many array dimensions")
	}
	return ast.ArrayOf(elem), nil
}
