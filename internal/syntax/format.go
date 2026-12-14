package syntax

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// Format returns the canonical linear text of prog: one statement per line,
// simple statements ended by ᛬, block contents indented by four spaces,
// single spaces around binary operators and only the parentheses that
// precedence requires. Parse(Format(p)) yields the same program as p apart
// from positions.
func Format(prog *ast.Program) string { return FormatIn(prog, lexicon.Latin()) }

// FormatIn is Format with the reserved words and type names of pack pk.
// ParseIn(FormatIn(p, pk), pk) yields the same program as p apart from
// positions.
func FormatIn(prog *ast.Program, pk *lexicon.Pack) string {
	var b strings.Builder
	writeStmts(&b, prog.Stmts, 0, pk, prog.Table)
	return b.String()
}

func writeStmts(b *strings.Builder, stmts []ast.Stmt, indent int, pk *lexicon.Pack, tb *ast.Table) {
	for _, s := range stmts {
		b.WriteString(strings.Repeat("    ", indent))
		writeStmt(b, s, indent, pk, tb)
		if !endsWithBlock(s) {
			b.WriteRune(StmtSep)
		}
		b.WriteByte('\n')
	}
}

// FormatStmt returns the canonical text of one statement without a final ᛬.
// A statement with blocks spans several lines.
func FormatStmt(s ast.Stmt) string { return FormatStmtIn(s, lexicon.Latin()) }

// FormatStmtIn is FormatStmt in pack pk. A statement alone has no names
// of classes and records, which belong to its program (ast.Program.Table),
// so such a type in it is written class#n or record#n; FormatStmtTable
// takes the table.
func FormatStmtIn(s ast.Stmt, pk *lexicon.Pack) string { return FormatStmtTable(s, pk, nil) }

// FormatStmtTable is FormatStmtIn with the table tb of the statement's
// program (ast.Program.Table), as the magic-circle tree
// formats a program one statement at a time (spatial.FromProgramIn).
func FormatStmtTable(s ast.Stmt, pk *lexicon.Pack, tb *ast.Table) string {
	var b strings.Builder
	writeStmt(&b, s, 0, pk, tb)
	return b.String()
}

func writeBlock(b *strings.Builder, blk *ast.Block, indent int, pk *lexicon.Pack, tb *ast.Table) {
	if len(blk.Stmts) == 0 {
		b.WriteString("{}")
		return
	}
	b.WriteString("{\n")
	writeStmts(b, blk.Stmts, indent+1, pk, tb)
	b.WriteString(strings.Repeat("    ", indent))
	b.WriteByte('}')
}

// writeFields writes the head of a STRUCT, a CLASS or an INTERFACE, its
// fields and the methods of a CLASS (ADR 0024, 段階 2) or an INTERFACE
// (段階 4), like the statements of a block.
func writeFields(b *strings.Builder, head string, fields []ast.FieldDecl, methods []*ast.FuncDecl, indent int, pk *lexicon.Pack, tb *ast.Table) {
	if len(fields)+len(methods) == 0 {
		b.WriteString(head + " {}")
		return
	}
	b.WriteString(head + " {\n")
	for _, f := range fields {
		b.WriteString(strings.Repeat("    ", indent+1) + f.Name + " " + typeText(f.Type, pk, tb))
		b.WriteRune(StmtSep)
		b.WriteByte('\n')
	}
	for _, m := range methods {
		b.WriteString(strings.Repeat("    ", indent+1))
		writeStmt(b, m, indent+1, pk, tb)
		if m.Body == nil { // a method of an INTERFACE
			b.WriteRune(StmtSep)
		}
		b.WriteByte('\n')
	}
	b.WriteString(strings.Repeat("    ", indent) + "}")
}

// word is the spelling of m in pk. A word that pk has no spelling of yet
// (lexicon.Pack.Missing: a pending row of its data file; none is pending
// since CLASS and NIL were spelled on 2026-12-14, D0024-13) is written in
// the Latin pack, which pk does not read back: Convert refuses such a
// program before it formats it.
func word(pk *lexicon.Pack, m lexicon.Meaning) string {
	if pk.Missing(m) {
		return lexicon.Latin().Form(m)
	}
	return pk.Form(m)
}

func writeStmt(b *strings.Builder, s ast.Stmt, indent int, pk *lexicon.Pack, tb *ast.Table) {
	switch s := s.(type) {
	case *ast.VarDecl:
		if s.Inferred {
			b.WriteString(s.Name + " := " + FormatExprIn(s.Init, pk))
			return
		}
		b.WriteString(pk.Form(lexicon.MVar) + " " + s.Name + " " + typeText(s.Type, pk, tb))
		if s.Init != nil {
			b.WriteString(" = " + FormatExprIn(s.Init, pk))
		}
	case *ast.Assign:
		b.WriteString(s.Name + " = " + FormatExprIn(s.Value, pk))
	case *ast.SetIndex:
		b.WriteString(FormatExprIn(s.Target, pk) + " = " + FormatExprIn(s.Value, pk))
	case *ast.SetField:
		b.WriteString(FormatExprIn(s.Target, pk) + " = " + FormatExprIn(s.Value, pk))
	case *ast.StructDecl:
		writeFields(b, word(pk, lexicon.MStruct)+" "+s.Name, s.Fields, nil, indent, pk, tb)
	case *ast.ClassDecl:
		writeFields(b, word(pk, lexicon.MClass)+" "+s.Name, s.Fields, s.Methods, indent, pk, tb)
	case *ast.InterfaceDecl:
		writeFields(b, word(pk, lexicon.MInterface)+" "+s.Name, nil, s.Methods, indent, pk, tb)
	case *ast.Print:
		b.WriteString("print(" + FormatExprIn(s.Value, pk) + ")")
	case *ast.Block:
		writeBlock(b, s, indent, pk, tb)
	case *ast.If:
		b.WriteString(pk.Form(lexicon.MIf) + " " + FormatExprIn(s.Cond, pk) + " ")
		writeBlock(b, s.Then, indent, pk, tb)
		if s.Else != nil {
			b.WriteString(" " + pk.Form(lexicon.MElse) + " ")
			writeStmt(b, s.Else, indent, pk, tb)
		}
	case *ast.For:
		b.WriteString(pk.Form(lexicon.MFor) + " ")
		if s.Cond != nil {
			b.WriteString(FormatExprIn(s.Cond, pk) + " ")
		}
		writeBlock(b, s.Body, indent, pk, tb)
	case *ast.Branch:
		if s.Continue {
			b.WriteString(pk.Form(lexicon.MContinue))
		} else {
			b.WriteString(pk.Form(lexicon.MBreak))
		}
	case *ast.Return:
		b.WriteString(pk.Form(lexicon.MReturn))
		if s.Value != nil {
			b.WriteString(" " + FormatExprIn(s.Value, pk))
		}
	case *ast.CallStmt:
		b.WriteString(FormatExprIn(s.Call, pk))
	case *ast.MethodCallStmt:
		b.WriteString(FormatExprIn(s.Call, pk))
	case *ast.FuncDecl:
		b.WriteString(pk.Form(lexicon.MFunc) + " " + s.Name + "(")
		for i, p := range s.Params {
			if i > 0 {
				b.WriteString("᛫ ")
			}
			b.WriteString(p.Name + " " + typeText(p.Type, pk, tb))
		}
		b.WriteString(")")
		if s.Result != ast.Invalid {
			b.WriteString(" " + typeText(s.Result, pk, tb))
		}
		if s.Body != nil { // a method of an INTERFACE has none
			b.WriteString(" ")
			writeBlock(b, s.Body, indent, pk, tb)
		}
	default:
		panic("syntax: unknown statement")
	}
}

// precedence of an expression's outermost operator; operands bind tighter.
func precedence(e ast.Expr) int {
	switch e := e.(type) {
	case *ast.Binary:
		level, ok := binaryLevel(e.Op)
		if !ok {
			panic("syntax: unknown binary operator " + e.Op)
		}
		return level
	case *ast.Unary:
		return len(binaryLevels)
	default:
		return len(binaryLevels) + 1
	}
}

// FormatTypeTable returns type t as it is written in pack pk, with the
// table tb of its program (ast.Program.Table) naming its records.
func FormatTypeTable(t ast.Type, pk *lexicon.Pack, tb *ast.Table) string { return typeText(t, pk, tb) }

// FormatExpr returns the canonical text of an expression.
func FormatExpr(e ast.Expr) string { return FormatExprIn(e, lexicon.Latin()) }

// FormatExprIn is FormatExpr in pack pk.
func FormatExprIn(e ast.Expr, pk *lexicon.Pack) string {
	switch e := e.(type) {
	case *ast.IntLit:
		return e.Digits
	case *ast.FloatLit:
		return e.Text
	case *ast.BoolLit:
		if e.Value {
			return pk.Form(lexicon.MTrue)
		}
		return pk.Form(lexicon.MFalse)
	case *ast.StringLit:
		return QuoteString(e.Value)
	case *ast.NilLit:
		return word(pk, lexicon.MNil)
	case *ast.Ident:
		return e.Name
	case *ast.SelfExpr:
		return word(pk, lexicon.MSelf)
	case *ast.Call:
		return e.Name + formatArgs(e.Args, pk)
	case *ast.MethodCall:
		return operand(e.X, len(binaryLevels)+1, false, pk) + "." + e.Name + formatArgs(e.Args, pk)
	case *ast.Index:
		return operand(e.X, len(binaryLevels)+1, false, pk) + "[" + FormatExprIn(e.Index, pk) + "]"
	case *ast.Selector:
		return operand(e.X, len(binaryLevels)+1, false, pk) + "." + e.Name
	case *ast.ArrayLit:
		var b strings.Builder
		b.WriteString("[")
		for i, x := range e.Elems {
			if i > 0 {
				b.WriteString("᛫ ")
			}
			b.WriteString(FormatExprIn(x, pk))
		}
		b.WriteString("]")
		return b.String()
	case *ast.Unary:
		return e.Op + operand(e.X, precedence(e), false, pk)
	case *ast.Binary:
		level := precedence(e)
		return operand(e.X, level, false, pk) + " " + e.Op + " " + operand(e.Y, level, true, pk)
	}
	panic("syntax: unknown expression")
}

// formatArgs writes `(a᛫ b)`.
func formatArgs(args []ast.Expr, pk *lexicon.Pack) string {
	var b strings.Builder
	b.WriteString("(")
	for i, a := range args {
		if i > 0 {
			b.WriteString("᛫ ")
		}
		b.WriteString(FormatExprIn(a, pk))
	}
	b.WriteString(")")
	return b.String()
}

// operand formats x inside an operator of the given precedence, adding
// parentheses when x binds more loosely (or equally, on the right of a
// left-associative operator).
func operand(x ast.Expr, parent int, right bool, pk *lexicon.Pack) string {
	text := FormatExprIn(x, pk)
	if p := precedence(x); p < parent || right && p == parent {
		return "(" + text + ")"
	}
	return text
}

// typeText writes a type with the type names of pack pk and the table tb
// of the program (ast.Program.Table). ast.Type.Name gives the
// same text in the Latin names, for diagnostics.
func typeText(t ast.Type, pk *lexicon.Pack, tb *ast.Table) string {
	switch {
	case t.IsArray():
		return "[]" + typeText(t.Elem(), pk, tb)
	case t.IsMap():
		return pk.Form(lexicon.MTypeMap) + "[" + typeText(t.MapKey(tb), pk, tb) + "]" + typeText(t.MapVal(tb), pk, tb)
	case t.IsHeap():
		return pk.Form(lexicon.MTypeHeap) + "[" + typeText(t.HeapElem(), pk, tb) + "]"
	case t.IsSet():
		return pk.Form(lexicon.MTypeSet) + "[" + typeText(t.SetElem(), pk, tb) + "]"
	}
	switch t {
	case ast.Int:
		return pk.Form(lexicon.MTypeInt)
	case ast.Bool:
		return pk.Form(lexicon.MTypeBool)
	case ast.String:
		return pk.Form(lexicon.MTypeString)
	case ast.Float:
		return pk.Form(lexicon.MTypeFloat)
	}
	return t.Name(tb) // a STRUCT, a CLASS, or "invalid"
}
