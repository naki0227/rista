package ast

// A map type Map[K]V (ADR 0015) keeps its key type K in its head, as a set
// does, and its value type V in the bits from mapShift on: V is any Type
// below 1<<23, so Map[Int][]Int is mapInt + ([]Int)<<mapShift. The type is
// still an integer that == compares, and it still fits the 32-bit operand
// of an instruction of package interp. A Map in V is not allowed yet, but
// the encoding holds one: lifting the ban is the one test in MapOf.

const mapShift = 8

// MapOf returns the type Map[k]v, or Invalid when k is not Int, Float or
// String, v is not a type, or v is a map or an array of maps.
func MapOf(k, v Type) Type {
	s := SetOf(k)
	if s == Invalid || v <= Invalid || v >= 1<<(31-mapShift) || v.Base().IsMap() {
		return Invalid
	}
	return s + mapInt - setInt + v<<mapShift
}

// IsMap reports whether t is a map type. An array of maps is an array.
// The placeholders of package check are negative and no map, nor is what
// Base makes of them.
func (t Type) IsMap() bool {
	h := t & headMask
	return t > 0 && t&dimsMask == 0 && h >= mapInt && h <= mapString
}

// MapKey returns the key type of a map type.
func (t Type) MapKey() Type { return (t&headMask - mapInt + setInt).SetElem() }

// MapVal returns the value type of a map type.
func (t Type) MapVal() Type { return t >> mapShift }
