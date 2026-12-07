package spatial

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/syntax"
)

// Lower validates a single circle and returns its program.
func Lower(c Circle) (*ast.Program, error) {
	return LowerDiagram(Diagram{Circles: []Circle{c}})
}

// LowerDiagram validates a diagram and returns its program. The outermost
// circle holds the top-level statements and must not be empty. A segment
// whose text is a header (IF cond, ELSE, ELSE IF cond, FOR [cond],
// FUNC name(...) [Type]) takes the child circle that follows it in reading
// order as its block; any other child circle is a plain block.
func LowerDiagram(d Diagram) (*ast.Program, error) {
	root, err := tree(d)
	if err != nil {
		return nil, err
	}
	if len(root.circle.Segments) == 0 && len(root.children) == 0 {
		return nil, &Error{Circle: root.circle.ID, Msg: "no statements on the circumference"}
	}
	l := &lowerer{seen: map[string]bool{}}
	for _, c := range d.Circles {
		if c.ID != "" {
			l.seen[c.ID] = true
		}
	}
	stmts, err := l.circle(root)
	if err != nil {
		return nil, err
	}
	return &ast.Program{Stmts: stmts}, nil
}

type lowerer struct {
	seen map[string]bool // segment and circle IDs, which must be unique
}

func (l *lowerer) circle(n *node) ([]ast.Stmt, error) {
	items, err := n.order(l.seen)
	if err != nil {
		return nil, err
	}
	var stmts []ast.Stmt
	for i := 0; i < len(items); i++ {
		it := items[i]
		if it.child != nil {
			blk, err := l.block(it.child)
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, blk)
			continue
		}
		seg := it.seg
		h, isHeader, err := syntax.ParseHeader(seg.ID, seg.Text)
		if err != nil {
			return nil, err
		}
		if !isHeader {
			s, err := syntax.ParseStmt(seg.ID, seg.Text)
			if err != nil {
				return nil, err
			}
			if _, ok := s.(*ast.FuncDecl); ok && n.depth > 0 {
				return nil, &Error{ID: seg.ID, Msg: "FUNC is only allowed in the outermost circle"}
			}
			stmts = append(stmts, s)
			continue
		}
		if i+1 == len(items) || items[i+1].child == nil {
			return nil, &Error{ID: seg.ID, Msg: "this header needs a child circle right after it, which holds its block"}
		}
		i++
		blk, err := l.block(items[i].child)
		if err != nil {
			return nil, err
		}
		if stmts, err = attach(stmts, h, blk, seg.ID, n.depth); err != nil {
			return nil, err
		}
	}
	return stmts, nil
}

func (l *lowerer) block(n *node) (*ast.Block, error) {
	stmts, err := l.circle(n)
	if err != nil {
		return nil, err
	}
	return &ast.Block{Pos: ast.Pos{Unit: n.circle.ID, Line: 1, Col: 1}, Stmts: stmts}, nil
}

// attach turns a header and its block into a statement. ELSE and ELSE IF
// extend the IF statement just before them.
func attach(stmts []ast.Stmt, h *syntax.Header, blk *ast.Block, id string, depth int) ([]ast.Stmt, error) {
	switch h.Kind {
	case syntax.HeaderIf:
		return append(stmts, &ast.If{Pos: h.Pos, Cond: h.Cond, Then: blk}), nil
	case syntax.HeaderFor:
		return append(stmts, &ast.For{Pos: h.Pos, Cond: h.Cond, Body: blk}), nil
	case syntax.HeaderFunc:
		if depth > 0 {
			return nil, &Error{ID: id, Msg: "FUNC is only allowed in the outermost circle"}
		}
		h.Func.Body = blk
		return append(stmts, h.Func), nil
	}
	var last *ast.If
	if len(stmts) > 0 {
		last, _ = stmts[len(stmts)-1].(*ast.If)
	}
	if last == nil {
		return nil, &Error{ID: id, Msg: "ELSE must come right after an IF and its child circle"}
	}
	for {
		next, ok := last.Else.(*ast.If)
		if !ok {
			break
		}
		last = next
	}
	if last.Else != nil {
		return nil, &Error{ID: id, Msg: "this IF already has an ELSE"}
	}
	if h.Kind == syntax.HeaderElse {
		last.Else = blk
	} else {
		last.Else = &ast.If{Pos: h.Pos, Cond: h.Cond, Then: blk}
	}
	return stmts, nil
}
