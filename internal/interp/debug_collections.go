//go:build ristadebug

package interp

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// The contents of a Heap, a Set and a Map in the step debugger (ADR 0018,
// stage 4, Q6). The form is a draft until the owner answers Q6:
//
//   - A Heap as "(size n) [a b c]" in the order it stores its elements,
//     a binary min-heap (heap.go): the smallest first, the rest not
//     sorted. Sorting them would take O(n log n) at every pause.
//   - A Set as "(size n) {a b c}" in its order, the order of keys.
//   - A Map as "(size n) {k: v k: v}" in the order of its keys.
//
// The size comes first, so that it shows even when the elements are cut.
// As for arrays, the elements that do not fit are not visited: a walk of
// the tree goes down at most its height (less than 46) before the first
// key, and stops once the width is used up. There is no paging yet; how
// many elements one page shows is Q6.

// size writes "(size n) ".
func (w *shower) size(n int) {
	w.put("(size " + strconv.Itoa(n) + ") ")
}

// heap writes the elements of h, of type elem, in the order they are stored.
func (w *shower) heap(h *array, elem ast.Type) {
	n := 0
	if h != nil {
		n = h.len()
	}
	w.size(n)
	w.put("[")
	for k := 0; k < n && !w.cut; k++ {
		if k > 0 {
			w.put(" ")
		}
		w.value(h.get(k), elem)
	}
	w.put("]")
}

// collection writes the keys of a Set, or the keys and values of a Map,
// of type t, in the order of the keys.
func (w *shower) collection(a *array, t ast.Type) {
	if a == nil || a.tree == nil {
		w.size(0)
		w.put("{}")
		return
	}
	w.size(a.tree.count) // a Set or a Map keeps freed slots (tree.go)
	w.put("{")
	key, val := t.SetElem(), ast.Type(0)
	if t.IsMap() {
		key, val = t.MapKey(w.tb), t.MapVal(w.tb)
	}
	first := true
	w.inorder(a, a.tree.root, func(n int32) {
		if !first {
			w.put(" ")
		}
		first = false
		w.value(a.get(int(n)), key)
		if a.tree.vals != nil {
			w.put(": ")
			w.value(a.tree.vals.get(int(n)), val)
		}
	})
	w.put("}")
}

// inorder calls visit for the slots of the subtree of n in the order of
// their keys, until the width is used up.
func (w *shower) inorder(a *array, n int32, visit func(int32)) {
	if n == nilSlot || w.cut {
		return
	}
	links := a.tree.links
	w.inorder(a, links[2*n], visit)
	if w.cut {
		return
	}
	visit(n)
	w.inorder(a, links[2*n+1], visit)
}
