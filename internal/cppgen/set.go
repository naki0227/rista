package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A set (ADR 0015) is a rista_set_ptr<K>, a std::shared_ptr<std::set<K>>
// shared like an array (rista_set is the store into an array).
// std::set orders Ints and Floats as numbers and std::u32string by code
// point, as the interpreter does, and holds -0 and 0 as one key, which
// prints as 0. The bounds come from lower_bound and upper_bound: the key
// before them, for atMost and below, is one step back.

// setHead is emitted before the helpers of arrays, so that rista_deep of an
// array, which copies its elements with rista_deep, finds the overload for
// sets. Like every helper text it is a constant (textlib.go).
const setHead = `template <class K>
using rista_set_ptr = std::shared_ptr<std::set<K>>;

template <class K>
rista_set_ptr<K> rista_set_new() {
    return std::make_shared<std::set<K>>();
}

template <class K>
rista_set_ptr<K> rista_deep(const rista_set_ptr<K>& s, const char* pos);

`

// setHelper is emitted after the helpers of arrays, whose rista_array and
// rista_array_error it uses.
const setHelper = `template <class K>
rista_set_ptr<K> rista_deep(const rista_set_ptr<K>& s, const char* pos) {
    rista_charge(` + arrays.SetKeyCostText + ` * static_cast<std::int64_t>(s->size()) + ` + arrays.ArrayCostText + `, pos);
    return std::make_shared<std::set<K>>(*s);
}

template <class K>
std::int64_t rista_set_size(const rista_set_ptr<K>& s) {
    return static_cast<std::int64_t>(s->size());
}

template <class K>
void rista_set_add(const rista_set_ptr<K>& s, const K& k, const char* pos) {
    if (s->insert(k).second) {
        rista_charge(` + arrays.SetKeyCostText + `, pos);
    }
}

template <class K>
void rista_set_delete(const rista_set_ptr<K>& s, const K& k) {
    s->erase(k);
}

template <class K>
bool rista_set_has(const rista_set_ptr<K>& s, const K& k) {
    return s->count(k) != 0;
}

template <class K>
rista_array<K> rista_set_keys(const rista_set_ptr<K>& s, const char* pos) {
    rista_charge(static_cast<std::int64_t>(s->size()) + ` + arrays.ArrayCostText + `, pos);
    return std::make_shared<std::vector<K>>(s->begin(), s->end());
}

template <class K>
K rista_set_first(const rista_set_ptr<K>& s, const char* pos) {
    if (s->empty()) {
        rista_array_error(pos, "` + arrays.SetEmptyMessage + `");
    }
    return *s->begin();
}

template <class K>
K rista_set_last(const rista_set_ptr<K>& s, const char* pos) {
    if (s->empty()) {
        rista_array_error(pos, "` + arrays.SetEmptyMessage + `");
    }
    return *s->rbegin();
}

template <class K>
K rista_set_atLeast(const rista_set_ptr<K>& s, const K& k, const K& none) {
    auto it = s->lower_bound(k);
    return it == s->end() ? none : *it;
}

template <class K>
K rista_set_above(const rista_set_ptr<K>& s, const K& k, const K& none) {
    auto it = s->upper_bound(k);
    return it == s->end() ? none : *it;
}

template <class K>
K rista_set_atMost(const rista_set_ptr<K>& s, const K& k, const K& none) {
    auto it = s->upper_bound(k);
    return it == s->begin() ? none : *--it;
}

template <class K>
K rista_set_below(const rista_set_ptr<K>& s, const K& k, const K& none) {
    auto it = s->lower_bound(k);
    return it == s->begin() ? none : *--it;
}

`

// setCall returns the C++ call of a function of sets, or of len on a set;
// args are already evaluated.
func (g *gen) setCall(e *ast.Call, args []string) string {
	g.arrays, g.sets = true, true
	name := e.Name
	switch name {
	case "len":
		name = "size"
	case "first", "last", "add", "keys":
		args = append(args, cString(e.Pos.String()))
	}
	return "rista_set_" + name + "<" + g.cppType(g.info.Types[e.Args[0]].SetElem()) + ">(" + strings.Join(args, ", ") + ")"
}

// uses notes that the program needs the helpers of a type that a variable,
// a parameter or a result has.
func (g *gen) uses(t ast.Type) {
	if t.IsRef() {
		g.arrays = true
	}
	if t.Base().IsSet() {
		g.sets = true
	}
	g.usesMap(t)
}
