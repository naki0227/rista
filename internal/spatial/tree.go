package spatial

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// Tree is the structure of a magic circle without geometry: what goes
// around one circle, in reading order, and what is written at its centre.
// A layout turns it into a Diagram; lowering that Diagram gives back the
// program the Tree was made from.
type Tree struct {
	Label string
	Items []TreeItem
}

// TreeItem is a statement on the circumference (Text), a child circle
// (Child) or a STRUCT rectangle (Struct), exactly one of them.
type TreeItem struct {
	Text   string
	Child  *Tree
	Struct *TreeStruct
}

// TreeStruct is a STRUCT drawn as a rectangle: Label (STRUCT Name) and one
// field (name Type) per line, from the top down.
type TreeStruct struct {
	Label  string
	Fields []string
}

// FromProgram returns the magic-circle structure of prog: control headers
// on the circumference followed by their blocks as child circles,
// functions as child circles with their signature at the centre, STRUCTs
// as rectangles, and CLASSes and INTERFACEs as child circles with their
// name at the centre (class.go).
func FromProgram(prog *ast.Program) *Tree { return FromProgramIn(prog, lexicon.Latin()) }

// FromProgramIn is FromProgram with the texts written in pack pk.
// The table of prog (ast.Program.Table) goes with every statement, so a
// class or record type is written by its name, not its number.
func FromProgramIn(prog *ast.Program, pk *lexicon.Pack) *Tree {
	return fromStmts(prog.Stmts, pk, prog.Table)
}

func fromStmts(stmts []ast.Stmt, pk *lexicon.Pack, tb *ast.Table) *Tree {
	t := &Tree{}
	for _, s := range stmts {
		t.Items = append(t.Items, fromStmt(s, pk, tb)...)
	}
	return t
}

func fromStmt(s ast.Stmt, pk *lexicon.Pack, tb *ast.Table) []TreeItem {
	switch s := s.(type) {
	case *ast.Block:
		return []TreeItem{{Child: fromStmts(s.Stmts, pk, tb)}}
	case *ast.If:
		ifWord, elseWord := pk.Form(lexicon.MIf), pk.Form(lexicon.MElse)
		items := []TreeItem{{Text: ifWord + " " + syntax.FormatExprIn(s.Cond, pk)}, {Child: fromStmts(s.Then.Stmts, pk, tb)}}
		for e := s.Else; e != nil; {
			switch el := e.(type) {
			case *ast.If:
				items = append(items, TreeItem{Text: elseWord + " " + ifWord + " " + syntax.FormatExprIn(el.Cond, pk)}, TreeItem{Child: fromStmts(el.Then.Stmts, pk, tb)})
				e = el.Else
			case *ast.Block:
				items = append(items, TreeItem{Text: elseWord}, TreeItem{Child: fromStmts(el.Stmts, pk, tb)})
				e = nil
			}
		}
		return items
	case *ast.For:
		header := pk.Form(lexicon.MFor)
		if s.Cond != nil {
			header += " " + syntax.FormatExprIn(s.Cond, pk)
		}
		return []TreeItem{{Text: header}, {Child: fromStmts(s.Body.Stmts, pk, tb)}}
	case *ast.StructDecl:
		r := &TreeStruct{Label: pk.Form(lexicon.MStruct) + " " + s.Name}
		for _, f := range s.Fields {
			r.Fields = append(r.Fields, f.Name+" "+syntax.FormatTypeTable(f.Type, pk, tb))
		}
		return []TreeItem{{Struct: r}}
	case *ast.FuncDecl:
		return []TreeItem{{Child: fromFunc(s, pk, tb)}}
	case *ast.ClassDecl: // class.go
		c := &Tree{Label: pk.Form(lexicon.MClass) + " " + s.Name}
		for _, f := range s.Fields {
			c.Items = append(c.Items, TreeItem{Text: f.Name + " " + syntax.FormatTypeTable(f.Type, pk, tb)})
		}
		for _, m := range s.Methods {
			c.Items = append(c.Items, TreeItem{Child: fromFunc(m, pk, tb)})
		}
		return []TreeItem{{Child: c}}
	case *ast.InterfaceDecl:
		c := &Tree{Label: pk.Form(lexicon.MInterface) + " " + s.Name}
		for _, m := range s.Methods {
			c.Items = append(c.Items, TreeItem{Text: signature(m, pk, tb)})
		}
		return []TreeItem{{Child: c}}
	}
	return []TreeItem{{Text: syntax.FormatStmtTable(s, pk, tb)}}
}

// fromFunc is the circle of a function or a method: its signature at the
// centre and its body around and inside it.
func fromFunc(s *ast.FuncDecl, pk *lexicon.Pack, tb *ast.Table) *Tree {
	body := fromStmts(s.Body.Stmts, pk, tb)
	body.Label = signature(s, pk, tb)
	return body
}

// signature is FUNC name(params) [Type] of s, without its body.
func signature(s *ast.FuncDecl, pk *lexicon.Pack, tb *ast.Table) string {
	sig := syntax.FormatStmtTable(&ast.FuncDecl{Name: s.Name, Params: s.Params, Result: s.Result, Body: &ast.Block{}}, pk, tb)
	return strings.TrimSuffix(sig, " {}")
}
