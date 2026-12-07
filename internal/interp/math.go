package interp

import (
	"math"
	"slices"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// mathCall runs min, max, abs, sort, write and the bit functions
// (ADR 0010); the arguments are evaluated left to right first.
//
//go:noinline
func (m *machine) mathCall(e *ast.Call) (value, error) {
	var args [2]value
	for i, a := range e.Args {
		v, err := m.expr(a)
		if err != nil {
			return value{}, err
		}
		args[i] = v
	}
	x, y := args[0], args[1]
	fail := func(msg string) (value, error) { return value{}, &RuntimeError{Pos: e.Pos, Msg: msg} }
	switch e.Name {
	case "min", "max":
		// A Float is stored so that its int64 orders it (float.go).
		if (x.i <= y.i) == (e.Name == "min") {
			return x, nil
		}
		return y, nil
	case "abs":
		if m.info.Types[e] == ast.Float {
			return fval(math.Abs(x.float())), nil
		}
		v, ok := intops.Abs(x.i)
		if !ok {
			return fail(intops.OverflowMessage)
		}
		return value{i: v}, nil
	case "sort":
		if x.a.elem == ast.String {
			slices.Sort(x.a.strs)
		} else {
			slices.Sort(x.a.ints) // Int, and Float in its ordered form
		}
		return value{}, nil
	case "write":
		return value{}, m.output(e.Pos, m.info.Types[e.Args[0]], x, false)
	case "bitAnd":
		return value{i: x.i & y.i}, nil
	case "bitOr":
		return value{i: x.i | y.i}, nil
	case "bitXor":
		return value{i: x.i ^ y.i}, nil
	}
	shift := intops.Shl
	if e.Name == "shr" {
		shift = intops.Shr
	}
	v, msg := shift(x.i, y.i)
	if msg == intops.ShiftMessage {
		msg = e.Name + ": " + msg
	}
	if msg != "" {
		return fail(msg)
	}
	return value{i: v}, nil
}
