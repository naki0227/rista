package interp

import "github.com/naki0227/rista/internal/ast"

// number gives every function of stmts its number in prog.funcs, in the
// order of the source, and then every method (ADR 0024, 段階 2), class by
// class, so that a call can name any of them before its body is compiled.
// The step debugger names the frame of a method Node.sum.
func (c *compiler) number(stmts []ast.Stmt) {
	for _, s := range stmts {
		if d, ok := s.(*ast.FuncDecl); ok {
			c.index[d.Name] = int32(len(c.decls))
			c.decls = append(c.decls, d)
			c.selfs = append(c.selfs, ast.Invalid)
			if debugBuild && c.dbg != nil {
				c.dbg.funcs = append(c.dbg.funcs, d.Name)
			}
		}
	}
	for _, s := range stmts { // the methods follow the functions
		if k, ok := s.(*ast.ClassDecl); ok {
			for _, d := range k.Methods {
				c.decls = append(c.decls, d)
				c.selfs = append(c.selfs, k.Type)
				if debugBuild && c.dbg != nil { // the frame of a method shows as Node.sum
					c.dbg.funcs = append(c.dbg.funcs, k.Name+"."+d.Name)
				}
			}
		}
	}
}
