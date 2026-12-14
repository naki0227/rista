// Package check type-checks the common AST and records the facts that the
// interpreter and the C++ generator share: expression types and literal
// values.
package check

import (
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/text"
)

// Info holds the results of checking a program.
type Info struct {
	Types   map[ast.Expr]ast.Type
	Ints    map[*ast.IntLit]int64
	Floats  map[*ast.FloatLit]float64
	Strs    map[*ast.StringLit]string // each literal as the interpreter stores a String (package text)
	Funcs   map[string]*ast.FuncDecl  // every function, by name
	Records map[string]ast.Type       // every STRUCT, by name
	Classes map[string]*ast.ClassDecl // every CLASS, by name (class.go)
	// Interfaces are every INTERFACE, by name, and Impls[k] the
	// interfaces, in the order of their numbers, that the program converts
	// an object of class k to (iface.go): the C++ classes derive from
	// these, and the interpreter's dispatch tables hold them.
	Interfaces map[string]*ast.InterfaceDecl
	Impls      map[ast.Type][]ast.Type
	// Table is the program's table of classes, records and maps keyed
	// by a record (ast.Program.Table): their numbers belong to one
	// program. It is never nil.
	Table *ast.Table
	Reads bool // the program calls a read function
}

// Check type-checks prog. Each block opens a scope. It fills in the type of `:=`
// declarations. Integer semantics follow ADR 0004 (option A, accepted):
// Int is a signed 64-bit integer, literals range over 0..2^63-1, and a
// constant expression that leaves the Int range is a compile-time error.
func Check(prog *ast.Program) (*Info, error) {
	c := &checker{
		info: &Info{
			Types: map[ast.Expr]ast.Type{}, Ints: map[*ast.IntLit]int64{}, Floats: map[*ast.FloatLit]float64{},
			Strs: map[*ast.StringLit]string{}, Funcs: map[string]*ast.FuncDecl{}, Table: prog.Table,
		},
	}
	if c.info.Table == nil {
		c.info.Table = &ast.Table{}
	}
	if err := nesting(prog.Stmts, 0); err != nil {
		return nil, err
	}
	if err := c.declareStructs(prog.Stmts); err != nil {
		return nil, err
	}
	if err := c.declareInterfaces(prog.Stmts); err != nil {
		return nil, err
	}
	if err := c.declareClasses(prog.Stmts); err != nil {
		return nil, err
	}
	if err := c.ifaceClasses(prog.Stmts); err != nil {
		return nil, err
	}
	if err := c.declareFuncs(prog.Stmts); err != nil {
		return nil, err
	}
	if err := c.stmts(prog.Stmts); err != nil {
		return nil, err
	}
	return c.info, nil
}

type checker struct {
	info    *Info
	scopes  []map[string]ast.Type         // innermost last
	loops   int                           // number of enclosing FOR loops
	fn      *ast.FuncDecl                 // function being checked, nil at the top level
	records map[string]ast.Type           // every STRUCT, by name (structs.go)
	classes map[string]*ast.ClassDecl     // every CLASS, by name (class.go)
	self    *ast.ClassDecl                // the class of the method being checked, or nil (method.go)
	ifaces  map[string]*ast.InterfaceDecl // every INTERFACE, by name (iface.go)

}

// stmts checks a statement list in a new scope.
func (c *checker) stmts(list []ast.Stmt) error {
	c.scopes = append(c.scopes, map[string]ast.Type{})
	for _, s := range list {
		if err := c.stmt(s); err != nil {
			return err // checking stops at the first error
		}
	}
	c.scopes = c.scopes[:len(c.scopes)-1]
	return nil
}

// lookup finds name in the innermost scope that declares it.
func (c *checker) lookup(name string) (ast.Type, bool) {
	for i := len(c.scopes) - 1; i >= 0; i-- {
		if t, ok := c.scopes[i][name]; ok {
			return t, true
		}
	}
	return ast.Invalid, false
}

func (c *checker) stmt(s ast.Stmt) error {
	switch s := s.(type) {
	case *ast.VarDecl:
		if predeclared(s.Name) {
			return errorf(s.NamePos, "%s is predeclared and cannot be declared", s.Name)
		}
		if _, ok := c.info.Funcs[s.Name]; ok {
			return errorf(s.NamePos, "%s is already declared as a function", s.Name)
		}
		if err := c.nameInUse(s.Name, s.NamePos); err != nil {
			return err
		}
		inner := c.scopes[len(c.scopes)-1]
		if _, ok := inner[s.Name]; ok {
			return errorf(s.NamePos, "%s is already declared", s.Name)
		}
		// Shadowing is rejected for now (specification/phase2.md): a name
		// means one variable wherever it is visible.
		if _, ok := c.lookup(s.Name); ok {
			return errorf(s.NamePos, "%s is already declared in an enclosing block", s.Name)
		}
		if err := c.knownClasses(s.Type, s.NamePos); err != nil {
			return err
		}
		if s.Init != nil {
			t, err := c.typedExprAs(s.Init, s.Type)
			if err != nil {
				return err
			}
			if s.Inferred && t == ast.Nil {
				return errorf(s.Init.ExprPos(), nilNeedsType)
			}
			if s.Inferred {
				s.Type = t
			} else if !c.assignable(t, s.Type) {
				return errorf(s.Init.ExprPos(), "cannot initialize %s (%s) with a %s value%s", s.Name, c.str(s.Type), c.str(t), c.why(t, s.Type))
			}
		}
		inner[s.Name] = s.Type
	case *ast.Assign:
		want, ok := c.lookup(s.Name)
		if !ok {
			return errorf(s.Pos, "undefined: %s", s.Name)
		}
		t, err := c.typedExprAs(s.Value, want)
		if err != nil {
			return err
		}
		if !c.assignable(t, want) {
			return errorf(s.Value.ExprPos(), "cannot assign a %s value to %s (%s)%s", c.str(t), s.Name, c.str(want), c.why(t, want))
		}
	case *ast.SetIndex:
		want, err := c.typedExpr(s.Target)
		if err != nil {
			return err
		}
		if c.info.Types[s.Target.X] == ast.String {
			return errorf(s.Target.Pos, "cannot assign to a character of a String: a String does not change (make a new one with + or join)")
		}
		t, err := c.typedExprAs(s.Value, want)
		if err != nil {
			return err
		}
		if !c.assignable(t, want) {
			return errorf(s.Value.ExprPos(), "cannot assign a %s value to an element of type %s%s", c.str(t), c.str(want), c.why(t, want))
		}
	case *ast.SetField:
		return c.setField(s)
	case *ast.StructDecl:
		// declareStructs has recorded it.
		if len(c.scopes) != 1 || c.fn != nil {
			return errorf(s.Pos, "STRUCT is only allowed at the top level, not inside a block")
		}
	case *ast.ClassDecl:
		// declareClasses has recorded it.
		if len(c.scopes) != 1 || c.fn != nil {
			return errorf(s.Pos, "CLASS is only allowed at the top level, not inside a block")
		}
		return c.methodBodies(s)
	case *ast.InterfaceDecl:
		// declareInterfaces has checked it but for the names of the
		// parameters, which need the functions (ifaceParams).
		if len(c.scopes) != 1 || c.fn != nil {
			return errorf(s.Pos, "INTERFACE is only allowed at the top level, not inside a block")
		}
		return c.ifaceParams(s)
	case *ast.Print:
		t, err := c.typedExpr(s.Value)
		if err != nil {
			return err
		}
		return c.noOutput("print", s.Value.ExprPos(), t)
	default:
		return c.control(s)
	}
	return nil
}

func (c *checker) cond(keyword string, e ast.Expr) error {
	t, err := c.typedExpr(e)
	if err != nil {
		return err
	}
	if t != ast.Bool {
		return errorf(e.ExprPos(), "%s condition must be Bool, got %s", keyword, c.str(t))
	}
	return nil
}

// typedExpr checks e and verifies that its constant Int subexpressions stay
// in range.
func (c *checker) typedExpr(e ast.Expr) (ast.Type, error) {
	t, err := c.expr(e)
	if err != nil {
		return ast.Invalid, err
	}
	if _, _, err := c.constant(e); err != nil {
		return ast.Invalid, err
	}
	return t, nil
}

func (c *checker) expr(e ast.Expr) (ast.Type, error) {
	t, err := c.exprType(e)
	if err == nil {
		c.info.Types[e] = t
	}
	return t, err
}

func (c *checker) exprType(e ast.Expr) (ast.Type, error) {
	switch e := e.(type) {
	case *ast.IntLit:
		v, err := strconv.ParseInt(e.Digits, 10, 64)
		if err != nil {
			return ast.Invalid, errorf(e.Pos, "integer literal %s exceeds the Int range (0 to %s)", e.Digits, strconv.FormatInt(math.MaxInt64, 10))
		}
		c.info.Ints[e] = v
		return ast.Int, nil
	case *ast.FloatLit:
		return c.floatLit(e)
	case *ast.BoolLit:
		return ast.Bool, nil
	case *ast.NilLit:
		return ast.Nil, nil
	case *ast.SelfExpr:
		return c.selfExpr(e)
	case *ast.StringLit:
		c.info.Strs[e] = text.Encode(e.Value)
		return ast.String, nil
	case *ast.Ident:
		t, ok := c.lookup(e.Name)
		if !ok {
			if _, isFunc := c.info.Funcs[e.Name]; isFunc {
				return ast.Invalid, errorf(e.Pos, "%s is a function; call it as %s(...)", e.Name, e.Name)
			}
			if _, isRecord := c.records[e.Name]; isRecord {
				return ast.Invalid, errorf(e.Pos, "%s is a STRUCT; make a value of it with %s(...)", e.Name, e.Name)
			}
			if _, isClass := c.classes[e.Name]; isClass {
				return ast.Invalid, errorf(e.Pos, "%s is a CLASS; make an object of it with %s(...)", e.Name, e.Name)
			}
			if _, isIface := c.ifaces[e.Name]; isIface {
				return ast.Invalid, errorf(e.Pos, "%s is an INTERFACE, not a value", e.Name)
			}
			return ast.Invalid, errorf(e.Pos, "undefined: %s", e.Name)
		}
		return t, nil
	case *ast.Call:
		t, err := c.call(e)
		if err == nil && t == ast.Invalid {
			return t, errorf(e.Pos, "%s(...) has no value", e.Name)
		}
		return t, err
	case *ast.MethodCall:
		t, err := c.methodCall(e)
		if err == nil && t == ast.Invalid {
			return t, errorf(e.Pos, "%s.%s(...) has no value", c.info.ObjectName(c.info.Types[e.X]), e.Name)
		}
		return t, err
	case *ast.Unary:
		x, err := c.expr(e.X)
		if err != nil {
			return ast.Invalid, err
		}
		return c.unary(e, x)
	case *ast.Binary:
		return c.binary(e)
	case *ast.Index:
		return c.index(e)
	case *ast.Selector:
		return c.selector(e)
	case *ast.ArrayLit:
		return c.arrayLit(e, ast.Invalid)
	}
	panic("check: unknown expression")
}

func (c *checker) binary(e *ast.Binary) (ast.Type, error) {
	x, err := c.expr(e.X)
	if err != nil {
		return ast.Invalid, err
	}
	y, err := c.expr(e.Y)
	if err != nil {
		return ast.Invalid, err
	}
	switch e.Op {
	case "+":
		// + adds Ints or Floats or joins Strings (ADR 0006, ADR 0009);
		// nothing is converted.
		if x == y && (numeric(x) || x == ast.String) {
			return x, nil
		}
		return ast.Invalid, errorf(e.Pos, "operator + needs two Int, two Float or two String operands, got %s and %s", c.str(x), c.str(y))
	case "-", "*", "/", "%", "<", ">", "<=", ">=", "&", "|", "^", "<<", ">>":
		return c.arith(e, x, y)
	case "&&", "||":
		if x != ast.Bool || y != ast.Bool {
			return ast.Invalid, errorf(e.Pos, "operator %s needs Bool operands, got %s and %s", e.Op, c.str(x), c.str(y))
		}
		return ast.Bool, nil
	case "==", "!=":
		// Two objects are equal when they are the same object (ADR 0024, 3).
		if objects, err := c.compareObjects(e, x, y); objects || err != nil {
			return ast.Bool, err
		}
		if err := compareRefs(e, x, y); err != nil {
			return ast.Invalid, err
		}
		if x != y {
			return ast.Invalid, errorf(e.Pos, "operator %s needs operands of the same type, got %s and %s", e.Op, c.str(x), c.str(y))
		}
		return ast.Bool, nil // two records are equal when every field is
	}
	panic("check: unknown binary operator " + e.Op)
}
