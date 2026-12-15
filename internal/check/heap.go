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
// arrays, and a heap, a set or a map or an array of them, whose order is
// not that of their values or that have no printed form yet.
func (c *checker) noOutput(name string, pos ast.Pos, t ast.Type) error {
	hint := "take its values out with pop"
	if t == ast.Nil {
		return errorf(pos, "cannot %s NIL", name)
	}
	if t.Base().IsInterface() {
		hint = name + " what its methods return, such as x.m()"
	} else if t.Base().IsClass() {
		hint = name + " its fields, such as o.x"
	} else if t.Base().IsRecord() {
		hint = name + " its fields, such as p.x"
	} else if t.IsSet() {
		hint = name + " keys(s)"
	} else if t.Base().IsSet() {
		hint = name + " the keys of each set"
	} else if t.IsMap() {
		hint = name + " keys(m)"
	} else if t.Base().IsMap() {
		hint = name + " the keys of each map"
	} else if !t.Base().IsHeap() {
		if !t.IsArray() || !t.Elem().IsArray() {
			return nil
		}
		hint = name + " each row"
	}
	return errorf(pos, "cannot %s %s; %s", name, c.str(t), hint)
}

// compareRefs rejects == and != on arrays, heaps, sets and maps, whose
// equality is not decided (ADR 0008, ADR 0015).
func compareRefs(e *ast.Binary, x, y ast.Type) error {
	switch {
	case x.IsArray() || y.IsArray():
		return errorf(e.Pos, "operator %s cannot compare arrays; compare their elements", e.Op)
	case x.IsHeap() || y.IsHeap():
		return errorf(e.Pos, "operator %s cannot compare heaps", e.Op)
	case x.IsSet() || y.IsSet():
		return errorf(e.Pos, "operator %s cannot compare sets", e.Op)
	case x.IsMap() || y.IsMap():
		return errorf(e.Pos, "operator %s cannot compare maps", e.Op)
	}
	return nil
}
