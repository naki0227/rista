package syntax

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
)

// Error is a diagnostic at a source position.
type Error struct {
	Pos ast.Pos
	Msg string
}

func (e *Error) Error() string { return e.Pos.String() + ": " + e.Msg }

type parser struct {
	lex   *Lexer
	tok   Token
	depth int
}

// maxDepth bounds the nesting of blocks, parentheses and operators so
// that the recursive parser, checker, interpreter and C++ generator cannot
// exhaust the stack (the TinyGo WASM build has a small fixed stack).
const maxDepth = 200

func (p *parser) enter() error {
	p.depth++
	if p.depth > maxDepth {
		return &Error{Pos: p.tok.Pos, Msg: "nesting is too deep (more than 200 levels of blocks, parentheses or operators)"}
	}
	return nil
}

func (p *parser) leave() { p.depth-- }

func newParser(unit, src string) *parser {
	p := &parser{lex: NewLexer(unit, src)}
	p.next()
	return p
}

func (p *parser) next() { p.tok = p.lex.Next() }

func describe(t Token) string {
	switch t.Kind {
	case EOF:
		return "end of input"
	case Illegal:
		r, size := utf8.DecodeRuneInString(t.Text)
		if r == utf8.RuneError && size <= 1 {
			return "invalid UTF-8 byte 0x" + strings.ToUpper(strconv.FormatUint(uint64(t.Text[0]), 16))
		}
		if r >= 0x20 && r < 0x7f {
			return `character "` + t.Text + `"`
		}
		hex := strings.ToUpper(strconv.FormatUint(uint64(r), 16))
		return "character U+" + strings.Repeat("0", max(0, 4-len(hex))) + hex
	default:
		return quote(t.Text)
	}
}

// quote wraps token text in double quotes. Tokens other than Illegal never
// contain quotes or control characters.
func quote(text string) string { return `"` + text + `"` }

func (p *parser) unexpected(want string) error {
	return &Error{Pos: p.tok.Pos, Msg: "unexpected " + describe(p.tok) + ", expected " + want}
}

func (p *parser) isOp(text string) bool { return p.tok.Kind == Op && p.tok.Text == text }

func (p *parser) expectOp(text string) error {
	if !p.isOp(text) {
		return p.unexpected(quote(text))
	}
	p.next()
	return nil
}

// binaryLevels lists binary operators from lowest to highest precedence
// (specification/syntax.ebnf). All are left-associative.
var binaryLevels = [][]string{
	{"||"},
	{"&&"},
	{"==", "!="},
	{"<", ">", "<=", ">="},
	{"+", "-"},
	{"*", "/", "%"},
}

func (p *parser) expr() (ast.Expr, error) { return p.binary(0) }

func (p *parser) binary(level int) (ast.Expr, error) {
	if level == len(binaryLevels) {
		return p.unary()
	}
	x, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	// A chain such as 1 + 1 + 1 builds a left-deep tree, so each operator
	// counts as one level of nesting.
	chain := 0
	for {
		op, ok := p.matchOp(binaryLevels[level])
		if !ok {
			p.depth -= chain
			return x, nil
		}
		if err := p.enter(); err != nil {
			return nil, err
		}
		chain++
		p.next()
		y, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		x = &ast.Binary{Pos: op.Pos, Op: op.Text, X: x, Y: y}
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
	if op, ok := p.matchOp([]string{"-", "+", "!"}); ok {
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.next()
		x, err := p.unary()
		p.leave()
		if err != nil {
			return nil, err
		}
		return &ast.Unary{Pos: op.Pos, Op: op.Text, X: x}, nil
	}
	return p.primary()
}

func (p *parser) primary() (ast.Expr, error) {
	t := p.tok
	switch {
	case t.Kind == Int:
		if len(t.Text) > 1 && t.Text[0] == '0' {
			return nil, &Error{Pos: t.Pos, Msg: "integer literal " + t.Text + " has a leading zero"}
		}
		p.next()
		return &ast.IntLit{Pos: t.Pos, Digits: t.Text}, nil
	case t.Kind == KwTrue || t.Kind == KwFalse:
		p.next()
		return &ast.BoolLit{Pos: t.Pos, Value: t.Kind == KwTrue}, nil
	case t.Kind == Ident:
		p.next()
		if p.isOp("(") {
			if t.Text == "print" {
				return nil, &Error{Pos: t.Pos, Msg: "print(...) cannot be used as a value"}
			}
			return p.callArgs(t)
		}
		return &ast.Ident{Pos: t.Pos, Name: t.Text}, nil
	case p.isOp("("):
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.next()
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expectOp(")"); err != nil {
			return nil, err
		}
		p.leave()
		return x, nil
	}
	return nil, p.unexpected("an expression")
}
