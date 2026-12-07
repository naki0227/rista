package interp

import (
	"math"
	"slices"
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// mathCall runs min, max, abs, sort and write (ADR 0010); the arguments
// are evaluated left to right first.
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
		return value{}, m.sort(e.Pos, x.a)
	}
	return value{}, m.output(e.Pos, m.info.Types[e.Args[0]], x, false) // write
}

// sort orders a in place. Its time is not bounded by what the program
// makes or prints, so it counts against the call limit: one call for every
// 16 elements and, for Strings, one call for every 2048 bytes that the
// comparisons may read. Strings share memory (fill, push of one value), so
// an array of long equal strings costs far more to sort than to build.
func (m *machine) sort(pos ast.Pos, a *array) error {
	m.calls += a.len() / 16
	if a.elem != ast.String {
		slices.Sort(a.ints) // Int, and Float in its ordered form
	} else {
		pending := 0
		slices.SortFunc(a.strs, func(x, y string) int {
			if m.calls > m.limits.Calls {
				return 0 // over the limit: finish without reading the strings
			}
			pending += min(len(x), len(y))
			m.calls += pending >> 11
			pending &= 2047
			return strings.Compare(x, y)
		})
	}
	if m.calls > m.limits.Calls {
		return m.callLimit(pos)
	}
	return nil
}
