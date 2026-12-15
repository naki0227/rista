package syntax

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// typeName reads a type: Int, Bool, String, Float, Heap[T], Set[K] or
// Map[K]V (ADR 0015) or []T for an array of T.
func (p *parser) typeName() (ast.Type, error) { return p.typeIn(false) }

// typeIn reads a type; inMap is set for the value type of a map, which
// cannot be a map in this stage. The parser then never goes deeper than one
// map, however long the input is.
func (p *parser) typeIn(inMap bool) (ast.Type, error) {
	dims := 0
	for p.isOp("[") {
		p.next()
		if err := p.expectOp("]"); err != nil {
			return ast.Invalid, err
		}
		dims++
		if dims > maxArrayDims {
			return ast.Invalid, &Error{Pos: p.tok.Pos, Msg: "too many array dimensions (more than 8)"}
		}
	}
	if p.tok.Kind == Ident {
		t, err := p.namedType()
		for ; err == nil && dims > 0; dims-- {
			t = ast.ArrayOf(t)
		}
		return t, err
	}
	if p.tok.Kind != TypeName {
		return ast.Invalid, p.unexpected("type Int, Float, Bool, String, Heap[T], Set[K], Map[K]V, []T or a STRUCT or CLASS name")
	}
	var t ast.Type
	var err error
	switch name := p.typeWord(); name {
	case "Heap", "Set":
		t, err = p.containerType(name)
	case "Map":
		if inMap {
			return ast.Invalid, &Error{Pos: p.tok.Pos, Msg: "a map value cannot be a map yet"}
		}
		t, err = p.mapType()
	default:
		t = scalarType(name)
		p.next()
	}
	if err != nil {
		return ast.Invalid, err
	}
	for ; dims > 0; dims-- {
		t = ast.ArrayOf(t)
	}
	return t, nil
}

// mapType reads Map[K]V from the word Map on: the key type as a set reads
// it, then the value type.
func (p *parser) mapType() (ast.Type, error) {
	at := p.tok.Pos // the word Map, where a full table is reported
	s, err := p.containerType("Map")
	if err != nil {
		return ast.Invalid, err
	}
	if p.tok.Kind != TypeName && !p.isOp("[") && !p.isTypeName() {
		return ast.Invalid, &Error{Pos: p.tok.Pos, Msg: "Map needs a value type: Map[K]V"}
	}
	v, err := p.typeIn(true)
	if err != nil {
		return ast.Invalid, err
	}
	t := p.table.MapOf(s.SetElem(), v)
	if t == ast.Invalid { // the program's table of maps of records is full
		return t, &Error{Pos: at, Msg: tooManyKeyedMaps}
	}
	return t, nil
}

// typeWord returns the Latin name of the current token, a type name in the
// pack being read; the parser and its diagnostics work with these names.
func (p *parser) typeWord() string {
	m, _ := p.lex.pack.Lookup(p.tok.Text)
	return lexicon.Latin().Form(m)
}

func scalarType(name string) ast.Type {
	switch name {
	case "Bool":
		return ast.Bool
	case "String":
		return ast.String
	case "Float":
		return ast.Float
	}
	return ast.Int
}

// containerType reads Heap[T] or Set[K] from the word Heap or Set on, or
// the [K] of Map[K]V, which it returns as Set[K]. T is read as one word,
// not as a type, so Heap[Heap[...]] stops at once however deep it goes. The
// diagnostics are constants, which keep the WASM build smaller than putting
// them together.
func (p *parser) containerType(name string) (ast.Type, error) {
	of := ast.HeapOf
	open, which, bad := `"[": write the element type, as in Heap[Int]`, "the element type of Heap: Int, Float, String or a STRUCT",
		"the element type of Heap must be Int, Float, String or a STRUCT, not "
	if name == "Set" {
		of = ast.SetOf
		open, which, bad = `"[": write the key type, as in Set[Int]`, "the key type of Set: Int, Float, String or a STRUCT",
			"the key type of Set must be Int, Float, String or a STRUCT, not "
	}
	if name == "Map" {
		of = ast.SetOf
		open, which, bad = `"[": write the key type, as in Map[Int]Int`, "the key type of Map: Int, Float, String or a STRUCT",
			"the key type of Map must be Int, Float, String or a STRUCT, not "
	}
	p.next() // Heap, Set or Map
	if !p.isOp("[") {
		return ast.Invalid, p.unexpected(open)
	}
	p.next()
	t := ast.Invalid
	got := "an array"
	switch {
	case p.tok.Kind == TypeName && p.typeWord() == "Heap":
		got = "a Heap"
	case p.tok.Kind == TypeName && p.typeWord() == "Set":
		got = "a Set"
	case p.tok.Kind == TypeName && p.typeWord() == "Map":
		got = "a Map"
	case p.isRecordName(): // ordered by its fields (ADR 0015, stage 3)
		t = of(p.records[p.tok.Text])
		if t == ast.Invalid {
			return t, &Error{Pos: p.tok.Pos, Msg: tooManyStructs}
		}
	case p.isClassName(): // an object has no order (ADR 0024, 3)
		got = "a CLASS"
		if p.classes[p.tok.Text].IsInterface() {
			got = "an INTERFACE"
		}
	case p.tok.Kind == TypeName:
		got = p.typeWord()
		t = of(scalarType(got)) // Invalid for Bool
	case p.tok.Kind == Ident: // not a STRUCT that is declared
		_, err := p.namedType()
		return ast.Invalid, err
	case !p.isOp("["):
		return ast.Invalid, p.unexpected(which)
	}
	if t == ast.Invalid {
		return ast.Invalid, &Error{Pos: p.tok.Pos, Msg: bad + got}
	}
	p.next()
	if err := p.expectOp("]"); err != nil {
		return ast.Invalid, err
	}
	return t, nil
}

// maxArrayDims bounds []...[]T; deeper arrays have no use in practice.
const maxArrayDims = 8

// funcDecl reads `FUNC name(p T ᛫ q U) [T] { ... }`.
func (p *parser) funcDecl() (*ast.FuncDecl, error) {
	if p.depth > 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "FUNC is only allowed at the top level, not inside a block"}
	}
	d, err := p.funcHead()
	if err != nil {
		return nil, err
	}
	body, err := p.block()
	if err != nil {
		return nil, err
	}
	d.Body = body
	return d, nil
}

// funcHead reads `FUNC name(p T ᛫ ...) [R]`, the head of a function or
// a method, or a method of an INTERFACE (iface.go), which has no body.
func (p *parser) funcHead() (*ast.FuncDecl, error) {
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
	if p.tok.Kind == TypeName || p.isOp("[") || p.isTypeName() {
		t, err := p.typeName()
		if err != nil {
			return nil, err
		}
		d.Result = t
	}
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
