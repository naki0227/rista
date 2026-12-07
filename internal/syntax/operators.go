package syntax

import "github.com/naki0227/rista/internal/ast"

// binaryLevels lists binary operators from lowest to highest precedence
// (specification/syntax.ebnf). All are left-associative. The bit operators
// bind tighter than the comparisons, so `x & 1 == 1` compares `x & 1`, and
// looser than + and -, so `1 << n - 1` shifts by `n - 1` (ADR 0010).
var binaryLevels = [][]string{
	{"||"},
	{"&&"},
	{"==", "!="},
	{"<", ">", "<=", ">="},
	{"|"},
	{"^"},
	{"&"},
	{"<<", ">>"},
	{"+", "-"},
	{"*", "/", "%"},
}

// binaryLevel returns the precedence level of a binary operator.
func binaryLevel(op string) (int, bool) {
	for level, ops := range binaryLevels {
		for _, o := range ops {
			if o == op {
				return level, true
			}
		}
	}
	return 0, false
}

func (p *parser) expr() (ast.Expr, error) { return p.binary(0) }

// binary reads operators of precedence level min or higher (precedence
// climbing). An operand costs one call however many levels there are, so
// nested parentheses use little of the stack; an operator of a higher level
// on the right goes one call deeper, at most once per level.
func (p *parser) binary(min int) (ast.Expr, error) {
	x, err := p.unary()
	if err != nil {
		return nil, err
	}
	for {
		op := p.tok
		level, ok := binaryLevel(op.Text)
		if op.Kind != Op || !ok || level < min {
			return x, nil
		}
		p.next()
		y, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		b := &ast.Binary{Pos: op.Pos, Op: op.Text, X: x, Y: y}
		if err := p.grow(b, op.Pos, x, y); err != nil {
			return nil, err
		}
		x = b
	}
}

func (p *parser) matchOp(ops []string) (Token, bool) {
	for _, op := range ops {
		if p.isOp(op) {
			return p.tok, true
		}
	}
	return Token{}, false
}

func (p *parser) unary() (ast.Expr, error) {
	if op, ok := p.matchOp([]string{"-", "+", "!", "~"}); ok {
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.next()
		x, err := p.unary()
		p.leave()
		if err != nil {
			return nil, err
		}
		u := &ast.Unary{Pos: op.Pos, Op: op.Text, X: x}
		return u, p.grow(u, op.Pos, x)
	}
	return p.postfix()
}
