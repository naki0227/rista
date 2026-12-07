// Package interp runs a checked program directly. It is the reference
// semantics that the generated C++ must reproduce: same standard output,
// same runtime diagnostic, evaluation strictly left to right with
// short-circuit && and ||.
package interp

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/intops"
)

// RuntimeError stops a program. Output printed before it is kept.
type RuntimeError struct {
	Pos ast.Pos
	Msg string
}

func (e *RuntimeError) Error() string { return e.Pos.String() + ": " + e.Msg }

// Run executes prog and returns its standard output (each print adds one
// line). On a runtime error it returns the output so far and the error.
func Run(prog *ast.Program, info *check.Info) (string, error) {
	m := &machine{info: info, vars: map[string]value{}}
	for _, s := range prog.Stmts {
		if err := m.stmt(s); err != nil {
			return m.out.String(), err
		}
	}
	return m.out.String(), nil
}

// value holds an Int or a Bool; the checker guarantees which.
type value struct {
	i int64
	b bool
}

type machine struct {
	info *check.Info
	vars map[string]value
	out  strings.Builder
}

func (m *machine) stmt(s ast.Stmt) error {
	switch s := s.(type) {
	case *ast.VarDecl:
		var v value
		if s.Init != nil {
			var err error
			if v, err = m.expr(s.Init); err != nil {
				return err
			}
		}
		m.vars[s.Name] = v
	case *ast.Assign:
		v, err := m.expr(s.Value)
		if err != nil {
			return err
		}
		m.vars[s.Name] = v
	case *ast.Print:
		v, err := m.expr(s.Value)
		if err != nil {
			return err
		}
		if m.info.Types[s.Value] == ast.Bool {
			m.out.WriteString(strconv.FormatBool(v.b))
		} else {
			m.out.WriteString(strconv.FormatInt(v.i, 10))
		}
		m.out.WriteByte('\n')
	default:
		panic("interp: unknown statement")
	}
	return nil
}

func overflow(pos ast.Pos) error { return &RuntimeError{Pos: pos, Msg: intops.OverflowMessage} }

func (m *machine) expr(e ast.Expr) (value, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return value{i: m.info.Ints[e]}, nil
	case *ast.BoolLit:
		return value{b: e.Value}, nil
	case *ast.Ident:
		return m.vars[e.Name], nil
	case *ast.Unary:
		x, err := m.expr(e.X)
		if err != nil {
			return value{}, err
		}
		switch e.Op {
		case "!":
			return value{b: !x.b}, nil
		case "-":
			v, ok := intops.Neg(x.i)
			if !ok {
				return value{}, overflow(e.Pos)
			}
			return value{i: v}, nil
		}
		return x, nil
	case *ast.Binary:
		return m.binary(e)
	}
	panic("interp: unknown expression")
}

func (m *machine) binary(e *ast.Binary) (value, error) {
	x, err := m.expr(e.X)
	if err != nil {
		return value{}, err
	}
	if e.Op == "&&" && !x.b || e.Op == "||" && x.b {
		return x, nil
	}
	y, err := m.expr(e.Y)
	if err != nil {
		return value{}, err
	}
	switch e.Op {
	case "&&", "||":
		return y, nil
	case "+", "-":
		add := intops.Add
		if e.Op == "-" {
			add = intops.Sub
		}
		v, ok := add(x.i, y.i)
		if !ok {
			return value{}, overflow(e.Pos)
		}
		return value{i: v}, nil
	case "==":
		return value{b: x == y}, nil
	case "!=":
		return value{b: x != y}, nil
	case "<":
		return value{b: x.i < y.i}, nil
	case ">":
		return value{b: x.i > y.i}, nil
	case "<=":
		return value{b: x.i <= y.i}, nil
	case ">=":
		return value{b: x.i >= y.i}, nil
	}
	panic("interp: unknown binary operator " + e.Op)
}
