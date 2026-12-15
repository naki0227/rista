package syntax

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// HeaderKind is the kind of statement a Header opens.
type HeaderKind int

const (
	HeaderIf     HeaderKind = iota + 1 // IF cond
	HeaderElse                         // ELSE
	HeaderElseIf                       // ELSE IF cond
	HeaderFor                          // FOR [cond]
	HeaderFunc                         // FUNC name(params) [Type]
)

// Header is the first part of a statement whose block is written
// elsewhere, as in a magic circle, where the block is a child circle.
type Header struct {
	Kind HeaderKind
	Pos  ast.Pos
	Cond ast.Expr      // IF, ELSE IF and FOR (nil for a FOR without condition)
	Func *ast.FuncDecl // FUNC, with an empty body
}

// ParseHeader reads text that is exactly a statement header: IF cond,
// ELSE, ELSE IF cond, FOR [cond] or FUNC name(params) [Type], without the
// block. ok is false (and err nil) when text does not start with one of
// these keywords or contains a block, so the caller can read it as a
// whole statement instead.
func ParseHeader(unit, text string) (h *Header, ok bool, err error) {
	return ParseHeaderIn(unit, text, lexicon.Latin())
}

// ParseHeaderIn is ParseHeader for text written in pack pk.
func ParseHeaderIn(unit, text string, pk *lexicon.Pack) (h *Header, ok bool, err error) {
	return ParseHeaderWith(unit, text, pk, nil)
}

// ParseHeaderWith is ParseHeaderIn for a header that is a fragment of
// the program of sc: it may use the STRUCTs declared before it in other
// fragments, and adds to the table of sc.
func ParseHeaderWith(unit, text string, pk *lexicon.Pack, sc *Scope) (h *Header, ok bool, err error) {
	p := newParserWith(unit, text, pk, sc)
	h = &Header{Pos: p.tok.Pos}
	switch p.tok.Kind {
	case KwIf:
		h.Kind = HeaderIf
		p.next()
		if h.Cond, err = p.expr(); err != nil {
			return nil, true, err
		}
	case KwElse:
		h.Kind = HeaderElse
		p.next()
		if p.tok.Kind == KwIf {
			h.Kind = HeaderElseIf
			p.next()
			if h.Cond, err = p.expr(); err != nil {
				return nil, true, err
			}
		}
	case KwFor:
		h.Kind = HeaderFor
		p.next()
		if p.tok.Kind != EOF && p.tok.Kind != StmtEnd {
			if h.Cond, err = p.expr(); err != nil {
				return nil, true, err
			}
		}
	case KwFunc:
		h.Kind = HeaderFunc
		// Parse the signature with an empty block appended, then drop it.
		q := newParserWith(unit, text+" {}", pk, sc)
		d, err := q.funcDecl()
		if err != nil {
			return nil, true, err
		}
		if q.tok.Kind != EOF || len(d.Body.Stmts) > 0 {
			return nil, false, nil
		}
		h.Func = d
		return h, true, nil
	default:
		return nil, false, nil
	}
	if p.isOp("{") {
		return nil, false, nil // a whole statement with its block
	}
	if p.tok.Kind == StmtEnd {
		p.next()
	}
	if p.tok.Kind != EOF {
		return nil, true, p.unexpected("end of segment")
	}
	return h, true, nil
}
