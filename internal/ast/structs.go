package ast

// StructDecl is `STRUCT Name { f T ᛬ g U }` (ADR 0015, 4). It may appear
// only among the top-level statements, before the record is used. Type is
// the record type, which the parser makes (record.go).
type StructDecl struct {
	Pos     Pos
	Name    string
	NamePos Pos
	Fields  []FieldDecl
	Type    Type
}

// FieldDecl is one field of a StructDecl.
type FieldDecl struct {
	Name    string
	NamePos Pos
	Type    Type
}

// Selector is `X.Name`, a field of a record. Pos is the position of ".".
type Selector struct {
	Pos  Pos
	X    Expr
	Name string
}

// SetField is `Target = Value` where Target is a field of a record held in
// a variable, an element of an array or a value of a map, such as `p.x`,
// `ps[i].x` or `p.from.x`. A record is a value: the statement changes the
// record of that one variable or element.
type SetField struct {
	Target *Selector
	Value  Expr
}

func (s *StructDecl) StmtPos() Pos { return s.Pos }
func (s *SetField) StmtPos() Pos   { return s.Target.Pos }
func (*StructDecl) stmt()          {}
func (*SetField) stmt()            {}

func (e *Selector) ExprPos() Pos { return e.Pos }
func (*Selector) expr()          {}
