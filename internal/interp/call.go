package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// loop runs a FOR. It finishes normally after BREAK or a false condition
// and passes a RETURN on to the caller.
func (m *machine) loop(s *ast.For) (flow, error) {
	for {
		if s.Cond != nil {
			c, err := m.expr(s.Cond)
			if err != nil || !c.b {
				return normal, err
			}
		}
		m.iterations++
		if m.iterations > m.limits.Iterations {
			return normal, &RuntimeError{Pos: s.Pos, Msg: "iteration limit exceeded (more than " + strconv.Itoa(m.limits.Iterations) + " FOR iterations)"}
		}
		f, err := m.block(s.Body.Stmts)
		if err != nil || f == returnFunc {
			return f, err
		}
		if f == breakLoop {
			return normal, nil
		}
	}
}

// call evaluates the arguments left to right and runs the function body in
// a fresh scope chain holding only the parameters.
func (m *machine) call(e *ast.Call) (value, error) {
	d := m.info.Funcs[e.Name]
	params := make(map[string]value, len(d.Params))
	for i, a := range e.Args {
		v, err := m.expr(a)
		if err != nil {
			return value{}, err
		}
		params[d.Params[i].Name] = v
	}
	saved := m.scopes
	m.scopes = []map[string]value{params}
	_, err := m.block(d.Body.Stmts)
	m.scopes = saved
	v := m.ret
	m.ret = value{}
	return v, err
}

// enter counts one level of the interpreter's recursion (a block or an
// expression) and stops the program when the depth limit is reached.
func (m *machine) enter(pos ast.Pos) error {
	m.depth++
	if m.depth > m.limits.Depth {
		return &RuntimeError{Pos: pos, Msg: "evaluation depth limit exceeded (more than " + strconv.Itoa(m.limits.Depth) + " nested blocks and expressions; recursion too deep)"}
	}
	return nil
}
