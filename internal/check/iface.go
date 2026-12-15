package check

import "github.com/naki0227/rista/internal/ast"

// Interfaces (ADR 0024, 段階 4; ast/iface.go) declare method signatures.
// Every INTERFACE is recorded with the classes, before any statement is
// checked, so classes and interfaces may name each other in any order.
// Satisfaction is structural (D0024-5) and checked on the whole program:
// a class satisfies an interface when it has every method of it with the
// same parameter and result types. An object converts to an interface its
// class satisfies at every place that stores or passes a value
// (assignable), never back (D0024-6).

// declareInterfaces records every INTERFACE and checks its methods: names
// unique in the interface and parameters unique in a method (ifaceClasses
// checks the types in the signatures). The linear parser
// already rejects an INTERFACE inside a block, declared twice or with a
// duplicate method; other front ends may not.
func (c *checker) declareInterfaces(stmts []ast.Stmt) error {
	c.ifaces = map[string]*ast.InterfaceDecl{}
	c.info.Interfaces = c.ifaces
	for _, s := range stmts {
		d, ok := s.(*ast.InterfaceDecl)
		if !ok {
			continue
		}
		if predeclared(d.Name) {
			return errorf(d.NamePos, "%s is predeclared and cannot be declared", d.Name)
		}
		if _, dup := c.records[d.Name]; dup {
			return errorf(d.NamePos, "%s is already declared as a STRUCT", d.Name)
		}
		if _, dup := c.ifaces[d.Name]; dup {
			return errorf(d.NamePos, "INTERFACE %s is already declared", d.Name)
		}
		if n := d.Type.InterfaceNumber(); !d.Type.IsInterface() || n > len(c.info.Table.Interfaces) || c.info.Table.Interfaces[n-1] != d.Name {
			return errorf(d.Pos, "INTERFACE %s has no interface type", d.Name)
		}
		c.ifaces[d.Name] = d
	}
	for _, s := range stmts {
		d, ok := s.(*ast.InterfaceDecl)
		if !ok {
			continue
		}
		for i, m := range d.Methods {
			if m.Body != nil {
				return errorf(m.NamePos, "a method of an INTERFACE has no body: write only FUNC %s(...) and give the body in a CLASS", m.Name)
			}
			if dup, _ := d.Method(m.Name); dup != d.Methods[i] {
				return errorf(m.NamePos, "duplicate method %s in %s", m.Name, d.Name)
			}
			for j, p := range m.Params {
				for _, q := range m.Params[:j] {
					if q.Name == p.Name {
						return errorf(p.NamePos, "duplicate parameter %s", p.Name)
					}
				}
			}
		}
	}
	return nil
}

// ifaceClasses checks that the signatures of every INTERFACE name only
// declared classes and interfaces. It runs after declareClasses: a
// signature may name a CLASS declared later in the program (ADR 0024, 3).
func (c *checker) ifaceClasses(stmts []ast.Stmt) error {
	for _, s := range stmts {
		if d, ok := s.(*ast.InterfaceDecl); ok {
			for _, m := range d.Methods {
				if err := c.funcClasses(m); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// ifaceParams checks the names of the parameters of the methods of d as
// funcBody checks those of a function or a method with a body: no name of
// a function, a predeclared function, a STRUCT, a CLASS or an INTERFACE.
func (c *checker) ifaceParams(d *ast.InterfaceDecl) error {
	for _, m := range d.Methods {
		for _, p := range m.Params {
			if _, ok := c.info.Funcs[p.Name]; ok || predeclared(p.Name) {
				return errorf(p.NamePos, "parameter %s has the name of a function", p.Name)
			}
			if err := c.nameInUse(p.Name, p.NamePos); err != nil {
				return err
			}
		}
	}
	return nil
}

// Interface returns the declaration of the interface type t of the
// program, or nil.
func (in *Info) Interface(t ast.Type) *ast.InterfaceDecl {
	if n := t.InterfaceNumber(); t.IsInterface() && n <= len(in.Table.Interfaces) {
		if d := in.Interfaces[in.Table.Interfaces[n-1]]; d != nil && d.Type == t {
			return d
		}
	}
	return nil
}

// ObjectName is the name of the class or interface t.
func (in *Info) ObjectName(t ast.Type) string {
	if d := in.Interface(t); d != nil {
		return d.Name
	}
	return in.Class(t).Name
}

// assignable reports whether a value of type from can be stored where a
// value of type to is wanted, and is the one test of every place that
// stores or passes a value (ADR 0024, 5): a VAR with an initial value,
// an assignment, an argument of a function, a method or a predeclared
// function, RETURN, a field and the values of C(...), an element of an
// array and of an array literal, push and a value of a map. Besides the
// same type and NIL (ast.Assignable), an object converts to an interface
// its class satisfies; such a conversion is recorded in Info.Impls.
func (c *checker) assignable(from, to ast.Type) bool {
	if ast.Assignable(from, to) {
		return true
	}
	if !from.IsClass() || !to.IsInterface() {
		return false
	}
	list := c.info.Impls[from]
	i := 0
	for i < len(list) && list[i] < to {
		i++
	}
	if i < len(list) && list[i] == to { // converted before: no need to check again
		return true
	}
	if !ast.Satisfies(c.class(from), c.info.Interface(to)) {
		return false
	}
	if c.info.Impls == nil {
		c.info.Impls = map[ast.Type][]ast.Type{}
	}
	list = append(list, 0) // kept in the order of the numbers
	copy(list[i+1:], list[i:])
	list[i] = to
	c.info.Impls[from] = list
	return true
}

// why explains, after the diagnostic of a value of type from that is not
// assignable to to, why an object does not convert, or returns "".
func (c *checker) why(from, to ast.Type) string {
	switch {
	case from.IsInterface() && to.IsClass():
		return " (an INTERFACE value never converts back to a CLASS: there is no downcast, ADR 0024)"
	case from.IsInterface() && to.IsInterface():
		return " (only an object of a CLASS converts to an INTERFACE)"
	case !from.IsClass() || !to.IsInterface():
		return ""
	}
	k, i := c.class(from), c.info.Interface(to)
	for _, m := range i.Methods {
		if km := k.Method(m.Name); km == nil || !ast.SameSignature(km, m) {
			what := "has no method %s"
			if km != nil {
				what = "has a method %s of other parameter or result types"
			}
			return subst(" (%s does not satisfy %s: it "+what+")", k.Name, i.Name, m.Name)
		}
	}
	return ""
}

// ifaceCall checks x.m(args) on a value of the interface type x.
func (c *checker) ifaceCall(e *ast.MethodCall, x ast.Type) (ast.Type, error) {
	d := c.info.Interface(x)
	m, _ := d.Method(e.Name)
	if m == nil {
		return ast.Invalid, errorf(e.Pos, "%s has no method %s", d.Name, e.Name)
	}
	return m.Result, c.args(e.Pos, d.Name+"."+m.Name, e.Args, m)
}
