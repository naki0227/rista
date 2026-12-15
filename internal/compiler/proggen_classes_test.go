package compiler

import (
	"strconv"
	"strings"
)

// Classes in the random programs (ADR 0024, 段階 6): one to three classes
// and up to two interfaces. A class has the fields v Int and b Bool and
// some of xs []Int, mp Map[Int]Int, nx (its own class), o (a class) and sh
// (an interface); its methods come from one table, so that an interface
// is satisfied by every class that has all of its methods. Expressions
// and statements on objects are in proggen_objects_test.go.
//
// Termination: method i calls only methods numbered below i (callable),
// as functions call only earlier functions. Method 0 is dn(d Int) Int,
// which may call dn on SELF, on SELF.nx or on SELF.sh with d - 1 and
// returns when d <= 0; every other call of dn passes a literal from 0 to 3.

// genTypes are the classes, interfaces and methods of a program.
type genTypes struct {
	classes []genClass
	ifaces  []genIface
	meths   []genFunc // meths[0] is dn
}

// genClass is a declared class; meths are indexes into genTypes.meths.
type genClass struct {
	name   string
	fields []genField
	meths  []int
}

type genField struct{ name, typ string }

// genIface is a declared interface.
type genIface struct {
	name  string
	meths []int
}

// genObj is a variable (or SELF, which cannot be assigned) of a class or
// interface type, or an array of such objects (typ is the element type).
type genObj struct {
	name, typ  string
	assignable bool
}

func (g *progGen) class(name string) *genClass {
	for i := range g.types.classes {
		if g.types.classes[i].name == name {
			return &g.types.classes[i]
		}
	}
	return nil
}

func (g *progGen) iface(name string) *genIface {
	for i := range g.types.ifaces {
		if g.types.ifaces[i].name == name {
			return &g.types.ifaces[i]
		}
	}
	return nil
}

func has(xs []int, x int) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}

// satisfies reports whether the class c has every method of the interface i.
func (g *progGen) satisfies(c *genClass, i *genIface) bool {
	for _, m := range i.meths {
		if !has(c.meths, m) {
			return false
		}
	}
	return true
}

// holds reports whether a value of type from can be stored where to is
// wanted: the same type, or a class that satisfies the interface to.
func (g *progGen) holds(to, from string) bool {
	if to == from {
		return true
	}
	c, i := g.class(from), g.iface(to)
	return c != nil && i != nil && g.satisfies(c, i)
}

// methods returns the methods of a class or interface type.
func (g *progGen) methods(t string) []int {
	if c := g.class(t); c != nil {
		return c.meths
	}
	return g.iface(t).meths
}

// anyType returns a class or an interface.
func (g *progGen) anyType() string {
	n := len(g.types.classes) + len(g.types.ifaces)
	if k := g.rng.Intn(n); k < len(g.types.classes) {
		return g.types.classes[k].name
	} else {
		return g.types.ifaces[k-len(g.types.classes)].name
	}
}

// classDecls chooses the types and writes their declarations, the
// interfaces before or after the classes, and mkM when a class has a map.
func (g *progGen) classDecls() string {
	t := &g.types
	for i := 1 + g.rng.Intn(3); i > 0; i-- {
		t.classes = append(t.classes, genClass{name: g.name("K")})
	}
	for i := []int{0, 1, 1, 2}[g.rng.Intn(4)]; i > 0; i-- {
		t.ifaces = append(t.ifaces, genIface{name: g.name("I")})
	}
	t.meths = []genFunc{{name: "dn", params: []bool{false}}}
	for i := 1 + g.rng.Intn(3); i > 0; i-- {
		f := genFunc{name: g.name("q"), result: g.rng.Intn(2) == 0}
		for j := g.rng.Intn(3); j > 0; j-- {
			f.params = append(f.params, g.rng.Intn(2) == 0)
		}
		if g.rng.Intn(3) == 0 {
			f.objs = []string{g.anyType()}
		}
		t.meths = append(t.meths, f)
	}
	for k := range t.ifaces {
		for m := range t.meths {
			if g.rng.Intn(2) == 0 {
				t.ifaces[k].meths = append(t.ifaces[k].meths, m)
			}
		}
	}
	maps := false
	for k := range t.classes {
		c := &t.classes[k]
		c.fields = []genField{{"v", "Int"}, {"b", "Bool"}}
		opt := []genField{{"xs", "[]Int"}, {"mp", "Map[Int]Int"}, {"nx", c.name}, {"o", g.pick(t.classes).name}}
		if len(t.ifaces) > 0 {
			opt = append(opt, genField{"sh", t.ifaces[g.rng.Intn(len(t.ifaces))].name})
		}
		for _, f := range opt {
			if g.rng.Intn(2) == 0 {
				c.fields = append(c.fields, f)
				maps = maps || f.name == "mp"
			}
		}
		// Most classes satisfy an interface: they take all its methods.
		for _, i := range t.ifaces {
			if g.rng.Intn(3) != 0 {
				for _, m := range i.meths {
					if !has(c.meths, m) {
						c.meths = append(c.meths, m)
					}
				}
			}
		}
		for m := range t.meths {
			if !has(c.meths, m) && g.rng.Intn(3) == 0 {
				c.meths = append(c.meths, m)
			}
		}
	}
	var b strings.Builder
	ifaces := g.rng.Intn(2) == 0
	if ifaces {
		g.ifaceDecls(&b)
	}
	for k := range t.classes {
		g.classDecl(&b, &t.classes[k])
	}
	if !ifaces {
		g.ifaceDecls(&b)
	}
	if maps {
		b.WriteString("FUNC mkM() Map[Int]Int {\n    VAR m Map[Int]Int᛬\n    RETURN m᛬\n}\n")
	}
	g.callable = len(t.meths)
	return b.String()
}

func (g *progGen) pick(cs []genClass) genClass { return cs[g.rng.Intn(len(cs))] }

// sig writes the signature of method m; names are the parameter names.
func (g *progGen) sig(m int, names []string) string {
	f := g.types.meths[m]
	var ps []string
	for i, isBool := range f.params {
		ps = append(ps, names[i]+" "+map[bool]string{false: "Int", true: "Bool"}[isBool])
	}
	for i, t := range f.objs {
		ps = append(ps, names[len(f.params)+i]+" "+t)
	}
	return "FUNC " + f.name + "(" + strings.Join(ps, "᛫ ") + ") " + map[bool]string{false: "Int", true: "Bool"}[f.result]
}

func (g *progGen) ifaceDecls(b *strings.Builder) {
	for _, i := range g.types.ifaces {
		var sigs []string
		for _, m := range i.meths {
			sigs = append(sigs, g.sig(m, []string{"a", "b", "c"}))
		}
		b.WriteString("INTERFACE " + i.name + " { " + strings.Join(sigs, "᛬ ") + " }\n")
	}
}

func (g *progGen) classDecl(b *strings.Builder, c *genClass) {
	b.WriteString("CLASS " + c.name + " {\n")
	for _, f := range c.fields {
		b.WriteString("    " + f.name + " " + f.typ + "᛬\n")
	}
	for _, m := range c.meths {
		g.methodDecl(b, c, m)
	}
	b.WriteString("}\n")
}

// methodDecl writes method m of c. In its body SELF.v and SELF.b are
// variables like the parameters, and SELF is an object that cannot be
// assigned; it may call only the methods numbered below m.
func (g *progGen) methodDecl(b *strings.Builder, c *genClass, m int) {
	defer g.saveScope()()
	f := g.types.meths[m]
	g.callable = m
	var names []string
	for _, isBool := range f.params {
		p := g.name("p")
		names = append(names, p)
		if m == 0 {
			continue // d of dn is never assigned
		}
		if isBool {
			g.bools = append(g.bools, p)
		} else {
			g.ints = append(g.ints, p)
		}
	}
	for _, t := range f.objs {
		p := g.name("p")
		names = append(names, p)
		g.objs = append(g.objs, genObj{name: p, typ: t, assignable: true})
	}
	g.ints = append(g.ints, "SELF.v")
	g.bools = append(g.bools, "SELF.b")
	g.objs = append(g.objs, genObj{name: "SELF", typ: c.name})
	g.self = c.name
	g.inFunc = &f
	b.WriteString("    " + g.sig(m, names) + " {\n")
	if m == 0 {
		b.WriteString("        IF " + names[0] + " <= 0 { RETURN " + g.intExpr(2) + " }᛬\n")
	}
	g.list(b, 2, g.rng.Intn(4))
	ret := g.value(f.result, 3)
	if m == 0 {
		// The recursion, on SELF or through a field, maybe guarded.
		recv := []string{"SELF"}
		for _, fl := range c.fields {
			if fl.name == "nx" || fl.name == "o" && g.class(fl.typ).hasDn() || fl.name == "sh" && has(g.iface(fl.typ).meths, 0) {
				recv = append(recv, "SELF."+fl.name)
			}
		}
		r := recv[g.rng.Intn(len(recv))]
		call := r + ".dn(" + names[0] + " - 1)"
		if r != "SELF" && g.rng.Intn(2) == 0 {
			b.WriteString("        IF " + r + " != NIL { RETURN " + call + " }᛬\n")
		} else {
			ret = "(" + call + " + " + ret + ")"
		}
	}
	b.WriteString("        RETURN " + ret + "᛬\n    }\n")
}

func (c *genClass) hasDn() bool { return has(c.meths, 0) }

// smallInt is a literal for an index or the d of dn.
func (g *progGen) smallInt() string { return strconv.Itoa(g.rng.Intn(4)) }
