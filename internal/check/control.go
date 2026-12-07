package check

import "github.com/naki0227/rista/internal/ast"

// control checks blocks, IF, FOR, BREAK and CONTINUE.
func (c *checker) control(s ast.Stmt) error {
	switch s := s.(type) {
	case *ast.Block:
		return c.stmts(s.Stmts)
	case *ast.If:
		if err := c.cond("IF", s.Cond); err != nil {
			return err
		}
		if err := c.stmts(s.Then.Stmts); err != nil {
			return err
		}
		if s.Else != nil {
			return c.stmt(s.Else)
		}
	case *ast.For:
		if s.Cond != nil {
			if err := c.cond("FOR", s.Cond); err != nil {
				return err
			}
		}
		c.loops++
		err := c.stmts(s.Body.Stmts)
		c.loops--
		return err
	case *ast.Branch:
		if c.loops == 0 {
			return errorf(s.Pos, "%s is not inside a FOR loop", s.Keyword())
		}
	case *ast.FuncDecl:
		return c.funcBody(s)
	case *ast.Return:
		return c.returnStmt(s)
	case *ast.CallStmt:
		t, err := c.call(s.Call)
		if err != nil {
			return err
		}
		if t != ast.Invalid {
			c.info.Types[s.Call] = t
		}
		_, _, err = c.constant(s.Call)
		return err
	default:
		panic("check: unknown statement")
	}
	return nil
}
