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

func (g *gen) resultType(t ast.Type) string {
	if t == ast.Invalid {
		return "void"
	}
	return g.cppType(t)
}

// signature returns the C++ declaration of d; with unused set, every
// parameter is marked [[maybe_unused]]. A String or a reference (an
// array, heap, set or map: a std::shared_ptr) that the body never assigns
// is received as a const reference, so a call copies no String and
// changes no reference count (G-4 of docs/atcoder-gaps.md). The body
// cannot see the caller's variables (phase2.md), so nothing can change
// the String while the call runs; an element of an array is passed by
// reference only when the callee cannot reach the array (argRef).
func (g *gen) signature(d *ast.FuncDecl, unused bool) string {
	return g.resultType(d.Result) + " " + FuncName(d.Name) + g.params(d, unused)
}

// params returns the parameter list of d, as signature describes it. A
// method of an INTERFACE (no body) receives every such parameter as a
// const reference, and so does a method that implements one (iface.go),
// as v_p_in when its body assigns it.
func (g *gen) params(d *ast.FuncDecl, unused bool) string {
	var set map[string]bool
	if d.Body != nil {
		set = assigned(d.Body.Stmts, map[string]bool{})
	}
	params := make([]string, len(d.Params))
	for i, p := range d.Params {
		params[i] = g.cppType(p.Type) + " " + Name(p.Name)
		if byRef(p.Type) && !set[p.Name] {
			params[i] = "const " + g.cppType(p.Type) + "& " + Name(p.Name)
		} else if byRef(p.Type) && g.uniform[d] {
			params[i] = "const " + g.cppType(p.Type) + "& " + Name(p.Name) + "_in"
		}
		if unused {
			params[i] = "[[maybe_unused]] " + params[i]
		}
	}
	return "(" + strings.Join(params, ", ") + ")"
}

// funcs returns prototypes and definitions of every function, in source
// order. They have external linkage, so an unused function is not a
// warning. A body falls off its end only when the function has no value
// (the checker requires RETURN otherwise).
func (g *gen) funcs(prog *ast.Program) string {
	var protos, defs strings.Builder
	for _, s := range prog.Stmts {
		if c, ok := s.(*ast.ClassDecl); ok {
			defs.WriteString(g.methodDefs(c))
			continue
		}
		d, ok := s.(*ast.FuncDecl)
		if !ok {
			continue
		}
		// A type that only a signature names needs its helpers too.
		g.uses(d.Result)
		for _, p := range d.Params {
			g.uses(p.Type)
		}
		protos.WriteString(g.signature(d, false) + ";\n")
		body := &block{indent: 1}
		g.stmts(body, d.Body.Stmts)
		defs.WriteString(g.signature(d, true) + " {\n" + body.String() + "}\n\n")
	}
	if defs.Len() == 0 {
		return ""
	}
	return protos.String() + "\n" + defs.String()
}

// args returns the C++ argument list; each argument's statements are
// emitted first, left to right.
func (g *gen) args(b *block, e *ast.Call) string {
	args := make([]string, len(e.Args))
	for i := range e.Args {
		args[i] = g.arg(b, e, i)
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
	if g.self != nil { // a method of the class could hide the function (method.go)
		return "::" + FuncName(e.Name) + "(" + strings.Join(args, ", ") + ")"
	}
	return FuncName(e.Name) + "(" + strings.Join(args, ", ") + ")"
}

// inPlace lists the predeclared functions whose helpers read a String or
// array argument through a const reference and change no array.
var inPlace = map[string]bool{"len": true, "write": true, "slice": true, "chars": true, "ord": true, "toInt": true, "toFloat": true}

// arg emits argument i of e. A String or array element that the function
// only reads is passed in place (ref.go) when no later argument has a
// call; a user function must also be unable to reach the array.
func (g *gen) arg(b *block, e *ast.Call, i int) string {
	a := e.Args[i]
	t := g.info.Types[a]
	user := g.info.Funcs[e.Name] != nil
	switch {
	case inPlace[e.Name] && !user && (t == ast.String || t.IsArray()),
		user && t == ast.String && g.argRef(e):
		return g.operand(b, a, e.Args[i+1:]...)
	}
	return g.expr(b, a)
}

// call emits a call that has a value as its own statement, since it may
// print or fail.
func (g *gen) call(b *block, e *ast.Call) string {
	text := g.args(b, e)
	t := g.temp()
	b.add("const %s %s = %s;", g.cppType(g.info.Types[e]), t, text)
	return t
}
