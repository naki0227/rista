package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// FuncName mangles a Rista function name like Name, with the prefix f_, so
// that functions and variables cannot collide.
func FuncName(name string) string {
	return "f_" + strings.ReplaceAll(name, "_", "u_")
}

func resultType(t ast.Type) string {
	if t == ast.Invalid {
		return "void"
	}
	return cppType(t)
}

// signature returns the C++ declaration of d; with unused set, every
// parameter is marked [[maybe_unused]].
func signature(d *ast.FuncDecl, unused bool) string {
	params := make([]string, len(d.Params))
	for i, p := range d.Params {
		params[i] = cppType(p.Type) + " " + Name(p.Name)
		if unused {
			params[i] = "[[maybe_unused]] " + params[i]
		}
	}
	return resultType(d.Result) + " " + FuncName(d.Name) + "(" + strings.Join(params, ", ") + ")"
}

// funcs returns prototypes and definitions of every function, in source
// order. They have external linkage, so an unused function is not a
// warning. A body falls off its end only when the function has no value
// (the checker requires RETURN otherwise).
func (g *gen) funcs(prog *ast.Program) string {
	var protos, defs strings.Builder
	for _, s := range prog.Stmts {
		d, ok := s.(*ast.FuncDecl)
		if !ok {
			continue
		}
		// A type that only a signature names needs its helpers too.
		g.uses(d.Result)
		for _, p := range d.Params {
			g.uses(p.Type)
		}
		protos.WriteString(signature(d, false) + ";\n")
		body := &block{indent: 1}
		g.stmts(body, d.Body.Stmts)
		defs.WriteString(signature(d, true) + " {\n" + body.String() + "}\n\n")
	}
	if protos.Len() == 0 {
		return ""
	}
	return protos.String() + "\n" + defs.String()
}

// args returns the C++ argument list; each argument's statements are
// emitted first, left to right.
func (g *gen) args(b *block, e *ast.Call) string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = g.expr(b, a)
	}
	switch e.Name {
	case "len":
		if g.info.Types[e.Args[0]].IsMap() {
			return g.mapCall(e, args)
		}
		if g.info.Types[e.Args[0]].IsSet() {
			return g.setCall(e, args)
		}
		if g.info.Types[e.Args[0]].IsRef() {
			return g.arrayCall(e, args)
		}
		// A String holds one char32_t for every code point (ADR 0012).
		return "static_cast<std::int64_t>(" + args[0] + ".size())"
	case "push", "pop", "top":
		if g.info.Types[e.Args[0]].IsHeap() {
			return g.heapCall(e, args)
		}
		return g.arrayCall(e, args)
	case "copy", "fill":
		if e.Name == "copy" && g.info.Types[e.Args[0]].IsMap() {
			return g.mapCall(e, args)
		}
		return g.arrayCall(e, args)
	case "add", "delete", "has", "keys", "first", "last", "atLeast", "above", "atMost", "below", "get":
		if g.info.Types[e.Args[0]].IsMap() {
			return g.mapCall(e, args)
		}
		return g.setCall(e, args)
	case "toFloat", "toInt", "sqrt":
		if g.info.Types[e.Args[0]] == ast.String {
			return g.textCall(e, args)
		}
		return floatCall(e, args)
	case "min", "max", "abs", "sort", "write":
		return g.mathCall(e, args)
	case "slice", "chars", "join", "ord", "chr", "toString", "toFixed", "reverse":
		return g.textCall(e, args)
	}
	if helper, ok := readers[e.Name]; ok {
		g.need(helper)
		return helper + "(" + cString(e.Pos.String()) + ")"
	}
	return FuncName(e.Name) + "(" + strings.Join(args, ", ") + ")"
}

// call emits a call that has a value as its own statement, since it may
// print or fail.
func (g *gen) call(b *block, e *ast.Call) string {
	text := g.args(b, e)
	t := g.temp()
	b.add("const %s %s = %s;", cppType(g.info.Types[e]), t, text)
	return t
}
