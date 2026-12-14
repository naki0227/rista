package ast

// A heap, set or map ordered by a record (ADR 0015, stage 3: Heap[R],
// Set[R], Map[R]V) has the head keyedHead and, from bit mapShift on, a
// kind (heap, set or map) in two bits and a number in the bits above them.
// For a heap or a set the number is that of the record's definition
// (record.go). For a map it is the number of the pair (R, V) in the table
// of its program (Table), like the number of a record: the record and V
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

// keyedMapOf returns Map[k]v for a record k, adding the pair to tb if it
// is new, or Invalid when tb is nil or already holds MaxRecords pairs.
func (tb *Table) keyedMapOf(k, v Type) Type {
	if tb == nil {
		return Invalid
	}
	key := [2]Type{k, v}
	n, ok := tb.maps[key]
	if !ok {
		if len(tb.pairs) >= MaxRecords {
			return Invalid
		}
		if tb.maps == nil {
			tb.maps = map[[2]Type]Type{}
		}
		tb.pairs = append(tb.pairs, key)
		n = Type(len(tb.pairs))
		tb.maps[key] = n
	}
	return keyed(keyedMap, n)
}

// keyedPair returns the key and the value type of a map of records in tb,
// or two Invalids when tb does not have it.
func (t Type) keyedPair(tb *Table) [2]Type {
	if n := int(t >> kindShift); tb != nil && n >= 1 && n <= len(tb.pairs) {
		return tb.pairs[n-1]
	}
	return [2]Type{}
}

// Ordered reports whether values of t have an order that sort, < and the
// keys of a heap, set or map use: Int, Float, String, and a record, whose
// order is that of its fields in the order of the STRUCT; Record.Leaves.
func Ordered(t Type) bool { return HeapOf(t) != Invalid }
