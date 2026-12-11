package check

import "github.com/naki0227/rista/internal/ast"

// Heaps (ADR 0015) are min-heaps of Int, Float or String. Like arrays they
// are references, and len and copy take them as they take arrays. The
// functions of their own:
//
//	push(h Heap[T] ᛫ v T)    pop(h Heap[T]) T    top(h Heap[T]) T
//
// A heap is not a sequence: it has no index and is not printed or
// compared; its values come out through top and pop.

// noOutput reports a value that print and write cannot show: an array of
// arrays, and a heap or an array of heaps, whose order is not that of its
// values.
func noOutput(name string, pos ast.Pos, t ast.Type) error {
	hint := "take its values out with pop"
	if !t.Base().IsHeap() {
		if !t.IsArray() || !t.Elem().IsArray() {
			return nil
		}
		hint = name + " each row"
	}
	return errorf(pos, "cannot %s %s; %s", name, t.String(), hint)
}

// compareRefs rejects == and != on arrays and heaps, whose equality is not
// decided (ADR 0008, ADR 0015).
func compareRefs(e *ast.Binary, x, y ast.Type) error {
	switch {
	case x.IsArray() || y.IsArray():
		return errorf(e.Pos, "operator %s cannot compare arrays; compare their elements", e.Op)
	case x.IsHeap() || y.IsHeap():
		return errorf(e.Pos, "operator %s cannot compare heaps", e.Op)
	}
	return nil
}
