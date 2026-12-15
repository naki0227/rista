package ast

// Methods (ADR 0024, 段階 2). A method is a FuncDecl in the body of a
// CLASS, after its fields. Its name belongs to the class: it is always
// called qualified, as x.m(...) or SELF.m(...), so it may have the name of
// a predeclared function or of a top-level function, but not of a field
// of its class or of another method of it. Inside its body SELF is the
// object it was called on (the receiver), which the caller has checked is
// not NIL; a field is reached only as SELF.f, and an unqualified call
// names a top-level function.

// Method returns the method of d called name, or nil.
func (d *ClassDecl) Method(name string) *FuncDecl {
	for _, m := range d.Methods {
		if m.Name == name {
			return m
		}
	}
	return nil
}

// MethodCall is `X.Name(Args)`, a call of a method of the class of X. Pos
// is the position of ".", where a NIL receiver is reported.
type MethodCall struct {
	Pos  Pos
	X    Expr
	Name string
	Args []Expr
}

// MethodCallStmt is a method call used as a statement; its value, if any,
// is discarded.
type MethodCallStmt struct {
	Call *MethodCall
}

// SelfExpr is SELF, the receiver of the method whose body it is in.
type SelfExpr struct {
	Pos Pos
}

func (e *MethodCall) ExprPos() Pos     { return e.Pos }
func (*MethodCall) expr()              {}
func (e *SelfExpr) ExprPos() Pos       { return e.Pos }
func (*SelfExpr) expr()                {}
func (s *MethodCallStmt) StmtPos() Pos { return s.Call.X.ExprPos() }
func (*MethodCallStmt) stmt()          {}
