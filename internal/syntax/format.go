package syntax

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// Format returns the canonical linear text of prog: one statement per line,
// simple statements ended by ᛬, block contents indented by four spaces,
// single spaces around binary operators and only the parentheses that
// precedence requires. Parse(Format(p)) yields the same program as p apart
// from positions.
func Format(prog *ast.Program) string {
	var b strings.Builder
	writeStmts(&b, prog.Stmts, 0)
	return b.String()
}

func writeStmts(b *strings.Builder, stmts []ast.Stmt, indent int) {
	for _, s := range stmts {
		b.WriteString(strings.Repeat("    ", indent))
		writeStmt(b, s, indent)
		if !endsWithBlock(s) {
			b.WriteRune(StmtSep)
		}
		b.WriteByte('\n')
	}
}

// FormatStmt returns the canonical text of one statement without a final ᛬.
// A statement with blocks spans several lines.
func FormatStmt(s ast.Stmt) string {
	var b strings.Builder
	writeStmt(&b, s, 0)
	return b.String()
}

func writeBlock(b *strings.Builder, blk *ast.Block, indent int) {
	if len(blk.Stmts) == 0 {
		b.WriteString("{}")
		return
	}
	b.WriteString("{\n")
	writeStmts(b, blk.Stmts, indent+1)
	b.WriteString(strings.Repeat("    ", indent))
	b.WriteByte('}')
}

func writeStmt(b *strings.Builder, s ast.Stmt, indent int) {
	switch s := s.(type) {
	case *ast.VarDecl:
		if s.Inferred {
			b.WriteString(s.Name + " := " + FormatExpr(s.Init))
			return
		}
		b.WriteString("VAR " + s.Name + " " + s.Type.String())
		if s.Init != nil {
			b.WriteString(" = " + FormatExpr(s.Init))
		}
	case *ast.Assign:
		b.WriteString(s.Name + " = " + FormatExpr(s.Value))
	case *ast.SetIndex:
		b.WriteString(FormatExpr(s.Target) + " = " + FormatExpr(s.Value))
	case *ast.Print:
		b.WriteString("print(" + FormatExpr(s.Value) + ")")
	case *ast.Block:
		writeBlock(b, s, indent)
	case *ast.If:
		b.WriteString("IF " + FormatExpr(s.Cond) + " ")
		writeBlock(b, s.Then, indent)
		if s.Else != nil {
			b.WriteString(" ELSE ")
			writeStmt(b, s.Else, indent)
		}
	case *ast.For:
		b.WriteString("FOR ")
		if s.Cond != nil {
			b.WriteString(FormatExpr(s.Cond) + " ")
		}
		writeBlock(b, s.Body, indent)
	case *ast.Branch:
		b.WriteString(s.Keyword())
	case *ast.Return:
		b.WriteString("RETURN")
		if s.Value != nil {
			b.WriteString(" " + FormatExpr(s.Value))
		}
	case *ast.CallStmt:
		b.WriteString(FormatExpr(s.Call))
	case *ast.FuncDecl:
		b.WriteString("FUNC " + s.Name + "(")
		for i, p := range s.Params {
			if i > 0 {
				b.WriteString("᛫ ")
			}
			b.WriteString(p.Name + " " + p.Type.String())
		}
		b.WriteString(") ")
		if s.Result != ast.Invalid {
			b.WriteString(s.Result.String() + " ")
		}
		writeBlock(b, s.Body, indent)
	default:
		panic("syntax: unknown statement")
	}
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
	case *ast.FloatLit:
		return e.Text
	case *ast.BoolLit:
		if e.Value {
			return "TRUE"
		}
		return "FALSE"
	case *ast.StringLit:
		return QuoteString(e.Value)
	case *ast.Ident:
		return e.Name
	case *ast.Call:
		var b strings.Builder
		b.WriteString(e.Name + "(")
		for i, a := range e.Args {
			if i > 0 {
				b.WriteString("᛫ ")
			}
			b.WriteString(FormatExpr(a))
		}
		b.WriteString(")")
		return b.String()
	case *ast.Index:
		return operand(e.X, len(binaryLevels)+1, false) + "[" + FormatExpr(e.Index) + "]"
	case *ast.ArrayLit:
		var b strings.Builder
		b.WriteString("[")
		for i, x := range e.Elems {
			if i > 0 {
				b.WriteString("᛫ ")
			}
			b.WriteString(FormatExpr(x))
		}
		b.WriteString("]")
		return b.String()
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
