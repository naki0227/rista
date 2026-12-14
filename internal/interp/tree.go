package interp

import "github.com/naki0227/rista/internal/ast"

// A set (ADR 0015) keeps its keys in an AVL tree whose nodes are slots of
// columns, not objects of their own. A tree of a million keys is then a few
// large arrays and not a million small objects, which would make every
// collection of the TinyGo build walk them (ADR 0013, ADR 0014). The keys
// are the elements of the set's array (array.go), slot n at index n, stored
// as arrays store them: Ints and Floats in ints, a Float in its ordered
// form (float.go), so one integer comparison orders both; Strings in strs,
// compared by code point like sort and <. The tree holds the rest: the
// links and heights of the slots.
//
// A slot that a delete empties goes on a free list, chained through its
// left link, and the next insert takes it, so a set does not grow while its
// size stays the same. The emptied slot of a String key is cleared, so that
// the collector can free the String.
//
// A map (map.go) is a set whose tree has one more column, vals: the value
// of the key of slot n at index n. A slot that a delete empties clears its
// value too, if the collector could free it.
//
// The functions that compare keys add to *read the bytes that the String
// comparisons may read; the caller counts them as work (set.go).

// tree is the index of the keys of a set.
type tree struct {
	links  []int32 // the children of slot n: links[2n] on the left, links[2n+1] on the right; nilSlot for none
	height []int8  // of the subtree; an AVL tree of 2^31 keys is less than 46 high
	root   int32
	free   int32 // the first free slot, or nilSlot
	count  int
	vals   *array // the values of a map, slot n at index n; nil for a set
	leaves string // the order of the leaves of a record key (compareRecord), or ""
	last   int32  // the slot of the key that the last add found or made
}

// The two children of a slot are next to each other in links, so that the
// code is written once for both sides: side 0 is the left and 1 the right,
// and 1-s is the other side of s. Code written once for each side was 1 KB
// more in the WASM build, where every access to a column is checked.

// nilSlot is the slot of no node.
const nilSlot int32 = -1

// newSet returns an empty set of keys of type k; leaves is the order of
// the leaves of k when it is a record (ast.Record.Leaves).
func newSet(k ast.Type, leaves string) *array {
	return &array{elem: k, tree: &tree{root: nilSlot, free: nilSlot, leaves: leaves}}
}

// cmp compares k with the key of slot n: negative if k comes first, zero if
// they are equal.
func (a *array) cmp(k value, n int32, read *int) int {
	if stored(a.elem) { // records (record_order.go)
		return compareRecord(k.a, a.arrs[n], a.tree.leaves, read)
	}
	if a.elem == ast.String {
		x, y := k.s.get(), a.strs[n].get()
		*read += min(len(x), len(y))
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
		return 0
	}
	switch b := a.ints[n]; {
	case k.i < b:
		return -1
	case k.i > b:
		return 1
	}
	return 0
}

// side returns the side of a node on which a key goes that compares as c
// with its key.
func side(c int) int32 {
	if c < 0 {
		return 0
	}
	return 1
}

func (t *tree) h(n int32) int8 {
	if uint32(n) < uint32(len(t.height)) {
		return t.height[n]
	}
	return 0
}

// add inserts k and reports whether it was not there; either way the slot
// of k is then in a.tree.last.
func (a *array) add(k value, read *int) bool {
	count := a.tree.count
	a.tree.root = a.insert(a.tree.root, k, read)
	return a.tree.count != count
}

// insert adds k to the subtree of n, if it is not there, and returns the
// new root of the subtree. The recursion is as deep as the tree is high.
func (a *array) insert(n int32, k value, read *int) int32 {
	if n < 0 {
		return a.slot(k)
	}
	c := a.cmp(k, n, read)
	if c == 0 {
		a.tree.last = n
		return n
	}
	t := a.tree
	i := 2*n + side(c)
	m := a.insert(t.links[i], k, read) // may grow t.links: call before the store
	t.links[i] = m
	return t.balance(n)
}

// slot puts k in a free slot, or in a new one at the end of the columns,
// as a leaf.
func (a *array) slot(k value) int32 {
	t := a.tree
	t.count++
	n := t.free
	if n < 0 {
		n = int32(len(t.height))
		t.last = n
		t.links = append(t.links, nilSlot, nilSlot)
		t.height = append(t.height, 1)
		a.push(k)
		return n
	}
	t.free = t.links[2*n]
	t.last = n
	t.links[2*n], t.links[2*n+1], t.height[n] = nilSlot, nilSlot, 1
	a.set(int(n), k)
	return n
}

// release puts slot n on the free list, chained through its left link.
func (a *array) release(n int32) {
	t := a.tree
	t.count--
	if a.elem == ast.String || stored(a.elem) {
		a.set(int(n), value{}) // let the collector free the String or record
	}
	if v := t.vals; v != nil && (v.elem == ast.String || stored(v.elem)) {
		v.set(int(n), value{}) // and the value
	}
	t.links[2*n] = t.free
	t.free = n
}

// delete removes k and reports whether it was there.
func (a *array) delete(k value, read *int) bool {
	root, n := a.remove(a.tree.root, k, read, false)
	a.tree.root = root
	if n < 0 {
		return false
	}
	a.release(n)
	return true
}

// remove takes the node of k, or the smallest node when least is set, out
// of the subtree of n and returns the new root of the subtree and the node
// (nilSlot if k is not there).
func (a *array) remove(n int32, k value, read *int, least bool) (int32, int32) {
	if n < 0 {
		return n, nilSlot
	}
	t := a.tree
	l, r := t.links[2*n], t.links[2*n+1]
	c := 0
	if !least {
		c = a.cmp(k, n, read)
	} else if l >= 0 {
		c = -1
	}
	if c != 0 {
		i := 2*n + side(c)
		m, found := a.remove(t.links[i], k, read, least)
		if found < 0 {
			return n, found
		}
		t.links[i] = m
		return t.balance(n), found
	}
	if l < 0 {
		return r, n
	}
	if r < 0 {
		return l, n
	}
	// The smallest node of the right subtree takes the place of n. The
	// node moves, not its key, so no String is compared again.
	r, m := a.remove(r, k, read, true)
	t.links[2*m], t.links[2*m+1] = l, r
	return t.balance(m), n
}

// balance sets the height of n from its children, whose heights differ by
// at most 2, rotates the subtree back into balance and returns its root.
func (t *tree) balance(n int32) int32 {
	d := t.h(t.links[2*n]) - t.h(t.links[2*n+1])
	if d >= -1 && d <= 1 {
		t.fix(n)
		return n
	}
	s := int32(0) // the higher side
	if d < 0 {
		s = 1
	}
	// A child that leans to the other side turns first, so that one
	// turn of n balances it.
	c := t.links[2*n+s]
	if t.h(t.links[2*c+s]) < t.h(t.links[2*c+1-s]) {
		t.links[2*n+s] = t.rotate(c, 1-s)
	}
	return t.rotate(n, s)
}

// rotate brings the child of n on side s up in its place and returns it.
func (t *tree) rotate(n, s int32) int32 {
	c := t.links[2*n+s]
	t.links[2*n+s] = t.links[2*c+1-s]
	t.links[2*c+1-s] = n
	t.fix(n)
	t.fix(c)
	return c
}

func (t *tree) fix(n int32) { t.height[n] = 1 + max(t.h(t.links[2*n]), t.h(t.links[2*n+1])) }

// build makes the array a, whose keys are in order and distinct, a set:
// the middle key is the root of each subtree, so the tree is as low as it
// can be and has no free slot. leaves is as for newSet.
func build(a *array, leaves string) {
	n := a.len()
	t := &tree{links: make([]int32, 2*n), height: make([]int8, n), free: nilSlot, count: n, leaves: leaves}
	t.root = t.span(0, int32(n))
	a.tree = t
}

// span links the slots from lo up to hi (not included) into a subtree and
// returns its root.
func (t *tree) span(lo, hi int32) int32 {
	if lo >= hi {
		return nilSlot
	}
	mid := lo + (hi-lo)/2
	t.links[2*mid] = t.span(lo, mid)
	t.links[2*mid+1] = t.span(mid+1, hi)
	t.fix(mid)
	return mid
}
