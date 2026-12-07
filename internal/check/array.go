package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// index checks x[i] (ADR 0008): x is an array and i an Int.
func (c *checker) index(e *ast.Index) (ast.Type, error) {
	x, err := c.expr(e.X)
	if err != nil {
		return ast.Invalid, err
	}
	if !x.IsArray() {
		return ast.Invalid, errorf(e.Pos, "cannot index a %s value", x.String())
	}
	i, err := c.expr(e.Index)
	if err != nil {
		return ast.Invalid, err
	}
	if i != ast.Int {
		return ast.Invalid, errorf(e.Index.ExprPos(), "array index must be Int, got %s", i.String())
	}
	return x.Elem(), nil
}

// arrayLit checks [a ᛫ b ...]: every element has the type of the first.
func (c *checker) arrayLit(e *ast.ArrayLit) (ast.Type, error) {
	var elem ast.Type
	for i, x := range e.Elems {
		t, err := c.expr(x)
		if err != nil {
			return ast.Invalid, err
		}
		if i == 0 {
			elem = t
		} else if t != elem {
			return ast.Invalid, errorf(x.ExprPos(), "array element %s is %s, but the first element is %s", strconv.Itoa(i+1), t.String(), elem.String())
		}
	}
	if dims(elem) >= maxDims {
		return ast.Invalid, errorf(e.Pos, "too many array dimensions")
	}
	return ast.ArrayOf(elem), nil
}
