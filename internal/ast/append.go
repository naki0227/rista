package ast

// AppendPieces recognizes an assignment that appends to its variable,
// `s = s + x + y`: the left operand of the innermost + is the variable
// itself and no other operand mentions it. It returns the + nodes in
// source order (the first is `s + x`), or nil. The caller checks that the
// value is a String; for other types + does not append.
//
// The C++ generator emits the form as `s += x; s += y;` and the
// interpreter appends in place (ADR 0022). Both evaluate every piece
// before s changes, which is why a piece may not mention s: `s = s + s`
// and `s = s + x + s` are left as they are, and so is `s = x + s`.
func AppendPieces(s *Assign) []*Binary {
	n := 0
	e := s.Value
	for {
		sum, ok := e.(*Binary)
		if !ok || sum.Op != "+" {
			break
		}
		if Mentions(sum.Y, s.Name) {
			return nil
		}
		n++
		e = sum.X
	}
	if id, ok := e.(*Ident); !ok || id.Name != s.Name || n == 0 {
		return nil
	}
	sums := make([]*Binary, n) // in source order: the innermost + first
	for e := s.Value; n > 0; e = sums[n].X {
		n--
		sums[n] = e.(*Binary)
	}
	return sums
}

// Mentions reports whether e reads the variable name.
func Mentions(e Expr, name string) bool {
	switch e := e.(type) {
	case *Ident:
		return e.Name == name
	case *Unary:
		return Mentions(e.X, name)
	case *Binary:
		return Mentions(e.X, name) || Mentions(e.Y, name)
	case *Index:
		return Mentions(e.X, name) || Mentions(e.Index, name)
	case *Call:
		return mentionsAny(e.Args, name)
	case *Selector:
		return Mentions(e.X, name)
	case *ArrayLit:
		return mentionsAny(e.Elems, name)
	}
	return false
}

func mentionsAny(es []Expr, name string) bool {
	for _, e := range es {
		if Mentions(e, name) {
			return true
		}
	}
	return false
}
