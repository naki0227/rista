package syntax

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// Parse reads a whole linear program. A simple statement is followed by ᛬
// unless it is the last one in its block or program; a statement that ends
// with a block (IF, FOR, { }) needs no ᛬ after it.
func Parse(src string) (*ast.Program, error) { return ParseIn(src, lexicon.Latin()) }

// ParseIn reads a whole linear program written in pack pk.
func ParseIn(src string, pk *lexicon.Pack) (*ast.Program, error) {
	p := newParser("", src, pk)
	if p.tok.Kind == EOF {
		return nil, &Error{Pos: p.tok.Pos, Msg: "empty input: expected a statement such as print(7 - 3)"}
	}
	stmts, err := p.stmtList(false)
	if err != nil {
		return nil, err
	}
	return &ast.Program{Stmts: stmts, Table: p.table}, nil
}

// ParseStmt reads exactly one statement (an optional trailing ᛬ is allowed).
// unit names the fragment in positions, e.g. a magic-circle segment ID.
func ParseStmt(unit, src string) (ast.Stmt, error) {
	return ParseStmtIn(unit, src, lexicon.Latin())
}

// ParseStmtIn is ParseStmt for a statement written in pack pk.
func ParseStmtIn(unit, src string, pk *lexicon.Pack) (ast.Stmt, error) {
	return ParseStmtWith(unit, src, pk, nil)
}

// ParseStmtWith is ParseStmtIn for a statement that is a fragment of
// the program of sc: it may use the STRUCTs declared before it in other
// fragments, and adds to the table of sc.
func ParseStmtWith(unit, src string, pk *lexicon.Pack, sc *Scope) (ast.Stmt, error) {
	p := newParserWith(unit, src, pk, sc)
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

// endsWithBlock reports whether s ends with "}", so it needs no ᛬ after it.
func endsWithBlock(s ast.Stmt) bool {
	switch s.(type) {
	case *ast.Block, *ast.If, *ast.For, *ast.FuncDecl, *ast.StructDecl, *ast.ClassDecl, *ast.InterfaceDecl:
		return true
	}
	return false
}

// stmtList reads statements up to the end of input, or up to "}" (not
// consumed) when inBlock is set.
func (p *parser) stmtList(inBlock bool) ([]ast.Stmt, error) {
	var stmts []ast.Stmt
	atEnd := func() bool {
		if inBlock {
			return p.isOp("}")
		}
		return p.tok.Kind == EOF
	}
	for !atEnd() {
		if inBlock && p.tok.Kind == EOF {
			return nil, p.unexpected(`"}"`)
		}
		s, err := p.stmt()
		if err != nil {
			return nil, err
		}
		stmts = append(stmts, s)
		switch {
		case p.tok.Kind == StmtEnd:
			p.next()
		case endsWithBlock(s) || atEnd():
		case inBlock:
			return nil, p.unexpected(`᛬ or "}"`)
		default:
			return nil, p.unexpected("᛬ or end of input")
		}
	}
	return stmts, nil
}

func (p *parser) block() (*ast.Block, error) {
	if !p.isOp("{") {
		return nil, p.unexpected(`"{"`)
	}
	b := &ast.Block{Pos: p.tok.Pos}
	if err := p.enter(); err != nil {
		return nil, err
	}
	p.next()
	stmts, err := p.stmtList(true)
	if err != nil {
		return nil, err
	}
	p.leave()
	b.Stmts = stmts
	p.next() // "}"
	return b, nil
}

func (p *parser) ifStmt() (*ast.If, error) {
	s := &ast.If{Pos: p.tok.Pos}
	p.next()
	cond, err := p.expr()
	if err != nil {
		return nil, err
	}
	s.Cond = cond
	if s.Then, err = p.block(); err != nil {
		return nil, err
	}
	if p.tok.Kind != KwElse {
		return s, nil
	}
	p.next()
	if p.tok.Kind == KwIf {
		// An ELSE IF chain nests each IF in the previous one's Else, so
		// each link is one level (check.MaxDepth counts it the same way).
		if err := p.enter(); err != nil {
			return nil, err
		}
		s.Else, err = p.ifStmt()
		p.leave()
	} else if p.isOp("{") {
		s.Else, err = p.block()
	} else {
		return nil, p.unexpected(`IF or "{"`)
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (p *parser) forStmt() (*ast.For, error) {
	s := &ast.For{Pos: p.tok.Pos}
	p.next()
	if !p.isOp("{") {
		cond, err := p.expr()
		if err != nil {
			return nil, err
		}
		s.Cond = cond
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	s.Body = body
	return s, nil
}

func (p *parser) stmt() (ast.Stmt, error) {
	start := p.tok
	switch {
	case p.isOp("{"):
		return p.block()
	case start.Kind == KwIf:
		return p.ifStmt()
	case start.Kind == KwFor:
		return p.forStmt()
	case start.Kind == KwBreak || start.Kind == KwContinue:
		p.next()
		return &ast.Branch{Pos: start.Pos, Continue: start.Kind == KwContinue}, nil
	case start.Kind == KwVar:
		return p.varDecl()
	case start.Kind == KwFunc:
		return p.funcDecl()
	case start.Kind == KwStruct:
		return p.structDecl()
	case start.Kind == KwClass:
		return p.classDecl()
	case start.Kind == KwInterface:
		return p.interfaceDecl()
	case start.Kind == KwReturn:
		return p.returnStmt()
	case start.Kind == KwSelf:
		return p.selfStmt()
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
		case p.isOp("("):
			call, err := p.callArgs(start)
			if err != nil {
				return nil, err
			}
			if p.isOp(".") { // f().x = v writes a field of the object f returns; f().m() calls a method of it
				return p.assignTo(call)
			}
			return &ast.CallStmt{Call: call}, nil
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
		case p.isOp("[") || p.isOp("."):
			return p.setIndex(start)
		}
		return nil, p.unexpected(`":=", "=", "[", "." or "("`)
	}
	return nil, p.unexpected("a statement (VAR, assignment, call, IF, FOR, RETURN, FUNC, STRUCT, CLASS or a block)")
}

// setIndex reads `name[i]... = value` or `name.f... = value` after the
// name, with any mix of indexes and fields.
func (p *parser) setIndex(name Token) (ast.Stmt, error) {
	return p.assignTo(&ast.Ident{Pos: name.Pos, Name: name.Text})
}

// assignTo reads the indexes and fields after root, then `= value`.
func (p *parser) assignTo(root ast.Expr) (ast.Stmt, error) {
	x, err := p.indexes(root)
	if err != nil {
		return nil, err
	}
	if m, ok := x.(*ast.MethodCall); ok && !p.isOp("=") { // a method call as a statement
		return &ast.MethodCallStmt{Call: m}, nil
	}
	if _, ok := x.(*ast.MethodCall); ok {
		return nil, &Error{Pos: p.tok.Pos, Msg: "cannot assign to the result of a method call"}
	}
	if err := p.expectOp("="); err != nil {
		return nil, err
	}
	value, err := p.expr()
	if err != nil {
		return nil, err
	}
	if f, ok := x.(*ast.Selector); ok {
		return &ast.SetField{Target: f, Value: value}, nil
	}
	return &ast.SetIndex{Target: x.(*ast.Index), Value: value}, nil
}

func (p *parser) varDecl() (ast.Stmt, error) {
	start := p.tok
	p.next()
	if p.tok.Kind != Ident {
		return nil, p.unexpected("identifier")
	}
	name := p.tok
	p.next()
	typ, err := p.typeName()
	if err != nil {
		return nil, err
	}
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
}
