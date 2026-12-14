package interp

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// FuzzTree runs random operations on a tree of Ints and one of Strings and
// compares them with sorted slices: add, delete, has, the four bounds,
// first, last and the walk in order. After each operation it checks the
// AVL invariants (every height is right and the children's heights differ
// by at most 1, the keys are in order), that the free list and the tree
// together hold every slot once, and that every free String slot is nil.
// The ops come two bytes each: the operation and the key, from a small
// range so that keys repeat and slots are reused.
func FuzzTree(f *testing.F) {
	// The operation of a pair is its first byte mod 8: 0 to 2 add, 3 and 4
	// delete, 5 has, 6 and 7 the bounds.
	f.Add([]byte{0, 5, 0, 3, 0, 8, 3, 5, 0, 5, 5, 4, 6, 6, 7, 8})
	f.Add([]byte{0, 1, 0, 2, 0, 3, 0, 4, 0, 5, 0, 6, 0, 7, 3, 4, 3, 2, 3, 6, 0, 9, 6, 0, 6, 4, 6, 10, 0, 4})
	ascending := make([]byte, 0, 300)
	for i := byte(0); i < 100; i++ {
		ascending = append(ascending, 0, i)
	}
	for i := byte(0); i < 100; i += 3 {
		ascending = append(ascending, 3, i, 6, i)
	}
	f.Add(ascending)
	// Found by fuzzing: each fails with a delete that does not rebalance.
	f.Add([]byte("000$0102C$"))
	f.Add([]byte("0001020Y090AC00700C2"))
	f.Add([]byte("0$0108020007090AC0"))
	f.Fuzz(func(t *testing.T, ops []byte) {
		ints, strs := newSet(ast.Int, ""), newSet(ast.String, "")
		var wantInts []int64
		var wantStrs []string
		read := 0
		for i := 0; i+1 < len(ops); i += 2 {
			op, k := ops[i]%8, ops[i+1]
			// Keys around zero, and Strings that share prefixes.
			ik := int64(k%64) - 32
			if k >= 250 {
				ik = []int64{-1 << 63, 1<<63 - 1, -1<<63 + 1, 1<<63 - 2, 0, 1}[k-250]
			}
			sk := strings.Repeat("a", int(k%4)) + string(rune('a'+k/4%16))
			iv, sv := value{i: ik}, value{s: box(sk)}
			ip, ifound := slices.BinarySearch(wantInts, ik)
			sp, sfound := slices.BinarySearch(wantStrs, sk)
			switch op {
			case 0, 1, 2: // add more often than delete, so that the trees grow
				if ints.add(iv, &read) == ifound || strs.add(sv, &read) == sfound {
					t.Fatalf("op %d: add(%d, %q) said the wrong thing", i/2, ik, sk)
				}
				if !ifound {
					wantInts = slices.Insert(wantInts, ip, ik)
				}
				if !sfound {
					wantStrs = slices.Insert(wantStrs, sp, sk)
				}
			case 3, 4:
				if ints.delete(iv, &read) != ifound || strs.delete(sv, &read) != sfound {
					t.Fatalf("op %d: delete(%d, %q) said the wrong thing", i/2, ik, sk)
				}
				if ifound {
					wantInts = slices.Delete(wantInts, ip, ip+1)
				}
				if sfound {
					wantStrs = slices.Delete(wantStrs, sp, sp+1)
				}
			case 5:
				if ints.has(iv, &read) != ifound || strs.has(sv, &read) != sfound {
					t.Fatalf("op %d: has(%d, %q) is wrong", i/2, ik, sk)
				}
			default:
				for mode := int32(atLeast); mode <= below; mode++ {
					if got, want := keyAt(ints, ints.bound(iv, mode, &read)), wantBound(wantInts, ik, mode); got != want {
						t.Fatalf("op %d: bound %d of %d in %v: %q, want %q", i/2, mode, ik, wantInts, got, want)
					}
					if got, want := keyAt(strs, strs.bound(sv, mode, &read)), wantBound(wantStrs, sk, mode); got != want {
						t.Fatalf("op %d: bound %d of %q in %v: %q, want %q", i/2, mode, sk, wantStrs, got, want)
					}
				}
			}
			checkTree(t, ints, len(wantInts))
			checkTree(t, strs, len(wantStrs))
			if len(wantInts) > 0 {
				if ints.ints[ints.tree.end(false)] != wantInts[0] || ints.ints[ints.tree.end(true)] != wantInts[len(wantInts)-1] {
					t.Fatalf("op %d: first or last of the Ints is wrong", i/2)
				}
			} else if ints.tree.end(false) != nilSlot || ints.tree.end(true) != nilSlot {
				t.Fatalf("op %d: an empty tree has an end", i/2)
			}
			if len(wantStrs) > 0 && (strs.strs[strs.tree.end(false)].get() != wantStrs[0] || strs.strs[strs.tree.end(true)].get() != wantStrs[len(wantStrs)-1]) {
				t.Fatalf("op %d: first or last of the Strings is wrong", i/2)
			}
		}
		gotInts, gotStrs := newArray(ast.Int), newArray(ast.String)
		ints.walk(ints.tree.root, gotInts, nil)
		strs.walk(strs.tree.root, gotStrs, nil)
		if !slices.Equal(gotInts.ints, wantInts) {
			t.Fatalf("walk: %v, want %v", gotInts.ints, wantInts)
		}
		var names []string
		for _, s := range gotStrs.strs {
			names = append(names, s.get())
		}
		if !slices.Equal(names, wantStrs) {
			t.Fatalf("walk: %q, want %q", names, wantStrs)
		}
		// A copy is built in order: balanced, with no free slot.
		for _, src := range []*array{ints, strs} {
			c := newArray(src.elem)
			src.walk(src.tree.root, c, nil)
			build(c, "")
			checkTree(t, c, src.tree.count)
			if c.tree.free != nilSlot || len(c.tree.height) != src.tree.count {
				t.Fatalf("the copy has %d slots for %d keys", len(c.tree.height), src.tree.count)
			}
		}
	})
}

func keyAt(a *array, n int32) string {
	switch {
	case n < 0:
		return "none"
	case a.elem == ast.String:
		return a.strs[n].get()
	}
	return strconv.FormatInt(a.ints[n], 10)
}

// wantBound finds the nearest key on one side of k in the sorted keys.
func wantBound[K int64 | string](keys []K, k K, mode int32) string {
	i, found := slices.BinarySearch(keys, k) // keys[i] is the first key >= k
	switch mode {
	case above:
		if found {
			i++
		}
	case atMost:
		if !found {
			i--
		}
	case below:
		i--
	}
	if i < 0 || i >= len(keys) {
		return "none"
	}
	return fmt.Sprint(keys[i])
}

// checkTree checks the AVL invariants, the order of the keys, the count,
// and that the tree and the free list hold every slot once, with every
// free String slot cleared.
func checkTree(t *testing.T, a *array, want int) {
	t.Helper()
	tr := a.tree
	seen := make([]bool, len(tr.height))
	var prev *value
	var check func(n int32) int8
	check = func(n int32) int8 {
		if n < 0 {
			return 0
		}
		if seen[n] {
			t.Fatalf("slot %d is in the tree twice", n)
		}
		seen[n] = true
		l := check(tr.links[2*n])
		k := a.get(int(n))
		if prev != nil {
			read := 0
			if a.cmp(*prev, n, &read) >= 0 {
				t.Fatalf("the keys are out of order at slot %d", n)
			}
		}
		prev = &k
		r := check(tr.links[2*n+1])
		if l-r > 1 || r-l > 1 {
			t.Fatalf("slot %d is out of balance: heights %d and %d", n, l, r)
		}
		if h := 1 + max(l, r); tr.height[n] != h {
			t.Fatalf("slot %d has height %d, want %d", n, tr.height[n], h)
		}
		return tr.height[n]
	}
	check(tr.root)
	count := 0
	for _, s := range seen {
		if s {
			count++
		}
	}
	if count != want || tr.count != want {
		t.Fatalf("the tree has %d keys and counts %d, want %d", count, tr.count, want)
	}
	for n := tr.free; n >= 0; n = tr.links[2*n] {
		if seen[n] {
			t.Fatalf("slot %d is free and in the tree", n)
		}
		seen[n] = true
		if a.elem == ast.String && a.strs[n] != nil {
			t.Fatalf("free slot %d still holds a String", n)
		}
	}
	for n, s := range seen {
		if !s {
			t.Fatalf("slot %d is neither in the tree nor free", n)
		}
	}
	if len(tr.links) != 2*len(seen) || a.len() != len(seen) {
		t.Fatal("the columns have different lengths")
	}
}

// TestTreeLarge inserts keys in order, which rotates at almost every
// insert, then deletes every other one and adds them back into the freed
// slots, and checks the invariants and the height bound of an AVL tree.
func TestTreeLarge(t *testing.T) {
	const n = 100000
	a := newSet(ast.Int, "")
	tr := a.tree
	read := 0
	for i := range n {
		a.add(value{i: int64(i)}, &read)
	}
	checkTree(t, a, n)
	for i := 0; i < n; i += 2 {
		a.delete(value{i: int64(i)}, &read)
	}
	checkTree(t, a, n/2)
	for i := n - 2; i >= 0; i -= 2 {
		a.add(value{i: int64(i)}, &read)
	}
	checkTree(t, a, n)
	if len(tr.height) != n || tr.free != nilSlot {
		t.Errorf("%d slots for %d keys; the freed slots were not reused", len(tr.height), n)
	}
	// An AVL tree of n keys is less than 1.45 log2(n + 2) high: 24 here.
	if h := tr.height[tr.root]; h > 24 {
		t.Errorf("height %d", h)
	}
	if read != 0 {
		t.Errorf("Int comparisons counted %d bytes", read)
	}
}
