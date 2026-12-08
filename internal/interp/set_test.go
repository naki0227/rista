package interp

import "testing"

// TestSetElementLimit: a new set counts 8 elements and every new key 2; a
// key that is there already counts nothing, and a delete gives nothing
// back (ADR 0015). The add that fails is the last one of the last
// iteration.
func TestSetElementLimit(t *testing.T) {
	prog, info := load(t, "VAR s Set[Int]᛬ VAR i Int᛬ FOR i < 5 { add(s᛫ i)᛬ add(s᛫ i)᛬ delete(s᛫ i)᛬ add(s᛫ i)᛬ i = i + 1 }")
	limits := DefaultLimits
	limits.Elements = 8 + 5*2*2
	if _, err := RunLimited(prog, info, "", limits); err != nil {
		t.Errorf("with room for 10 new keys: %v", err)
	}
	limits.Elements--
	_, err := RunLimited(prog, info, "", limits)
	if want := "1:76: array limit exceeded (more than 27 elements made in one run)"; err == nil || err.Error() != want {
		t.Errorf("with room for 9 new keys: %v, want %s", err, want)
	}
}

// TestSetCopyCounts: keys(s) counts as an array of len(s) elements, and a
// copy as a new set with its keys, however many keys the set has lost:
// the copy has a slot for every key and no more.
func TestSetCopyCounts(t *testing.T) {
	base := "VAR s Set[Int]᛬ VAR i Int᛬ FOR i < 10 { add(s᛫ i)᛬ i = i + 1 }᛬ i = 0᛬ FOR i < 7 { delete(s᛫ i)᛬ i = i + 1 }᛬ "
	m := ran(t, base+"print(1)", "")
	for _, tt := range []struct {
		src  string
		want int
	}{
		{"k := keys(s)", 3 + arrayCost},
		{"c := copy(s)", 3*setKeyCost + arrayCost},
		{"a := fill(2᛫ s)", 2 + arrayCost + 2*(3*setKeyCost+arrayCost)},
		{"x := atLeast(s᛫ 0᛫ 0) + first(s) + last(s)᛬ y := has(s᛫ 1)᛬ z := len(s)", 0},
	} {
		got := ran(t, base+tt.src, "")
		if n := got.elements - m.elements; n != tt.want {
			t.Errorf("%s counted %d elements, want %d", tt.src, n, tt.want)
		}
	}
	c := ran(t, base+"c := copy(s)", "").stack[2].a.tree
	if len(c.height) != 3 || c.free != nilSlot {
		t.Errorf("the copy has %d slots for 3 keys", len(c.height))
	}
}

// TestSetStringWork pins the String comparisons of each operation through
// the work they count. The keys share 1365 characters, 4095 bytes in the
// stored form, and differ in the last: a comparison reads 4098 bytes, two
// calls of the call limit, and up to a thousand comparisons of one
// operation stay at two calls each.
func TestSetStringWork(t *testing.T) {
	prefix := "x := join(fill(1365᛫ ᚛a᚜)᛫ ᚛᚜)᛬ a := x + ᚛1᚜᛬ b := x + ᚛2᚜᛬ c := x + ᚛3᚜᛬ d := x + ᚛0᚜᛬ VAR s Set[String]᛬ "
	calls := ran(t, prefix+"print(1)", "").calls
	src := prefix
	for _, tt := range []struct {
		op    string
		calls int
	}{
		{"add(s᛫ a)", 0},             // the empty tree
		{"add(s᛫ b)", 2},             // a
		{"add(s᛫ c)", 4},             // a, b; the tree turns and b is the root
		{"add(s᛫ a)", 4},             // b, a: there already
		{"x = c᛬ q := has(s᛫ c)", 4}, // b, c
		{"r := atLeast(s᛫ d᛫ x)", 4}, // b, a
		{"r = below(s᛫ b᛫ x)", 4},    // b, a
		{"delete(s᛫ a)", 4},          // b, a
		{"delete(s᛫ d)", 2},          // b: not there
		{"k := keys(s)᛬ r = first(s) + last(s)᛬ n := len(s)", 0},
	} {
		src += tt.op + "᛬ "
		got := ran(t, src+"print(1)", "").calls
		if got-calls != tt.calls {
			t.Errorf("%s counted %d calls, want %d", tt.op, got-calls, tt.calls)
		}
		calls = got
	}
}

// TestSetStringWorkShortest: a comparison counts the bytes of the shorter
// key only, as < of Strings does.
func TestSetStringWorkShortest(t *testing.T) {
	prefix := "x := join(fill(4096᛫ ᚛a᚜)᛫ ᚛᚜)᛬ VAR s Set[String]᛬ add(s᛫ x)᛬ "
	calls := ran(t, prefix+"print(1)", "").calls
	got := ran(t, prefix+"add(s᛫ ᚛b᚜)᛬ q := has(s᛫ ᚛a᚜)᛬ delete(s᛫ ᚛c᚜)᛬ print(1)", "").calls
	if got != calls {
		t.Errorf("comparing with a 1-byte key counted %d calls, want 0", got-calls)
	}
}

// TestSetDeleteClearsString: the slot that delete frees no longer holds the
// String, so that the collector can free it.
func TestSetDeleteClearsString(t *testing.T) {
	m := ran(t, "VAR s Set[String]᛬ add(s᛫ ᚛c᚜)᛬ add(s᛫ ᚛a᚜)᛬ add(s᛫ ᚛b᚜)᛬ delete(s᛫ ᚛b᚜)᛬ delete(s᛫ ᚛c᚜)", "")
	a := m.stack[0].a
	tr := a.tree
	if tr.count != 1 {
		t.Fatalf("the set holds %d Strings, want 1", tr.count)
	}
	for n := tr.free; n >= 0; n = tr.links[2*n] {
		if a.strs[n] != nil {
			t.Errorf("delete left a String in slot %d", n)
		}
	}
}
