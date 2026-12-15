package syntax

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// structDecl reads `STRUCT Name { f T ᛬ g U }` (ADR 0015, 4). A record is
// declared at the top level before it is used, so a field cannot have the
// type of its own record, and the parser knows every type name it reads.
func (p *parser) structDecl() (*ast.StructDecl, error) {
	if p.depth > 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "STRUCT is only allowed at the top level, not inside a block"}
	}
	d := &ast.StructDecl{Pos: p.tok.Pos}
	p.next()
	if p.tok.Kind != Ident {
		return nil, p.unexpected("record name")
	}
	d.Name, d.NamePos = p.tok.Text, p.tok.Pos
	if t, isClass := p.classes[d.Name]; isClass {
		kind := "a CLASS"
		if t.IsInterface() {
			kind = "an INTERFACE"
		}
		return nil, &Error{Pos: d.NamePos, Msg: d.Name + " is already declared as " + kind}
	}
	if _, dup := p.records[d.Name]; dup {
		return nil, &Error{Pos: d.NamePos, Msg: "STRUCT " + d.Name + " is already declared"}
	}
	p.next()
	if !p.isOp("{") {
		return nil, p.unexpected(`"{"`)
	}
	p.next()
	var fields []ast.Field
	for !p.isOp("}") {
		if p.tok.Kind != Ident {
			return nil, p.unexpected(`field name or "}"`)
		}
		f := ast.FieldDecl{Name: p.tok.Text, NamePos: p.tok.Pos}
		for _, g := range d.Fields {
			if g.Name == f.Name {
				return nil, &Error{Pos: f.NamePos, Msg: "duplicate field " + f.Name}
			}
		}
		p.next()
		at := p.tok.Pos
		if p.tok.Kind == Ident && p.tok.Text == d.Name {
			return nil, &Error{Pos: at, Msg: "a field cannot have the type of its own STRUCT " + d.Name}
		}
		t, err := p.typeName()
		if err != nil {
			return nil, err
		}
		if b := objectIn(t, p.table); b.IsObject() {
			kind := "a CLASS"
			if b.IsInterface() {
				kind = "an INTERFACE"
			}
			return nil, &Error{Pos: at, Msg: "a STRUCT cannot hold " + t.Name(p.table) + ": " + kind + " is a reference, and a STRUCT holds plain data only (ADR 0024)"}
		}
		if !ast.FieldAllowed(t) {
			return nil, &Error{Pos: at, Msg: "a field cannot be " + t.Name(p.table) + ": a STRUCT holds Int, Bool, String, Float and other STRUCTs only"}
		}
		f.Type = t
		d.Fields = append(d.Fields, f)
		fields = append(fields, ast.Field{Name: f.Name, Type: t})
		if p.tok.Kind == StmtEnd {
			p.next()
		} else if !p.isOp("}") {
			return nil, p.unexpected(`᛬ or "}"`)
		}
	}
	if len(d.Fields) == 0 {
		return nil, &Error{Pos: p.tok.Pos, Msg: "STRUCT " + d.Name + " needs at least one field"}
	}
	p.next() // "}"
	d.Type = p.table.RecordOf(d.Name, fields)
	if d.Type == ast.Invalid {
		return nil, &Error{Pos: d.NamePos, Msg: tooManyStructs}
	}
	p.records[d.Name] = d.Type
	return d, nil
}

// isRecordName reports whether the current token names a declared record.
func (p *parser) isRecordName() bool {
	_, ok := p.records[p.tok.Text]
	return p.tok.Kind == Ident && ok
}

// tooManyStructs and tooManyKeyedMaps are the diagnostics when the
// program's table of records or of the pairs of maps keyed by a record
// (ast.Table) is full.
var (
	tooManyStructs   = "too many STRUCTs in one program (at most " + strconv.Itoa(ast.MaxRecords) + ")"
	tooManyKeyedMaps = "too many different Map types keyed by a STRUCT in one program (at most " + strconv.Itoa(ast.MaxRecords) + ")"
)
