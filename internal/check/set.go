package check

import "github.com/naki0227/rista/internal/ast"

// Sets (ADR 0015) are ordered sets of Int, Float or String keys. Like
// arrays they are references, and len, copy and fill take them as they take
// arrays. The functions of their own:
//
//	add(s Set[K] ᛫ k K)       delete(s Set[K] ᛫ k K)     has(s Set[K] ᛫ k K) Bool
//	keys(s Set[K]) []K        first(s Set[K]) K          last(s Set[K]) K
//	atLeast(s Set[K] ᛫ k K ᛫ none K) K, and above, atMost and below alike
//
// A set is not a sequence: it has no index and is not printed or compared;
// keys(s) gives its keys in order. The functions of sets but add take maps
// too (map.go).

// The parameters and results of the functions of sets and maps are written
// with types of their own, which stand for the set or map that the call
// takes, its key type K and the value type V of a map. They are negative,
// so no real type is one of them.
const (
	anySet     ast.Type = -1 - iota // any set; it decides K
	setKeyType                      // K
	setKeys                         // []K
	anyOrdered                      // any set or map; it decides K (and V)
	anyMap                          // any map; it decides K and V (map.go)
	mapValType                      // V
)

var (
	setKey       = []ast.Type{anySet, setKeyType}
	orderedOnly  = []ast.Type{anyOrdered}
	orderedKey   = []ast.Type{anyOrdered, setKeyType}
	orderedBound = []ast.Type{anyOrdered, setKeyType, setKeyType}
)

// setResult returns the result type of a predeclared function whose
// result is r, for a call on a set or map of keys of type key and values
// of type val.
func setResult(r, key, val ast.Type) ast.Type {
	switch r {
	case setKeyType:
		return key
	case setKeys:
		return ast.ArrayOf(key)
	case mapValType:
		return val
	}
	return r
}

// collection returns what an argument of type t that stands for want
// should have been, or "" if it is one.
func collection(want, t ast.Type) string {
	switch {
	case want == anySet && !t.IsSet():
		return "a set"
	case want == anyMap && !t.IsMap():
		return "a map"
	case want == anyOrdered && !t.IsSet() && !t.IsMap():
		return "a set or a map"
	}
	return ""
}

// orderedHint points a call of a function of arrays or heaps on a set or a
// map, or of add on a map, to the function that does the same.
func orderedHint(name string, t ast.Type) string {
	m := t.IsMap()
	if !t.IsSet() && !m {
		return ""
	}
	switch {
	case name == "push" && m, name == "add" && m:
		return "; set a value with m[k] = v"
	case name == "push":
		return "; add a key with add(s᛫ k)"
	case (name == "pop" || name == "top") && m:
		return "; read a key with first(m) or last(m)"
	case name == "pop" || name == "top":
		return "; read a key with first(s) or last(s)"
	}
	return ""
}
