package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A map (ADR 0015) is a rista_map_ptr<K, V>, a
// std::shared_ptr<std::map<K, V>> shared like an array. std::map orders
// its keys as std::set orders those of a set (set.go). m[k] is find, never
// operator[], so a read never adds a key; m[k] = v is insert_or_assign,
// after its map, key and value are in temporaries in that order. The
// functions of sets on a map have helpers of their own, so that the set
// helpers stay as they are.

// mapHead is emitted before the helpers of arrays, so that rista_deep of an
// array finds the overload for maps (as setHead does for sets).
const mapHead = `template <class K, class V>
using rista_map_ptr = std::shared_ptr<std::map<K, V>>;

template <class K, class V>
rista_map_ptr<K, V> rista_map_new() {
    return std::make_shared<std::map<K, V>>();
}

template <class K, class V>
rista_map_ptr<K, V> rista_deep(const rista_map_ptr<K, V>& m, const char* pos);

`

// mapFloatMissing is the diagnostic of a Float key, emitted after the
// Float helpers when the program has them, since it needs rista_fmt.
const mapFloatMissing = `[[maybe_unused]] std::string rista_map_missing(double k) {
    return "` + arrays.KeyPrefix + `" + rista_fmt(k) + "` + arrays.KeySuffix + `";
}

`

// mapRecordMissing is the diagnostic of a record key, emitted when the
// program has records. A key that is an Int, a Float or a String matches
// one of the other overloads exactly, which C++ prefers to a template.
const mapRecordMissing = `template <class K>
std::string rista_map_missing(const K&) {
    return "` + arrays.MapKeyHidden + `";
}

`

// mapHelper is emitted after the helpers of arrays and sets, whose
// rista_array, rista_array_error and rista_deep it uses.
const mapHelper = `[[maybe_unused]] std::string rista_map_missing(std::int64_t k) {
    return "` + arrays.KeyPrefix + `" + std::to_string(k) + "` + arrays.KeySuffix + `";
}

[[maybe_unused]] std::string rista_map_missing(const std::u32string&) {
    return "` + arrays.MapKeyHidden + `";
}

template <class K, class V>
rista_map_ptr<K, V> rista_deep(const rista_map_ptr<K, V>& m, const char* pos) {
    rista_charge(` + arrays.MapKeyCostText + ` * static_cast<std::int64_t>(m->size()) + ` + arrays.ArrayCostText + `, pos);
    rista_map_ptr<K, V> c = rista_map_new<K, V>();
    for (const auto& [k, v] : *m) {
        c->emplace_hint(c->end(), k, rista_deep(v, pos));
    }
    return c;
}

template <class K, class V>
V rista_map_at(const rista_map_ptr<K, V>& m, const K& k, const char* pos) {
    const auto it = m->find(k);
    if (it == m->end()) {
        rista_array_error(pos, rista_map_missing(k));
    }
    return it->second;
}

template <class K, class V>
void rista_map_put(const rista_map_ptr<K, V>& m, K k, const V& v, const char* pos) {
    if (k == K()) {
        k = K(); // -0 is stored as 0, as in the interpreter
    }
    if (m->insert_or_assign(std::move(k), v).second) {
        rista_charge(` + arrays.MapKeyCostText + `, pos);
    }
}

template <class K, class V>
V rista_map_get(const rista_map_ptr<K, V>& m, const K& k, const V& d) {
    const auto it = m->find(k);
    return it == m->end() ? d : it->second;
}

template <class K, class V>
std::int64_t rista_map_size(const rista_map_ptr<K, V>& m) {
    return static_cast<std::int64_t>(m->size());
}

template <class K, class V>
bool rista_map_has(const rista_map_ptr<K, V>& m, const K& k) {
    return m->count(k) != 0;
}

template <class K, class V>
void rista_map_delete(const rista_map_ptr<K, V>& m, const K& k) {
    m->erase(k);
}

template <class K, class V>
rista_array<K> rista_map_keys(const rista_map_ptr<K, V>& m, const char* pos) {
    rista_charge(static_cast<std::int64_t>(m->size()) + ` + arrays.ArrayCostText + `, pos);
    rista_array<K> a = rista_new<K>();
    a->reserve(m->size());
    for (const auto& kv : *m) {
        a->push_back(kv.first);
    }
    return a;
}

template <class K, class V>
K rista_map_first(const rista_map_ptr<K, V>& m, const char* pos) {
    if (m->empty()) {
        rista_array_error(pos, "` + arrays.MapEmptyMessage + `");
    }
    return m->begin()->first;
}

template <class K, class V>
K rista_map_last(const rista_map_ptr<K, V>& m, const char* pos) {
    if (m->empty()) {
        rista_array_error(pos, "` + arrays.MapEmptyMessage + `");
    }
    return m->rbegin()->first;
}

template <class K, class V>
K rista_map_atLeast(const rista_map_ptr<K, V>& m, const K& k, const K& none) {
    auto it = m->lower_bound(k);
    return it == m->end() ? none : it->first;
}

template <class K, class V>
K rista_map_above(const rista_map_ptr<K, V>& m, const K& k, const K& none) {
    auto it = m->upper_bound(k);
    return it == m->end() ? none : it->first;
}

template <class K, class V>
K rista_map_atMost(const rista_map_ptr<K, V>& m, const K& k, const K& none) {
    auto it = m->upper_bound(k);
    return it == m->begin() ? none : (--it)->first;
}

template <class K, class V>
K rista_map_below(const rista_map_ptr<K, V>& m, const K& k, const K& none) {
    auto it = m->lower_bound(k);
    return it == m->begin() ? none : (--it)->first;
}

`

// mapArgs returns the template arguments <K, V> of a map type.
func (g *gen) mapArgs(t ast.Type) string {
	return "<" + g.cppType(t.MapKey(g.info.Table)) + ", " + g.cppType(t.MapVal(g.info.Table)) + ">"
}

// mapCall returns the C++ call of get, len or copy on a map, or of a
// function of sets on a map; args are already evaluated.
func (g *gen) mapCall(e *ast.Call, args []string) string {
	g.arrays, g.maps = true, true
	name := e.Name
	switch name {
	case "len":
		name = "size"
	case "copy":
		return "rista_deep" + g.mapArgs(g.info.Types[e.Args[0]]) + "(" + args[0] + ", " + cString(e.Pos.String()) + ")"
	case "first", "last", "keys":
		args = append(args, cString(e.Pos.String()))
	}
	return "rista_map_" + name + g.mapArgs(g.info.Types[e.Args[0]]) + "(" + strings.Join(args, ", ") + ")"
}

// mapIndex emits m[k] as its own statement: the value, or the diagnostic
// of a key that is not there.
func (g *gen) mapIndex(b *block, e *ast.Index, x, k string) string {
	g.arrays, g.maps = true, true
	t := g.temp()
	b.add("const %s %s = rista_map_at%s(%s, %s, %s);", g.cppType(g.info.Types[e]), t, g.mapArgs(g.info.Types[e.X]), x, k, cString(e.Pos.String()))
	return t
}

// usesMap notes that the program needs the helpers of maps, and of the
// values of the map, if t is a map or an array of maps.
func (g *gen) usesMap(t ast.Type) {
	if b := t.Base(); b.IsMap() {
		g.arrays, g.maps = true, true
		g.uses(b.MapVal(g.info.Table))
	}
}

// floatIn reports whether t has a Float in it: as its base type, or as the
// key or in the value of a map; tb is the table of the program.
func floatIn(t ast.Type, tb *ast.Table) bool {
	b := t.Base()
	if b.IsMap() {
		return b.MapKey(tb) == ast.Float || floatIn(b.MapVal(tb), tb)
	}
	return b == ast.Float
}
