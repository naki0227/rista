package cppgen

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A heap (ADR 0015) is the same std::shared_ptr<std::vector<T>> as an
// array, kept in heap order by std::push_heap and std::pop_heap with
// std::greater<>, so the smallest value is at the front. len and copy are
// then those of arrays (rista_size, rista_deep). The interpreter may place
// equal values otherwise, but they cannot be told apart, so the output is
// the same.

// heapHelper is emitted once when the program pushes, pops or reads the
// top of a heap. Like every helper text it is a constant (textlib.go).
const heapHelper = `template <class T>
void rista_heap_push(const rista_array<T>& h, const T& v, const char* pos) {
    rista_charge(1, pos);
    h->push_back(v);
    std::push_heap(h->begin(), h->end(), std::greater<>());
}

template <class T>
T rista_heap_top(const rista_array<T>& h, const char* pos) {
    if (h->empty()) {
        rista_array_error(pos, "` + arrays.HeapEmptyMessage + `");
    }
    return h->front();
}

template <class T>
T rista_heap_pop(const rista_array<T>& h, const char* pos) {
    T v = rista_heap_top<T>(h, pos);
    std::pop_heap(h->begin(), h->end(), std::greater<>());
    h->pop_back();
    return v;
}

`

// elemType returns the element type of an array or a heap, or the key
// type of a set.
func elemType(t ast.Type) ast.Type {
	if t.IsHeap() {
		return t.HeapElem()
	}
	if t.IsSet() {
		return t.SetElem()
	}
	return t.Elem()
}

// heapCall returns the C++ call of push, pop or top on a heap; args are
// already evaluated.
func (g *gen) heapCall(e *ast.Call, args []string) string {
	g.arrays, g.heaps = true, true
	elem := g.cppType(g.info.Types[e.Args[0]].HeapElem())
	if e.Name == "push" {
		return "rista_heap_push<" + elem + ">(" + args[0] + ", " + args[1] + ", " + cString(e.Pos.String()) + ")"
	}
	return "rista_heap_" + e.Name + "<" + elem + ">(" + args[0] + ", " + cString(e.Pos.String()) + ")"
}
