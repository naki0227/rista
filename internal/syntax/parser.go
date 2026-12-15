package syntax

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// Error is a diagnostic at a source position.
type Error struct {
	Pos ast.Pos
	Msg string
}

func (e *Error) Error() string { return e.Pos.String() + ": " + e.Msg }

type parser struct {
	lex      *Lexer
	tok      Token
	depth    int                 // enclosing blocks, parentheses and unary operators
	heights  map[ast.Expr]int    // height of each parsed expression; 0 if absent
	records  map[string]ast.Type // the STRUCTs declared so far (structs.go)
	classes  map[string]ast.Type // every CLASS of the source (class.go)
	table    *ast.Table          // the program's classes, records and keyed maps (ast.Program.Table)
	declared map[string]bool     // the CLASSes declared so far
	over     map[string]Kind     // CLASSes and INTERFACEs past their limits, with KwClass or KwInterface (class.go)
}

// maxDepth bounds the nesting of blocks, parentheses and operators so
// that the recursive parser, checker and compilers cannot exhaust the stack
// (the TinyGo WASM build has a small fixed stack).
//
// The parser's own recursion is bounded by depth (enter). A chain of binary
// operators is parsed by a loop but builds a deep tree, so the tree itself
// is measured: every expression has a height (a binary operator, unary
// operator or pair of parentheses is one more than its tallest operand), and
// depth plus the height of any expression must stay within maxDepth. Chains
// at different precedence levels and parenthesised operands therefore add
// up, while sibling operands do not.
const maxDepth = 200

const tooDeep = "nesting is too deep (more than 200 levels of blocks, parentheses or operators)"

func (p *parser) enter() error {
	p.depth++
	if p.depth > maxDepth {
		return &Error{Pos: p.tok.Pos, Msg: tooDeep}
	}
	return nil
}

// grow records that e is one level above its tallest operand and checks
// the limit at pos.
func (p *parser) grow(e ast.Expr, pos ast.Pos, operands ...ast.Expr) error {
	h := 0
	for _, x := range operands {
		h = max(h, p.heights[x])
	}
	h++
	if p.depth+h > maxDepth {
		return &Error{Pos: pos, Msg: tooDeep}
	}
	p.heights[e] = h
	return nil
}

func (p *parser) leave() { p.depth-- }

func newParser(unit, src string, pack *lexicon.Pack) *parser {
	return newParserWith(unit, src, pack, nil)
}

// Scope is what the fragments of one program share when each is parsed on
// its own, as a magic circle parses each segment and rectangle: the
// program's table (ast.Program.Table), so that every fragment numbers its
// records and keyed maps alike, and the STRUCTs declared so far, by name.
type Scope struct {
	Table   *ast.Table
	Records map[string]ast.Type
}

// NewScope returns an empty Scope.
func NewScope() *Scope { return &Scope{Table: &ast.Table{}, Records: map[string]ast.Type{}} }

// newParserWith starts a parser for a fragment of the program of sc, or
// of a program of its own if sc is nil. It knows the STRUCTs of sc and adds
// to its table; the caller adds a STRUCT the fragment declares to
// sc.Records.
func newParserWith(unit, src string, pack *lexicon.Pack, sc *Scope) *parser {
	tb := &ast.Table{}
	if sc != nil && sc.Table != nil {
		tb = sc.Table
	}
	p := &parser{lex: NewLexerIn(unit, src, pack), heights: map[ast.Expr]int{}, records: map[string]ast.Type{},
		classes: map[string]ast.Type{}, declared: map[string]bool{}, table: tb}
	if sc != nil {
		for name, t := range sc.Records {
			p.records[name] = t
		}
	}
	p.findClasses(unit, src, pack)
	p.next()
	return p
}

func (p *parser) next() { p.tok = p.lex.Next() }

func describe(t Token) string {
	switch t.Kind {
	case EOF:
		return "end of input"
	case String:
		return "string literal"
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
	if p.tok.Kind == BadToken {
		return &Error{Pos: p.tok.Pos, Msg: p.tok.Text}
	}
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

// postfix reads an operand followed by any number of indexes `[i]`,
// fields `.f` and method calls `.m(args)`.
func (p *parser) postfix() (ast.Expr, error) {
	x, err := p.primary()
	if err != nil {
		return nil, err
	}
	return p.indexes(x)
}

// indexes reads `[i]` and `.f` suffixes after x. Each index is one level
// above both the indexed value and the index, and each field one above
// the record.
func (p *parser) indexes(x ast.Expr) (ast.Expr, error) {
	for p.isOp("[") || p.isOp(".") {
		if p.isOp(".") {
			dot := p.tok
			switch x.(type) {
			case *ast.IntLit, *ast.FloatLit:
				return nil, &Error{Pos: dot.Pos, Msg: "a number has no fields; write a fraction with digits on both sides of the point, as in 1.0 or 0.5"}
			}
			p.next()
			if p.tok.Kind != Ident {
				return nil, p.unexpected("field name")
			}
			name := p.tok
			p.next()
			if p.isOp("(") { // x.m(args), a method call (ADR 0024, 段階 2)
				m, err := p.methodArgs(dot, x, name)
				if err != nil {
					return nil, err
				}
				x = m
				continue
			}
			e := &ast.Selector{Pos: dot.Pos, X: x, Name: name.Text}
			if err := p.grow(e, dot.Pos, x); err != nil {
				return nil, err
			}
			x = e
			continue
		}
		lb := p.tok
		if err := p.enter(); err != nil {
			return nil, err
		}
		p.next()
		i, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expectOp("]"); err != nil {
			return nil, err
		}
		p.leave()
		e := &ast.Index{Pos: lb.Pos, X: x, Index: i}
		if err := p.grow(e, lb.Pos, x, i); err != nil {
			return nil, err
		}
		x = e
	}
	return x, nil
}

// arrayLit reads `[a ᛫ b ...]`; an empty literal has no element type.
func (p *parser) arrayLit() (ast.Expr, error) {
	lit := &ast.ArrayLit{Pos: p.tok.Pos}
	if err := p.enter(); err != nil {
		return nil, err
	}
	p.next() // "["
	if p.isOp("]") {
		return nil, &Error{Pos: lit.Pos, Msg: "empty array literal: declare an empty array with VAR name []T"}
	}
	for !p.isOp("]") {
		if len(lit.Elems) > 0 {
			if p.tok.Kind != ItemSep {
				return nil, p.unexpected(`᛫ or "]"`)
			}
			p.next()
		}
		e, err := p.expr()
		if err != nil {
			return nil, err
		}
		lit.Elems = append(lit.Elems, e)
	}
	p.leave()
	p.next() // "]"
	return lit, p.grow(lit, lit.Pos, lit.Elems...)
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
	case t.Kind == Float:
		if len(t.Text) > 1 && t.Text[0] == '0' && isDigit(t.Text[1]) {
			return nil, &Error{Pos: t.Pos, Msg: "float literal " + t.Text + " has a leading zero"}
		}
		p.next()
		return &ast.FloatLit{Pos: t.Pos, Text: t.Text}, nil
	case t.Kind == String:
		p.next()
		return &ast.StringLit{Pos: t.Pos, Value: t.Text}, nil
	case t.Kind == KwTrue || t.Kind == KwFalse:
		p.next()
		return &ast.BoolLit{Pos: t.Pos, Value: t.Kind == KwTrue}, nil
	case t.Kind == KwNil:
		p.next()
		return &ast.NilLit{Pos: t.Pos}, nil
	case t.Kind == KwSelf:
		p.next()
		return &ast.SelfExpr{Pos: t.Pos}, nil
	case t.Kind == Ident:
		p.next()
		if p.isOp("(") {
			if t.Text == "print" {
				return nil, &Error{Pos: t.Pos, Msg: "print(...) cannot be used as a value"}
			}
			return p.callArgs(t)
		}
		return &ast.Ident{Pos: t.Pos, Name: t.Text}, nil
	case p.isOp("["):
		return p.arrayLit()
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
		// Parentheses leave no node; count them on the expression inside.
		p.heights[x] = p.heights[x] + 1
		return x, nil
	}
	if p.isOp(".") {
		return nil, &Error{Pos: t.Pos, Msg: "unexpected \".\", expected an expression; write a fraction with digits on both sides of the point, as in 0.5"}
	}
	return nil, p.unexpected("an expression")
}
