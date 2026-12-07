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

// Parse reads a whole linear program: statements separated by ᛬, with an
// optional ᛬ after the last one.
func Parse(src string) (*ast.Program, error) {
	p := newParser("", src)
	if p.tok.Kind == EOF {
		return nil, &Error{Pos: p.tok.Pos, Msg: "empty input: expected a statement such as print(7 - 3)"}
	}
	prog := &ast.Program{}
	for {
		s, err := p.stmt()
		if err != nil {
			return nil, err
		}
		prog.Stmts = append(prog.Stmts, s)
		if p.tok.Kind == StmtEnd {
			p.next()
		} else if p.tok.Kind != EOF {
			return nil, p.unexpected("᛬ or end of input")
		}
		if p.tok.Kind == EOF {
			return prog, nil
		}
	}
}

// ParseStmt reads exactly one statement (an optional trailing ᛬ is allowed).
// unit names the fragment in positions, e.g. a magic-circle segment ID.
func ParseStmt(unit, src string) (ast.Stmt, error) {
	p := newParser(unit, src)
	if p.tok.Kind == EOF {
		return nil, &Error{Pos: p.tok.Pos, Msg: "empty segment: expected a statement"}
	}
	s, err := p.stmt()
	if err != nil {
		return nil, err
	}
	if p.tok.Kind == StmtEnd {
		p.next()
	}
	if p.tok.Kind != EOF {
		return nil, p.unexpected("end of segment")
	}
	return s, nil
}

type parser struct {
	lex *Lexer
	tok Token
}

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

func (p *parser) stmt() (ast.Stmt, error) {
	start := p.tok
	switch {
	case start.Kind == KwVar:
		p.next()
		if p.tok.Kind != Ident {
			return nil, p.unexpected("identifier")
		}
		name := p.tok
		p.next()
		if p.tok.Kind != TypeName {
			return nil, p.unexpected("type Int or Bool")
		}
		typ := ast.Int
		if p.tok.Text == "Bool" {
			typ = ast.Bool
		}
		p.next()
		decl := &ast.VarDecl{Pos: start.Pos, Name: name.Text, NamePos: name.Pos, Type: typ}
		if p.isOp("=") {
			p.next()
			init, err := p.expr()
			if err != nil {
				return nil, err
			}
			decl.Init = init
		}
		return decl, nil
	case start.Kind == Ident:
		p.next()
		switch {
		case start.Text == "print" && p.isOp("("):
			p.next()
			value, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.expectOp(")"); err != nil {
				return nil, err
			}
			return &ast.Print{Pos: start.Pos, Value: value}, nil
		case p.isOp(":="):
			p.next()
			init, err := p.expr()
			if err != nil {
				return nil, err
			}
			return &ast.VarDecl{Pos: start.Pos, Name: start.Text, NamePos: start.Pos, Init: init, Inferred: true}, nil
		case p.isOp("="):
			p.next()
			value, err := p.expr()
			if err != nil {
				return nil, err
			}
			return &ast.Assign{Pos: start.Pos, Name: start.Text, Value: value}, nil
		}
		return nil, p.unexpected(`":=", "=" or "("`)
	}
	return nil, p.unexpected("a statement (VAR, assignment or print)")
}

// binaryLevels lists binary operators from lowest to highest precedence
// (specification/syntax.ebnf). All are left-associative.
var binaryLevels = [][]string{
	{"||"},
	{"&&"},
	{"==", "!="},
	{"<", ">", "<=", ">="},
	{"+", "-"},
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
	for {
		op, ok := p.matchOp(binaryLevels[level])
		if !ok {
			return x, nil
		}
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
		p.next()
		x, err := p.unary()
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
			return nil, &Error{Pos: t.Pos, Msg: t.Text + "(...) cannot be used as a value"}
		}
		return &ast.Ident{Pos: t.Pos, Name: t.Text}, nil
	case p.isOp("("):
		p.next()
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		if err := p.expectOp(")"); err != nil {
			return nil, err
		}
		return x, nil
	}
	return nil, p.unexpected("an expression")
}
