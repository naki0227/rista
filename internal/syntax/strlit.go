package syntax

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
)

// String literals are written between the Ogham feather marks ᚛ and ᚜
// (ADR 0006).
const (
	StringOpen  = '᚛'
	StringClose = '᚜'
)

// stringLit reads a literal after the opening mark at pos. Escapes are \n,
// \\ and \᚜. A line break, a control character other than tab, a
// bidirectional control or invalid UTF-8 inside the literal is an error.
func (l *Lexer) stringLit(pos ast.Pos) Token {
	l.advance() // ᚛
	var b strings.Builder
	for {
		if l.off == len(l.src) {
			return Token{Kind: BadToken, Text: "unterminated string literal: expected ᚜", Pos: pos}
		}
		at := l.pos()
		r, size := utf8.DecodeRuneInString(l.src[l.off:])
		switch {
		case r == StringClose:
			l.advance()
			return Token{Kind: String, Text: b.String(), Pos: pos}
		case r == '\\':
			l.advance()
			if l.off == len(l.src) {
				return Token{Kind: BadToken, Text: "unterminated string literal: expected ᚜", Pos: pos}
			}
			e, _ := utf8.DecodeRuneInString(l.src[l.off:])
			switch e {
			case 'n':
				b.WriteByte('\n')
			case '\\':
				b.WriteByte('\\')
			case StringClose:
				b.WriteRune(StringClose)
			default:
				return Token{Kind: BadToken, Text: `unknown escape in string literal: use \n, \\ or \᚜`, Pos: at}
			}
			l.advance()
		case r == utf8.RuneError && size <= 1:
			return Token{Kind: BadToken, Text: "invalid UTF-8 byte 0x" + hex(uint32(l.src[l.off]), 2) + " in string literal", Pos: at}
		case r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029:
			return Token{Kind: BadToken, Text: `line break in string literal: write \n`, Pos: at}
		case r < 0x20 && r != '\t' || r == 0x7f || 0x80 <= r && r < 0xa0:
			return Token{Kind: BadToken, Text: "control character U+" + hex(uint32(r), 4) + " in string literal", Pos: at}
		case isBidiControl(r):
			return Token{Kind: BadToken, Text: "bidirectional control character U+" + hex(uint32(r), 4) + " in string literal", Pos: at}
		default:
			b.WriteString(l.src[l.off : l.off+size])
			l.advance()
		}
	}
}

// isBidiControl reports the Unicode Bidi_Control characters: ALM, LRM, RLM,
// the embeddings and overrides, and the isolates.
func isBidiControl(r rune) bool {
	return r == 0x061c || r == 0x200e || r == 0x200f ||
		0x202a <= r && r <= 0x202e || 0x2066 <= r && r <= 0x2069
}

func hex(v uint32, width int) string {
	h := strings.ToUpper(strconv.FormatUint(uint64(v), 16))
	return strings.Repeat("0", max(0, width-len(h))) + h
}

// QuoteString writes s as a literal that reads back as s.
func QuoteString(s string) string {
	var b strings.Builder
	b.WriteRune(StringOpen)
	for _, r := range s {
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\\':
			b.WriteString(`\\`)
		case StringClose:
			b.WriteString(`\᚜`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteRune(StringClose)
	return b.String()
}
