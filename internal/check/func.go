package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// declareFuncs records every top-level function before any body is checked,
// so a function can call itself and functions declared after it.
func (c *checker) declareFuncs(stmts []ast.Stmt) error {
	for _, s := range stmts {
		d, ok := s.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if predeclared(d.Name) {
			return errorf(d.NamePos, "%s is predeclared and cannot be declared", d.Name)
		}
		if err := c.nameInUse(d.Name, d.NamePos); err != nil {
			return err
		}
		if err := c.funcClasses(d); err != nil {
			return err
		}
		if _, dup := c.info.Funcs[d.Name]; dup {
			return errorf(d.NamePos, "function %s is already declared", d.Name)
		}
		c.info.Funcs[d.Name] = d
	}
	return nil
}

// funcClasses rejects a parameter or result of a class that the program
// does not declare.
func (c *checker) funcClasses(d *ast.FuncDecl) error {
	for _, p := range d.Params {
		if err := c.knownClasses(p.Type, p.NamePos); err != nil {
			return err
		}
	}
	return c.knownClasses(d.Result, d.NamePos)
}

// funcBody checks a function body in a scope of its own: it sees its
// parameters and other functions, not the variables of the top level.
func (c *checker) funcBody(d *ast.FuncDecl) error {
	params := map[string]ast.Type{}
	for _, p := range d.Params {
		if _, ok := c.info.Funcs[p.Name]; ok || predeclared(p.Name) {
			return errorf(p.NamePos, "parameter %s has the name of a function", p.Name)
		}
		if err := c.nameInUse(p.Name, p.NamePos); err != nil {
			return err
		}
		if _, dup := params[p.Name]; dup {
			return errorf(p.NamePos, "duplicate parameter %s", p.Name)
		}
		params[p.Name] = p.Type
	}
	scopes, loops, fn := c.scopes, c.loops, c.fn
	c.scopes, c.loops, c.fn = []map[string]ast.Type{params}, 0, d
	name := c.fnName()
	err := c.stmts(d.Body.Stmts)
	c.scopes, c.loops, c.fn = scopes, loops, fn
	if err != nil {
		return err
	}
	if d.Result != ast.Invalid && !terminates(d.Body) {
		return errorf(d.Pos, "missing RETURN at the end of %s, which returns %s", name, c.str(d.Result))
	}
	return nil
}

func (c *checker) returnStmt(r *ast.Return) error {
	if c.fn == nil {
		return errorf(r.Pos, "RETURN is not inside a FUNC")
	}
	want := c.fn.Result
	if r.Value == nil {
		if want != ast.Invalid {
			return errorf(r.Pos, "RETURN needs a %s value in %s", c.str(want), c.fnName())
		}
		return nil
	}
	if want == ast.Invalid {
		return errorf(r.Value.ExprPos(), "%s returns no value", c.fnName())
	}
	t, err := c.typedExprAs(r.Value, want)
	if err != nil {
		return err
	}
	if !c.assignable(t, want) {
		return errorf(r.Value.ExprPos(), "cannot return a %s value from %s, which returns %s%s", c.str(t), c.fnName(), c.str(want), c.why(t, want))
	}
	return nil
}

// call checks a call and returns the function's result type (Invalid for
// a function without a value).
func (c *checker) call(e *ast.Call) (ast.Type, error) {
	if b, ok := builtins[e.Name]; ok {
		return c.builtinCall(e, b)
	}
	if t, ok := c.records[e.Name]; ok {
		return c.construct(e, t)
	}
	if d, ok := c.classes[e.Name]; ok {
		return c.constructObject(e, d)
	}
	if _, ok := c.ifaces[e.Name]; ok {
		return ast.Invalid, errorf(e.Pos, "%s is an INTERFACE and makes no objects; make an object of a CLASS that has its methods", e.Name)
	}
	d, ok := c.info.Funcs[e.Name]
	if !ok {
		if _, isVar := c.lookup(e.Name); isVar {
			return ast.Invalid, errorf(e.Pos, "%s is a variable, not a function", e.Name)
		}
		if c.self != nil && c.self.Method(e.Name) != nil {
			return ast.Invalid, errorf(e.Pos, "undefined: %s (a method of %s is called as SELF.%s(...))", e.Name, c.self.Name, e.Name)
		}
		return ast.Invalid, errorf(e.Pos, "undefined: %s", e.Name)
	}
	return d.Result, c.args(e.Pos, e.Name, e.Args, d)
}

// args checks the arguments of a call at pos of the function or method d,
// which diagnostics call name.
func (c *checker) args(pos ast.Pos, name string, args []ast.Expr, d *ast.FuncDecl) error {
	if len(args) != len(d.Params) {
		return errorf(pos, "%s takes %s argument(s), got %s", name, strconv.Itoa(len(d.Params)), strconv.Itoa(len(args)))
	}
	for i, a := range args {
		want := d.Params[i].Type
		t, err := c.exprAs(a, want)
		if err != nil {
			return err
		}
		if !c.assignable(t, want) {
			return errorf(a.ExprPos(), "argument %s of %s must be %s, got %s%s", strconv.Itoa(i+1), name, c.str(want), c.str(t), c.why(t, want))
		}
	}
	return nil
}

// terminates reports whether s never completes normally: it returns, or
// loops forever without BREAK. It is deliberately simple, like Go's rule.
func terminates(s ast.Stmt) bool {
	switch s := s.(type) {
	case *ast.Return:
		return true
	case *ast.Block:
		return len(s.Stmts) > 0 && terminates(s.Stmts[len(s.Stmts)-1])
	case *ast.If:
		return s.Else != nil && terminates(s.Then) && terminates(s.Else)
	case *ast.For:
		return s.Cond == nil && !hasBreak(s.Body.Stmts)
	}
	return false
}

// hasBreak reports whether stmts contain a BREAK of the enclosing loop
// (not one inside a nested FOR).
func hasBreak(stmts []ast.Stmt) bool {
	for _, s := range stmts {
		switch s := s.(type) {
		case *ast.Branch:
			if !s.Continue {
				return true
			}
		case *ast.Block:
			if hasBreak(s.Stmts) {
				return true
			}
		case *ast.If:
			if hasBreak(s.Then.Stmts) || s.Else != nil && hasBreak([]ast.Stmt{s.Else}) {
				return true
			}
		}
	}
	return false
}
