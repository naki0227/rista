package check

import "github.com/naki0227/rista/internal/ast"

// MaxDepth is the nesting limit of package syntax (maxDepth): blocks,
// ELSE IF links, operators and calls, counted on the finished tree. The
// text parser enforces it while parsing (and also counts parentheses), but
// other front ends such as the magic circle build trees from many pieces,
// so Check measures every tree before the recursive passes run. This keeps
// the checker, the compiler of package interp and the C++ generator within
// the stack of the TinyGo build (a running program does not recurse there:
// docs/adr/0011-stack-machine.md).
const MaxDepth = 200

const tooDeep = "nesting is too deep (more than 200 levels of blocks, parentheses or operators)"

// nesting reports the first place where depth exceeds MaxDepth. It stops
// descending there, so its own recursion is bounded too.
func nesting(list []ast.Stmt, depth int) error {
	for _, s := range list {
		if err := stmtNesting(s, depth); err != nil {
			return err
		}
	}
	return nil
}

func blockNesting(b *ast.Block, depth int) error {
	if depth+1 > MaxDepth {
		return &Error{Pos: b.Pos, Msg: tooDeep}
	}
	return nesting(b.Stmts, depth+1)
}

func stmtNesting(s ast.Stmt, depth int) error {
	switch s := s.(type) {
	case *ast.VarDecl:
		return exprNesting(s.Init, depth)
	case *ast.Assign:
		return exprNesting(s.Value, depth)
	case *ast.SetIndex:
		if err := exprNesting(s.Target, depth); err != nil {
			return err
		}
		return exprNesting(s.Value, depth)
	case *ast.SetField:
		if err := exprNesting(s.Target, depth); err != nil {
			return err
		}
		return exprNesting(s.Value, depth)
	case *ast.Print:
		return exprNesting(s.Value, depth)
	case *ast.Return:
		return exprNesting(s.Value, depth)
	case *ast.CallStmt:
		return exprNesting(s.Call, depth)
	case *ast.MethodCallStmt:
		return exprNesting(s.Call, depth)
	case *ast.ClassDecl:
		for _, m := range s.Methods {
			if err := blockNesting(m.Body, depth); err != nil {
				return err
			}
		}
	case *ast.Block:
		return blockNesting(s, depth)
	case *ast.For:
		if err := exprNesting(s.Cond, depth); err != nil {
			return err
		}
		return blockNesting(s.Body, depth)
	case *ast.FuncDecl:
		return blockNesting(s.Body, depth)
	case *ast.If:
		// An ELSE IF chain nests one If in the Else of the previous one.
		for {
			if err := exprNesting(s.Cond, depth); err != nil {
				return err
			}
			if err := blockNesting(s.Then, depth); err != nil {
				return err
			}
			next, ok := s.Else.(*ast.If)
			if !ok {
				if s.Else == nil {
					return nil
				}
				return stmtNesting(s.Else, depth)
			}
			depth++
			if depth > MaxDepth {
				return &Error{Pos: next.Pos, Msg: tooDeep}
			}
			s = next
		}
	}
	return nil
}

// exprNesting checks that every operator and call in e, used depth levels
// deep, is within the limit: each is one level below its parent.
func exprNesting(e ast.Expr, depth int) error {
	var operands []ast.Expr
	switch e := e.(type) {
	case *ast.Unary:
		operands = []ast.Expr{e.X}
	case *ast.Binary:
		operands = []ast.Expr{e.X, e.Y}
	case *ast.Call:
		operands = e.Args
	case *ast.MethodCall:
		operands = append([]ast.Expr{e.X}, e.Args...)
	case *ast.Index:
		operands = []ast.Expr{e.X, e.Index}
	case *ast.Selector:
		operands = []ast.Expr{e.X}
	case *ast.ArrayLit:
		operands = e.Elems
	default:
		return nil
	}
	if depth+1 > MaxDepth {
		return &Error{Pos: e.ExprPos(), Msg: tooDeep}
	}
	for _, x := range operands {
		if err := exprNesting(x, depth+1); err != nil {
			return err
		}
	}
	return nil
}
