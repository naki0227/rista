package spatial

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/syntax"
)

// Classes and interfaces in a magic circle (ADR 0024, 10 and 段階 5; the
// owner's answer D0024-12: the fields go on the circumference). A CLASS is
// a circle directly inside the outermost one with CLASS and its name at the
// centre. Its fields are the segments on its circumference, read clockwise
// from ᛭, in the order that Name(...) takes their values; its methods are
// the circles inside it, each with a FUNC signature at its centre and its
// body drawn as a function circle's. As in the linear notation, the fields
// come before the methods. An INTERFACE is a circle directly inside the
// outermost one with INTERFACE and its name at the centre and one method
// signature per segment; it holds no circle, since its methods have no
// body. The kind is given by the word at the centre, never guessed. Each
// segment holds exactly one field or one signature: a segment with ᛬, a
// brace, a line break or no text is refused and named.

// declareObjects numbers the CLASSes and INTERFACEs drawn directly inside
// the outermost circle root, in reading order, before any text is parsed,
// as the linear parser numbers those of a program before reading it: a text
// may use a class drawn after it. A drawing whose order is not clear is
// left alone here; lowering reports it.
func (l *lowerer) declareObjects(root *node) {
	items, err := root.order(map[string]bool{})
	if err != nil {
		return
	}
	for _, it := range items {
		if it.child != nil && it.child.rect == nil && it.child.circle.Label != "" {
			l.scope.DeclareObjects(it.child.circle.ID, it.child.circle.Label, l.pack)
		}
	}
}

// centre returns the kind of the word that the centre text of n starts with.
func (l *lowerer) centre(n *node) syntax.Kind {
	return syntax.NewLexerIn(n.circle.ID, n.circle.Label, l.pack).Next().Kind
}

// object lowers a circle with CLASS Name (class) or INTERFACE Name at its
// centre: the declaration, with the fields or the method signatures on the
// circumference, and for a class the methods drawn inside it.
func (l *lowerer) object(n *node, parentDepth int, class bool) (ast.Stmt, error) {
	what, msg := "an INTERFACE", "a segment of an interface circle is one method signature, such as FUNC area() Int; got "
	if class {
		what, msg = "a CLASS", "a field is one name and its type, such as next Node; got "
	}
	if parentDepth > 0 {
		return nil, &Error{Circle: n.circle.ID, Msg: what + " circle must be directly inside the outermost circle"}
	}
	items, err := n.order(l.seen)
	if err != nil {
		return nil, err
	}
	var parts []*Segment
	var methods []*node
	for _, it := range items {
		switch {
		case it.seg == nil && !class:
			return nil, &Error{Circle: it.child.circle.ID, Msg: "an INTERFACE has no body: write only the signature of each method on its circumference, and give the bodies in a CLASS"}
		case it.seg == nil && (it.child.rect != nil || it.child.circle.Label == ""):
			return nil, &Error{Circle: it.child.circle.ID, Msg: "only methods go inside a class circle: write a signature such as FUNC m(x Int) Int at the centre of each"}
		case it.seg == nil:
			if k := l.centre(it.child); k == syntax.KwClass || k == syntax.KwInterface {
				return l.object(it.child, 1, k == syntax.KwClass) // refused: not directly inside the outermost circle
			}
			methods = append(methods, it.child)
		case len(methods) > 0:
			return nil, &Error{ID: it.seg.ID, Msg: "the fields of a CLASS come before its methods: write this field before circle " + methods[0].circle.ID + " in reading order"}
		case strings.TrimSpace(it.seg.Text) == "" || strings.ContainsAny(it.seg.Text, "{}᛬\n"):
			// One field or one signature per segment: a separator, a body or
			// nothing at all would make the drawing of a program ambiguous.
			return nil, &Error{ID: it.seg.ID, Msg: msg + strconv.Quote(it.seg.Text)}
		default:
			parts = append(parts, it.seg)
		}
	}
	s, err := l.parseDecl(n.circle.ID, n.circle.Label, " {}", parts, msg)
	if err != nil {
		return nil, err
	}
	d, _ := s.(*ast.ClassDecl) // the word at the centre makes s a ClassDecl or an InterfaceDecl; methods only a class has
	for _, m := range methods {
		fn, err := l.signature(m)
		if err != nil {
			return nil, err
		}
		if d.Field(fn.Name) >= 0 {
			return nil, &Error{Circle: m.circle.ID, Msg: d.Name + " has a field " + fn.Name + "; a method cannot have the name of a field"}
		}
		if d.Method(fn.Name) != nil {
			return nil, &Error{Circle: m.circle.ID, Msg: "duplicate method " + fn.Name + " in " + d.Name}
		}
		if fn, err = l.body(m, fn); err != nil {
			return nil, err
		}
		d.Methods = append(d.Methods, fn)
	}
	return s, nil
}

// parseDecl parses the declaration whose head is label and whose parts are
// the texts of parts, one per line of the linear form. When it does not
// parse but label followed by alone does, the first part that does not
// parse alone after label is named (msg and its text) rather than a column
// of the joined text. The full parse has declared the name of a CLASS or an
// INTERFACE already, so each probe parses in a trial scope taken before it;
// probes may add to the shared table, but the program is dropped then.
func (l *lowerer) parseDecl(id, label, alone string, parts []*Segment, msg string) (ast.Stmt, error) {
	texts := make([]string, len(parts))
	for i, p := range parts {
		texts[i] = p.Text
	}
	trial := l.scope.Trial()
	s, err := syntax.ParseStmtWith(id, label+" { "+strings.Join(texts, "᛬ ")+" }", l.pack, l.scope)
	if err == nil {
		return s, nil
	}
	if _, lerr := syntax.ParseStmtWith(id, label+alone, l.pack, trial.Trial()); lerr != nil {
		return nil, err
	}
	for _, p := range parts {
		if _, perr := syntax.ParseStmtWith(p.ID, label+" { "+p.Text+" }", l.pack, trial.Trial()); perr != nil {
			return nil, &Error{ID: p.ID, Msg: msg + strconv.Quote(p.Text)}
		}
	}
	return nil, err
}
