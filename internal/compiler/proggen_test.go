package compiler

import (
	"fmt"
	"math/rand"
	"strings"
)

// progGen builds random well-typed linear programs. Literals cluster near
// the Int limits so that overflow paths are exercised.
type progGen struct {
	rng    *rand.Rand
	ints   []string
	bools  []string
	names  int // counter for unique variable names (shadowing is an error)
	loops  int // enclosing FOR loops
	funcs  []genFunc
	inFunc *genFunc // function whose body is being generated
	// records makes programs with the record R (proggen_records_test.go);
	// recs are the variables of type R in scope.
	records bool
	recs    []string
	// collections makes programs with Heap, Set and Map
	// (proggen_collections_test.go); colls are those in scope.
	collections bool
	colls       []genColl
}

// genFunc is a generated function. Functions call only functions declared
// before them, so generated programs never recurse.
type genFunc struct {
	name   string
	params []bool // true for Bool
	result bool
}

var edgeInts = []string{"0", "1", "2", "3", "9223372036854775807", "9223372036854775806", "4611686018427387904", "3037000500"}

func (g *progGen) program() string {
	var b strings.Builder
	if g.records {
		b.WriteString(recordDecl)
	}
	for i := g.rng.Intn(3); i > 0; i-- {
		b.WriteString(g.funcDecl())
	}
	g.list(&b, 0, 2+g.rng.Intn(8))
	return b.String()
}

func (g *progGen) funcDecl() string {
	f := genFunc{name: g.name("f"), result: g.rng.Intn(2) == 0}
	ints, bools, recs, colls := g.ints, g.bools, g.recs, g.colls
	g.ints, g.bools, g.recs, g.colls = nil, nil, nil, nil
	var params []string
	for i := g.rng.Intn(3); i > 0; i-- {
		p := g.name("p")
		isBool := g.rng.Intn(2) == 0
		f.params = append(f.params, isBool)
		if isBool {
			params = append(params, p+" Bool")
			g.bools = append(g.bools, p)
		} else {
			params = append(params, p+" Int")
			g.ints = append(g.ints, p)
		}
	}
	result := "Int"
	if f.result {
		result = "Bool"
	}
	g.inFunc = &f
	var b strings.Builder
	b.WriteString("FUNC " + f.name + "(" + strings.Join(params, "᛫ ") + ") " + result + " {\n")
	g.list(&b, 1, g.rng.Intn(4))
	b.WriteString("    RETURN " + g.value(f.result, 3) + "᛬\n}\n")
	g.inFunc = nil
	g.ints, g.bools, g.recs, g.colls = ints, bools, recs, colls
	g.funcs = append(g.funcs, f)
	return b.String()
}

func (g *progGen) value(isBool bool, depth int) string {
	if isBool {
		return g.boolExpr(depth)
	}
	return g.intExpr(depth)
}

// call returns a call of a declared function with the given result type,
// or "" if there is none.
func (g *progGen) call(isBool bool, depth int) string {
	var fs []genFunc
	for _, f := range g.funcs {
		if f.result == isBool {
			fs = append(fs, f)
		}
	}
	if len(fs) == 0 || depth == 0 {
		return ""
	}
	f := fs[g.rng.Intn(len(fs))]
	args := make([]string, len(f.params))
	for i, isBool := range f.params {
		args[i] = g.value(isBool, depth-1)
	}
	return f.name + "(" + strings.Join(args, "᛫ ") + ")"
}

// list writes n statements at the given block depth.
func (g *progGen) list(b *strings.Builder, depth, n int) {
	for i := 0; i < n; i++ {
		b.WriteString(strings.Repeat("    ", depth))
		b.WriteString(g.stmt(depth))
		b.WriteString("᛬\n")
	}
}

// block writes { ... } with its own scope: names declared inside are
// forgotten afterwards.
func (g *progGen) block(depth int, prefix string) string {
	ints, bools, recs, colls := len(g.ints), len(g.bools), len(g.recs), len(g.colls)
	defer func() {
		g.ints, g.bools, g.recs, g.colls = g.ints[:ints], g.bools[:bools], g.recs[:recs], g.colls[:colls]
	}()
	var b strings.Builder
	b.WriteString("{\n")
	if prefix != "" {
		b.WriteString(strings.Repeat("    ", depth+1) + prefix + "᛬\n")
	}
	g.list(&b, depth+1, g.rng.Intn(4))
	b.WriteString(strings.Repeat("    ", depth) + "}")
	return b.String()
}

func (g *progGen) name(prefix string) string {
	g.names++
	return fmt.Sprintf("%s%d", prefix, g.names)
}

func (g *progGen) stmt(depth int) string {
	if depth < 2 {
		switch g.rng.Intn(8) {
		case 0:
			s := "IF " + g.boolExpr(2) + " " + g.block(depth, "")
			if g.rng.Intn(2) == 0 {
				s += " ELSE " + g.block(depth, "")
			}
			return s
		case 1:
			// Every loop counts with a variable that the random statements
			// never assign, and counts first, so CONTINUE cannot loop forever.
			k := g.name("k")
			pad := strings.Repeat("    ", depth)
			bound := g.rng.Intn(5)
			g.loops++
			defer func() { g.loops-- }()
			if g.rng.Intn(2) == 0 {
				return fmt.Sprintf("%s := 0᛬\n%sFOR %s < %d %s", k, pad, k, bound, g.block(depth, k+" = "+k+" + 1"))
			}
			return fmt.Sprintf("%s := 0᛬\n%sFOR %s", k, pad, g.block(depth, fmt.Sprintf("%s = %s + 1᛬ IF %s > %d { BREAK }", k, k, k, bound)))
		case 2:
			if g.loops > 0 {
				return "IF " + g.boolExpr(2) + " { " + []string{"BREAK", "CONTINUE"}[g.rng.Intn(2)] + " }"
			}
		case 3:
			if g.inFunc != nil {
				return "IF " + g.boolExpr(2) + " { RETURN " + g.value(g.inFunc.result, 2) + " }"
			}
			if c := g.call(g.rng.Intn(2) == 0, 2); c != "" {
				return c
			}
		}
	}
	if g.records && g.rng.Intn(4) == 0 {
		return g.recordStmt()
	}
	if g.collections && g.rng.Intn(4) == 0 {
		return g.collStmt()
	}
	switch k := g.rng.Intn(5); {
	case k == 0 || len(g.ints)+len(g.bools) == 0:
		name := g.name("v")
		if g.rng.Intn(2) == 0 {
			defer func() { g.ints = append(g.ints, name) }()
			if g.rng.Intn(3) == 0 {
				return "VAR " + name + " Int"
			}
			return name + " := " + g.intExpr(3)
		}
		defer func() { g.bools = append(g.bools, name) }()
		return "VAR " + name + " Bool = " + g.boolExpr(3)
	case k == 1 && len(g.ints) > 0:
		return g.ints[g.rng.Intn(len(g.ints))] + " = " + g.intExpr(3)
	case k == 2 && len(g.bools) > 0:
		return g.bools[g.rng.Intn(len(g.bools))] + " = " + g.boolExpr(3)
	case k == 3:
		return "print(" + g.boolExpr(3) + ")"
	default:
		return "print(" + g.intExpr(3) + ")"
	}
}

func (g *progGen) intExpr(depth int) string {
	if g.rng.Intn(6) == 0 {
		if c := g.call(false, depth); c != "" {
			return c
		}
	}
	if depth == 0 || g.rng.Intn(3) == 0 {
		switch {
		case len(g.recs) > 0 && g.rng.Intn(5) == 0:
			return g.recs[g.rng.Intn(len(g.recs))] + ".a"
		case len(g.colls) > 0 && g.rng.Intn(6) == 0:
			return g.collInt()
		case len(g.ints) > 0 && g.rng.Intn(5) < 3:
			return g.ints[g.rng.Intn(len(g.ints))]
		case g.rng.Intn(2) == 0:
			// Small literals keep many programs free of constant overflow,
			// which the checker rejects before anything runs.
			return edgeInts[g.rng.Intn(4)]
		}
		return edgeInts[g.rng.Intn(len(edgeInts))]
	}
	switch g.rng.Intn(10) {
	case 7:
		return []string{"~", "-~", "~-"}[g.rng.Intn(3)] + "(" + g.intExpr(depth-1) + ")"
	case 8:
		return "(" + g.intExpr(depth-1) + " " + []string{"&", "|", "^"}[g.rng.Intn(3)] + " " + g.intExpr(depth-1) + ")"
	case 9:
		// The count is in range, at an end of the range or outside it. A
		// count outside the range is built from a variable when there is
		// one, so that it fails at run time and not in the checker.
		count := []string{"0", "1", "2", "3", "62", "63"}[g.rng.Intn(6)]
		if g.rng.Intn(4) == 0 {
			count = []string{"64", "(0 - 1)"}[g.rng.Intn(2)]
			if len(g.ints) > 0 {
				v := g.ints[g.rng.Intn(len(g.ints))]
				count = "(" + v + " - " + v + " + " + count + ")"
			}
		} else if g.rng.Intn(4) == 0 {
			count = g.intExpr(depth - 1)
		}
		return "(" + g.intExpr(depth-1) + " " + []string{"<<", ">>"}[g.rng.Intn(2)] + " " + count + ")"
	case 0:
		return "-" + "(" + g.intExpr(depth-1) + ")"
	case 1:
		return "(" + g.intExpr(depth-1) + " - " + g.intExpr(depth-1) + ")"
	case 2:
		return "(" + g.intExpr(depth-1) + " * " + g.intExpr(depth-1) + ")"
	case 3:
		// A divisor that is often 0, -1 or 1 at run time.
		divisor := g.intExpr(depth - 1)
		if len(g.ints) > 0 && g.rng.Intn(2) == 0 {
			v := g.ints[g.rng.Intn(len(g.ints))]
			divisor = "(" + v + " - " + v + " - " + []string{"0", "1"}[g.rng.Intn(2)] + ")"
		}
		return "(" + g.intExpr(depth-1) + " " + []string{"/", "%"}[g.rng.Intn(2)] + " " + divisor + ")"
	default:
		return "(" + g.intExpr(depth-1) + " + " + g.intExpr(depth-1) + ")"
	}
}

func (g *progGen) boolExpr(depth int) string {
	if g.rng.Intn(6) == 0 {
		if c := g.call(true, depth); c != "" {
			return c
		}
	}
	if len(g.recs) > 0 && depth > 0 && g.rng.Intn(6) == 0 {
		return g.recordBool(depth)
	}
	if len(g.colls) > 0 && depth > 0 && g.rng.Intn(6) == 0 {
		return g.collBool(depth)
	}
	if depth == 0 || g.rng.Intn(4) == 0 {
		if len(g.bools) > 0 && g.rng.Intn(2) == 0 {
			return g.bools[g.rng.Intn(len(g.bools))]
		}
		return []string{"TRUE", "FALSE"}[g.rng.Intn(2)]
	}
	switch g.rng.Intn(5) {
	case 0:
		return "!(" + g.boolExpr(depth-1) + ")"
	case 1:
		ops := []string{"<", ">", "<=", ">=", "==", "!="}
		return "(" + g.intExpr(depth-1) + " " + ops[g.rng.Intn(len(ops))] + " " + g.intExpr(depth-1) + ")"
	case 2:
		return "(" + g.boolExpr(depth-1) + " == " + g.boolExpr(depth-1) + ")"
	case 3:
		return "(" + g.boolExpr(depth-1) + " && " + g.boolExpr(depth-1) + ")"
	default:
		return "(" + g.boolExpr(depth-1) + " || " + g.boolExpr(depth-1) + ")"
	}
}
