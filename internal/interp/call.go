package interp

import (
	"strconv"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// loop runs a FOR. It finishes normally after BREAK or a false condition
// and passes a RETURN on to the caller.
func (m *machine) loop(s *ast.For) (flow, error) {
	for {
		if s.Cond != nil {
			c, err := m.expr(s.Cond)
			if err != nil || !c.truth() {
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
	d, ok := m.info.Funcs[e.Name]
	if !ok { // predeclared; no function can take these names
		return m.builtin(e)
	}
	if m.calls++; m.calls > m.limits.Calls {
		return value{}, m.callLimit(e.Pos)
	}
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

// builtin runs a predeclared function. Like every case that is not on the
// path of an ordinary recursion, it stays out of line: TinyGo's stack does
// not grow, and a larger frame in call, eval or stmt lowers the depth that
// the WASM build reaches (DefaultLimits.Depth).
//
//go:noinline
func (m *machine) builtin(e *ast.Call) (value, error) {
	switch e.Name {
	case "len":
		v, err := m.expr(e.Args[0])
		if v.a != nil {
			return value{i: int64(v.a.len())}, err
		}
		return value{i: int64(utf8.RuneCountInString(v.s))}, err
	case "push", "pop", "copy", "fill":
		return m.arrayCall(e)
	case "readInt":
		n, err := m.in.readInt(e.Pos)
		return value{i: n}, err
	case "readString":
		w, err := m.in.word(e.Pos, "readString")
		return value{s: w}, err
	case "readLine":
		l, err := m.in.readLine(e.Pos)
		return value{s: l}, err
	case "toFloat", "toInt", "sqrt", "readFloat":
		return m.floatCall(e)
	}
	return m.mathCall(e)
}

// callLimit is the error for a run that makes too many calls. Without it
// a recursion that needs no FOR, such as f(n - 1) + f(n - 1), would run for
// days within the depth limit. sort is the one predeclared function whose
// time is not bounded by what it makes or prints, so it counts as several
// calls (see sort).
//
//go:noinline
func (m *machine) callLimit(pos ast.Pos) error {
	return &RuntimeError{Pos: pos, Msg: "call limit exceeded (more than " + strconv.Itoa(m.limits.Calls) + " function calls; a sort counts as several calls)"}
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

// arrayCall runs push, pop, copy and fill (ADR 0008); the arguments are
// evaluated left to right first.
//
//go:noinline
func (m *machine) arrayCall(e *ast.Call) (value, error) {
	args := make([]value, len(e.Args))
	for i, a := range e.Args {
		v, err := m.expr(a)
		if err != nil {
			return value{}, err
		}
		args[i] = v
	}
	switch e.Name {
	case "push":
		if err := m.grow(e.Pos); err != nil {
			return value{}, err
		}
		args[0].a.push(args[1])
		return value{}, nil
	case "pop":
		a := args[0].a
		n := a.len()
		if n == 0 {
			return value{}, &RuntimeError{Pos: e.Pos, Msg: arrays.PopEmptyMessage}
		}
		v := a.get(n - 1)
		a.truncate()
		return v, nil
	case "copy":
		c, err := m.deepCopy(e.Pos, args[0].a)
		return value{a: c}, err
	}
	return m.fill(e.Pos, args[0].i, args[1], m.info.Types[e].Elem())
}
