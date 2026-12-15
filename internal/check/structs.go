package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// declareStructs records every STRUCT (ADR 0015, 4). The linear parser
// already makes the record types and rejects a STRUCT inside a block or
// declared twice; other front ends may not.
func (c *checker) declareStructs(stmts []ast.Stmt) error {
	c.records = map[string]ast.Type{}
	c.info.Records = c.records
	for _, s := range stmts {
		d, ok := s.(*ast.StructDecl)
		if !ok {
			continue
		}
		if predeclared(d.Name) {
			return errorf(d.NamePos, "%s is predeclared and cannot be declared", d.Name)
		}
		if _, dup := c.records[d.Name]; dup {
			return errorf(d.NamePos, "STRUCT %s is already declared", d.Name)
		}
		if r := c.info.Record(d.Type); !d.Type.IsRecord() || r == nil || r.Name != d.Name {
			return errorf(d.Pos, "STRUCT %s has no record type", d.Name)
		}
		c.records[d.Name] = d.Type
	}
	return nil
}

// nameInUse rejects a variable, parameter or function named like a record:
// R(...) makes a record, and the name stays one thing in the program.
func (c *checker) nameInUse(name string, pos ast.Pos) error {
	if _, ok := c.records[name]; ok {
		return errorf(pos, "%s is already declared as a STRUCT", name)
	}
	if _, ok := c.classes[name]; ok {
		return errorf(pos, "%s is already declared as a CLASS", name)
	}
	if _, ok := c.ifaces[name]; ok {
		return errorf(pos, "%s is already declared as an INTERFACE", name)
	}
	return nil
}

// selector checks x.f: x is a record with a field f.
func (c *checker) selector(e *ast.Selector) (ast.Type, error) {
	x, err := c.expr(e.X)
	if err != nil {
		return ast.Invalid, err
	}
	if x.IsClass() {
		return c.objectField(e, x)
	}
	if x.IsInterface() {
		return ast.Invalid, errorf(e.Pos, "%s is an INTERFACE and has no fields; call its methods, such as x.m(...)", c.str(x))
	}
	if x == ast.Nil {
		return ast.Invalid, errorf(e.Pos, "NIL has no fields")
	}
	if !x.IsRecord() {
		return ast.Invalid, errorf(e.Pos, "a %s value has no fields", c.str(x))
	}
	r := c.info.Record(x)
	i := r.Field(e.Name)
	if i < 0 {
		return ast.Invalid, errorf(e.Pos, "%s has no field %s", r.Name, e.Name)
	}
	return r.Fields[i].Type, nil
}

// setField checks `x.f = v`: the field is one of a record in a variable,
// an element of an array or a value of a map, perhaps through more fields.
func (c *checker) setField(s *ast.SetField) error {
	want, err := c.typedExpr(s.Target)
	if err != nil {
		return err
	}
	if !c.fieldRoot(s.Target) {
		if x, ok := root(s.Target).(*ast.Index); ok && c.info.Types[x.X] == ast.String {
			return errorf(s.Target.Pos, "a character of a String has no fields")
		}
		return errorf(s.Target.Pos, "cannot assign to a field of this value: assign to a field of a variable, of an element or of an object")
	}
	t, err := c.typedExprAs(s.Value, want)
	if err != nil {
		return err
	}
	if !c.assignable(t, want) {
		return errorf(s.Value.ExprPos(), "cannot assign a %s value to field %s (%s)%s", c.str(t), s.Target.Name, c.str(want), c.why(t, want))
	}
	return nil
}

// root returns the expression below the chain of fields of s.
func root(s *ast.Selector) ast.Expr {
	var x ast.Expr = s
	for {
		f, ok := x.(*ast.Selector)
		if !ok {
			return x
		}
		x = f.X
	}
}

// construct checks R(a ᛫ b ...), which makes a record from a value for
// every field, in the order of the STRUCT.
func (c *checker) construct(e *ast.Call, t ast.Type) (ast.Type, error) {
	r := c.info.Record(t)
	if len(e.Args) != len(r.Fields) {
		return ast.Invalid, errorf(e.Pos, "%s has %s field(s), got %s value(s)", r.Name, strconv.Itoa(len(r.Fields)), strconv.Itoa(len(e.Args)))
	}
	for i, a := range e.Args {
		at, err := c.expr(a)
		if err != nil {
			return ast.Invalid, err
		}
		if f := r.Fields[i]; at != f.Type {
			return ast.Invalid, errorf(a.ExprPos(), "field %s of %s is %s, got %s", f.Name, r.Name, c.str(f.Type), c.str(at))
		}
	}
	return t, nil
}
