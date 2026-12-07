package syntax

import "github.com/naki0227/rista/internal/ast"

func (p *parser) typeName() (ast.Type, error) {
	if p.tok.Kind != TypeName {
		return ast.Invalid, p.unexpected("type Int, Bool or String")
	}
	t := ast.Int
	switch p.tok.Text {
	case "Bool":
		t = ast.Bool
	case "String":
		t = ast.String
	}
	p.next()
	return t, nil
}

// funcDecl reads `FUNC name(p T ᛫ q U) [T] { ... }`.
func (p *parser) funcDecl() (*ast.FuncDecl, error) {
	if p.depth > 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "FUNC is only allowed at the top level, not inside a block"}
	}
	d := &ast.FuncDecl{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind != Ident {
		return nil, p.unexpected("function name")
	}
	d.Name, d.NamePos = p.tok.Text, p.tok.Pos
	p.next()
	if err := p.expectOp("("); err != nil {
		return nil, err
	}
	for !p.isOp(")") {
		if len(d.Params) > 0 {
			if p.tok.Kind != ItemSep {
				return nil, p.unexpected(`᛫ or ")"`)
			}
			p.next()
		}
		if p.tok.Kind != Ident {
			return nil, p.unexpected("parameter name")
		}
		param := ast.Param{Name: p.tok.Text, NamePos: p.tok.Pos}
		p.next()
		t, err := p.typeName()
		if err != nil {
			return nil, err
		}
		param.Type = t
		d.Params = append(d.Params, param)
	}
	p.next() // ")"
	if p.tok.Kind == TypeName {
		t, _ := p.typeName()
		d.Result = t
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	d.Body = body
	return d, nil
}

// returnStmt reads `RETURN [expr]`. The value is absent when the next token
// ends the statement.
func (p *parser) returnStmt() (*ast.Return, error) {
	r := &ast.Return{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind == StmtEnd || p.tok.Kind == EOF || p.isOp("}") {
		return r, nil
	}
	v, err := p.expr()
	if err != nil {
		return nil, err
	}
	r.Value = v
	return r, nil
}

// callArgs reads `(a ᛫ b)` after a function name.
func (p *parser) callArgs(name Token) (*ast.Call, error) {
	call := &ast.Call{Pos: name.Pos, Name: name.Text}
	if err := p.enter(); err != nil {
		return nil, err
	}
	p.next() // "("
	for !p.isOp(")") {
		if len(call.Args) > 0 {
			if p.tok.Kind != ItemSep {
				return nil, p.unexpected(`᛫ or ")"`)
			}
			p.next()
		}
		arg, err := p.expr()
		if err != nil {
			return nil, err
		}
		call.Args = append(call.Args, arg)
	}
	p.leave()
	p.next() // ")"
	return call, p.grow(call, name.Pos, call.Args...)
}
