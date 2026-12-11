package syntax

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// word returns the token for a scanned word: a reserved word or type name
// of the pack, or else an identifier.
func (l *Lexer) word(text string, pos ast.Pos) Token {
	if m, ok := l.pack.Lookup(text); ok {
		return Token{Kind: meaningKinds[m], Text: text, Pos: pos}
	}
	return Token{Kind: Ident, Text: own(text), Pos: pos}
}

// startsRunicWord reports whether a word of a runic pack starts at off: an
// ASCII letter, a rune letter, or a rune kept back for numerals (which
// runicWord reports).
func (l *Lexer) startsRunicWord(off int) bool {
	if isLetter(l.src[off]) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(l.src[off:])
	return lexicon.IsRuneLetter(r) || lexicon.IsReservedRune(r)
}

// runicWord reads a word of a runic pack (ADR 0016, 決定 4): ASCII letters,
// digits and underscores, or runes of the pack's alphabet with digits and
// underscores, but not both kinds of letter. Any rune letter is read as
// part of the word, so that a rune outside the alphabet or a reserved rune
// gets a message of its own.
func (l *Lexer) runicWord(start int, pos ast.Pos) Token {
	var ascii, runes bool
	bad := rune(-1)
	for l.off < len(l.src) {
		c := l.src[l.off]
		if isLetter(c) || isDigit(c) {
			ascii = ascii || isLetter(c) && c != '_'
			l.advance()
			continue
		}
		r, _ := utf8.DecodeRuneInString(l.src[l.off:])
		if !lexicon.IsRuneLetter(r) && !lexicon.IsReservedRune(r) {
			break
		}
		runes = true
		if bad < 0 && !l.pack.IdentRune(r) {
			bad = r
		}
		l.advance()
	}
	text := l.src[start:l.off]
	switch {
	case bad >= 0 && lexicon.IsReservedRune(bad):
		return Token{Kind: BadToken, Text: "the rune " + runeName(bad) + " is reserved: numerals and bind-runes are not defined yet", Pos: pos}
	case bad >= 0:
		return Token{Kind: BadToken, Text: "the rune " + runeName(bad) + " is not in the alphabet of pack " + l.pack.ID, Pos: pos}
	case ascii && runes:
		return Token{Kind: BadToken, Text: "the word " + quote(text) + " mixes runes and Latin letters", Pos: pos}
	}
	return l.word(text, pos)
}

// runeName writes r with its code point, as in ᚨ (U+16A8).
func runeName(r rune) string {
	hex := strings.ToUpper(strconv.FormatUint(uint64(r), 16))
	return string(r) + " (U+" + hex + ")"
}
