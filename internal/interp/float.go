package interp

import "math"

// A Float is kept in value.i (ADR 0009), so a value needs no field of its
// own for a Float and an []Float shares the storage of []Int. The IEEE 754
// bits of a negative number have every bit but the sign flipped, so that
// comparing the int64 values orders the numbers, and -0 is stored as 0.
// The comparisons therefore treat Floats like Ints, and == holds for equal
// numbers. Nothing can tell -0 from 0: both print as 0, compare equal and
// are no divisor.

const flip = math.MaxInt64

func fval(x float64) value {
	if x == 0 {
		return value{}
	}
	b := int64(math.Float64bits(x))
	if b < 0 {
		b ^= flip
	}
	return value{i: b}
}

func (v value) float() float64 {
	b := v.i
	if b < 0 {
		b ^= flip
	}
	return math.Float64frombits(uint64(b))
}

// negFloat negates a Float as stored in value.i: the stored form of -x is
// the bitwise complement of that of x, and 0 stays 0.
func negFloat(b int64) int64 {
	if b == 0 {
		return 0
	}
	return ^b
}
