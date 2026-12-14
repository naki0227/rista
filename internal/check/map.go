package check

import "github.com/naki0227/rista/internal/ast"

// Maps (ADR 0015) map Int, Float or String keys, in order, to values of
// any type but a map. Like arrays they are references, and len, copy and
// fill take them as they take arrays. The functions of sets but add take
// them too and see their keys (set.go); their own:
//
//	m[k] V                    m[k] = v                 get(m Map[K]V ᛫ k K ᛫ d V) V
//
// m[k] of a key that is not there is an error at run time, and neither it
// nor get adds the key; m[k] = v adds it or replaces its value.

var mapGet = []ast.Type{anyMap, setKeyType, mapValType}

// mapIndex checks m[k] on a map of type m.
func (c *checker) mapIndex(e *ast.Index, m ast.Type) (ast.Type, error) {
	k, err := c.expr(e.Index)
	if err != nil {
		return ast.Invalid, err
	}
	if k != m.MapKey(c.info.Table) {
		return ast.Invalid, errorf(e.Index.ExprPos(), "map key must be %s, got %s", c.str(m.MapKey(c.info.Table)), c.str(k))
	}
	return m.MapVal(c.info.Table), nil
}
