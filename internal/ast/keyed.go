package ast

// A heap, set or map ordered by a record (ADR 0015, stage 3: Heap[R],
// Set[R], Map[R]V) has the head keyedHead and, from bit mapShift on, a
// kind (heap, set or map) in two bits and a number in the bits above them.
// For a heap or a set the number is that of the record's definition
// (record.go). For a map it is the number of the pair (R, V) in a table
// that every program shares, like the table of records: the record and V
// together do not fit in one Type. Every such Type stays below 1<<23, so
// it can be the value of a map, and the tests of IsHeap, IsSet, IsMap and
// IsRef stay on the bits.

const keyedHead = 15

const (
	keyedHeap = iota
	keyedSet
	keyedMap
	kindShift = mapShift + 2
)

func keyed(kind, n Type) Type { return keyedHead + kind<<mapShift + n<<kindShift }

// isKeyed reports whether t is a heap, set or map of records of the given
// kind.
func (t Type) isKeyed(kind Type) bool {
	return t > 0 && t&dimsMask == 0 && t&headMask == keyedHead && t>>mapShift&3 == kind
}

// keyedRecord returns the record type of a heap or a set of records.
func (t Type) keyedRecord() Type { return recordHead + t>>kindShift<<mapShift }

// keyedMapOf returns Map[k]v for a record k, adding the pair to the table
// if it is new, or Invalid when the table is full.
func keyedMapOf(k, v Type) Type {
	key := [2]Type{k, v}
	t := Invalid
	records.lock.lock()
	n, ok := records.maps[key]
	switch {
	case ok:
		t = keyed(keyedMap, n)
	case len(records.pairs) < MaxRecords:
		if records.maps == nil {
			records.maps = map[[2]Type]Type{}
		}
		records.pairs = append(records.pairs, key)
		n = Type(len(records.pairs))
		records.maps[key] = n
		t = keyed(keyedMap, n)
	}
	records.lock.unlock()
	return t
}

// keyedPair returns the key and the value type of a map of records.
func (t Type) keyedPair() [2]Type {
	records.lock.lock()
	p := records.pairs[t>>kindShift-1]
	records.lock.unlock()
	return p
}

// Ordered reports whether values of t have an order that sort, < and the
// keys of a heap, set or map use: Int, Float, String, and a record, whose
// order is that of its fields in the order of the STRUCT; Record.Leaves.
func Ordered(t Type) bool { return HeapOf(t) != Invalid }
