// Package syntax reads Rista's linear notation into the common AST and
// formats the AST back to canonical linear text.
package syntax

import (
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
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
	KwFunc      // FUNC
	KwReturn    // RETURN
	ItemSep     // ᛫ (U+16EB), the separator of parameters and arguments
	String      // ᚛…᚜ literal; Text is the value with escapes resolved
	BadToken    // a malformed literal; Text is the diagnostic
	Float       // 2.5, 1e-9 (ADR 0009)
	KwStruct    // STRUCT (ADR 0015, 4)
	KwClass     // CLASS (ADR 0024, 段階 1)
	KwNil       // NIL
	KwSelf      // SELF (ADR 0024, 段階 2)
	KwInterface // INTERFACE (ADR 0024, 段階 4)
)

// StmtSep is the statement separator rune of the linear notation.
const StmtSep = '᛬'

// ItemSepRune separates parameters and arguments.
const ItemSepRune = '᛫'

// meaningKinds is the token kind of each meaning of a reserved word; the
// language pack (package lexicon) decides how the word is spelled.
var meaningKinds = [lexicon.NumMeanings]Kind{
	lexicon.MVar: KwVar, lexicon.MTrue: KwTrue, lexicon.MFalse: KwFalse,
	lexicon.MIf: KwIf, lexicon.MElse: KwElse, lexicon.MFor: KwFor,
	lexicon.MBreak: KwBreak, lexicon.MContinue: KwContinue,
	lexicon.MFunc: KwFunc, lexicon.MReturn: KwReturn, lexicon.MStruct: KwStruct,
	lexicon.MClass: KwClass, lexicon.MNil: KwNil, lexicon.MSelf: KwSelf, lexicon.MInterface: KwInterface,
	lexicon.MTypeInt: TypeName, lexicon.MTypeBool: TypeName, lexicon.MTypeString: TypeName,
	lexicon.MTypeFloat: TypeName, lexicon.MTypeHeap: TypeName, lexicon.MTypeSet: TypeName,
	lexicon.MTypeMap: TypeName,
}

// Token is a lexeme and where it starts.
type Token struct {
	Kind Kind
	Text string
	Pos  ast.Pos
}

// Lexer splits linear source into tokens. Whitespace is ASCII space, tab, CR
// and LF only. Reserved words are spelled as the language pack says;
// identifiers are ASCII, and in a runic pack may instead be written in the
// runes of its alphabet (ADR 0016, 決定 4).
type Lexer struct {
	src       string
	off       int
	line, col int
	unit      string
	pack      *lexicon.Pack
}

// NewLexer returns a lexer for src in the default pack, lexicon.Latin();
// unit names the source in positions.
func NewLexer(unit, src string) *Lexer { return NewLexerIn(unit, src, lexicon.Latin()) }

// NewLexerIn returns a lexer for src written in pack p.
func NewLexerIn(unit, src string, p *lexicon.Pack) *Lexer {
	return &Lexer{src: src, line: 1, col: 1, unit: unit, pack: p}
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
	case l.pack.Runic() && l.startsRunicWord(start):
		return l.runicWord(start, pos)
	case isLetter(c):
		for l.off < len(l.src) && (isLetter(l.src[l.off]) || isDigit(l.src[l.off])) {
			l.advance()
		}
		return l.word(l.src[start:l.off], pos)
	}
	for _, op := range twoCharOps {
		if c == op[0] && l.peek(1) == op[1] {
			l.advance()
			l.advance()
			return Token{Kind: Op, Text: op, Pos: pos}
		}
	}
	switch c {
	case '(', ')', '{', '}', '[', ']', '.', '+', '-', '*', '/', '%', '!', '=', '<', '>', '&', '|', '^', '~':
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
