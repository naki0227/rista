package cppgen

import (
	"fmt"
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// block collects statements at one indentation level.
type block struct {
	indent int
	lines  []string
}

func (b *block) add(format string, args ...any) {
	b.lines = append(b.lines, strings.Repeat("    ", b.indent)+fmt.Sprintf(format, args...))
}

func (b *block) String() string {
	if len(b.lines) == 0 {
		return ""
	}
	return strings.Join(b.lines, "\n") + "\n"
}

// nested emits a C++ block body one level deeper than b.
func (g *gen) nested(b *block, fill func(inner *block)) {
	inner := &block{indent: b.indent + 1}
	fill(inner)
	b.lines = append(b.lines, inner.lines...)
}

func (g *gen) stmts(b *block, stmts []ast.Stmt) {
	for _, s := range stmts {
		g.stmt(b, s)
	}
}

// control emits blocks, IF, FOR, BREAK and CONTINUE. Rista blocks map to C++
// blocks, so declarations keep their scope. A condition that needs checked
// arithmetic is computed by statements before it is tested; for FOR this
// happens at the top of every iteration, which is also where CONTINUE goes.
func (g *gen) control(b *block, s ast.Stmt) {
	switch s := s.(type) {
	case *ast.Block:
		b.add("{")
		g.nested(b, func(inner *block) { g.stmts(inner, s.Stmts) })
		b.add("}")
	case *ast.If:
		c := g.expr(b, s.Cond)
		b.add("if (%s) {", bare(c))
		g.nested(b, func(inner *block) { g.stmts(inner, s.Then.Stmts) })
		if s.Else == nil {
			b.add("}")
			return
		}
		b.add("} else {")
		g.nested(b, func(inner *block) {
			if blk, ok := s.Else.(*ast.Block); ok {
				g.stmts(inner, blk.Stmts)
			} else {
				g.stmt(inner, s.Else)
			}
		})
		b.add("}")
	case *ast.For:
		b.add("for (;;) {")
		g.nested(b, func(inner *block) {
			if s.Cond != nil {
				c := g.expr(inner, s.Cond)
				inner.add("if (!(%s)) {", bare(c))
				inner.add("    break;")
				inner.add("}")
			}
			g.stmts(inner, s.Body.Stmts)
		})
		b.add("}")
	case *ast.Branch:
		if s.Continue {
			b.add("continue;")
		} else {
			b.add("break;")
		}
	case *ast.FuncDecl:
		// Emitted before main by funcs.
	case *ast.Return:
		if s.Value == nil {
			b.add("return;")
		} else {
			b.add("return %s;", g.expr(b, s.Value))
		}
	case *ast.CallStmt:
		b.add("%s;", g.args(b, s.Call))
	case *ast.MethodCallStmt:
		g.methodCall(b, s.Call, false)
	default:
		panic("cppgen: unknown statement")
	}
}

// bare removes one pair of parentheses that encloses all of x, so that
// `if ((a == b))` does not trip Clang's -Wparentheses-equality. String
// literals from cString are skipped: they may hold parentheses, and they
// hold no '"' of their own (cString escapes it in octal).
func bare(x string) string {
	if len(x) < 2 || x[0] != '(' {
		return x
	}
	depth := 0
	for i := 0; i < len(x); i++ {
		switch x[i] {
		case '"':
			i += strings.IndexByte(x[i+1:], '"') + 1
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 && i != len(x)-1 {
				return x
			}
		}
	}
	return x[1 : len(x)-1]
}

// cString returns s as a C++ string literal. Printable ASCII other than
// backslash, double quote and '?' is copied; every other byte becomes a
// three-digit octal escape, which cannot run into the following character.
func cString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x20 && c < 0x7f && c != '\\' && c != '"' && c != '?' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "\\%03o", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}
