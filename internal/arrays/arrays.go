// Package arrays holds the runtime diagnostics of arrays (ADR 0008) and
// of heaps and sets (ADR 0015) that the interpreter and the generated C++
// share.
package arrays

import "strconv"

// IndexPrefix, IndexMiddle and IndexSuffix build the out-of-range
// diagnostic around the index and the length; the C++ helper uses the same
// pieces.
const (
	IndexPrefix = "index "
	IndexMiddle = " is out of range for an array of length "
	IndexSuffix = ""
)

// IndexMessage is the diagnostic for a[i] with i outside 0..n-1.
func IndexMessage(i int64, n int) string {
	return IndexPrefix + strconv.FormatInt(i, 10) + IndexMiddle + strconv.Itoa(n) + IndexSuffix
}

// PopEmptyMessage is the diagnostic for pop on an empty array.
const PopEmptyMessage = "pop from an empty array"

// FillPrefix and FillSuffix build the diagnostic for fill with a negative
// length.
const (
	FillPrefix = "fill: the length "
	FillSuffix = " is negative"
)

// FillMessage is the diagnostic for fill(n, v) with n < 0.
func FillMessage(n int64) string { return FillPrefix + strconv.FormatInt(n, 10) + FillSuffix }

// HeapEmptyMessage is the diagnostic for pop or top on an empty heap.
const HeapEmptyMessage = "the heap is empty"

// SetEmptyMessage is the diagnostic for first or last of an empty set.
const SetEmptyMessage = "the set is empty"
