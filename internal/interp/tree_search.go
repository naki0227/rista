package interp

// The searches of a set (tree.go), which change nothing.

// has reports whether k is in the tree.
func (a *array) has(k value, read *int) bool {
	t := a.tree
	n := t.root
	for n >= 0 {
		c := a.cmp(k, n, read)
		if c == 0 {
			return true
		}
		n = t.links[2*n+side(c)]
	}
	return false
}

// Bounds of bound: the nearest key at least, above, at most or below k.
const (
	atLeast = iota
	above
	atMost
	below
)

// bound returns the slot of the nearest key on one side of k, or nilSlot.
// Going down from the root, every key that is on the wanted side is closer
// than the one found before it.
func (a *array) bound(k value, mode int32, read *int) int32 {
	t := a.tree
	up, strict := mode < atMost, mode&1 == 1
	found := nilSlot
	for n := t.root; n >= 0; {
		c := a.cmp(k, n, read)
		if c == 0 && !strict {
			return n
		}
		if !up {
			c = -c
		}
		ok := c < 0 // the key of n is on the wanted side
		if ok {
			found = n
		}
		d := int32(0) // toward k: left of a key above k, right of a key below it
		if ok != up {
			d = 1
		}
		n = t.links[2*n+d]
	}
	return found
}

// end returns the slot of the smallest key, or of the largest when last is
// set; nilSlot when the tree is empty.
func (t *tree) end(last bool) int32 {
	d := int32(0)
	if last {
		d = 1
	}
	n := t.root
	for n >= 0 {
		m := t.links[2*n+d]
		if m < 0 {
			break
		}
		n = m
	}
	return n
}

// walk appends the keys of the subtree of n to dst, smallest first.
func (a *array) walk(n int32, dst *array) {
	t := a.tree
	for n >= 0 {
		a.walk(t.links[2*n], dst)
		dst.push(a.get(int(n)))
		n = t.links[2*n+1]
	}
}
