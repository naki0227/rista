// Package intops implements Rista's checked Int arithmetic (ADR 0004,
// proposed option A). The interpreter, the constant checker and the C++
// runtime helpers in package cppgen must agree with these functions.
package intops

import "math"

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

// OverflowMessage is the diagnostic text for an out-of-range result.
const OverflowMessage = "integer overflow: the result is outside the Int range"
