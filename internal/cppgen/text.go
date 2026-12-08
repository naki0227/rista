package cppgen

import (
	"fmt"
	"slices"
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// A String (ADR 0006, ADR 0012) is a std::u32string: one char32_t for
// every code point, so that the length and a character are found in
// constant time and < compares by code point, as in package interp. Text
// is UTF-8 only outside the program: literals in the source, standard
// input and standard output.

// stringBlock lists the String helpers that the array helpers use; they
// are emitted before them, in this order.
var stringBlock = []string{"rista_string_error", "rista_utf8", "rista_put_string"}

// earlyHelpers are called by other helpers and are emitted before them, in
// this order.
var earlyHelpers = []string{"rista_read_word", "rista_scan_int", "rista_scan_float", "rista_narrow", "rista_utf32", "rista_wide"}

// needs lists the helpers that a helper calls.
var needs = map[string][]string{
	"rista_put_string":  {"rista_utf8"},
	"rista_char":        {"rista_string_error"},
	"rista_slice":       {"rista_string_error"},
	"rista_ord":         {"rista_string_error"},
	"rista_chr":         {"rista_string_error"},
	"rista_fixed":       {"rista_string_error", "rista_wide"},
	"rista_to_int":      {"rista_string_error", "rista_narrow", "rista_scan_int"},
	"rista_to_float":    {"rista_string_error", "rista_narrow", "rista_scan_float"},
	"rista_read_int":    {"rista_read_word", "rista_scan_int"},
	"rista_read_float":  {"rista_read_word", "rista_scan_float"},
	"rista_read_string": {"rista_read_word", "rista_utf32"},
	"rista_read_line":   {"rista_utf32"},
}

// need marks a helper and the helpers that it calls for emission.
func (g *gen) need(name string) {
	if g.helpers[name] {
		return
	}
	g.helpers[name] = true
	for _, n := range needs[name] {
		g.need(n)
	}
}

// u32Literal returns s as a C++ char32_t string literal. Printable ASCII
// other than backslash, double quote and '?' is copied; the rest of ASCII
// becomes a three-digit octal escape and every other code point a
// universal character name, neither of which can run into the following
// character.
func u32Literal(s string) string {
	var b strings.Builder
	b.WriteString(`U"`)
	for _, r := range s {
		switch {
		case r >= 0x20 && r < 0x7f && r != '\\' && r != '"' && r != '?':
			b.WriteRune(r)
		case r < 0xa0:
			fmt.Fprintf(&b, "\\%03o", r)
		default:
			fmt.Fprintf(&b, "\\U%08X", r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// stringLit returns the C++ value of a literal. The literal has no NUL
// (the lexer rejects control characters), so the array-to-pointer
// conversion loses nothing.
func stringLit(e *ast.StringLit) string {
	if e.Value == "" {
		return "std::u32string()"
	}
	return "std::u32string(" + u32Literal(e.Value) + ")"
}

// utf8 returns C++ text for the UTF-8 bytes of the String expression e,
// whose C++ value is v: what print and write send to std::cout. A literal
// is written as a plain string literal.
func (g *gen) utf8(e ast.Expr, v string) string {
	if lit, ok := e.(*ast.StringLit); ok {
		return cString(lit.Value)
	}
	g.need("rista_utf8")
	return "rista_utf8(" + v + ")"
}

// appendTo emits `s = s + x + y` on a String as `s += x; s += y;`, so
// that building a String piece by piece takes time in proportion to the
// pieces and not to the whole String every time (the interpreter counts
// the whole String against its limit; the C++ has no limit). The pieces
// are evaluated before s changes, so none of them may mention s.
func (g *gen) appendTo(b *block, s *ast.Assign) bool {
	if g.info.Types[s.Value] != ast.String {
		return false
	}
	var pieces []ast.Expr
	e := s.Value
	for {
		sum, ok := e.(*ast.Binary)
		if !ok || sum.Op != "+" {
			break
		}
		pieces = append(pieces, sum.Y)
		e = sum.X
	}
	if id, ok := e.(*ast.Ident); !ok || id.Name != s.Name || len(pieces) == 0 {
		return false
	}
	slices.Reverse(pieces) // back into source order
	for _, p := range pieces {
		if mentions(p, s.Name) {
			return false
		}
	}
	values := make([]string, len(pieces))
	for i, p := range pieces {
		values[i] = g.expr(b, p)
		if lit, ok := p.(*ast.StringLit); ok {
			values[i] = u32Literal(lit.Value)
		}
	}
	for _, v := range values {
		b.add("%s += %s;", Name(s.Name), v)
	}
	return true
}

// mentions reports whether e reads the variable name.
func mentions(e ast.Expr, name string) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name == name
	case *ast.Unary:
		return mentions(e.X, name)
	case *ast.Binary:
		return mentions(e.X, name) || mentions(e.Y, name)
	case *ast.Index:
		return mentions(e.X, name) || mentions(e.Index, name)
	case *ast.Call:
		return slices.ContainsFunc(e.Args, func(a ast.Expr) bool { return mentions(a, name) })
	case *ast.ArrayLit:
		return slices.ContainsFunc(e.Elems, func(a ast.Expr) bool { return mentions(a, name) })
	}
	return false
}

// textCall returns the C++ text of a call of a String function of ADR 0012
// or of reverse; args are already evaluated.
func (g *gen) textCall(e *ast.Call, args []string) string {
	pos := cString(e.Pos.String())
	switch e.Name {
	case "slice":
		g.need("rista_slice")
		return "rista_slice(" + strings.Join(args, ", ") + ", " + pos + ")"
	case "chars":
		g.arrays = true
		g.need("rista_chars")
		return "rista_chars(" + args[0] + ")"
	case "join":
		g.arrays = true
		g.need("rista_join")
		return "rista_join(" + args[0] + ", " + args[1] + ")"
	case "ord":
		g.need("rista_ord")
		return "rista_ord(" + args[0] + ", " + pos + ")"
	case "chr":
		g.need("rista_chr")
		return "rista_chr(" + args[0] + ", " + pos + ")"
	case "toFixed":
		g.need("rista_fixed")
		return "rista_fixed(" + args[0] + ", " + args[1] + ", " + pos + ")"
	case "toString":
		switch g.info.Types[e.Args[0]] {
		case ast.Bool:
			return "std::u32string(" + args[0] + ` ? U"true" : U"false")`
		case ast.Float:
			g.need("rista_wide")
			return "rista_wide(rista_fmt(" + args[0] + "))"
		}
		g.need("rista_wide")
		return "rista_wide(std::to_string(" + args[0] + "))"
	case "toInt":
		g.need("rista_to_int")
		return "rista_to_int(" + args[0] + ", " + pos + ")"
	case "toFloat":
		g.need("rista_to_float")
		return "rista_to_float(" + args[0] + ", " + pos + ")"
	case "reverse":
		g.algorithm = true
		return "std::reverse(" + args[0] + "->begin(), " + args[0] + "->end())"
	}
	panic("cppgen: unknown function " + e.Name)
}

// usesString reports whether any expression of the program has a String
// in its type.
func (g *gen) usesString() bool {
	for _, t := range g.info.Types {
		if t.Base() == ast.String {
			return true
		}
	}
	return false
}
