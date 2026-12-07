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

// Limits bound a run. They protect the page and the CLI from programs that
// loop forever or print without end; they are limits of this execution
// environment, not part of the language (the generated C++ has none).
type Limits struct {
	Iterations int // FOR iterations in the whole run
	Output     int // bytes of standard output
}

// DefaultLimits are used by Run.
var DefaultLimits = Limits{Iterations: 1_000_000, Output: 1 << 20}

// Run executes prog with DefaultLimits.
func Run(prog *ast.Program, info *check.Info) (string, error) {
	return RunLimited(prog, info, DefaultLimits)
}

// RunLimited executes prog and returns its standard output (each print adds
// one line). On a runtime error it returns the output so far and the error.
func RunLimited(prog *ast.Program, info *check.Info, limits Limits) (string, error) {
	m := &machine{info: info, limits: limits}
	_, err := m.block(prog.Stmts)
	return m.out.String(), err
}

// value holds an Int or a Bool; the checker guarantees which.
type value struct {
	i int64
	b bool
}

type machine struct {
	info       *check.Info
	scopes     []map[string]value // innermost last
	out        strings.Builder
	limits     Limits
	iterations int
}

// flow says how a statement finished.
type flow int

const (
	normal flow = iota
	breakLoop
	continueLoop
)

// block runs stmts in a new scope and stops at the first BREAK or CONTINUE.
func (m *machine) block(stmts []ast.Stmt) (flow, error) {
	m.scopes = append(m.scopes, map[string]value{})
	f, err := normal, error(nil)
	for _, s := range stmts {
		if f, err = m.stmt(s); f != normal || err != nil {
			break
		}
	}
	m.scopes = m.scopes[:len(m.scopes)-1]
	return f, err
}

// lookup returns the scope that declares name; the checker guarantees one.
func (m *machine) lookup(name string) map[string]value {
	for i := len(m.scopes) - 1; ; i-- {
		if _, ok := m.scopes[i][name]; ok {
			return m.scopes[i]
		}
	}
}

func (m *machine) stmt(s ast.Stmt) (flow, error) {
	switch s := s.(type) {
	case *ast.VarDecl:
		var v value
		if s.Init != nil {
			var err error
			if v, err = m.expr(s.Init); err != nil {
				return normal, err
			}
		}
		m.scopes[len(m.scopes)-1][s.Name] = v
	case *ast.Assign:
		v, err := m.expr(s.Value)
		if err != nil {
			return normal, err
		}
		m.lookup(s.Name)[s.Name] = v
	case *ast.Print:
		v, err := m.expr(s.Value)
		if err != nil {
			return normal, err
		}
		text := strconv.FormatInt(v.i, 10)
		if m.info.Types[s.Value] == ast.Bool {
			text = strconv.FormatBool(v.b)
		}
		if m.out.Len()+len(text)+1 > m.limits.Output {
			return normal, &RuntimeError{Pos: s.Pos, Msg: "output limit exceeded (more than " + strconv.Itoa(m.limits.Output) + " bytes)"}
		}
		m.out.WriteString(text)
		m.out.WriteByte('\n')
	case *ast.Block:
		return m.block(s.Stmts)
	case *ast.If:
		c, err := m.expr(s.Cond)
		if err != nil {
			return normal, err
		}
		if c.b {
			return m.block(s.Then.Stmts)
		}
		if s.Else != nil {
			return m.stmt(s.Else)
		}
	case *ast.For:
		return normal, m.loop(s)
	case *ast.Branch:
		if s.Continue {
			return continueLoop, nil
		}
		return breakLoop, nil
	default:
		panic("interp: unknown statement")
	}
	return normal, nil
}

func (m *machine) loop(s *ast.For) error {
	for {
		if s.Cond != nil {
			c, err := m.expr(s.Cond)
			if err != nil || !c.b {
				return err
			}
		}
		m.iterations++
		if m.iterations > m.limits.Iterations {
			return &RuntimeError{Pos: s.Pos, Msg: "iteration limit exceeded (more than " + strconv.Itoa(m.limits.Iterations) + " FOR iterations)"}
		}
		f, err := m.block(s.Body.Stmts)
		if err != nil || f == breakLoop {
			return err
		}
	}
}

func overflow(pos ast.Pos) error { return &RuntimeError{Pos: pos, Msg: intops.OverflowMessage} }

func (m *machine) expr(e ast.Expr) (value, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return value{i: m.info.Ints[e]}, nil
	case *ast.BoolLit:
		return value{b: e.Value}, nil
	case *ast.Ident:
		return m.lookup(e.Name)[e.Name], nil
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
	case "+", "-", "*", "/", "%":
		v, fault := intops.Arith(e.Op, x.i, y.i)
		if fault != intops.OK {
			return value{}, &RuntimeError{Pos: e.Pos, Msg: fault.Message()}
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
