package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// Arrays (ADR 0008) are std::shared_ptr<std::vector<T>>, so copies of an
// array value share it, as in the interpreter. Every helper takes its
// element type explicitly: std::int64_t and long long are different types
// on some platforms, so deduction from a literal would pick the wrong one.

// arrayHelper is emitted once when the program uses arrays.
const arrayHelper = `template <class T>
using rista_array = std::shared_ptr<std::vector<T>>;

[[maybe_unused]] [[noreturn]] void rista_array_error(const char* pos, const std::string& msg) {
    std::cout.flush();
    std::cerr << pos << ": " << msg << "\n";
    std::exit(1);
}

template <class T>
rista_array<T> rista_new() {
    return std::make_shared<std::vector<T>>();
}

template <class T>
rista_array<T> rista_make(std::initializer_list<T> elems) {
    return std::make_shared<std::vector<T>>(elems);
}

template <class T>
std::size_t rista_index(const rista_array<T>& a, std::int64_t i, const char* pos) {
    if (i < 0 || static_cast<std::uint64_t>(i) >= a->size()) {
        rista_array_error(pos, "` + arrays.IndexPrefix + `" + std::to_string(i) + "` + arrays.IndexMiddle + `" + std::to_string(a->size()) + "` + arrays.IndexSuffix + `");
    }
    return static_cast<std::size_t>(i);
}

template <class T>
T rista_get(const rista_array<T>& a, std::int64_t i, const char* pos) {
    return (*a)[rista_index(a, i, pos)];
}

template <class T>
void rista_set(const rista_array<T>& a, std::int64_t i, const T& v, const char* pos) {
    (*a)[rista_index(a, i, pos)] = v;
}

template <class T>
std::int64_t rista_size(const rista_array<T>& a) {
    return static_cast<std::int64_t>(a->size());
}

template <class T>
void rista_push(const rista_array<T>& a, const T& v, const char* pos) {
    rista_charge(1, pos);
    a->push_back(v);
}

template <class T>
T rista_pop(const rista_array<T>& a, const char* pos) {
    if (a->empty()) {
        rista_array_error(pos, "` + arrays.PopEmptyMessage + `");
    }
    T v = a->back();
    a->pop_back();
    return v;
}

// rista_deep copies a value; an array is copied with every array in it,
// and each counts against the budget at pos (budget.go).
template <class T>
T rista_deep(const T& v, const char* pos);
template <class T>
rista_array<T> rista_deep(const rista_array<T>& a, const char* pos);

template <class T>
T rista_deep(const T& v, const char*) {
    return v;
}

template <class T>
rista_array<T> rista_deep(const rista_array<T>& a, const char* pos) {
    rista_charge(static_cast<std::int64_t>(a->size()) + ` + arrays.ArrayCostText + `, pos);
    rista_array<T> c = rista_new<T>();
    c->reserve(a->size());
    for (const T& v : *a) {
        c->push_back(rista_deep(v, pos));
    }
    return c;
}

template <class T>
rista_array<T> rista_fill(std::int64_t n, const T& v, const char* pos) {
    if (n < 0) {
        rista_array_error(pos, "` + arrays.FillPrefix + `" + std::to_string(n) + "` + arrays.FillSuffix + `");
    }
    if (n > INT64_C(` + arrays.DefaultElementsText + `)) {
        rista_budget_spent(pos);
    }
    rista_charge(n + ` + arrays.ArrayCostText + `, pos);
    if constexpr (std::is_arithmetic_v<T>) {
        // A number is its own copy: one allocation, without a call per element.
        return std::make_shared<std::vector<T>>(static_cast<std::size_t>(n), v);
    }
    rista_array<T> a = rista_new<T>();
    a->reserve(static_cast<std::size_t>(n));
    for (std::int64_t i = 0; i < n; ++i) {
        a->push_back(rista_deep(v, pos));
    }
    return a;
}

[[maybe_unused]] void rista_put(std::int64_t v) { std::cout << v; }
[[maybe_unused]] void rista_put(bool v) { std::cout << (v ? "true" : "false"); }

template <class T>
void rista_write(const rista_array<T>& a) {
    for (std::size_t i = 0; i < a->size(); ++i) {
        if (i > 0) {
            std::cout << ' ';
        }
        rista_put(static_cast<T>((*a)[i]));
    }
}

template <class T>
[[maybe_unused]] void rista_print(const rista_array<T>& a) {
    rista_write<T>(a);
    std::cout << '\n';
}

`

// arrayFuncs maps the array functions to their helpers.
var arrayFuncs = map[string]string{
	"push": "rista_push",
	"pop":  "rista_pop",
	"copy": "rista_deep",
	"fill": "rista_fill",
}

// arrayCall returns the C++ call of len on an array or a heap, push, pop,
// copy or fill; args are already evaluated.
func (g *gen) arrayCall(e *ast.Call, args []string) string {
	g.arrays = true
	if e.Name == "len" {
		return "rista_size<" + g.cppType(elemType(g.info.Types[e.Args[0]])) + ">(" + args[0] + ")"
	}
	elem := elemType(g.info.Types[e.Args[0]])
	switch e.Name {
	case "fill":
		elem = g.info.Types[e.Args[1]]
		args = append(args, cString(e.Pos.String()))
	case "pop", "push", "copy":
		args = append(args, cString(e.Pos.String()))
	}
	return arrayFuncs[e.Name] + "<" + g.cppType(elem) + ">(" + strings.Join(args, ", ") + ")"
}

// index emits a checked read of x[i] as its own statement: an element of
// an array, or a character of a String as a String of length 1.
func (g *gen) index(b *block, e *ast.Index) string {
	x := g.operand(b, e.X, e.Index) // ref.go: an element of an array is not copied
	i := g.expr(b, e.Index)
	if g.info.Types[e.X].IsMap() {
		return g.mapIndex(b, e, x, i)
	}
	elem := g.info.Types[e]
	t := g.temp()
	if g.info.Types[e.X] == ast.String {
		g.need("rista_char")
		b.add("const std::u32string %s = rista_char(%s, %s, %s);", t, x, i, cString(e.Pos.String()))
		return t
	}
	g.arrays = true
	b.add("const %s %s = rista_get<%s>(%s, %s, %s);", g.cppType(elem), t, g.cppType(elem), x, i, cString(e.Pos.String()))
	return t
}

// arrayLit emits a new array holding the elements, left to right, and
// counts it against the budget once they are all evaluated, as the
// interpreter does.
func (g *gen) arrayLit(b *block, e *ast.ArrayLit) string {
	g.arrays = true
	elems := make([]string, len(e.Elems))
	for i, x := range e.Elems {
		elems[i] = g.expr(b, x)
	}
	b.charge(len(e.Elems)+arrays.ArrayCost, e.Pos)
	t := g.temp()
	typ := g.info.Types[e]
	b.add("const %s %s = rista_make<%s>({%s});", g.cppType(typ), t, g.cppType(typ.Elem()), strings.Join(elems, ", "))
	return t
}

// setIndex emits `a[i]... = v`: the array, the index and the value are
// evaluated in that order, then the index is checked by the store.
func (g *gen) setIndex(b *block, s *ast.SetIndex) {
	g.arrays = true
	x, ok := g.fieldRef(b, s.Target.X, s.Target.Index, s.Value) // class.go: a field is not copied
	if !ok {
		x = g.expr(b, s.Target.X)
	}
	i := g.expr(b, s.Target.Index)
	v := g.expr(b, s.Value)
	if m := g.info.Types[s.Target.X]; m.IsMap() {
		g.maps = true
		b.add("rista_map_put%s(%s, %s, %s, %s);", g.mapArgs(m), x, i, v, cString(s.Target.Pos.String()))
		return
	}
	elem := g.cppType(g.info.Types[s.Target])
	b.add("rista_set<%s>(%s, %s, %s, %s);", elem, x, i, v, cString(s.Target.Pos.String()))
}
