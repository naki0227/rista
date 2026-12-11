package interp

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// binary evaluates the operands left to right, with short-circuit && and
// ||. The compiler inlines it into expr; see DefaultLimits.Depth before
// adding to it.
func (m *machine) binary(e *ast.Binary) (value, error) {
	x, err := m.expr(e.X)
	if err != nil {
		return value{}, err
	}
	if e.Op == "&&" && !x.truth() || e.Op == "||" && x.truth() {
		return x, nil
	}
	y, err := m.expr(e.Y)
	if err != nil {
		return value{}, err
	}
	switch e.Op {
	case "&&", "||":
		return y, nil
	case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>":
		if t := m.info.Types[e]; t != ast.Int {
			if t == ast.String {
				return m.join(e.Pos, x.s, y.s)
			}
			return floatArith(e, x.i, y.i)
		}
		v, fault := intops.Arith(e.Op, x.i, y.i)
		if fault != intops.OK {
			return value{}, &RuntimeError{Pos: e.Pos, Msg: fault.Message()}
		}
		return value{i: v}, nil
	// A Float is stored so that comparing the int64 orders it (float.go).
	case "==":
		return boolean(x == y), nil
	case "!=":
		return boolean(x != y), nil
	case "<":
		return boolean(x.i < y.i), nil
	case ">":
		return boolean(x.i > y.i), nil
	case "<=":
		return boolean(x.i <= y.i), nil
	case ">=":
		return boolean(x.i >= y.i), nil
	}
	panic("interp: unknown binary operator " + e.Op)
}
