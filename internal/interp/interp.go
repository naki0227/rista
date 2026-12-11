// Package interp runs a checked program directly. It is the reference
// semantics that the generated C++ must reproduce: same standard output,
// same runtime diagnostic, evaluation strictly left to right with
// short-circuit && and ||.
package interp

import (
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
	Depth      int // nested blocks and expressions being evaluated, across calls
	Strings    int // bytes of strings made by + in the whole run (ADR 0006)
	Elements   int // array elements made in the whole run (ADR 0008)
}

// DefaultLimits are used by Run. Depth bounds recursion of any kind (calls,
// nested blocks, nested expressions). The TinyGo build in Node (V8's
// Liftoff tier, about 1 MB of native stack) fails at about 1900 levels for
// a recursion through nested calls and about 2500 for a simple one; the 2
// MB goroutine stack (scripts/build-wasm.sh) holds more. 1200 leaves a
// margin of about 1.6. See docs/work-logs/2026-12-07-arrays.md.
var DefaultLimits = Limits{Iterations: 1_000_000, Output: 1 << 20, Depth: 1200, Strings: 16 << 20, Elements: 1 << 24}

// Run executes prog with DefaultLimits and the given standard input.
func Run(prog *ast.Program, info *check.Info, input string) (string, error) {
	return RunLimited(prog, info, input, DefaultLimits)
}

// RunLimited executes prog and returns its standard output (each print adds
// one line). On a runtime error it returns the output so far and the error.
func RunLimited(prog *ast.Program, info *check.Info, input string, limits Limits) (string, error) {
	m := &machine{info: info, limits: limits, in: reader{src: input}}
	_, err := m.block(prog.Stmts)
	return m.out.String(), err
}

// binding is one variable. Blocks and calls push bindings on one stack
// and cut it back when they end, so running a block or a call allocates
// nothing once the stack has grown (the TinyGo GC is simple and slow).
type binding struct {
	name string
	v    value
}

// value holds an Int, a Bool (in i: 1 or 0), a String or an array; the
// checker guarantees which. It is kept small because every level of
// evaluation passes values on TinyGo's fixed stack.
type value struct {
	i int64
	s string
	a *array
}

func boolean(b bool) value {
	if b {
		return value{i: 1}
	}
	return value{}
}

func (v value) truth() bool { return v.i != 0 }

type machine struct {
	info       *check.Info
	vars       []binding // variables in scope, innermost last
	frame      int       // index in vars where the current function's variables start
	out        strings.Builder
	in         reader
	limits     Limits
	iterations int
	strings    int   // bytes made by string +, against limits.Strings
	elements   int   // array elements made, against limits.Elements
	depth      int   // current block and expression depth
	ret        value // value of the last RETURN
}

// flow says how a statement finished.
type flow int

const (
	normal flow = iota
	breakLoop
	continueLoop
	returnFunc
)

// block runs stmts in a new scope and stops at the first BREAK or CONTINUE.
func (m *machine) block(stmts []ast.Stmt) (flow, error) {
	if len(stmts) > 0 {
		if err := m.enter(stmts[0].StmtPos()); err != nil {
			return normal, err
		}
	}
	mark := len(m.vars)
	f, err := normal, error(nil)
	for _, s := range stmts {
		if f, err = m.stmt(s); f != normal || err != nil {
			break
		}
	}
	m.vars = m.vars[:mark]
	if len(stmts) > 0 {
		m.depth--
	}
	return f, err
}

// lookup returns the variable called name in the current function (or
// at the top level); the checker guarantees one. Shadowing is not allowed,
// so the first match from the end is the only one.
func (m *machine) lookup(name string) *value {
	for i := len(m.vars) - 1; ; i-- {
		if i < m.frame {
			panic("interp: undefined variable " + name)
		}
		if m.vars[i].name == name {
			return &m.vars[i].v
		}
	}
}

func (m *machine) stmt(s ast.Stmt) (flow, error) {
	switch s := s.(type) {
	case *ast.VarDecl:
		var v value
		var err error
		if s.Init != nil {
			v, err = m.expr(s.Init)
		} else if s.Type.IsArray() {
			v, err = m.emptyArray(s.Pos, s.Type.Elem())
		}
		if err != nil {
			return normal, err
		}
		m.vars = append(m.vars, binding{s.Name, v})
	case *ast.Assign:
		v, err := m.expr(s.Value)
		if err != nil {
			return normal, err
		}
		*m.lookup(s.Name) = v
	case *ast.SetIndex:
		return normal, m.setIndex(s)
	case *ast.Print:
		v, err := m.expr(s.Value)
		if err != nil {
			return normal, err
		}
		return normal, m.print(s.Pos, m.info.Types[s.Value], v)
	case *ast.Block:
		return m.block(s.Stmts)
	case *ast.If:
		c, err := m.expr(s.Cond)
		if err != nil {
			return normal, err
		}
		if c.truth() {
			return m.block(s.Then.Stmts)
		}
		if s.Else != nil {
			return m.stmt(s.Else)
		}
	case *ast.For:
		return m.loop(s)
	case *ast.Branch:
		if s.Continue {
			return continueLoop, nil
		}
		return breakLoop, nil
	case *ast.FuncDecl:
		// Declarations have no effect when reached.
	case *ast.Return:
		if s.Value != nil {
			v, err := m.expr(s.Value)
			if err != nil {
				return normal, err
			}
			m.ret = v
		}
		return returnFunc, nil
	case *ast.CallStmt:
		_, err := m.call(s.Call)
		return normal, err
	default:
		panic("interp: unknown statement")
	}
	return normal, nil
}

func overflow(pos ast.Pos) error { return &RuntimeError{Pos: pos, Msg: intops.OverflowMessage} }

func (m *machine) expr(e ast.Expr) (value, error) {
	if err := m.enter(e.ExprPos()); err != nil {
		return value{}, err
	}
	v, err := m.eval(e)
	m.depth--
	return v, err
}

func (m *machine) eval(e ast.Expr) (value, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		return value{i: m.info.Ints[e]}, nil
	case *ast.FloatLit:
		return m.floatLit(e), nil
	case *ast.BoolLit:
		return boolean(e.Value), nil
	case *ast.StringLit:
		return value{s: e.Value}, nil
	case *ast.Ident:
		return *m.lookup(e.Name), nil
	case *ast.Unary:
		x, err := m.expr(e.X)
		if err != nil {
			return value{}, err
		}
		switch e.Op {
		case "!":
			return boolean(!x.truth()), nil
		case "-":
			if m.info.Types[e] == ast.Float {
				return value{i: negFloat(x.i)}, nil
			}
			v, ok := intops.Neg(x.i)
			if !ok {
				return value{}, overflow(e.Pos)
			}
			return value{i: v}, nil
		}
		return x, nil
	case *ast.Binary:
		return m.binary(e)
	case *ast.Call:
		return m.call(e)
	case *ast.Index:
		return m.index(e)
	case *ast.ArrayLit:
		return m.arrayLit(e)
	}
	panic("interp: unknown expression")
}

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
	case "+", "-", "*", "/", "%":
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
