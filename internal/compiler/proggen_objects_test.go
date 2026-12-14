package compiler

import "strings"

// Expressions and statements on objects in the random programs (ADR 0024,
// 段階 6; the declarations are in proggen_classes_test.go). Field reads,
// writes and method calls on NIL are left in on purpose, a fifth of them
// unguarded, so that "the object is NIL" and its position are compared.

// objExpr returns an expression of the class or interface t. With exact,
// it is of type t itself (for ==), and "" when there is none; otherwise
// it may be NIL or an object of a class that satisfies t.
func (g *progGen) objExpr(t string, depth int, exact bool) string {
	var cands []string
	for _, o := range g.objs {
		if o.typ == t || !exact && g.holds(t, o.typ) {
			cands = append(cands, o.name)
		}
	}
	for _, o := range g.objs {
		if c := g.class(o.typ); c != nil && depth > 0 {
			for _, f := range c.fields {
				if f.typ == t || !exact && g.class(f.typ) != nil && g.holds(t, f.typ) {
					cands = append(cands, o.name+"."+f.name)
				}
			}
		}
	}
	for _, a := range g.oarrs {
		if a.typ == t || !exact && g.holds(t, a.typ) {
			cands = append(cands, a.name+"["+g.index(a.name)+"]")
		}
	}
	if depth > 0 && g.rng.Intn(3) == 0 || len(cands) == 0 {
		var cs []string
		for _, c := range g.types.classes {
			if c.name == t || !exact && g.holds(t, c.name) {
				cs = append(cs, c.name)
			}
		}
		if len(cs) > 0 && depth > 0 {
			return g.newObj(cs[g.rng.Intn(len(cs))], depth)
		}
		if exact && len(cands) == 0 && len(cs) == 0 {
			return ""
		}
		if !exact && (len(cands) == 0 || g.rng.Intn(2) == 0) {
			return "NIL"
		}
		if len(cands) == 0 {
			return g.newObj(cs[0], 1)
		}
	}
	return cands[g.rng.Intn(len(cands))]
}

// newObj returns C(...) with a value for every field.
func (g *progGen) newObj(c string, depth int) string {
	var args []string
	for _, f := range g.class(c).fields {
		switch f.typ {
		case "Int":
			args = append(args, g.intExpr(max(depth-1, 0)))
		case "Bool":
			args = append(args, g.boolExpr(max(depth-1, 0)))
		case "[]Int":
			args = append(args, g.intsExpr())
		case "Map[Int]Int":
			if r := g.recvWith("mp"); r != "" && g.rng.Intn(2) == 0 {
				args = append(args, r+".mp") // shared with another object
			} else {
				args = append(args, "mkM()")
			}
		default:
			args = append(args, g.objExpr(f.typ, depth-1, false))
		}
	}
	return c + "(" + strings.Join(args, "᛫ ") + ")"
}

// intsExpr returns a []Int: a new one or the field of an object (shared).
func (g *progGen) intsExpr() string {
	if r := g.recvWith("xs"); r != "" && g.rng.Intn(3) == 0 {
		return r + ".xs"
	}
	if g.rng.Intn(2) == 0 {
		return "fill(" + g.smallInt() + "᛫ " + g.intExpr(0) + ")"
	}
	return "[" + g.intExpr(0) + "]"
}

// recvWith returns an object in scope whose class has the field f, or "".
func (g *progGen) recvWith(f string) string {
	var rs []string
	for _, o := range g.objs {
		if g.field(o.typ, f) != "" {
			rs = append(rs, o.name)
		}
	}
	if len(rs) == 0 {
		return ""
	}
	return rs[g.rng.Intn(len(rs))]
}

// field returns the type of field f of type t, or "".
func (g *progGen) field(t, f string) string {
	if c := g.class(t); c != nil {
		for _, fl := range c.fields {
			if fl.name == f {
				return fl.typ
			}
		}
	}
	return ""
}

// index returns an index into the array a, often in range.
func (g *progGen) index(a string) string {
	if g.rng.Intn(3) == 0 {
		return "len(" + a + ") - 1"
	}
	return g.smallInt()
}

// receiver returns an object in scope (of a class when classOnly), or a
// field or element of one, and its type; guard is a test that it is not
// NIL, "" for SELF.
func (g *progGen) receiver(classOnly bool) (recv, typ, guard string) {
	var os []genObj
	for _, o := range g.objs {
		if !classOnly || g.class(o.typ) != nil {
			os = append(os, o)
		}
	}
	for _, a := range g.oarrs {
		if !classOnly || g.class(a.typ) != nil {
			os = append(os, genObj{name: a.name + "[" + g.index(a.name) + "]", typ: a.typ})
		}
	}
	if len(os) == 0 {
		return "", "", ""
	}
	o := os[g.rng.Intn(len(os))]
	if g.self != "" && g.rng.Intn(3) == 0 {
		o = genObj{name: "SELF", typ: g.self}
	}
	recv, typ = o.name, o.typ
	if c := g.class(typ); c != nil && g.rng.Intn(4) == 0 {
		for _, f := range c.fields {
			if (g.class(f.typ) != nil || !classOnly && g.iface(f.typ) != nil) && g.rng.Intn(2) == 0 {
				recv, typ = recv+"."+f.name, f.typ
				break
			}
		}
	}
	if recv != "SELF" {
		guard = recv + " != NIL"
	}
	return recv, typ, guard
}

// guarded wraps s in IF guard { s } four times in five.
func (g *progGen) guarded(guard, s string) string {
	if guard == "" || g.rng.Intn(5) == 0 {
		return s
	}
	return "IF " + guard + " { " + s + " }"
}

// methodCall returns recv.m(...) of a callable method of typ with the
// given result type, or "".
func (g *progGen) methodCall(recv, typ string, isBool bool, depth int) string {
	var ms []int
	for _, m := range g.methods(typ) {
		if m < g.callable && g.types.meths[m].result == isBool {
			ms = append(ms, m)
		}
	}
	if len(ms) == 0 || depth <= 0 {
		return ""
	}
	m := ms[g.rng.Intn(len(ms))]
	if m == 0 {
		return recv + ".dn(" + g.smallInt() + ")"
	}
	return recv + "." + g.types.meths[m].name + "(" + g.args(g.types.meths[m], depth) + ")"
}

// objInt reads an Int from an object: a field, a length, a map value or
// the result of a method.
func (g *progGen) objInt(depth int) string {
	recv, typ, _ := g.receiver(false)
	if c := g.methodCall(recv, typ, false, depth); c != "" && (g.class(typ) == nil || g.rng.Intn(2) == 0) {
		return c
	}
	if g.class(typ) == nil {
		if recv, typ, _ = g.receiver(true); recv == "" {
			return edgeInts[g.rng.Intn(4)]
		}
	}
	switch k := g.rng.Intn(4); {
	case k == 1 && g.field(typ, "xs") != "":
		return "len(" + recv + ".xs)"
	case k == 2 && g.field(typ, "mp") != "":
		return "get(" + recv + ".mp᛫ " + g.intExpr(0) + "᛫ " + g.intExpr(0) + ")"
	case k == 3 && g.field(typ, "xs") != "":
		return recv + ".xs[" + g.index(recv+".xs") + "]"
	}
	return recv + ".v"
}

// objBool reads a Bool from an object or compares two objects (identity).
func (g *progGen) objBool(depth int) string {
	recv, typ, _ := g.receiver(false)
	switch g.rng.Intn(5) {
	case 0, 1:
		x := g.objExpr(typ, depth-1, true)
		if x == "" || g.rng.Intn(3) == 0 {
			x = "NIL"
		}
		return "(" + recv + " " + []string{"==", "!="}[g.rng.Intn(2)] + " " + x + ")"
	case 2:
		if c := g.methodCall(recv, typ, true, depth); c != "" {
			return c
		}
	case 3:
		if g.field(typ, "mp") != "" {
			return "has(" + recv + ".mp᛫ " + g.intExpr(depth-1) + ")"
		}
	}
	if g.class(typ) == nil {
		return "(" + recv + " != NIL)"
	}
	return recv + ".b"
}
