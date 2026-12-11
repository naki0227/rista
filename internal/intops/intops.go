// Package intops implements Rista's checked Int arithmetic (ADR 0004,
// option A, accepted). The interpreter, the constant checker and the C++
// runtime helpers in package cppgen must agree with these functions.
package intops

import "math"

// Fault is why an Int operation has no result.
type Fault int

const (
	OK Fault = iota
	Overflow
	DivByZero
	ShiftCount
)

// Message is the diagnostic text for f.
func (f Fault) Message() string {
	switch f {
	case DivByZero:
		return DivByZeroMessage
	case ShiftCount:
		return ShiftMessage
	}
	return OverflowMessage
}

// OverflowMessage is the diagnostic text for an out-of-range result.
const OverflowMessage = "integer overflow: the result is outside the Int range"

// DivByZeroMessage is the diagnostic text for x / 0 and x % 0.
const DivByZeroMessage = "integer division by zero"

// Add returns x+y and whether the result is in the Int range.
func Add(x, y int64) (int64, bool) {
	if y > 0 && x > math.MaxInt64-y || y < 0 && x < math.MinInt64-y {
		return 0, false
	}
	return x + y, true
}

// Sub returns x-y and whether the result is in the Int range.
func Sub(x, y int64) (int64, bool) {
	if y < 0 && x > math.MaxInt64+y || y > 0 && x < math.MinInt64+y {
		return 0, false
	}
	return x - y, true
}

// Neg returns -x and whether the result is in the Int range.
func Neg(x int64) (int64, bool) {
	if x == math.MinInt64 {
		return 0, false
	}
	return -x, true
}

// Mul returns x*y and whether the result is in the Int range. The test is
// written with division only, as in the generated C++ (rista_mul).
func Mul(x, y int64) (int64, bool) {
	if x > 0 {
		if y > 0 && x > math.MaxInt64/y || y < 0 && y < math.MinInt64/x {
			return 0, false
		}
	} else if x < 0 {
		if y > 0 && x < math.MinInt64/y || y < 0 && y < math.MaxInt64/x {
			return 0, false
		}
	}
	return x * y, true
}

// Div returns x/y truncated toward zero. y == 0 is DivByZero and
// MinInt64 / -1 is Overflow.
func Div(x, y int64) (int64, Fault) {
	if y == 0 {
		return 0, DivByZero
	}
	if x == math.MinInt64 && y == -1 {
		return 0, Overflow
	}
	return x / y, OK
}

// Rem returns the remainder of x/y, with the sign of x. y == 0 is
// DivByZero; MinInt64 % -1 is 0, its mathematical value (ADR 0004).
func Rem(x, y int64) (int64, Fault) {
	if y == 0 {
		return 0, DivByZero
	}
	if y == -1 {
		return 0, OK
	}
	return x % y, OK
}

// IsArith reports whether op is a binary Int operator with an Int result.
func IsArith(op string) bool {
	switch op {
	case "+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>":
		return true
	}
	return false
}

// Arith applies the binary Int operator op (see IsArith).
func Arith(op string, x, y int64) (int64, Fault) {
	var v int64
	var inRange bool
	switch op {
	case "+":
		v, inRange = Add(x, y)
	case "-":
		v, inRange = Sub(x, y)
	case "*":
		v, inRange = Mul(x, y)
	case "/":
		return Div(x, y)
	case "%":
		return Rem(x, y)
	case "&":
		return x & y, OK
	case "|":
		return x | y, OK
	case "^":
		return x ^ y, OK
	case "<<":
		return Shl(x, y)
	case ">>":
		return Shr(x, y)
	default:
		panic("intops: unknown operator " + op)
	}
	if !inRange {
		return 0, Overflow
	}
	return v, OK
}

// ShiftMessage is the diagnostic text for a shift count outside 0..63.
const ShiftMessage = "shift count out of range: << and >> take a count from 0 to 63"

// Abs returns |x| and whether the result is in the Int range.
func Abs(x int64) (int64, bool) {
	if x < 0 {
		return Neg(x)
	}
	return x, true
}

// Shl returns x << n, which is x * 2^n (ADR 0010). n outside 0..63 is
// ShiftCount; a result outside the Int range is Overflow, as for *.
func Shl(x, n int64) (int64, Fault) {
	if n < 0 || n > 63 {
		return 0, ShiftCount
	}
	v := x << n
	if v>>n != x {
		return 0, Overflow
	}
	return v, OK
}

// Shr returns x >> n, which is x / 2^n rounded down (an arithmetic
// shift). n outside 0..63 is ShiftCount.
func Shr(x, n int64) (int64, Fault) {
	if n < 0 || n > 63 {
		return 0, ShiftCount
	}
	return x >> n, OK
}
