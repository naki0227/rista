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
		// The linear parser already rejects this; other front ends may not.
		if len(c.scopes) != 1 || c.fn != nil {
			return errorf(s.Pos, "FUNC is only allowed at the top level, not inside a block")
		}
		return c.funcBody(s)
	case *ast.Return:
		return c.returnStmt(s)
	case *ast.MethodCallStmt:
		return c.methodCallStmt(s)
	case *ast.CallStmt:
		_, isClass := c.classes[s.Call.Name]
		if _, ok := c.records[s.Call.Name]; ok || isClass || builtins[s.Call.Name].pure {
			return errorf(s.Call.Pos, "the value of %s(...) is not used", s.Call.Name)
		}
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
