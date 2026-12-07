package syntax

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// Format returns the canonical linear text of prog: one statement per line,
// each ended by ᛬, single spaces around binary operators and only the
// parentheses that precedence requires. Parse(Format(p)) yields the same
// program as p apart from positions.
func Format(prog *ast.Program) string {
	var b strings.Builder
	for _, s := range prog.Stmts {
		b.WriteString(FormatStmt(s))
		b.WriteRune(StmtSep)
		b.WriteByte('\n')
	}
	return b.String()
}

// FormatStmt returns the canonical text of one statement without ᛬.
func FormatStmt(s ast.Stmt) string {
	switch s := s.(type) {
	case *ast.VarDecl:
		if s.Inferred {
			return s.Name + " := " + FormatExpr(s.Init)
		}
		text := "VAR " + s.Name + " " + s.Type.String()
		if s.Init != nil {
			text += " = " + FormatExpr(s.Init)
		}
		return text
	case *ast.Assign:
		return s.Name + " = " + FormatExpr(s.Value)
	case *ast.Print:
		return "print(" + FormatExpr(s.Value) + ")"
	}
	panic("syntax: unknown statement")
}

// precedence of an expression's outermost operator; operands bind tighter.
func precedence(e ast.Expr) int {
	switch e := e.(type) {
	case *ast.Binary:
		for level, ops := range binaryLevels {
			for _, op := range ops {
				if op == e.Op {
					return level
				}
			}
		}
		panic("syntax: unknown binary operator " + e.Op)
	case *ast.Unary:
		return len(binaryLevels)
	default:
		return len(binaryLevels) + 1
	}
}

// FormatExpr returns the canonical text of an expression.
func FormatExpr(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.IntLit:
		return e.Digits
	case *ast.BoolLit:
		if e.Value {
			return "TRUE"
		}
		return "FALSE"
	case *ast.Ident:
		return e.Name
	case *ast.Unary:
		return e.Op + operand(e.X, precedence(e), false)
	case *ast.Binary:
		level := precedence(e)
		return operand(e.X, level, false) + " " + e.Op + " " + operand(e.Y, level, true)
	}
	panic("syntax: unknown expression")
}

// operand formats x inside an operator of the given precedence, adding
// parentheses when x binds more loosely (or equally, on the right of a
// left-associative operator).
func operand(x ast.Expr, parent int, right bool) string {
	text := FormatExpr(x)
	if p := precedence(x); p < parent || right && p == parent {
		return "(" + text + ")"
	}
	return text
}
