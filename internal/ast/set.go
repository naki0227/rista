package ast

// SetOf returns the type Set[k] (ADR 0015), or Invalid when k has no order
// that a set can use: like a heap, a set takes Int, Float, String and a
// record (keyed.go).
func SetOf(k Type) Type {
	if k.IsRecord() {
		return keyed(keyedSet, k>>mapShift)
	}
	if h := HeapOf(k); h != Invalid {
		return h + setInt - heapInt
	}
	return Invalid
}

// IsSet reports whether t is a set type. An array of sets is an array.
func (t Type) IsSet() bool { return t >= setInt && t <= setString || t.isKeyed(keyedSet) }

// SetElem returns the key type of a set type.
func (t Type) SetElem() Type {
	if t.isKeyed(keyedSet) {
		return t.keyedRecord()
	}
	return (t - setInt + heapInt).HeapElem()
}
