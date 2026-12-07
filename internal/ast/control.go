package ast

// Block is `{ Stmts }`. It opens a new scope.
type Block struct {
	Pos   Pos // position of "{"
	Stmts []Stmt
}

// If is `IF Cond Then [ELSE Else]`. Else is nil, an *If or a *Block.
type If struct {
	Pos  Pos
	Cond Expr
	Then *Block
	Else Stmt
}

// For is `FOR [Cond] Body`. A nil Cond loops until BREAK.
type For struct {
	Pos  Pos
	Cond Expr
	Body *Block
}

// Branch is BREAK or CONTINUE; it applies to the innermost FOR.
type Branch struct {
	Pos      Pos
	Continue bool
}

func (s *Block) StmtPos() Pos  { return s.Pos }
func (s *If) StmtPos() Pos     { return s.Pos }
func (s *For) StmtPos() Pos    { return s.Pos }
func (s *Branch) StmtPos() Pos { return s.Pos }
func (*Block) stmt()           {}
func (*If) stmt()              {}
func (*For) stmt()             {}
func (*Branch) stmt()          {}

// Keyword returns the source keyword of the branch.
func (s *Branch) Keyword() string {
	if s.Continue {
		return "CONTINUE"
	}
	return "BREAK"
}
