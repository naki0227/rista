// Package syntax reads Rista's linear notation into the common AST and
// formats the AST back to canonical linear text.
package syntax

import (
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
)

// Kind classifies a token.
type Kind int

const (
	EOF Kind = iota
	Illegal
	Ident
	Int
	Op       // operators and punctuation, see Token.Text
	StmtEnd  // ᛬ (U+16EC), the statement separator
	KwVar    // VAR
	KwTrue   // TRUE
	KwFalse  // FALSE
	TypeName // Int, Bool, String, Float, Heap, Set, Map
	KwIf     // IF
	KwElse   // ELSE
	KwFor    // FOR
	KwBreak  // BREAK
	KwContinue
	KwFunc   // FUNC
	KwReturn // RETURN
	ItemSep  // ᛫ (U+16EB), the separator of parameters and arguments
	String   // ᚛…᚜ literal; Text is the value with escapes resolved
	BadToken // a malformed literal; Text is the diagnostic
	Float    // 2.5, 1e-9 (ADR 0009)
)

// StmtSep is the statement separator rune of the linear notation.
const StmtSep = '᛬'

// ItemSepRune separates parameters and arguments.
const ItemSepRune = '᛫'

var keywords = map[string]Kind{
	"VAR":      KwVar,
	"TRUE":     KwTrue,
	"FALSE":    KwFalse,
	"Int":      TypeName,
	"Bool":     TypeName,
	"String":   TypeName,
	"Float":    TypeName,
	"Heap":     TypeName, // Heap[T], ADR 0015
	"Set":      TypeName, // Set[K], ADR 0015
	"Map":      TypeName, // Map[K]V, ADR 0015
	"IF":       KwIf,
	"ELSE":     KwElse,
	"FOR":      KwFor,
	"BREAK":    KwBreak,
	"CONTINUE": KwContinue,
	"FUNC":     KwFunc,
	"RETURN":   KwReturn,
}

// Token is a lexeme and where it starts.
type Token struct {
	Kind Kind
	Text string
	Pos  ast.Pos
}

// Lexer splits linear source into tokens. Whitespace is ASCII space, tab, CR
// and LF only; identifiers are ASCII for now (rune vocabulary comes later).
type Lexer struct {
	src       string
	off       int
	line, col int
	unit      string
}

// NewLexer returns a lexer for src; unit names the source in positions.
func NewLexer(unit, src string) *Lexer {
	return &Lexer{src: src, line: 1, col: 1, unit: unit}
}

func (l *Lexer) pos() ast.Pos { return ast.Pos{Unit: l.unit, Line: l.line, Col: l.col} }

// own returns text, a part of the source, as a string of its own. The
// syntax tree keeps the names and numbers of a program, and the tree is
// alive while the program runs: with parts of the source in it, the
// collector of the TinyGo build would find a reference into the source for
// every name, and each one costs it the distance to the end of the source
// (docs/adr/0013-string-values.md).
func own(text string) string { return strings.Clone(text) }

func (l *Lexer) peek(ahead int) byte {
	if l.off+ahead < len(l.src) {
		return l.src[l.off+ahead]
	}
	return 0
}

// advance consumes one code point (or one invalid byte) and updates the
// position.
func (l *Lexer) advance() {
	if l.src[l.off] == '\n' {
		l.off++
		l.line++
		l.col = 1
		return
	}
	_, size := utf8.DecodeRuneInString(l.src[l.off:])
	l.off += size
	l.col++
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }
func isDigit(c byte) bool { return '0' <= c && c <= '9' }
func isLetter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_'
}

var twoCharOps = [...]string{":=", "==", "!=", "<=", ">=", "&&", "||", "<<", ">>"}

// Next returns the next token.
func (l *Lexer) Next() Token {
	for l.off < len(l.src) && isSpace(l.src[l.off]) {
		l.advance()
	}
	pos := l.pos()
	start := l.off
	if start == len(l.src) {
		return Token{Kind: EOF, Pos: pos}
	}
	c := l.src[start]
	switch {
	case isDigit(c):
		return l.number(start, pos)
	case isLetter(c):
		for l.off < len(l.src) && (isLetter(l.src[l.off]) || isDigit(l.src[l.off])) {
			l.advance()
		}
		text := l.src[start:l.off]
		if kind, ok := keywords[text]; ok {
			return Token{Kind: kind, Text: text, Pos: pos}
		}
		return Token{Kind: Ident, Text: own(text), Pos: pos}
	}
	for _, op := range twoCharOps {
		if c == op[0] && l.peek(1) == op[1] {
			l.advance()
			l.advance()
			return Token{Kind: Op, Text: op, Pos: pos}
		}
	}
	switch c {
	case '(', ')', '{', '}', '[', ']', '+', '-', '*', '/', '%', '!', '=', '<', '>', '&', '|', '^', '~':
		l.advance()
		return Token{Kind: Op, Text: string(c), Pos: pos}
	}
	r, size := utf8.DecodeRuneInString(l.src[start:])
	if r == StringOpen {
		return l.stringLit(pos)
	}
	l.advance()
	if r == StmtSep {
		return Token{Kind: StmtEnd, Text: string(r), Pos: pos}
	}
	if r == ItemSepRune {
		return Token{Kind: ItemSep, Text: string(r), Pos: pos}
	}
	return Token{Kind: Illegal, Text: l.src[start : start+size], Pos: pos}
}

// number reads an Int literal, or a Float literal when the digits are
// followed by a fraction, an exponent or both (ADR 0009):
// digits [ "." digits ] [ ("e" | "E") [ "+" | "-" ] digits ].
func (l *Lexer) number(start int, pos ast.Pos) Token {
	digits := func() {
		for l.off < len(l.src) && isDigit(l.src[l.off]) {
			l.advance()
		}
	}
	digits()
	kind := Int
	if l.peek(0) == '.' && isDigit(l.peek(1)) {
		l.advance()
		digits()
		kind = Float
	}
	if e := l.peek(0); e == 'e' || e == 'E' {
		n := 1
		if s := l.peek(1); s == '+' || s == '-' {
			n = 2
		}
		if isDigit(l.peek(n)) {
			for ; n > 0; n-- {
				l.advance()
			}
			digits()
			kind = Float
		}
	}
	return Token{Kind: kind, Text: own(l.src[start:l.off]), Pos: pos}
}
