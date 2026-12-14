package syntax

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// findClasses numbers every CLASS and every INTERFACE (段階 4; apart from
// the classes) at the top level of src 1, 2, ... before
// the parser reads it (ADR 0024, 段階 1): a class may name itself and
// classes declared after it in its fields, and a variable may have a class
// type before the class is declared. Unlike a STRUCT, a class needs no
// declaration before it is used. The numbers and names belong to this
// program alone (ast.Table.Classes; ast/object.go). Errors (a name
// declared twice, more than ast.MaxClasses classes) are reported where
// the declaration is parsed; a name past the limit is kept in over, so
// that a use before its CLASS is reported as one class too many rather
// than as an undefined type.
func (p *parser) findClasses(unit, src string, pk *lexicon.Pack) {
	l := NewLexerIn(unit, src, pk)
	depth := 0
	for t := l.Next(); t.Kind != EOF; t = l.Next() {
		switch {
		case t.Kind == Op && t.Text == "{":
			depth++
		case t.Kind == Op && t.Text == "}":
			depth--
		case (t.Kind == KwClass || t.Kind == KwInterface) && depth == 0:
			n := l.Next()
			if _, dup := p.classes[n.Text]; n.Kind != Ident || dup {
				break
			}
			tb := p.table
			if t.Kind == KwInterface && len(tb.Interfaces) < ast.MaxInterfaces { // iface.go
				tb.Interfaces = append(tb.Interfaces, n.Text)
				p.classes[n.Text] = ast.InterfaceType(len(tb.Interfaces))
			} else if t.Kind == KwClass && len(tb.Classes) < ast.MaxClasses {
				tb.Classes = append(tb.Classes, n.Text)
				p.classes[n.Text] = ast.ClassType(len(tb.Classes))
			} else {
				if p.over == nil {
					p.over = map[string]Kind{}
				}
				p.over[n.Text] = t.Kind
			}
		}
	}
}

// classDecl reads `CLASS Name { f T ᛬ g U ᛬ FUNC m() R { ... } }`: the
// fields of a class, in the order that Name(...) takes their values, then
// its methods (段階 2). A method name is unique in its class and is not
// the name of a field.
func (p *parser) classDecl() (*ast.ClassDecl, error) {
	if p.depth > 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "CLASS is only allowed at the top level, not inside a block"}
	}
	d := &ast.ClassDecl{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind != Ident {
		return nil, p.unexpected("class name")
	}
	d.Name, d.NamePos = p.tok.Text, p.tok.Pos
	if err := p.declareObject(d.Name, d.NamePos); err != nil {
		return nil, err
	}
	d.Type = p.classes[d.Name]
	if !d.Type.IsClass() {
		return nil, tooMany(d.NamePos, KwClass)
	}
	p.declared[d.Name] = true
	p.next()
	if !p.isOp("{") {
		return nil, p.unexpected(`"{"`)
	}
	p.next()
	for !p.isOp("}") {
		if p.tok.Kind == KwFunc {
			m, err := p.method(d)
			if err != nil {
				return nil, err
			}
			d.Methods = append(d.Methods, m)
			continue
		}
		if p.tok.Kind != Ident {
			return nil, p.unexpected(`field name, FUNC or "}"`)
		}
		if len(d.Methods) > 0 {
			return nil, &Error{Pos: p.tok.Pos, Msg: "the fields of a CLASS come before its methods"}
		}
		f := ast.FieldDecl{Name: p.tok.Text, NamePos: p.tok.Pos}
		if d.Field(f.Name) >= 0 {
			return nil, &Error{Pos: f.NamePos, Msg: "duplicate field " + f.Name}
		}
		p.next()
		t, err := p.typeName()
		if err != nil {
			return nil, err
		}
		f.Type = t
		d.Fields = append(d.Fields, f)
		if p.tok.Kind == StmtEnd {
			p.next()
		} else if !p.isOp("}") {
			return nil, p.unexpected(`᛬ or "}"`)
		}
	}
	p.next() // "}"
	return d, nil
}

// method reads a method of the class d being read, and the ᛬ that may
// follow it.
func (p *parser) method(d *ast.ClassDecl) (*ast.FuncDecl, error) {
	m, err := p.funcDecl()
	if err != nil {
		return nil, err
	}
	if d.Field(m.Name) >= 0 {
		return nil, &Error{Pos: m.NamePos, Msg: d.Name + " has a field " + m.Name + "; a method cannot have the name of a field"}
	}
	if d.Method(m.Name) != nil {
		return nil, &Error{Pos: m.NamePos, Msg: "duplicate method " + m.Name + " in " + d.Name}
	}
	if p.tok.Kind == StmtEnd {
		p.next()
	}
	return m, nil
}

// methodArgs reads `(a ᛫ b)` after x.name, a method call whose "." is dot.
func (p *parser) methodArgs(dot Token, x ast.Expr, name Token) (*ast.MethodCall, error) {
	call, err := p.callArgs(name)
	if err != nil {
		return nil, err
	}
	m := &ast.MethodCall{Pos: dot.Pos, X: x, Name: name.Text, Args: call.Args}
	return m, p.grow(m, dot.Pos, append([]ast.Expr{x}, call.Args...)...)
}

// selfStmt reads a statement that starts with SELF: SELF.f... = v, or a
// method call SELF.m(...). SELF itself is never assigned.
func (p *parser) selfStmt() (ast.Stmt, error) {
	self := &ast.SelfExpr{Pos: p.tok.Pos}
	p.next()
	if p.isOp("=") || p.isOp(":=") {
		return nil, &Error{Pos: self.Pos, Msg: "cannot assign to SELF: it is the object the method was called on"}
	}
	if !p.isOp(".") && !p.isOp("[") {
		return nil, p.unexpected(`"." after SELF`)
	}
	return p.assignTo(self)
}

// namedType reads the name of a declared STRUCT or of a CLASS or an
// INTERFACE of the program as a type.
func (p *parser) namedType() (ast.Type, error) {
	t, ok := p.records[p.tok.Text]
	if !ok {
		t, ok = p.classes[p.tok.Text]
	}
	if k := p.over[p.tok.Text]; !ok && k != 0 {
		return ast.Invalid, tooMany(p.tok.Pos, k)
	}
	if !ok {
		return ast.Invalid, &Error{Pos: p.tok.Pos, Msg: "undefined type " + p.tok.Text + " (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"}
	}
	p.next()
	return t, nil
}

// isTypeName reports whether the current token names a declared STRUCT or
// a CLASS of the program.
func (p *parser) isTypeName() bool {
	if p.tok.Kind != Ident {
		return false
	}
	_, ok := p.classes[p.tok.Text]
	return ok || p.isRecordName()
}

// isClassName reports whether the current token names a CLASS or an
// INTERFACE.
func (p *parser) isClassName() bool {
	_, ok := p.classes[p.tok.Text]
	return p.tok.Kind == Ident && ok
}

// tooMany is the diagnostic of a CLASS (k is KwClass) or an INTERFACE past
// the limit of one program.
func tooMany(pos ast.Pos, k Kind) error {
	what := "CLASSes"
	if k == KwInterface {
		what = "INTERFACEs" // as many as classes (ast.MaxInterfaces)
	}
	return &Error{Pos: pos, Msg: "too many " + what + " in one program (at most " + strconv.Itoa(ast.MaxClasses) + ")"}
}

// declareObject rejects the name of a CLASS or an INTERFACE that a STRUCT,
// a CLASS or an INTERFACE already has.
func (p *parser) declareObject(name string, pos ast.Pos) error {
	kind := "CLASS"
	if _, dup := p.records[name]; dup {
		return &Error{Pos: pos, Msg: name + " is already declared as a STRUCT"}
	}
	if !p.declared[name] {
		return nil
	}
	if p.classes[name].IsInterface() { // the kind of the first declaration
		kind = "INTERFACE"
	} else {
		kind = "CLASS"
	}
	return &Error{Pos: pos, Msg: kind + " " + name + " is already declared"}
}
