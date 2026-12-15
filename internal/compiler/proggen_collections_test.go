package compiler

// Collections in the random programs (ADR 0015, stages 1 and 4 to 6):
// Heap[T] and Set[T] of Int, or of the record R when the program has it,
// and Map[K]Int. Some reads are guarded by len and some are not, so the
// errors on an empty heap or set and on a missing key are compared too.

// genColl is a collection variable in scope.
type genColl struct {
	name, kind, elem string // kind Heap, Set or Map; elem Int or R (a Map's key)
}

// elemExpr returns an expression of type elem.
func (g *progGen) elemExpr(elem string, depth int) string {
	if elem == "R" {
		return g.record(depth)
	}
	return g.intExpr(depth)
}

// intOf returns an Int read from an expression of type elem.
func intOf(elem, e string) string {
	if elem == "R" {
		return e + ".a"
	}
	return e
}

// collStmt declares a collection or changes or prints one.
func (g *progGen) collStmt() string {
	if len(g.colls) == 0 || g.rng.Intn(5) == 0 {
		c := genColl{name: g.name("c"), kind: []string{"Heap", "Set", "Map"}[g.rng.Intn(3)], elem: "Int"}
		if g.records && g.rng.Intn(2) == 0 {
			c.elem = "R"
		}
		defer func() { g.colls = append(g.colls, c) }()
		if c.kind == "Map" {
			return "VAR " + c.name + " Map[" + c.elem + "]Int"
		}
		return "VAR " + c.name + " " + c.kind + "[" + c.elem + "]"
	}
	c := g.colls[g.rng.Intn(len(g.colls))]
	guard := func(s string) string {
		if g.rng.Intn(5) == 0 { // unguarded: an empty one is an error
			return s
		}
		return "IF len(" + c.name + ") > 0 { " + s + " }"
	}
	switch c.kind {
	case "Heap":
		switch g.rng.Intn(4) {
		case 0, 1:
			return "push(" + c.name + "᛫ " + g.elemExpr(c.elem, 2) + ")"
		case 2:
			return guard("print(" + intOf(c.elem, "pop("+c.name+")") + ")")
		}
		return guard("print(" + intOf(c.elem, "top("+c.name+")") + ")")
	case "Set":
		switch g.rng.Intn(6) {
		case 0, 1:
			return "add(" + c.name + "᛫ " + g.elemExpr(c.elem, 2) + ")"
		case 2:
			return "delete(" + c.name + "᛫ " + g.elemExpr(c.elem, 2) + ")"
		case 3:
			f := []string{"first", "last"}[g.rng.Intn(2)]
			return guard("print(" + intOf(c.elem, f+"("+c.name+")") + ")")
		case 4:
			f := []string{"atLeast", "above", "atMost", "below"}[g.rng.Intn(4)]
			return "print(" + intOf(c.elem, f+"("+c.name+"᛫ "+g.elemExpr(c.elem, 1)+"᛫ "+g.elemExpr(c.elem, 1)+")") + ")"
		}
		if c.elem == "Int" {
			return "print(keys(" + c.name + "))"
		}
		return "print(len(keys(" + c.name + ")))"
	}
	k := g.elemExpr(c.elem, 1)
	switch g.rng.Intn(5) {
	case 0, 1:
		return c.name + "[" + k + "] = " + g.intExpr(2)
	case 2:
		// A key that is often missing: an error.
		return "print(" + c.name + "[" + k + "])"
	case 3:
		return "delete(" + c.name + "᛫ " + k + ")"
	}
	return "print(get(" + c.name + "᛫ " + k + "᛫ " + g.intExpr(1) + "))"
}

// collInt reads an Int from a collection without failing.
func (g *progGen) collInt() string {
	c := g.colls[g.rng.Intn(len(g.colls))]
	return "len(" + c.name + ")"
}

// collBool asks whether a set or a map has a key, or compares a length.
func (g *progGen) collBool(depth int) string {
	c := g.colls[g.rng.Intn(len(g.colls))]
	if c.kind != "Heap" && g.rng.Intn(2) == 0 {
		return "has(" + c.name + "᛫ " + g.elemExpr(c.elem, depth-1) + ")"
	}
	return "(len(" + c.name + ") > " + g.intExpr(depth-1) + ")"
}
