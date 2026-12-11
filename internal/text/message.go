package text

import (
	"strconv"

	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/stdin"
)

// The runtime diagnostics of Strings. The C++ helpers in package cppgen
// build the same text from the same pieces.
const (
	IndexPrefix = "index "
	IndexMiddle = " is out of range for a string of length "

	SlicePrefix = "slice: the range "
	SliceTo     = " to "
	SliceMiddle = " is out of range for a string of length "

	OrdPrefix = "ord: the string has "
	OrdSuffix = " characters, not one"

	ChrPrefix = "chr: "
	ChrSuffix = " is not a Unicode code point (0 to 1114111, except 55296 to 57343)"

	NotIntMessage     = "toInt: the string is not an integer (an optional sign and decimal digits)"
	IntRangeMessage   = "toInt: the integer is outside the Int range"
	NotFloatMessage   = "toFloat: the string is not a number (an optional sign, digits, an optional fraction and exponent)"
	FloatRangeMessage = "toFloat: the number is outside the Float range"
)

// IndexMessage is the diagnostic for s[i] with i outside 0..n-1.
func IndexMessage(i int64, n int) string {
	return IndexPrefix + strconv.FormatInt(i, 10) + IndexMiddle + strconv.Itoa(n)
}

// SliceMessage is the diagnostic for slice(s, from, to) unless
// 0 <= from <= to <= n.
func SliceMessage(from, to int64, n int) string {
	return SlicePrefix + strconv.FormatInt(from, 10) + SliceTo + strconv.FormatInt(to, 10) + SliceMiddle + strconv.Itoa(n)
}

// OrdMessage is the diagnostic for ord of a String of n != 1 characters.
func OrdMessage(n int) string { return OrdPrefix + strconv.Itoa(n) + OrdSuffix }

// ChrMessage is the diagnostic for chr(n) when n is not a scalar value.
func ChrMessage(n int64) string { return ChrPrefix + strconv.FormatInt(n, 10) + ChrSuffix }

// ToInt parses a stored String as readInt parses a word: an optional sign
// and decimal digits. It returns the diagnostic when the String is not
// such an integer.
func ToInt(s string) (int64, string) {
	w, ok := ASCII(s)
	if !ok {
		return 0, NotIntMessage
	}
	n, fault := stdin.Scan(w)
	switch fault {
	case stdin.NotInt:
		return 0, NotIntMessage
	case stdin.OutOfRange:
		return 0, IntRangeMessage
	}
	return n, ""
}

// ToFloat parses a stored String as readFloat parses a word.
func ToFloat(s string) (float64, string) {
	w, ok := ASCII(s)
	if !ok {
		return 0, NotFloatMessage
	}
	v, fault := floats.Scan(w)
	switch fault {
	case floats.NotFloat:
		return 0, NotFloatMessage
	case floats.OutOfRange:
		return 0, FloatRangeMessage
	}
	return v, ""
}
