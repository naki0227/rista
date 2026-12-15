package syntax

import "github.com/naki0227/rista/internal/ast"

// interfaceDecl reads `INTERFACE Name { FUNC m(p T) R ᛬ ... }` (ADR 0024,
// 段階 4): the signatures of its methods, each without a body. A method
// name is unique in the interface.
func (p *parser) interfaceDecl() (*ast.InterfaceDecl, error) {
	if p.depth > 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "INTERFACE is only allowed at the top level, not inside a block"}
	}
	d := &ast.InterfaceDecl{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind != Ident {
		return nil, p.unexpected("interface name")
	}
	d.Name, d.NamePos = p.tok.Text, p.tok.Pos
	if err := p.declareObject(d.Name, d.NamePos); err != nil {
		return nil, err
	}
	d.Type = p.classes[d.Name]
	if !d.Type.IsInterface() {
		return nil, tooMany(d.NamePos, KwInterface)
	}
	p.declared[d.Name] = true
	p.next()
	if !p.isOp("{") {
		return nil, p.unexpected(`"{"`)
	}
	p.next()
	for !p.isOp("}") {
		if p.tok.Kind != KwFunc {
			return nil, p.unexpected(`FUNC or "}"`)
		}
		m, err := p.funcHead()
		if err != nil {
			return nil, err
		}
		if p.isOp("{") {
			return nil, &Error{Pos: p.tok.Pos, Msg: "a method of an INTERFACE has no body: write only FUNC " + m.Name + "(...) and give the body in a CLASS"}
		}
		if dup, _ := d.Method(m.Name); dup != nil {
			return nil, &Error{Pos: m.NamePos, Msg: "duplicate method " + m.Name + " in " + d.Name}
		}
		d.Methods = append(d.Methods, m)
		if p.tok.Kind == StmtEnd {
			p.next()
		} else if !p.isOp("}") {
			return nil, p.unexpected(`᛬ or "}"`)
		}
	}
	p.next() // "}"
	return d, nil
}

// objectIn returns the class or interface that a value of t holds itself
// (t, the element of an array, the value of a map), or Invalid.
func objectIn(t ast.Type, tb *ast.Table) ast.Type {
	b := t.Base()
	if b.IsMap() {
		b = b.MapVal(tb).Base()
	}
	if b.IsObject() {
		return b
	}
	return ast.Invalid
}
