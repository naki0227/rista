package compiler

import "strings"

// Functions in the random programs: declarations, their parameters and
// scope, and calls.

func (g *progGen) funcDecl() string {
	f := genFunc{name: g.name("f"), result: g.rng.Intn(2) == 0}
	defer g.saveScope()()
	params := g.params(&f)
	result := "Int"
	if f.result {
		result = "Bool"
	}
	g.inFunc = &f
	var b strings.Builder
	b.WriteString("FUNC " + f.name + "(" + strings.Join(params, "᛫ ") + ") " + result + " {\n")
	g.list(&b, 1, g.rng.Intn(4))
	b.WriteString("    RETURN " + g.value(f.result, 3) + "᛬\n}\n")
	g.funcs = append(g.funcs, f)
	return b.String()
}

// saveScope empties the scope for the body of a function or method and
// returns the function that restores it.
func (g *progGen) saveScope() func() {
	ints, bools, recs, colls, objs, oarrs, in, self := g.ints, g.bools, g.recs, g.colls, g.objs, g.oarrs, g.inFunc, g.self
	g.ints, g.bools, g.recs, g.colls, g.objs, g.oarrs, g.self = nil, nil, nil, nil, nil, nil, ""
	return func() {
		g.ints, g.bools, g.recs, g.colls, g.objs, g.oarrs, g.inFunc, g.self = ints, bools, recs, colls, objs, oarrs, in, self
	}
}

// params chooses the parameters of f, puts them in scope and returns them
// as they are declared.
func (g *progGen) params(f *genFunc) []string {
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
	if g.classes {
		for i := g.rng.Intn(2); i > 0; i-- {
			p, t := g.name("p"), g.anyType()
			f.objs = append(f.objs, t)
			params = append(params, p+" "+t)
			g.objs = append(g.objs, genObj{name: p, typ: t, assignable: true})
		}
	}
	return params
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
	return f.name + "(" + g.args(f, depth) + ")"
}

// args returns the arguments of a call of f.
func (g *progGen) args(f genFunc, depth int) string {
	var args []string
	for _, isBool := range f.params {
		args = append(args, g.value(isBool, depth-1))
	}
	for _, t := range f.objs {
		args = append(args, g.objExpr(t, depth-1, false))
	}
	return strings.Join(args, "᛫ ")
}
