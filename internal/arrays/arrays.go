// Package arrays holds the runtime diagnostics of arrays (ADR 0008) and
// of heaps, sets and maps (ADR 0015) that the interpreter and the generated
// C++ share.
package arrays

import (
	"strconv"

	"github.com/naki0227/rista/internal/floats"
)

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

// MapEmptyMessage is the diagnostic for first or last of an empty map.
const MapEmptyMessage = "the map is empty"

// KeyPrefix and KeySuffix build the diagnostic for m[k] of an Int or Float
// key k that is not in the map; the C++ helper uses the same pieces.
const (
	KeyPrefix = "key "
	KeySuffix = " is not in the map"
)

// MapKeyMessage is the diagnostic for m[k] of an Int key that is not there.
func MapKeyMessage(k int64) string { return KeyPrefix + strconv.FormatInt(k, 10) + KeySuffix }

// MapFloatKeyMessage is the diagnostic for m[k] of a Float key that is not
// there; the key is written as print writes it.
func MapFloatKeyMessage(k float64) string { return KeyPrefix + floats.Format(k) + KeySuffix }

// MapKeyHidden is the diagnostic for m[k] of a String or record key that is not
// there. The key is left out: it can be long, and it may be input that
// the message should not repeat.
const MapKeyHidden = "the key is not in the map"

// NilMessage is the diagnostic for reading or writing a field of NIL, the
// zero value of a class (ADR 0024, 6).
const NilMessage = "the object is NIL"

// DefaultElements is the default element budget of a run (ADR 0008): the
// interpreter counts arrays, heaps, sets, maps and objects against it, and
// the generated C++ counts the same things at the same places against the
// same number (ADR 0024, D0024-17 (b)).
const DefaultElements = 1 << 24

// The costs of the budget, shared by the interpreter and the generated C++
// so that the two stop at the same place. ArrayCost is what making one
// array, heap, set, map or object counts besides its elements or fields:
// an array takes about 64 bytes in the WASM build, the size of 8 Ints,
// even when it is empty. SetKeyCost is what a new key of a set counts: its
// slot takes the key and about as much again for the links of the tree.
// MapKeyCost is what a new key of a map counts: its slot takes the key,
// the value and the links of the tree. A pop or a delete gives nothing
// back (ADR 0008).
const (
	ArrayCost  = 8
	SetKeyCost = 2
	MapKeyCost = 3
)

// ArrayCostText, SetKeyCostText and MapKeyCostText are the costs in
// decimal, constants for the helpers of the generated C++
// (TestCostTexts checks them).
const (
	ArrayCostText  = "8"
	SetKeyCostText = "2"
	MapKeyCostText = "3"
)

// DefaultElementsText is DefaultElements in decimal, a constant for the
// helpers of the generated C++ (TestDefaultElementsText checks it).
const DefaultElementsText = "16777216"

// ElementLimitPrefix and ElementLimitSuffix build the diagnostic of a run
// that makes more elements than its budget around the budget.
const (
	ElementLimitPrefix = "array limit exceeded (more than "
	ElementLimitSuffix = " elements made in one run)"
)

// ElementLimitMessage is the diagnostic of a run that makes more than n
// elements.
func ElementLimitMessage(n int) string {
	return ElementLimitPrefix + strconv.Itoa(n) + ElementLimitSuffix
}
