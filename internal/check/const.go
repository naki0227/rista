package check

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// constant evaluates e if it is built only from Int literals and the Int
// operators. It reports a compile-time error when any constant
// subexpression of e, at any depth, leaves the Int range, and when the
// divisor of / or % is a constant zero or the count of << or >> is a
// constant outside 0..63, even if the other operand is not constant. ok is
// false for non-constant expressions.
func (c *checker) constant(e ast.Expr) (v int64, ok bool, err error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return c.info.Ints[e], true, nil
	case *ast.Index:
		if _, _, err := c.constant(e.X); err != nil {
			return 0, false, err
		}
		_, _, err := c.constant(e.Index)
		return 0, false, err
	case *ast.Selector:
		_, _, err := c.constant(e.X)
		return 0, false, err
	case *ast.ArrayLit:
		for _, a := range e.Elems {
			if _, _, err := c.constant(a); err != nil {
				return 0, false, err
			}
		}
		return 0, false, nil
	case *ast.MethodCall:
		if _, _, err := c.constant(e.X); err != nil {
			return 0, false, err
		}
		for _, a := range e.Args {
			if _, _, err := c.constant(a); err != nil {
				return 0, false, err
			}
		}
		return 0, false, nil
	case *ast.Call:
		for _, a := range e.Args {
			if _, _, err := c.constant(a); err != nil {
				return 0, false, err
			}
		}
		return 0, false, nil
	case *ast.Unary:
		x, ok, err := c.constant(e.X)
		if e.Op == "!" || !ok || err != nil {
			return 0, false, err
		}
		if e.Op == "+" {
			return x, true, nil
		}
		if e.Op == "~" {
			return ^x, true, nil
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
		if err != nil {
			return 0, false, err
		}
		if (e.Op == "/" || e.Op == "%") && okY && y == 0 {
			return 0, false, errorf(e.Pos, "%s", intops.DivByZeroMessage)
		}
		if (e.Op == "<<" || e.Op == ">>") && okY && (y < 0 || y > 63) {
			return 0, false, errorf(e.Pos, "%s", intops.ShiftMessage)
		}
		if !okX || !okY {
			return 0, false, nil
		}
		if !intops.IsArith(e.Op) {
			return 0, false, nil
		}
		v, fault := intops.Arith(e.Op, x, y)
		if fault != intops.OK {
			return 0, false, errorf(e.Pos, "constant %s", fault.Message())
		}
		return v, true, nil
	}
	return 0, false, nil
}
