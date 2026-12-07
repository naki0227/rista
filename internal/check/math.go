package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// mathCall checks the predeclared functions whose types depend on their
// arguments (ADR 0010):
//
//	min(x T ᛫ y T) T    max(x T ᛫ y T) T    abs(x T) T     (T is Int or Float)
//	sort(a []T)                                           (T is Int, Float or String)
//	write(v)                                              (like print, no line break)
func (c *checker) mathCall(e *ast.Call) (ast.Type, error) {
	want := map[string]int{"min": 2, "max": 2, "abs": 1, "sort": 1, "write": 1}[e.Name]
	if len(e.Args) != want {
		return ast.Invalid, errorf(e.Pos, "%s takes %s argument(s), got %s", e.Name, strconv.Itoa(want), strconv.Itoa(len(e.Args)))
	}
	types := make([]ast.Type, len(e.Args))
	for i, a := range e.Args {
		t, err := c.expr(a)
		if err != nil {
			return ast.Invalid, err
		}
		types[i] = t
	}
	first := e.Args[0].ExprPos()
	switch e.Name {
	case "write":
		if types[0].IsArray() && types[0].Elem().IsArray() {
			return ast.Invalid, errorf(first, "cannot write %s; write each row", types[0].String())
		}
		return ast.Invalid, nil
	case "sort":
		if t := types[0]; !t.IsArray() || t.Elem() == ast.Bool || t.Elem().IsArray() {
			return ast.Invalid, errorf(first, "argument 1 of sort must be []Int, []Float or []String, got %s", t.String())
		}
		return ast.Invalid, nil
	}
	if !numeric(types[0]) {
		return ast.Invalid, errorf(first, "argument 1 of %s must be Int or Float, got %s", e.Name, types[0].String())
	}
	if len(types) == 2 && types[1] != types[0] {
		return ast.Invalid, errorf(e.Args[1].ExprPos(), "argument 2 of %s must be %s like argument 1, got %s", e.Name, types[0].String(), types[1].String())
	}
	return types[0], nil
}
