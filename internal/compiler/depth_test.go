package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

func elseIfChain(n int) string {
	return "VAR x Int = " + "7᛬ IF x == 0 { print(0) }" + strings.Repeat(" ELSE IF x == 7 { print(7) }", n)
}

// TestElseIfChain: each ELSE IF nests one level, so a long chain stops with
// a diagnostic instead of overflowing the stack of the recursive passes.
func TestElseIfChain(t *testing.T) {
	c, err := Compile(elseIfChain(199))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "7\n" || err != nil {
		t.Fatalf("got %q, %v", out, err)
	}
	for _, n := range []int{200, 100000} {
		if _, err := Compile(elseIfChain(n)); err == nil || !strings.Contains(err.Error(), "nesting is too deep") {
			t.Errorf("%d links: %v", n, err)
		}
	}
}

// TestCheckDepth: trees built by other front ends (the magic circle) are
// measured by the checker too; the error is at the deepest node past the
// limit (for a chain, its innermost operator).
func TestCheckDepth(t *testing.T) {
	at := func(col int) ast.Pos { return ast.Pos{Line: 1, Col: col} }
	one := &ast.IntLit{Pos: at(1), Digits: "1"}
	print := func(e ast.Expr) *ast.Print { return &ast.Print{Pos: at(1), Value: e} }

	blocks := func(n int, inner ast.Stmt) []ast.Stmt {
		s := inner
		for i := n; i >= 1; i-- {
			s = &ast.Block{Pos: at(i), Stmts: []ast.Stmt{s}}
		}
		return []ast.Stmt{s}
	}
	chain := func(n int) ast.Expr {
		var e ast.Expr = one
		for i := 1; i <= n; i++ {
			e = &ast.Binary{Pos: at(1000 + i), Op: "+", X: e, Y: one}
		}
		return e
	}
	elseIfs := func(n int) ast.Stmt {
		var s ast.Stmt
		for i := n; i >= 0; i-- {
			s = &ast.If{Pos: at(2000 + i), Cond: &ast.BoolLit{Pos: at(1)}, Then: &ast.Block{Pos: at(3000 + i)}, Else: s}
		}
		return s
	}
	tests := []struct {
		name  string
		stmts []ast.Stmt
		want  string // "" for no error
	}{
		{"200 blocks", blocks(200, print(one)), ""},
		{"201 blocks", blocks(201, print(one)), "1:201: nesting is too deep"},
		{"100 blocks and 100 operators", blocks(100, print(chain(100))), ""},
		{"100 blocks and 101 operators", blocks(100, print(chain(101))), "1:1001: nesting is too deep"},
		{"150 blocks and 60 ELSE IF", blocks(150, elseIfs(60)), "1:3050: nesting is too deep"},
		{"10000 ELSE IF", []ast.Stmt{elseIfs(10000)}, "1:3200: nesting is too deep"},
	}
	for _, tt := range tests {
		_, err := CompileAST(&ast.Program{Stmts: tt.stmts})
		if tt.want == "" && err != nil || tt.want != "" && (err == nil || !strings.HasPrefix(err.Error(), tt.want)) {
			t.Errorf("%s: got %v, want %q", tt.name, err, tt.want)
		}
	}
}
