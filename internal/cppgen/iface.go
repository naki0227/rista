package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// An interface (ADR 0024, 段階 4; INTERFACE) is an abstract struct i_Name
// of pure virtual member functions, f_ like the methods that implement
// them, with a protected destructor: no object is ever deleted through an
// interface, since the deque of its class owns it (class.go). A value of
// an interface is a pointer i_Name* (o_Name, like a class), and a call on
// it is a virtual call, emitted like a call on an object (method.go).
//
// A class derives from the interfaces that the program converts its
// objects to (check.Info.Impls), and is final; a class that the program
// never converts has no base and no vtable. The pointer conversion of
// C++ is the conversion of Rista, so a conversion needs no code. A class
// with a base is no aggregate, so it has a constructor of its fields.
//
// A method that implements a method of an interface must have the
// signature of the pure virtual one: its String, record and container
// parameters are const references even when its body assigns them, and
// such a parameter is received as v_p_in and copied into v_p (uniform),
// which no mangled name can be: Name writes every "_" as "u_".

// ifaceName mangles the name of an INTERFACE with the prefix i_.
func ifaceName(name string) string { return "i_" + strings.ReplaceAll(name, "_", "u_") }

// interfaces returns the forward declarations and the definitions of the
// interfaces of prog.
func (g *gen) interfaces(prog *ast.Program) (decls, defs string) {
	var d, b strings.Builder
	for _, s := range prog.Stmts {
		i, ok := s.(*ast.InterfaceDecl)
		if !ok {
			continue
		}
		g.objects = true
		d.WriteString("struct " + ifaceName(i.Name) + ";\nusing " + ObjectType(i.Name) + " = " + ifaceName(i.Name) + "*;\n")
		b.WriteString("struct " + ifaceName(i.Name) + " {\n")
		for _, m := range i.Methods {
			g.uses(m.Result)
			for _, p := range m.Params {
				g.uses(p.Type)
			}
			b.WriteString("    virtual " + g.methodSignature(m, "", false) + " = 0;\n")
		}
		b.WriteString("\nprotected:\n    ~" + ifaceName(i.Name) + "() = default;\n};\n\n")
	}
	return d.String(), b.String()
}

// bases returns the base list of the struct of class c and records which
// of its methods implement a method of an interface (uniform).
func (g *gen) bases(c *ast.ClassDecl) string {
	ifaces := g.info.Impls[c.Type]
	if len(ifaces) == 0 {
		return ""
	}
	names := make([]string, len(ifaces))
	for k, t := range ifaces {
		i := g.info.Interface(t)
		names[k] = ifaceName(i.Name)
		for _, m := range i.Methods {
			if g.uniform == nil {
				g.uniform = map[*ast.FuncDecl]bool{}
			}
			g.uniform[c.Method(m.Name)] = true
		}
	}
	return " final : " + strings.Join(names, ", ")
}

// constructor returns the constructor of the struct of class c, which has
// a base (bases): it takes every field in order, as T{...} does for the
// classes that are aggregates. A class without fields gets one too: its
// bases may all be interfaces without methods, which leave it an
// aggregate, and T{} would then initialize a base from outside, which its
// protected destructor forbids (clang rejects it, GCC does not).
func (g *gen) constructor(c *ast.ClassDecl) string {
	if len(c.Fields) == 0 {
		return "    " + ClassName(c.Name) + "() {}\n"
	}
	params := make([]string, len(c.Fields))
	inits := make([]string, len(c.Fields))
	for k, f := range c.Fields {
		params[k] = g.cppType(f.Type) + " " + Name(f.Name)
		inits[k] = fieldName(f.Name) + "(std::move(" + Name(f.Name) + "))"
	}
	return "    " + ClassName(c.Name) + "(" + strings.Join(params, ", ") + ") : " + strings.Join(inits, ", ") + " {}\n"
}

// copyIns returns the copies at the start of the body of a method d that
// implements a method of an interface: one for every parameter that its
// signature receives as v_p_in (params).
func (g *gen) copyIns(d *ast.FuncDecl) string {
	if !g.uniform[d] {
		return ""
	}
	var b strings.Builder
	set := assigned(d.Body.Stmts, map[string]bool{})
	for _, p := range d.Params {
		if byRef(p.Type) && set[p.Name] {
			b.WriteString("    " + g.cppType(p.Type) + " " + Name(p.Name) + " = " + Name(p.Name) + "_in;\n")
		}
	}
	return b.String()
}

// byRef reports whether a parameter of type t may be received as a const
// reference (func.go).
func byRef(t ast.Type) bool { return t == ast.String || t.IsRef() || t.IsRecord() }

// methodOf returns the method called name of the class or interface t.
func (g *gen) methodOf(t ast.Type, name string) *ast.FuncDecl {
	if i := g.info.Interface(t); i != nil {
		m, _ := i.Method(name)
		return m
	}
	return g.info.Class(t).Method(name)
}
