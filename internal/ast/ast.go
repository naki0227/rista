// Package ast defines Rista's common semantic syntax tree. Every front end
// (linear text, magic-circle data) lowers to these nodes, and the type
// checker, interpreter and C++ generator consume only them (ADR 0001).
package ast

import "strconv"

// Pos locates a node in its source. Unit names the source fragment (empty for
// a whole linear file, a segment ID for magic-circle data). Line and Col are
// 1-based; Col counts Unicode code points.
type Pos struct {
	Unit      string
	Line, Col int
}

func (p Pos) String() string {
	lc := strconv.Itoa(p.Line) + ":" + strconv.Itoa(p.Col)
	if p.Unit == "" {
		return lc
	}
	return p.Unit + ":" + lc
}

// Type is a Rista value type.
type Type int

const (
	Invalid Type = iota
	Int
	Bool
	String // ADR 0006
)

func (t Type) String() string {
	switch t {
	case Int:
		return "Int"
	case Bool:
		return "Bool"
	case String:
		return "String"
	default:
		return "invalid"
	}
}

// Program is a sequence of statements in the top-level scope.
type Program struct {
	Stmts []Stmt
}

// Stmt is a statement node.
type Stmt interface {
	StmtPos() Pos
	stmt()
}

// VarDecl is `VAR Name Type [= Init]`; Init is nil for the zero value.
type VarDecl struct {
	Pos      Pos
	Name     string
	NamePos  Pos
	Type     Type
	Init     Expr
	Inferred bool // declared with `Name := Init`; Type is set by the checker
}

// Assign is `Name = Value`.
type Assign struct {
	Pos   Pos
	Name  string
	Value Expr
}

// Print is `print(Value)`.
type Print struct {
	Pos   Pos
	Value Expr
}

func (s *VarDecl) StmtPos() Pos { return s.Pos }
func (s *Assign) StmtPos() Pos  { return s.Pos }
func (s *Print) StmtPos() Pos   { return s.Pos }
func (*VarDecl) stmt()          {}
func (*Assign) stmt()           {}
func (*Print) stmt()            {}

// Expr is an expression node.
type Expr interface {
	ExprPos() Pos
	expr()
}

// IntLit is a non-negative decimal literal. Digits keeps the source text so
// the checker can report literals outside the Int range (ADR 0004).
type IntLit struct {
	Pos    Pos
	Digits string
}

// BoolLit is TRUE or FALSE.
type BoolLit struct {
	Pos   Pos
	Value bool
}

// StringLit is a ᚛…᚜ literal; Value has its escapes resolved.
type StringLit struct {
	Pos   Pos
	Value string
}

// Ident refers to a variable.
type Ident struct {
	Pos  Pos
	Name string
}

// Unary is `Op X` for Op in "-", "+", "!".
type Unary struct {
	Pos Pos
	Op  string
	X   Expr
}

// Binary is `X Op Y`. Pos is the operator's position.
type Binary struct {
	Pos  Pos
	Op   string
	X, Y Expr
}

func (e *IntLit) ExprPos() Pos    { return e.Pos }
func (e *BoolLit) ExprPos() Pos   { return e.Pos }
func (e *StringLit) ExprPos() Pos { return e.Pos }
func (e *Ident) ExprPos() Pos     { return e.Pos }
func (e *Unary) ExprPos() Pos     { return e.Pos }
func (e *Binary) ExprPos() Pos    { return e.Pos }
func (*IntLit) expr()             {}
func (*BoolLit) expr()            {}
func (*StringLit) expr()          {}
func (*Ident) expr()              {}
func (*Unary) expr()              {}
func (*Binary) expr()             {}
