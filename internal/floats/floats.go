// Package floats holds the rules of Float (ADR 0009) that the checker, the
// interpreter and the generated C++ share: arithmetic that never yields an
// infinity or NaN, the printed form, and the conversions.
package floats

import (
	"math"
	"strconv"
)

// Diagnostics. The C++ helpers in package cppgen use the same text.
const (
	OverflowMessage  = "float overflow: the result is too large for a Float"
	DivByZeroMessage = "float division by zero"
	IntRangeMessage  = "toInt: the Float value is outside the Int range"
	SqrtMessage      = "sqrt: the argument is negative"
	NotFloatMessage  = "readFloat: the input is not a number (an optional sign, digits, an optional fraction and exponent)"
	RangeMessage     = "readFloat: the input number is outside the Float range"
)

// Arith returns x op y for op in + - * /, or the diagnostic when the
// result would not be a finite number.
func Arith(op string, x, y float64) (float64, string) {
	var v float64
	switch op {
	case "+":
		v = x + y
	case "-":
		v = x - y
	case "*":
		v = x * y
	case "/":
		if y == 0 {
			return 0, DivByZeroMessage
		}
		v = x / y
	}
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, OverflowMessage
	}
	return v, ""
}

// Format returns the printed form of x: the shortest decimal that reads
// back as x, in fixed notation for 1e-4 <= |x| < 1e15 and in scientific
// notation (1e+20, 2.5e-07) otherwise; zero prints as 0. C++'s
// std::to_chars gives the same text with the same choice of notation.
func Format(x float64) string {
	if x == 0 {
		return "0"
	}
	if a := math.Abs(x); a >= 1e-4 && a < 1e15 {
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return strconv.FormatFloat(x, 'e', -1, 64)
}

// ToInt truncates x toward zero, or reports that it is outside the Int
// range.
func ToInt(x float64) (int64, bool) {
	if !(x >= -9223372036854775808.0 && x < 9223372036854775808.0) {
		return 0, false
	}
	return int64(x), true
}

// Parse reads a number word: an optional sign, decimal digits, an optional
// fraction "." digits and an optional exponent e[sign]digits. A number that
// is too large, or not zero but too small to be told from zero, is outside
// the Float range (std::from_chars reports both).
func Parse(w string) (float64, string) {
	i := 0
	if i < len(w) && (w[i] == '+' || w[i] == '-') {
		i++
	}
	digits := func() bool {
		start := i
		for i < len(w) && '0' <= w[i] && w[i] <= '9' {
			i++
		}
		return i > start
	}
	nonzero := false
	for k := i; k < len(w) && w[k] != 'e' && w[k] != 'E'; k++ {
		nonzero = nonzero || '1' <= w[k] && w[k] <= '9'
	}
	if !digits() {
		return 0, NotFloatMessage
	}
	if i < len(w) && w[i] == '.' {
		i++
		if !digits() {
			return 0, NotFloatMessage
		}
	}
	if i < len(w) && (w[i] == 'e' || w[i] == 'E') {
		i++
		if i < len(w) && (w[i] == '+' || w[i] == '-') {
			i++
		}
		if !digits() {
			return 0, NotFloatMessage
		}
	}
	if i != len(w) {
		return 0, NotFloatMessage
	}
	v, err := strconv.ParseFloat(w, 64)
	if err != nil || v == 0 && nonzero {
		return 0, RangeMessage
	}
	return v, ""
}
