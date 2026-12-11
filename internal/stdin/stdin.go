// Package stdin holds the rules for reading standard input (ADR 0007) that
// the interpreter and the generated C++ share: the diagnostics and how a
// word becomes an Int.
package stdin

// NotUTF8Message is the diagnostic when the input is not valid UTF-8.
const NotUTF8Message = "standard input is not valid UTF-8"

// NoInputMessage is the diagnostic when fn finds nothing left to read.
func NoInputMessage(fn string) string { return fn + ": no more input" }

// NotIntMessage is the diagnostic for a word that is not an integer.
const NotIntMessage = "readInt: the input is not an integer (an optional sign and decimal digits)"

// RangeMessage is the diagnostic for an integer outside the Int range.
const RangeMessage = "readInt: the input integer is outside the Int range"

// Fault says why a word is not an Int.
type Fault int

const (
	OK         Fault = iota
	NotInt           // not an optional sign and decimal digits
	OutOfRange       // outside the signed 64-bit range
)

// ParseInt parses a word read by readInt and returns the diagnostic when
// the word is not an integer in the Int range.
func ParseInt(w string) (int64, string) {
	n, fault := Scan(w)
	switch fault {
	case NotInt:
		return 0, NotIntMessage
	case OutOfRange:
		return 0, RangeMessage
	}
	return n, ""
}

// Scan parses an integer: an optional + or - and one or more decimal
// digits, within the signed 64-bit range. readInt and toInt of a String
// share it.
func Scan(w string) (int64, Fault) {
	i, neg := 0, false
	if len(w) > 0 && (w[0] == '+' || w[0] == '-') {
		neg = w[0] == '-'
		i = 1
	}
	if i == len(w) {
		return 0, NotInt
	}
	// Accumulate as a negative number, whose range is one larger.
	// The form of the whole word is checked before its range: a long word
	// with a non-digit is not an integer (ADR 0007).
	var n int64
	const min = -1 << 63
	over := false
	for ; i < len(w); i++ {
		c := w[i]
		if c < '0' || c > '9' {
			return 0, NotInt
		}
		d := int64(c - '0')
		if over || n < (min+d)/10 {
			over = true
			continue
		}
		n = n*10 - d
	}
	if over {
		return 0, OutOfRange
	}
	if !neg {
		if n == min {
			return 0, OutOfRange
		}
		n = -n
	}
	return n, OK
}
