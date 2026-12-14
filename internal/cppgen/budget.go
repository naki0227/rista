package cppgen

import (
	"strconv"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// The element budget (ADR 0008; ADR 0024, D0024-17 (b)). The generated
// program counts what it makes against the interpreter's budget, at the
// interpreter's places and with its costs (package arrays), in one
// counter for arrays, heaps, sets, maps and objects, and stops with the
// interpreter's diagnostic and exit status 1 at the allocation that
// spends it. Each place adds once and compares once:
//
//   - an array literal of n elements: n + 8, after its elements, at the
//     literal (arrayLit);
//   - VAR of an array, a heap, a set or a map without a value: 8, at the
//     VAR (zeroValue);
//   - push onto an array or a heap: 1, at the call (rista_push,
//     rista_heap_push);
//   - copy: n + 8 for an array or a heap of n, 2n + 8 for a set and 3n + 8
//     for a map of n keys, and the same again for every array, heap, set
//     or map inside, at the call (rista_deep);
//   - fill(n ᛫ v): n + 8, then a copy of v for each element when v is an
//     array, a heap, a set or a map, at the call (rista_fill); an n above
//     the budget stops at once without counting, as the interpreter does;
//   - chars(s): len(s) + 8, keys(s) and keys(m): len + 8, at the call
//     (rista_chars, rista_set_keys, rista_map_keys);
//   - a new key: 2 for add(s ᛫ k), 3 for m[k] = v, at the call and at
//     m[k] (rista_set_add, rista_map_put); a key that is there counts
//     nothing;
//   - an object: 8 + the number of its fields, at the call
//     (rista_new_object, class.go).
//
// Pop, delete and the end of a scope give nothing back. Records, Strings
// and the values that sort, reverse, join or slice make count nothing here
// (Strings have a budget of their own in the interpreter).

// budgetHelper is emitted once when the program uses arrays, before every
// other helper of arrays, sets, maps and objects.
const budgetHelper = `[[maybe_unused]] std::int64_t rista_elements = 0;

[[maybe_unused]] [[noreturn]] void rista_budget_spent(const char* pos) {
    std::cout.flush();
    std::cerr << pos << ": ` + arrays.ElementLimitPrefix + arrays.DefaultElementsText + arrays.ElementLimitSuffix + `\n";
    std::exit(1);
}

[[maybe_unused]] inline void rista_charge(std::int64_t n, const char* pos) {
    rista_elements += n;
    if (rista_elements > INT64_C(` + arrays.DefaultElementsText + `)) {
        rista_budget_spent(pos);
    }
}

`

// charge emits the count of n elements against the budget, at pos.
func (b *block) charge(n int, pos ast.Pos) {
	b.add("rista_charge(%sLL, %s);", strconv.Itoa(n), cString(pos.String()))
}

// zeroValue returns the zero value of a variable of type t that VAR
// declares at pos without a value. A new array, heap, set or map counts
// arrays.ArrayCost against the budget, as in the interpreter.
func (g *gen) zeroValue(b *block, t ast.Type, pos ast.Pos) string {
	if t.IsRef() || t.IsSet() || t.IsMap() {
		g.arrays = true // the helpers of the budget
	}
	switch {
	case t.IsMap():
		b.charge(arrays.ArrayCost, pos)
		return "rista_map_new" + g.mapArgs(t) + "()"
	case t.IsSet():
		b.charge(arrays.ArrayCost, pos)
		return "rista_set_new<" + g.cppType(t.SetElem()) + ">()"
	case t.IsRef():
		b.charge(arrays.ArrayCost, pos)
		return "rista_new<" + g.cppType(elemType(t)) + ">()"
	case t.IsRecord():
		return g.cppType(t) + "{}"
	case t.IsObject():
		return "nullptr"
	case t == ast.Bool:
		return "false"
	case t == ast.String:
		return "std::u32string()"
	}
	return "0"
}
