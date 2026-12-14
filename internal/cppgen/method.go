package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// Methods (ADR 0024, 段階 2) are member functions of the struct of their
// class, f_name like functions, declared in the struct and defined after
// every class and function prototype, so that a method can use any class
// and call any function or method. SELF is this, which the caller has
// checked is not NIL. A member function hides a free function of the same
// name, so inside a method a call of a top-level function is written
// ::f_name (args).
//
// A call x.m(a ᛫ b) evaluates the receiver into a temporary first, then the
// arguments left to right, then checks the receiver for NIL, then calls:
// the order of the interpreter (ADR 0024, 6), whatever order C++ gives
// the operands of the call. The arguments are copies (never references to
// elements, ref.go): the method may change any array that its object
// reaches.

// methodSignature is the declaration of the method d; with qualified set,
// the definition outside the struct of class qualified.
func (g *gen) methodSignature(d *ast.FuncDecl, qualified string, unused bool) string {
	name := FuncName(d.Name)
	if qualified != "" {
		name = ClassName(qualified) + "::" + name
	}
	return g.resultType(d.Result) + " " + name + g.params(d, unused)
}

// methodDefs returns the definitions of the methods of c.
func (g *gen) methodDefs(c *ast.ClassDecl) string {
	var defs strings.Builder
	g.self = c
	for _, m := range c.Methods {
		g.uses(m.Result)
		for _, p := range m.Params {
			g.uses(p.Type)
		}
		body := &block{indent: 1}
		g.stmts(body, m.Body.Stmts)
		defs.WriteString(g.methodSignature(m, c.Name, true) + " {\n" + g.copyIns(m) + body.String() + "}\n\n")
	}
	g.self = nil
	return defs.String()
}

// methodCall emits x.m(args). With value set the call is an expression and
// its value, if any, is returned in a temporary; otherwise it is a
// statement.
func (g *gen) methodCall(b *block, e *ast.MethodCall, value bool) string {
	t := g.info.Types[e.X]
	d := g.methodOf(t, e.Name) // a virtual call on an interface (iface.go)
	recv := g.expr(b, e.X)
	_, self := e.X.(*ast.SelfExpr)
	if !self { // pinned before the arguments are evaluated
		r := g.temp()
		b.add("const %s %s = %s;", g.cppType(t), r, recv)
		recv = "rista_obj(" + r + ", " + cString(e.Pos.String()) + ")"
	}
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = g.expr(b, a)
		if g.info.Types[a] == ast.Nil {
			args[i] = "static_cast<" + g.cppType(d.Params[i].Type) + ">(nullptr)"
		}
	}
	call := recv + "->" + FuncName(e.Name) + "(" + strings.Join(args, ", ") + ")"
	if !value || d.Result == ast.Invalid {
		b.add("%s;", call)
		return ""
	}
	v := g.temp()
	b.add("const %s %s = %s;", g.cppType(d.Result), v, call)
	return v
}
