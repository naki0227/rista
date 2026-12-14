package check

import "github.com/naki0227/rista/internal/ast"

// Methods (ADR 0024, 段階 2; ast/method.go). The signatures of every
// method are known before any body is checked, like those of functions,
// so a method may call itself, other methods of its class and methods of
// classes declared later. A body is checked like that of a function: it
// sees its parameters, SELF and the top-level functions, never the
// variables of the top level. A field is reached as SELF.f only, and an
// unqualified call names a top-level function. The top-level CONST that
// D0024-16 lets methods see does not exist yet (docs/atcoder-gaps.md
// G-11); when it lands, it is visible here as in a function.

// declareMethods checks the methods of the class d: names unique in the
// class and different from its fields, and only declared classes in the
// signatures. The linear parser already rejects the first two; other front
// ends may not.
func (c *checker) declareMethods(d *ast.ClassDecl) error {
	for i, m := range d.Methods {
		if d.Field(m.Name) >= 0 {
			return errorf(m.NamePos, "%s has a field %s; a method cannot have the name of a field", d.Name, m.Name)
		}
		if d.Method(m.Name) != d.Methods[i] {
			return errorf(m.NamePos, "duplicate method %s in %s", m.Name, d.Name)
		}
		if err := c.funcClasses(m); err != nil {
			return err
		}
	}
	return nil
}

// methodBodies checks the bodies of the methods of d, with SELF of its
// class.
func (c *checker) methodBodies(d *ast.ClassDecl) error {
	c.self = d
	for _, m := range d.Methods {
		if err := c.funcBody(m); err != nil {
			c.self = nil
			return err
		}
	}
	c.self = nil
	return nil
}

// fnName is the name of the function being checked as diagnostics write
// it: Node.sum for a method.
func (c *checker) fnName() string {
	if c.self != nil {
		return c.self.Name + "." + c.fn.Name
	}
	return c.fn.Name
}

// selfExpr checks SELF: only in the body of a method.
func (c *checker) selfExpr(e *ast.SelfExpr) (ast.Type, error) {
	if c.self == nil || c.fn == nil {
		return ast.Invalid, errorf(e.Pos, "SELF is only allowed inside a method of a CLASS")
	}
	return c.self.Type, nil
}

// methodCall checks x.m(args) and returns the method's result type
// (Invalid for a method without a value).
func (c *checker) methodCall(e *ast.MethodCall) (ast.Type, error) {
	x, err := c.expr(e.X)
	if err != nil {
		return ast.Invalid, err
	}
	if x == ast.Nil {
		return ast.Invalid, errorf(e.Pos, "NIL has no methods")
	}
	if x.IsInterface() {
		return c.ifaceCall(e, x)
	}
	if !x.IsClass() {
		return ast.Invalid, errorf(e.Pos, "a %s value has no methods", c.str(x))
	}
	d := c.class(x)
	m := d.Method(e.Name)
	if m == nil {
		if d.Field(e.Name) >= 0 {
			return ast.Invalid, errorf(e.Pos, "%s is a field of %s, not a method; read it as x.%s", e.Name, d.Name, e.Name)
		}
		return ast.Invalid, errorf(e.Pos, "%s has no method %s", d.Name, e.Name)
	}
	return m.Result, c.args(e.Pos, d.Name+"."+m.Name, e.Args, m)
}

// methodCallStmt checks a method call used as a statement.
func (c *checker) methodCallStmt(s *ast.MethodCallStmt) error {
	t, err := c.methodCall(s.Call)
	if err != nil {
		return err
	}
	if t != ast.Invalid {
		c.info.Types[s.Call] = t
	}
	_, _, err = c.constant(s.Call)
	return err
}
