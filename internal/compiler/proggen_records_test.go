package compiler

// Records in the random programs (ADR 0015, stages 2 and 3): one STRUCT R
// with an Int and a Bool, variables of it, field writes, whole copies
// (which must not share: a record is a value), equality and order.

const recordDecl = "STRUCT R { a Int᛬ b Bool }\n"

// record returns an expression of type R.
func (g *progGen) record(depth int) string {
	if len(g.recs) > 0 && (depth == 0 || g.rng.Intn(2) == 0) {
		return g.recs[g.rng.Intn(len(g.recs))]
	}
	return "R(" + g.intExpr(max(depth-1, 0)) + "᛫ " + g.boolExpr(max(depth-1, 0)) + ")"
}

// recordStmt declares a record, writes a field, copies a whole record
// over another, or prints a field.
func (g *progGen) recordStmt() string {
	if len(g.recs) == 0 || g.rng.Intn(4) == 0 {
		name := g.name("r")
		defer func() { g.recs = append(g.recs, name) }()
		if g.rng.Intn(4) == 0 {
			return "VAR " + name + " R"
		}
		return name + " := " + g.record(2)
	}
	r := g.recs[g.rng.Intn(len(g.recs))]
	switch g.rng.Intn(4) {
	case 0:
		return r + ".a = " + g.intExpr(2)
	case 1:
		return r + ".b = " + g.boolExpr(2)
	case 2:
		return r + " = " + g.record(2)
	}
	return "print(" + r + ".a)"
}

// recordBool compares two records or reads the Bool field of one.
func (g *progGen) recordBool(depth int) string {
	switch g.rng.Intn(3) {
	case 0:
		return g.recs[g.rng.Intn(len(g.recs))] + ".b"
	case 1:
		ops := []string{"==", "!=", "<", ">", "<=", ">="}
		return "(" + g.record(depth-1) + " " + ops[g.rng.Intn(len(ops))] + " " + g.record(depth-1) + ")"
	}
	return "(" + g.record(depth-1) + ".a == " + g.intExpr(depth-1) + ")"
}
