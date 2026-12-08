package cppgen

import "github.com/naki0227/rista/internal/ast"

func (g *gen) binary(b *block, e *ast.Binary) string {
	if g.info.Types[e.X] == ast.String && e.Op != "+" {
		return g.compareText(b, e)
	}
	x := g.expr(b, e.X)
	switch e.Op {
	case "&&", "||":
		right := &block{indent: b.indent + 1}
		y := g.expr(right, e.Y)
		if len(right.lines) == 0 {
			return "(" + x + " " + e.Op + " " + y + ")"
		}
		t := g.temp()
		b.add("bool %s = %s;", t, x)
		if e.Op == "&&" {
			b.add("if (%s) {", t)
		} else {
			b.add("if (!%s) {", t)
		}
		b.lines = append(b.lines, right.lines...)
		b.add("    %s = %s;", t, y)
		b.add("}")
		return t
	}
	y := g.expr(b, e.Y)
	if g.info.Types[e.X] == ast.Float {
		return g.floatBinary(b, e, x, y)
	}
	if e.Op == "+" && g.info.Types[e] == ast.String {
		// Operands have no side effects, so joining them in place keeps
		// the left-to-right order.
		return "(" + x + " + " + y + ")"
	}
	switch e.Op {
	case "+":
		return g.checked(b, "rista_add", e.Pos, x, y)
	case "-":
		return g.checked(b, "rista_sub", e.Pos, x, y)
	case "*":
		return g.checked(b, "rista_mul", e.Pos, x, y)
	case "/":
		return g.checked(b, "rista_div", e.Pos, x, y)
	case "%":
		return g.checked(b, "rista_rem", e.Pos, x, y)
	case "<<":
		return g.checked(b, "rista_shl", e.Pos, x, y)
	case ">>":
		return g.checked(b, "rista_shr", e.Pos, x, y)
	case "^":
		return g.xor(e, x, y)
	}
	return "(" + x + " " + e.Op + " " + y + ")"
}

// compareText emits a comparison of two Strings. An operand that is an
// element of an array is compared in place (ref.go); the result is then
// computed at once, while the reference is valid.
func (g *gen) compareText(b *block, e *ast.Binary) string {
	x, refX := g.elem(b, e.X, e.Y)
	y, refY := g.elem(b, e.Y)
	text := "(" + x + " " + e.Op + " " + y + ")"
	if !refX && !refY {
		return text
	}
	t := g.temp()
	b.add("const bool %s = %s;", t, text)
	return t
}
