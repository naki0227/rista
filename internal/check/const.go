package check

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// constant evaluates e if it is built only from Int literals and the Int
// operators + and -. It reports a compile-time error when any constant
// subexpression of e, at any depth, leaves the Int range. ok is false for
// non-constant expressions.
func (c *checker) constant(e ast.Expr) (v int64, ok bool, err error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return c.info.Ints[e], true, nil
	case *ast.Unary:
		x, ok, err := c.constant(e.X)
		if e.Op == "!" || !ok || err != nil {
			return 0, false, err
		}
		if e.Op == "+" {
			return x, true, nil
		}
		v, inRange := intops.Neg(x)
		if !inRange {
			return 0, false, errorf(e.Pos, "constant %s", intops.OverflowMessage)
		}
		return v, true, nil
	case *ast.Binary:
		x, okX, err := c.constant(e.X)
		if err != nil {
			return 0, false, err
		}
		y, okY, err := c.constant(e.Y)
		if err != nil || !okX || !okY || e.Op != "+" && e.Op != "-" {
			return 0, false, err
		}
		var inRange bool
		if e.Op == "+" {
			v, inRange = intops.Add(x, y)
		} else {
			v, inRange = intops.Sub(x, y)
		}
		if !inRange {
			return 0, false, errorf(e.Pos, "constant %s", intops.OverflowMessage)
		}
		return v, true, nil
	}
	return 0, false, nil
}
