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
// keys(s) gives its keys in order.

// The parameters and results of the functions of sets are written with
// three types of their own, which stand for the set that the call takes and
// its key type K. They are negative, so no real type is one of them.
const (
	anySet     ast.Type = -1 - iota // any set; it decides K
	setKeyType                      // K
	setKeys                         // []K
)

var (
	setOnly  = []ast.Type{anySet}
	setKey   = []ast.Type{anySet, setKeyType}
	setBound = []ast.Type{anySet, setKeyType, setKeyType}
)

// setResult returns the result type of a predeclared function whose
// result is r, for a call on a set of keys of type key.
func setResult(r, key ast.Type) ast.Type {
	switch r {
	case setKeyType:
		return key
	case setKeys:
		return ast.ArrayOf(key)
	}
	return r
}

// setHint points a call of a function of arrays or heaps on a set to the
// function of sets that does the same.
func setHint(name string, t ast.Type) string {
	if !t.IsSet() {
		return ""
	}
	switch name {
	case "push":
		return "; add a key with add(s᛫ k)"
	case "pop", "top":
		return "; read a key with first(s) or last(s)"
	}
	return ""
}
