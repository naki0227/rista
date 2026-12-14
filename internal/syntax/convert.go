package syntax

import (
	"strings"

	"github.com/naki0227/rista/internal/lexicon"
)

// Convert rewrites a program written in pack from with the reserved words
// and type names of pack to (ADR 0016, 決定 5). Like Format, it lays the
// program out again. Identifiers are kept as they are, so Convert refuses
// a program with an identifier that pack to could not read back as the
// same name: one that is a reserved word or type name of to, that
// transliterates like one, or that has characters to does not allow.
// Converting into the same pack only lays the program out again.
func Convert(src string, from, to *lexicon.Pack) (string, error) {
	prog, err := ParseIn(src, from)
	if err != nil {
		return "", err
	}
	if to == from {
		// The program already reads in this pack: only the layout changes.
		// An identifier that merely transliterates like a reserved word
		// (sat beside ᛋᛅᛏ) is allowed by the lexer, so it stays.
		return FormatIn(prog, to), nil
	}
	l := NewLexerIn("", src, from)
	for t := l.Next(); t.Kind != EOF; t = l.Next() {
		// Only the word itself: a String literal whose text spells a word
		// is not the word, and an identifier is checked below.
		if m, ok := from.Lookup(t.Text); ok && t.Kind == meaningKinds[m] && to.Missing(m) {
			return "", &Error{Pos: t.Pos, Msg: "cannot convert to pack " + to.ID + ": " + m.Name() + noSpelling}
		}
		if t.Kind != Ident {
			continue
		}
		if msg := clash(t.Text, to); msg != "" {
			return "", &Error{Pos: t.Pos, Msg: "cannot convert to pack " + to.ID + ": the identifier " + quote(t.Text) + " " + msg}
		}
	}
	return FormatIn(prog, to), nil
}

// noSpelling ends the diagnostic of a word that the target pack has no
// spelling of yet (lexicon.Pack.Missing).
const noSpelling = " has no spelling there yet (no spelling yet: the pack marks the word pending)"

// NoSpellingYet reports whether err is Convert's refusal of a word that
// the target pack has no spelling of yet.
func NoSpellingYet(err error) bool {
	e, ok := err.(*Error)
	return ok && strings.HasSuffix(e.Msg, noSpelling)
}

// clash says why name cannot stay an identifier in pack p, or "".
func clash(name string, p *lexicon.Pack) string {
	if !p.ValidIdent(name) {
		return "has characters that the pack does not allow in an identifier"
	}
	key := lexicon.Translit(name)
	for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
		f := p.Form(m)
		if f == name {
			return "is a reserved word there; rename it first"
		}
		if lexicon.Translit(f) == key {
			return "transliterates like the reserved word " + quote(f) + "; rename it first"
		}
	}
	return ""
}
