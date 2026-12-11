package ast

// HeapOf returns the type Heap[t] (ADR 0015), or Invalid when t has no
// order that a heap can use: only Int, Float and String do.
func HeapOf(t Type) Type {
	switch t {
	case Int:
		return heapInt
	case Float:
		return heapFloat
	case String:
		return heapString
	}
	return Invalid
}

// IsHeap reports whether t is a heap type. An array of heaps is an array.
func (t Type) IsHeap() bool { return t >= heapInt && t <= heapString }

// HeapElem returns the element type of a heap type.
func (t Type) HeapElem() Type {
	switch t {
	case heapInt:
		return Int
	case heapFloat:
		return Float
	case heapString:
		return String
	}
	return Invalid
}

// IsRef reports whether a value of type t is a reference to an object
// that assignment shares: an array, a heap, a set or a map.
func (t Type) IsRef() bool { return t.IsArray() || t.IsHeap() || t.IsSet() || t.IsMap() }
