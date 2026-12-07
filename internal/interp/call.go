package interp

import (
	"strconv"
	"unicode/utf8"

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
// a new frame holding only the parameters. Arguments are pushed without a
// name while the others are evaluated, so they cannot hide a variable of the
// caller; they are named once all are known.
func (m *machine) call(e *ast.Call) (value, error) {
	if e.Name == "len" { // predeclared; no function can take its name
		v, err := m.expr(e.Args[0])
		return value{i: int64(utf8.RuneCountInString(v.s))}, err
	}
	d := m.info.Funcs[e.Name]
	base := len(m.vars)
	for _, a := range e.Args {
		v, err := m.expr(a)
		if err != nil {
			m.vars = m.vars[:base]
			return value{}, err
		}
		m.vars = append(m.vars, binding{v: v})
	}
	for i, p := range d.Params {
		m.vars[base+i].name = p.Name
	}
	saved := m.frame
	m.frame = base
	_, err := m.block(d.Body.Stmts)
	m.frame = saved
	m.vars = m.vars[:base]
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

// join concatenates two Strings within the run's string budget.
func (m *machine) join(pos ast.Pos, x, y string) (value, error) {
	m.strings += len(x) + len(y)
	if m.strings > m.limits.Strings {
		return value{}, &RuntimeError{Pos: pos, Msg: "string limit exceeded (strings made by + total more than " + strconv.Itoa(m.limits.Strings) + " bytes in one run)"}
	}
	return value{s: x + y}, nil
}
