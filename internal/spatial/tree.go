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
// on the circumference followed by their blocks as child circles, and
// functions as child circles with their signature at the centre.
func FromProgram(prog *ast.Program) *Tree { return FromProgramIn(prog, lexicon.Latin()) }

// FromProgramIn is FromProgram with the texts written in pack pk.
// The class names of prog (ast.Program.Classes) go with every statement,
// so a class type is written by its name, not its number.
func FromProgramIn(prog *ast.Program, pk *lexicon.Pack) *Tree {
	return fromStmts(prog.Stmts, pk, prog.Classes)
}

func fromStmts(stmts []ast.Stmt, pk *lexicon.Pack, cls []string) *Tree {
	t := &Tree{}
	for _, s := range stmts {
		t.Items = append(t.Items, fromStmt(s, pk, cls)...)
	}
	return t
}

func fromStmt(s ast.Stmt, pk *lexicon.Pack, cls []string) []TreeItem {
	switch s := s.(type) {
	case *ast.Block:
		return []TreeItem{{Child: fromStmts(s.Stmts, pk, cls)}}
	case *ast.If:
		ifWord, elseWord := pk.Form(lexicon.MIf), pk.Form(lexicon.MElse)
		items := []TreeItem{{Text: ifWord + " " + syntax.FormatExprIn(s.Cond, pk)}, {Child: fromStmts(s.Then.Stmts, pk, cls)}}
		for e := s.Else; e != nil; {
			switch el := e.(type) {
			case *ast.If:
				items = append(items, TreeItem{Text: elseWord + " " + ifWord + " " + syntax.FormatExprIn(el.Cond, pk)}, TreeItem{Child: fromStmts(el.Then.Stmts, pk, cls)})
				e = el.Else
			case *ast.Block:
				items = append(items, TreeItem{Text: elseWord}, TreeItem{Child: fromStmts(el.Stmts, pk, cls)})
				e = nil
			}
		}
		return items
	case *ast.For:
		header := pk.Form(lexicon.MFor)
		if s.Cond != nil {
			header += " " + syntax.FormatExprIn(s.Cond, pk)
		}
		return []TreeItem{{Text: header}, {Child: fromStmts(s.Body.Stmts, pk, cls)}}
	case *ast.StructDecl:
		r := &TreeStruct{Label: pk.Form(lexicon.MStruct) + " " + s.Name}
		for _, f := range s.Fields {
			r.Fields = append(r.Fields, f.Name+" "+syntax.FormatTypeClasses(f.Type, pk, cls))
		}
		return []TreeItem{{Struct: r}}
	case *ast.FuncDecl:
		body := fromStmts(s.Body.Stmts, pk, cls)
		sig := syntax.FormatStmtClasses(&ast.FuncDecl{Name: s.Name, Params: s.Params, Result: s.Result, Body: &ast.Block{}}, pk, cls)
		body.Label = strings.TrimSuffix(sig, " {}")
		return []TreeItem{{Child: body}}
	}
	return []TreeItem{{Text: syntax.FormatStmtClasses(s, pk, cls)}}
}
