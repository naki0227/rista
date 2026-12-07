package spatial

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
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

// TreeItem is a statement on the circumference (Text) or a child circle
// (Child), never both.
type TreeItem struct {
	Text  string
	Child *Tree
}

// FromProgram returns the magic-circle structure of prog: control headers
// on the circumference followed by their blocks as child circles, and
// functions as child circles with their signature at the centre.
func FromProgram(prog *ast.Program) *Tree {
	return fromStmts(prog.Stmts)
}

func fromStmts(stmts []ast.Stmt) *Tree {
	t := &Tree{}
	for _, s := range stmts {
		t.Items = append(t.Items, fromStmt(s)...)
	}
	return t
}

func fromStmt(s ast.Stmt) []TreeItem {
	switch s := s.(type) {
	case *ast.Block:
		return []TreeItem{{Child: fromStmts(s.Stmts)}}
	case *ast.If:
		items := []TreeItem{{Text: "IF " + syntax.FormatExpr(s.Cond)}, {Child: fromStmts(s.Then.Stmts)}}
		for e := s.Else; e != nil; {
			switch el := e.(type) {
			case *ast.If:
				items = append(items, TreeItem{Text: "ELSE IF " + syntax.FormatExpr(el.Cond)}, TreeItem{Child: fromStmts(el.Then.Stmts)})
				e = el.Else
			case *ast.Block:
				items = append(items, TreeItem{Text: "ELSE"}, TreeItem{Child: fromStmts(el.Stmts)})
				e = nil
			}
		}
		return items
	case *ast.For:
		header := "FOR"
		if s.Cond != nil {
			header += " " + syntax.FormatExpr(s.Cond)
		}
		return []TreeItem{{Text: header}, {Child: fromStmts(s.Body.Stmts)}}
	case *ast.FuncDecl:
		body := fromStmts(s.Body.Stmts)
		sig := syntax.FormatStmt(&ast.FuncDecl{Name: s.Name, Params: s.Params, Result: s.Result, Body: &ast.Block{}})
		body.Label = strings.TrimSuffix(sig, " {}")
		return []TreeItem{{Child: body}}
	}
	return []TreeItem{{Text: syntax.FormatStmt(s)}}
}
