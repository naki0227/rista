package spatial

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// Lower validates a single circle and returns its program.
func Lower(c Circle) (*ast.Program, error) {
	return LowerDiagram(Diagram{Circles: []Circle{c}})
}

// LowerDiagram validates a diagram whose texts are in the default pack,
// lexicon.Latin(), and returns its program; see LowerDiagramIn.
func LowerDiagram(d Diagram) (*ast.Program, error) { return LowerDiagramIn(d, lexicon.Latin()) }

// LowerDiagramIn validates a diagram whose texts are written in pack pk and
// returns its program. The outermost circle holds the top-level statements
// and must not be empty. A child circle with a FUNC signature at its centre
// is that function; a segment whose text is a control header (IF cond,
// ELSE, ELSE IF cond, FOR [cond]) takes the child circle that follows it in
// reading order as its block; any other child circle is a plain block.
func LowerDiagramIn(d Diagram, pk *lexicon.Pack) (*ast.Program, error) {
	root, err := tree(d)
	if err != nil {
		return nil, err
	}
	if len(root.circle.Segments) == 0 && len(root.children) == 0 {
		return nil, &Error{Circle: root.circle.ID, Msg: "no statements on the circumference"}
	}
	l := &lowerer{seen: map[string]bool{}, pack: pk, scope: syntax.NewScope()}
	for _, c := range d.Circles {
		if c.ID != "" {
			l.seen[c.ID] = true
		}
	}
	for _, r := range d.Rects {
		l.seen[r.ID] = true
	}
	if root.circle.Label != "" {
		return nil, &Error{Circle: root.circle.ID, Msg: "the outermost circle has no centre text yet; write a function in a circle inside it"}
	}
	l.declareObjects(root)
	stmts, err := l.circle(root)
	if err != nil {
		return nil, err
	}
	return &ast.Program{Stmts: stmts, Table: l.scope.Table}, nil
}

type lowerer struct {
	seen  map[string]bool // segment, circle and rectangle IDs, which must be unique
	pack  *lexicon.Pack   // of the texts
	scope *syntax.Scope   // the program's table, its classes and the STRUCTs declared so far, by rectangles
}

func (l *lowerer) circle(n *node) ([]ast.Stmt, error) {
	items, err := n.order(l.seen)
	if err != nil {
		return nil, err
	}
	var stmts []ast.Stmt
	for i := 0; i < len(items); i++ {
		it := items[i]
		if it.child != nil && it.child.rect != nil {
			d, err := l.record(it.child.rect, n.depth)
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, d)
			continue
		}
		if it.child != nil && it.child.circle.Label != "" {
			var d ast.Stmt
			var err error
			switch k := l.centre(it.child); k {
			case syntax.KwClass, syntax.KwInterface:
				d, err = l.object(it.child, n.depth, k == syntax.KwClass)
			default:
				d, err = l.function(it.child, n.depth)
			}
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, d)
			continue
		}
		if it.child != nil {
			blk, err := l.block(it.child)
			if err != nil {
				return nil, err
			}
			stmts = append(stmts, blk)
			continue
		}
		seg := it.seg
		h, isHeader, err := syntax.ParseHeaderWith(seg.ID, seg.Text, l.pack, l.scope)
		if err != nil {
			return nil, err
		}
		if !isHeader {
			s, err := syntax.ParseStmtWith(seg.ID, seg.Text, l.pack, l.scope)
			if err != nil {
				return nil, err
			}
			if _, ok := s.(*ast.StructDecl); ok {
				return nil, &Error{ID: seg.ID, Msg: "draw a STRUCT as a rectangle inside the outermost circle, with its name inside and one field per line"}
			}
			if _, ok := s.(*ast.ClassDecl); ok {
				return nil, &Error{ID: seg.ID, Msg: "draw a CLASS as a circle inside the outermost circle, with CLASS and its name at the centre, its fields on the circumference and each method in a circle inside it"}
			}
			if _, ok := s.(*ast.InterfaceDecl); ok {
				return nil, &Error{ID: seg.ID, Msg: "draw an INTERFACE as a circle inside the outermost circle, with INTERFACE and its name at the centre and one method signature on the circumference per segment"}
			}
			if _, ok := s.(*ast.FuncDecl); ok && n.depth > 0 {
				return nil, &Error{ID: seg.ID, Msg: "FUNC is only allowed in the outermost circle"}
			}
			stmts = append(stmts, s)
			continue
		}
		if h.Kind == syntax.HeaderFunc {
			return nil, &Error{ID: seg.ID, Msg: "write a FUNC signature at the centre of a circle inside this one; that circle is its body"}
		}
		if i+1 == len(items) || items[i+1].child == nil || items[i+1].child.rect != nil || items[i+1].child.circle.Label != "" {
			return nil, &Error{ID: seg.ID, Msg: "this header needs a child circle right after it, which holds its block"}
		}
		i++
		blk, err := l.block(items[i].child)
		if err != nil {
			return nil, err
		}
		if stmts, err = attach(stmts, h, blk, seg.ID); err != nil {
			return nil, err
		}
	}
	return stmts, nil
}

// function lowers a circle whose centre holds a FUNC signature. Its unit in
// positions is the circle ID.
func (l *lowerer) function(n *node, parentDepth int) (*ast.FuncDecl, error) {
	fn, err := l.signature(n)
	if err != nil {
		return nil, err
	}
	if parentDepth > 0 {
		return nil, &Error{Circle: n.circle.ID, Msg: "a function circle must be directly inside the outermost circle, or a method circle directly inside a class circle"}
	}
	return l.body(n, fn)
}

// signature parses the FUNC signature at the centre of n.
func (l *lowerer) signature(n *node) (*ast.FuncDecl, error) {
	h, isHeader, err := syntax.ParseHeaderWith(n.circle.ID, n.circle.Label, l.pack, l.scope)
	if err != nil {
		return nil, err
	}
	if !isHeader || h.Kind != syntax.HeaderFunc {
		return nil, &Error{Circle: n.circle.ID, Msg: "the centre text must be a function signature such as FUNC f(x Int) Int"}
	}
	return h.Func, nil
}

// body lowers the body of the function or method circle n, whose signature is fn.
func (l *lowerer) body(n *node, fn *ast.FuncDecl) (*ast.FuncDecl, error) {
	blk, err := l.block(n)
	if err != nil {
		return nil, err
	}
	fn.Body = blk
	return fn, nil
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
func attach(stmts []ast.Stmt, h *syntax.Header, blk *ast.Block, id string) ([]ast.Stmt, error) {
	switch h.Kind {
	case syntax.HeaderIf:
		return append(stmts, &ast.If{Pos: h.Pos, Cond: h.Cond, Then: blk}), nil
	case syntax.HeaderFor:
		return append(stmts, &ast.For{Pos: h.Pos, Cond: h.Cond, Body: blk}), nil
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

// record lowers a rectangle to its STRUCT declaration, which later texts can use.
func (l *lowerer) record(r *Rect, parentDepth int) (*ast.StructDecl, error) {
	if parentDepth > 0 {
		return nil, &Error{Circle: r.ID, Msg: "a STRUCT rectangle must be directly inside the outermost circle"}
	}
	fields, err := r.source(l.seen)
	if err != nil {
		return nil, err
	}
	// A STRUCT has a field at least, so the label is tried with one.
	s, err := l.parseDecl(r.ID, r.Label, " { x "+l.pack.Form(lexicon.MTypeInt)+" }", fields, "a field is one name and its type, such as cost Int; got ")
	if err != nil {
		return nil, err
	}
	d, ok := s.(*ast.StructDecl)
	if !ok {
		return nil, &Error{Circle: r.ID, Msg: "the text inside a rectangle must be STRUCT and the name of the record"}
	}
	l.scope.Records[d.Name] = d.Type
	return d, nil
}
