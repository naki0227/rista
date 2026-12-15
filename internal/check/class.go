package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// Classes (ADR 0024, 段階 1) are references to objects whose fields change
// in place. Every CLASS is recorded before any statement is checked, so
// fields, variables and functions may name a class declared later, and a
// class may name itself. NIL is the zero value of every class and has no
// type of its own (ast.Nil): it goes wherever an object does
// (ast.Assignable), and nowhere that would have to infer a type from it.

// nilNeedsType is the diagnostic of a NIL whose class nothing says.
const nilNeedsType = "NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"

// declareClasses records every CLASS. The linear parser already rejects a
// CLASS inside a block or declared twice; other front ends may not.
func (c *checker) declareClasses(stmts []ast.Stmt) error {
	c.classes = map[string]*ast.ClassDecl{}
	c.info.Classes = c.classes
	for _, s := range stmts {
		d, ok := s.(*ast.ClassDecl)
		if !ok {
			continue
		}
		if predeclared(d.Name) {
			return errorf(d.NamePos, "%s is predeclared and cannot be declared", d.Name)
		}
		if _, dup := c.records[d.Name]; dup {
			return errorf(d.NamePos, "%s is already declared as a STRUCT", d.Name)
		}
		if _, dup := c.classes[d.Name]; dup {
			return errorf(d.NamePos, "CLASS %s is already declared", d.Name)
		}
		if _, dup := c.ifaces[d.Name]; dup {
			return errorf(d.NamePos, "%s is already declared as an INTERFACE", d.Name)
		}
		if n := d.Type.ClassNumber(); !d.Type.IsClass() || n > len(c.info.Table.Classes) || c.info.Table.Classes[n-1] != d.Name {
			return errorf(d.Pos, "CLASS %s has no class type", d.Name)
		}
		c.classes[d.Name] = d
	}
	for _, d := range c.classes {
		for i, f := range d.Fields {
			if d.Field(f.Name) != i {
				return errorf(f.NamePos, "duplicate field %s", f.Name)
			}
			if err := c.knownClasses(f.Type, f.NamePos); err != nil {
				return err
			}
		}
		if err := c.declareMethods(d); err != nil {
			return err
		}
	}
	return nil
}

// knownClasses rejects a type that names a class the program does not
// declare, which a front end other than the linear parser could make.
func (c *checker) knownClasses(t ast.Type, pos ast.Pos) error {
	b := t.Base()
	if b.IsMap() {
		b = b.MapVal(c.info.Table).Base()
	}
	if b.IsClass() && c.info.Class(b) == nil || b.IsInterface() && c.info.Interface(b) == nil {
		return errorf(pos, "undefined type %s (declare it with STRUCT before it is used, or with CLASS or INTERFACE)", c.str(b))
	}
	return nil
}

// class returns the declaration of a class type.
func (c *checker) class(t ast.Type) *ast.ClassDecl { return c.info.Class(t) }

// Class returns the declaration of the class type t of the program, or
// nil. The number in t means a class of this program only (ast/object.go).
func (in *Info) Class(t ast.Type) *ast.ClassDecl {
	if n := t.ClassNumber(); t.IsClass() && n <= len(in.Table.Classes) {
		if d := in.Classes[in.Table.Classes[n-1]]; d != nil && d.Type == t {
			return d
		}
	}
	return nil
}

// TypeName writes t like ast.Type.String, with the names of the program's
// classes and records.
func (in *Info) TypeName(t ast.Type) string { return t.Name(in.Table) }

// Record returns the description of the record type t of the program.
func (in *Info) Record(t ast.Type) *ast.Record { return t.Record(in.Table) }

// str is TypeName, for diagnostics.
func (c *checker) str(t ast.Type) string { return c.info.TypeName(t) }

// objectField checks x.f on an object of class type x.
func (c *checker) objectField(e *ast.Selector, x ast.Type) (ast.Type, error) {
	d := c.class(x)
	i := d.Field(e.Name)
	if i < 0 && d.Method(e.Name) != nil {
		return ast.Invalid, errorf(e.Pos, "%s is a method of %s; call it as x.%s(...)", e.Name, d.Name, e.Name)
	}
	if i < 0 {
		return ast.Invalid, errorf(e.Pos, "%s has no field %s", d.Name, e.Name)
	}
	return d.Fields[i].Type, nil
}

// constructObject checks C(a ᛫ b ...), which makes a new object from a
// value for every field, in the order of the CLASS.
func (c *checker) constructObject(e *ast.Call, d *ast.ClassDecl) (ast.Type, error) {
	if len(e.Args) != len(d.Fields) {
		return ast.Invalid, errorf(e.Pos, "%s has %s field(s), got %s value(s)", d.Name, strconv.Itoa(len(d.Fields)), strconv.Itoa(len(e.Args)))
	}
	for i, a := range e.Args {
		f := d.Fields[i]
		at, err := c.exprAs(a, f.Type)
		if err != nil {
			return ast.Invalid, err
		}
		if !c.assignable(at, f.Type) {
			return ast.Invalid, errorf(a.ExprPos(), "field %s of %s is %s, got %s%s", f.Name, d.Name, c.str(f.Type), c.str(at), c.why(at, f.Type))
		}
	}
	return d.Type, nil
}

// compareObjects checks == and != when an operand is an object or NIL:
// both are of one class or of one interface, or one of them is NIL (ADR
// 0024, 3; D0024-9: the same object). A class and an interface are not
// compared: in C++ the two pointers to one object may differ. It reports
// whether the operands were objects.
func (c *checker) compareObjects(e *ast.Binary, x, y ast.Type) (bool, error) {
	xo, yo := x.IsObject() || x == ast.Nil, y.IsObject() || y == ast.Nil
	switch {
	case !xo && !yo:
		return false, nil
	case x == ast.Nil && y == ast.Nil:
		return true, errorf(e.Pos, nilNeedsType)
	case x == y, x == ast.Nil && y.IsObject(), y == ast.Nil && x.IsObject():
		return true, nil
	case x.IsObject() && y.IsObject() && x.IsInterface() != y.IsInterface():
		return true, errorf(e.Pos, "operator %s cannot compare a CLASS with an INTERFACE (%s and %s): compare two values of one CLASS or of one INTERFACE, or a value with NIL", e.Op, c.str(x), c.str(y))
	}
	return true, errorf(e.Pos, "operator %s needs operands of the same type, got %s and %s", e.Op, c.str(x), c.str(y))
}

// fieldRoot reports whether x.f = v may write the field of the selector
// s: through the fields of records it reaches either an object, which any
// expression may give and which changes in place, or a record in a
// variable, an element of an array or a value of a map.
func (c *checker) fieldRoot(s *ast.Selector) bool {
	var x ast.Expr = s
	for {
		f, ok := x.(*ast.Selector)
		if !ok {
			break
		}
		if c.info.Types[f.X].IsClass() {
			return true
		}
		x = f.X
	}
	switch x := x.(type) {
	case *ast.Ident:
		return true
	case *ast.Index:
		return c.info.Types[x.X] != ast.String
	}
	return false
}

// onlyNil reports whether x is NIL or an array literal of only such
// elements, whose type only the place of x can say.
func onlyNil(x ast.Expr) bool {
	switch x := x.(type) {
	case *ast.NilLit:
		return true
	case *ast.ArrayLit:
		for _, y := range x.Elems {
			if !onlyNil(y) {
				return false
			}
		}
		return len(x.Elems) > 0
	}
	return false
}

// exprAs checks e at a place that needs a want value (VAR with a type,
// assignment, argument, return value, an element of an array literal), so
// that an array literal of NIL takes its class from want (ADR 0024). The
// caller still checks that the type is assignable to want.
func (c *checker) exprAs(e ast.Expr, want ast.Type) (ast.Type, error) {
	lit, ok := e.(*ast.ArrayLit)
	if !ok || !want.IsArray() {
		return c.expr(e)
	}
	t, err := c.arrayLit(lit, want.Elem())
	if err == nil {
		c.info.Types[e] = t
	}
	return t, err
}

// typedExprAs is typedExpr at a place that needs a want value (exprAs).
func (c *checker) typedExprAs(e ast.Expr, want ast.Type) (ast.Type, error) {
	t, err := c.exprAs(e, want)
	if err != nil {
		return ast.Invalid, err
	}
	if _, _, err := c.constant(e); err != nil {
		return ast.Invalid, err
	}
	return t, nil
}
