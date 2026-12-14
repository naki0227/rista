package interp

import "github.com/naki0227/rista/internal/ast"

// A value of an interface type (ADR 0024, 段階 4) is a value of a class
// type: NIL, or the object itself, whose elem says its class. Converting
// an object to an interface therefore makes no code. A call of a method on
// an interface value is counted and checked like a call of a method on an
// object (object.go), and then opCallIface finds the method of the
// object's class in the tables of the program and calls it like opCall
// (methodCall).
//
// The tables belong to the program, like the rest of its code, and never
// change once it is compiled, so a compiled program may run in several
// goroutines at once. They hold only the pairs of a class and an interface
// that the program converts (check.Info.Impls), whose number is bounded by
// the program's text: a class that satisfies an interface but is never
// converted to it needs no entry, since no value of the interface can
// refer to its objects.

// site is an interface call in the code: the method j of the interface
// iface, with argc arguments above the receiver.
type site struct {
	iface ast.Type
	j     int32
	argc  int32
}

// impl is the methods of a class that implement the interface iface:
// fns[j] is the function of its method j.
type impl struct {
	iface ast.Type
	fns   []int32
}

// dispatch returns the function that the interface call at site a runs on
// the receiver below the arguments on stack, whose top is at sp. The
// receiver is not NIL (opCheckNil came first), and its class was
// converted to the interface, so the class has the method.
func (p *program) dispatch(stack []value, sp int, a int32) int32 {
	s := &p.sites[a]
	k := stack[sp-1-int(s.argc)].a.elem.ClassNumber()
	for _, im := range p.impls[k-1] {
		if im.iface == s.iface {
			return im.fns[s.j]
		}
	}
	panic("interp: an object of a class that was not converted to the interface")
}

// site adds the interface call x.m(...) on a value of the interface type
// t to prog.sites and returns its number and the method of t it calls;
// methodCall compiles the rest.
func (c *compiler) site(e *ast.MethodCall, t ast.Type) (int32, *ast.FuncDecl) {
	if c.prog.impls == nil {
		c.implTables()
	}
	d, j := c.info.Interface(t).Method(e.Name)
	c.prog.sites = append(c.prog.sites, site{iface: t, j: int32(j), argc: int32(len(e.Args))})
	return int32(len(c.prog.sites) - 1), d
}

// implTables fills prog.impls from the conversions of the program, the
// first time the program calls a method of an interface.
func (c *compiler) implTables() {
	tb := c.info.Table
	c.prog.impls = make([][]impl, len(tb.Classes))
	for k, ifaces := range c.info.Impls {
		d := c.info.Class(k)
		for _, i := range ifaces {
			im := impl{iface: i}
			for _, m := range c.info.Interface(i).Methods {
				im.fns = append(im.fns, c.method(d.Method(m.Name)))
			}
			c.prog.impls[k.ClassNumber()-1] = append(c.prog.impls[k.ClassNumber()-1], im)
		}
	}
}
