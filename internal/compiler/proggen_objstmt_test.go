package compiler

// objStmt declares an object or an array of objects, assigns one, writes
// a field, pushes onto or indexes a field array or an array of objects,
// writes a map field, calls a method or prints what an object holds.
func (g *progGen) objStmt() string {
	if len(g.objs) == 0 || g.rng.Intn(5) == 0 {
		return g.objDecl()
	}
	switch g.rng.Intn(9) {
	case 0:
		var as []genObj
		for _, o := range g.objs {
			if o.assignable {
				as = append(as, o)
			}
		}
		if len(as) > 0 {
			o := as[g.rng.Intn(len(as))]
			return o.name + " = " + g.objExpr(o.typ, 2, false)
		}
	case 1:
		if len(g.oarrs) > 0 {
			a := g.oarrs[g.rng.Intn(len(g.oarrs))]
			switch g.rng.Intn(3) {
			case 0:
				return "push(" + a.name + "᛫ " + g.objExpr(a.typ, 2, false) + ")"
			case 1:
				return a.name + "[" + g.index(a.name) + "] = " + g.objExpr(a.typ, 2, false)
			}
			return "print(len(" + a.name + "))"
		}
	case 2, 3, 4:
		recv, typ, guard := g.receiver(false)
		if g.iface(typ) == nil && g.rng.Intn(2) == 0 {
			recv, typ, guard = g.receiver(false) // more calls through interfaces
		}
		c := g.methodCall(recv, typ, g.rng.Intn(2) == 0, 2)
		if c == "" {
			c = g.methodCall(recv, typ, false, 2)
		}
		if c != "" {
			if g.rng.Intn(2) == 0 {
				c = "print(" + c + ")"
			}
			return g.guarded(guard, c)
		}
	}
	recv, typ, guard := g.receiver(true)
	if recv == "" {
		return g.objDecl()
	}
	fs := g.class(typ).fields
	f := fs[g.rng.Intn(len(fs))]
	x := recv + "." + f.name
	var s string
	switch f.typ {
	case "Int":
		s = []string{x + " = " + g.intExpr(2), "print(" + x + ")"}[g.rng.Intn(2)]
	case "Bool":
		s = x + " = " + g.boolExpr(2)
	case "[]Int":
		switch g.rng.Intn(4) {
		case 0:
			s = x + " = " + g.intsExpr()
		case 1:
			s = x + "[" + g.index(x) + "] = " + g.intExpr(2)
		case 2:
			s = "print(" + x + ")"
		default:
			s = "push(" + x + "᛫ " + g.intExpr(2) + ")"
		}
	case "Map[Int]Int":
		switch g.rng.Intn(4) {
		case 0:
			s = "print(" + x + "[" + g.intExpr(1) + "])" // often missing: an error
		case 1:
			s = "delete(" + x + "᛫ " + g.intExpr(1) + ")"
		case 2:
			s = "print(len(" + x + "))"
		default:
			s = x + "[" + g.intExpr(1) + "] = " + g.intExpr(2)
		}
	default:
		s = x + " = " + g.objExpr(f.typ, 2, false)
	}
	return g.guarded(guard, s)
}

// objDecl declares an object or an array of objects.
func (g *progGen) objDecl() string {
	t := g.anyType()
	if len(g.types.ifaces) > 0 && g.rng.Intn(2) == 0 {
		t = g.types.ifaces[g.rng.Intn(len(g.types.ifaces))].name
	}
	name := g.name("o")
	if g.rng.Intn(4) == 0 {
		defer func() { g.oarrs = append(g.oarrs, genObj{name: name, typ: t}) }()
		if g.rng.Intn(3) == 0 {
			return "VAR " + name + " []" + t
		}
		var es []string
		for i := 1 + g.rng.Intn(3); i > 0; i-- {
			es = append(es, g.objExpr(t, 1, false))
		}
		return "VAR " + name + " []" + t + " = [" + join(es) + "]"
	}
	defer func() { g.objs = append(g.objs, genObj{name: name, typ: t, assignable: true}) }()
	switch g.rng.Intn(4) {
	case 0:
		return "VAR " + name + " " + t
	case 1:
		if g.class(t) != nil {
			return name + " := " + g.newObj(t, 2)
		}
	}
	return "VAR " + name + " " + t + " = " + g.objExpr(t, 2, false)
}

func join(es []string) string {
	s := ""
	for i, e := range es {
		if i > 0 {
			s += "᛫ "
		}
		s += e
	}
	return s
}
