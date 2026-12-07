package ast

// Param is one parameter of a function.
type Param struct {
	Name    string
	NamePos Pos
	Type    Type
}

// FuncDecl is `FUNC Name(Params) [Result] Body`. It may appear only among
// the top-level statements; every function is visible in the whole program.
// Result is Invalid for a function without a value.
type FuncDecl struct {
	Pos     Pos
	Name    string
	NamePos Pos
	Params  []Param
	Result  Type
	Body    *Block
}

// Return is `RETURN [Value]`.
type Return struct {
	Pos   Pos
	Value Expr
}

// CallStmt is a call used as a statement; its value, if any, is discarded.
type CallStmt struct {
	Call *Call
}

// Call is `Name(Args)`. Pos is the position of the name.
type Call struct {
	Pos  Pos
	Name string
	Args []Expr
}

func (s *FuncDecl) StmtPos() Pos { return s.Pos }
func (s *Return) StmtPos() Pos   { return s.Pos }
func (s *CallStmt) StmtPos() Pos { return s.Call.Pos }
func (*FuncDecl) stmt()          {}
func (*Return) stmt()            {}
func (*CallStmt) stmt()          {}

func (e *Call) ExprPos() Pos { return e.Pos }
func (*Call) expr()          {}
