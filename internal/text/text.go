// Package text holds the rules of String values (ADR 0006, ADR 0012) that
// the checker, the interpreter and the generated C++ share: how the
// interpreter stores a String, the conversions and the diagnostics.
//
// The interpreter keeps a String as a Go string with three bytes for
// every code point, the high byte first (a code point needs 21 bits).
// The length, the i-th character and the place of a part are then found
// in constant time, == compares the bytes, and the order of the bytes is
// the order of the code points. Text comes in as UTF-8 (literals, standard
// input) through Encode and goes out through Decode (print, write). The
// generated C++ uses std::u32string, which has the same properties.
package text

import (
	"strings"
	"unicode/utf8"
)

// Width is the number of bytes of one code point in a stored String.
const Width = 3

// Encode returns the stored form of UTF-8 text. Invalid UTF-8 does not
// reach it: literals are checked by the lexer and standard input by the
// reader.
func Encode(u string) string {
	if u == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(Width * utf8.RuneCountInString(u))
	var w [Width]byte
	for _, r := range u {
		w[0], w[1], w[2] = byte(r>>16), byte(r>>8), byte(r)
		b.Write(w[:])
	}
	return b.String()
}

// Decode returns a stored String as UTF-8.
func Decode(s string) string {
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s) / Width) // every code point is at least one byte
	for i := 0; i+Width <= len(s); i += Width {
		if r := rune(s[i])<<16 | rune(s[i+1])<<8 | rune(s[i+2]); r < utf8.RuneSelf {
			b.WriteByte(byte(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Len returns the number of code points of a stored String.
func Len(s string) int { return len(s) / Width }

// Slice returns the code points from..to-1 of a stored String; the caller
// checks the range. The result shares the memory of s: the interpreter
// copies it before it becomes a value.
func Slice(s string, from, to int) string { return s[from*Width : to*Width] }

// Rune returns code point i of a stored String.
func Rune(s string, i int) rune {
	i *= Width
	return rune(s[i])<<16 | rune(s[i+1])<<8 | rune(s[i+2])
}

// PageRunes is the number of consecutive code points on one page.
const PageRunes = 256

// Page returns the stored forms of the PageRunes code points from first,
// one after the other. The interpreter takes the one-character Strings of
// a run from such pages, so that a character does not point into the
// String it was read from.
func Page(first rune) string {
	var b strings.Builder
	b.Grow(PageRunes * Width)
	for r := first; r < first+PageRunes; r++ {
		b.WriteByte(byte(r >> 16))
		b.WriteByte(byte(r >> 8))
		b.WriteByte(byte(r))
	}
	return b.String()
}

// MaxRune is the largest code point.
const MaxRune = utf8.MaxRune

// IsScalar reports whether n is a Unicode scalar value: a code point that
// is not a surrogate, which is what a String can hold.
func IsScalar(n int64) bool {
	return 0 <= n && n <= MaxRune && !(0xD800 <= n && n <= 0xDFFF)
}

// ASCII returns the bytes of a stored String if every code point is ASCII;
// numbers are written in ASCII only.
func ASCII(s string) (string, bool) {
	b := make([]byte, 0, Len(s))
	for i := 0; i+Width <= len(s); i += Width {
		if s[i] != 0 || s[i+1] != 0 || s[i+2] >= utf8.RuneSelf {
			return "", false
		}
		b = append(b, s[i+2])
	}
	return string(b), true
}
