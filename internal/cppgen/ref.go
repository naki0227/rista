package cppgen

import "github.com/naki0227/rista/internal/ast"

// Reads of an element without a copy (G-3 of docs/atcoder-gaps.md).
//
// rista_get returns an element by value, which copies a String (O(length))
// and a reference (a change of the reference count). When the element is
// only read again at once (a character of it, its length, an element of
// it, its text in print, or an argument) the generator refers to it in
// place: (*a)[k], after rista_index checked k. Such a reference must not
// outlive a change of the vector: a push or pop moves the elements, and a
// store replaces the element that the interpreter had already read. Only
// a call can change an array inside an expression (a user function, or
// a predeclared one such as pop), so a reference is used only when every
// expression evaluated after the element and before the reference is used
// has no such call (hasCall; len, min and the like do not count). Otherwise the
// element is copied, as before. The order of evaluation and of the checks
// stays that of the interpreter: the array, then the index, then the check
// of the index, then whatever comes later.

// assigned adds to set every variable that an assignment in stmts names.
func assigned(stmts []ast.Stmt, set map[string]bool) map[string]bool {
	for _, s := range stmts {
		switch s := s.(type) {
		case *ast.Assign:
			set[s.Name] = true
		case *ast.SetField:
			if name := rootName(s); name != "" {
				set[name] = true
			}
		case *ast.Block:
			assigned(s.Stmts, set)
		case *ast.If:
			assigned(s.Then.Stmts, set)
			if s.Else != nil {
				assigned([]ast.Stmt{s.Else}, set)
			}
		case *ast.For:
			assigned(s.Body.Stmts, set)
		}
	}
	return set
}

// unchanging lists the predeclared functions that change no array, heap,
// set or map: they only read their arguments (or standard input) and
// make new values. A call of one of them, whose arguments change
// nothing either, cannot move or replace an element, even when it fails.
// Every other call (a user function, push, pop, add, delete, sort,
// reverse, and any predeclared function added later) may change one.
var unchanging = map[string]bool{
	"len": true, "copy": true, "fill": true, "top": true,
	"has": true, "keys": true, "first": true, "last": true,
	"atLeast": true, "above": true, "atMost": true, "below": true, "get": true,
	"readInt": true, "readString": true, "readLine": true, "readFloat": true,
	"toFloat": true, "toInt": true, "toString": true, "sqrt": true,
	"min": true, "max": true, "abs": true,
	"slice": true, "chars": true, "join": true, "ord": true, "chr": true, "toFixed": true,
}

// hasCall reports whether evaluating any of es may call a function that
// changes an array (a user function, or a predeclared one outside
// unchanging). A predeclared function such as len or min does not count,
// so g[y][min(x, w - 1)] still reads the row in place.
func (g *gen) hasCall(es ...ast.Expr) bool {
	for _, e := range es {
		switch e := e.(type) {
		case *ast.Call:
			_, isClass := g.info.Classes[e.Name]
			if _, ok := g.info.Records[e.Name]; ok || isClass { // makes a record or an object
				if g.hasCall(e.Args...) {
					return true
				}
				continue
			}
			if g.info.Funcs[e.Name] != nil || !unchanging[e.Name] || g.hasCall(e.Args...) {
				return true
			}
		case *ast.MethodCall:
			// A method may change any array its object or its arguments
			// reach (ADR 0024, 7.5): always a call.
			return true
		case *ast.Unary:
			if g.hasCall(e.X) {
				return true
			}
		case *ast.Binary:
			if g.hasCall(e.X, e.Y) {
				return true
			}
		case *ast.Index:
			if g.hasCall(e.X, e.Index) {
				return true
			}
		case *ast.Selector:
			if g.hasCall(e.X) {
				return true
			}
		case *ast.ArrayLit:
			if g.hasCall(e.Elems...) {
				return true
			}
		case *ast.IntLit, *ast.FloatLit, *ast.BoolLit, *ast.StringLit, *ast.NilLit, *ast.Ident, *ast.SelfExpr:
			// Leaves: nothing to evaluate that could change an array.
		default:
			// An expression kind added later counts as a call until it
			// is listed above: the element is then copied, which is only
			// slower.
			return true
		}
	}
	return false
}

// elem emits e and returns C++ text for its value, which is used right
// after the expressions in later are evaluated. If e reads an element of
// an array and none of later has a call, the text refers to the element
// in place and ref is true; otherwise the text is g.expr(b, e). An element
// of a Bool array is read as a bool value, never as a vector<bool> proxy.
func (g *gen) elem(b *block, e ast.Expr, later ...ast.Expr) (text string, ref bool) {
	if text, ok := g.fieldRef(b, e, later...); ok {
		return text, true
	}
	ix, ok := e.(*ast.Index)
	if !ok || !g.info.Types[ix.X].IsArray() || g.hasCall(later...) {
		return g.expr(b, e), false
	}
	g.arrays = true
	x, _ := g.elem(b, ix.X, append([]ast.Expr{ix.Index}, later...)...)
	i := g.expr(b, ix.Index)
	k := g.temp()
	b.add("const std::size_t %s = rista_index<%s>(%s, %s, %s);", k, g.cppType(g.info.Types[ix]), x, i, cString(ix.Pos.String()))
	text = "(*" + x + ")[" + k + "]"
	if g.info.Types[ix] == ast.Bool {
		// std::vector<bool> gives a proxy, not a bool&: a proxy kept
		// (by auto or a template argument) would follow later stores and
		// dangle after a push. Reading it as a bool fixes its value now.
		text = "static_cast<bool>(" + text + ")"
	}
	return text, true
}

// operand is elem without the report.
func (g *gen) operand(b *block, e ast.Expr, later ...ast.Expr) string {
	text, _ := g.elem(b, e, later...)
	return text
}

// argRef reports whether the String arguments of a call of a user
// function may refer to elements in place: the function cannot reach an
// array through any other argument, so nothing changes the element
// while it runs. Arguments are the only way in: a function body sees
// only its parameters, its own declarations and functions, never the
// variables of its callers or of the top level (specification/phase2.md),
// so there is no global array a callee could change. If the language
// ever lets functions see top-level variables (docs/atcoder-gaps.md
// G-11), this must return false for those calls.
func (g *gen) argRef(e *ast.Call) bool {
	for _, a := range e.Args {
		// An object reaches arrays through its fields (ADR 0024).
		if t := g.info.Types[a]; t.IsRef() || t.IsObject() {
			return false
		}
	}
	return true
}
