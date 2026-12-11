package interp

import (
	"math"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// TestHeapOrder pushes random values, some of them equal or at the ends of
// the range, and checks that pop returns them smallest first, with top
// agreeing, for Ints, Floats in their stored form and Strings.
func TestHeapOrder(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	edges := []int64{0, 1, -1, math.MaxInt64, math.MinInt64}
	for round := 0; round < 200; round++ {
		m := &machine{limits: DefaultLimits}
		ints, strs := newArray(ast.Int), newArray(ast.String)
		var wantInts []int64
		var wantStrs []string
		for k := rng.Intn(40); k > 0; k-- {
			v := int64(rng.Intn(10))
			switch rng.Intn(3) {
			case 0:
				v = edges[rng.Intn(len(edges))]
			case 1:
				v = fval(rng.NormFloat64()).i // a Float as it is stored
			}
			s := strings.Repeat("ab", rng.Intn(3)) + string(rune('a'+rng.Intn(3)))
			if m.heapPush(ints, value{i: v}) != "" || m.heapPush(strs, value{s: box(s)}) != "" {
				t.Fatal("push failed")
			}
			wantInts, wantStrs = append(wantInts, v), append(wantStrs, s)
		}
		slices.Sort(wantInts)
		slices.Sort(wantStrs)
		for i := range wantInts {
			if top := ints.get(0).i; top != wantInts[i] {
				t.Fatalf("round %d: top %d, want %d", round, top, wantInts[i])
			}
			if top := strs.get(0).s.get(); top != wantStrs[i] {
				t.Fatalf("round %d: top %q, want %q", round, top, wantStrs[i])
			}
			m.heapPop(ints)
			m.heapPop(strs)
		}
		if ints.len() != 0 || strs.len() != 0 {
			t.Fatalf("round %d: the heaps are not empty", round)
		}
	}
}

// TestHeapElementLimit: an empty heap counts like an empty array and every
// push one element; pop gives nothing back, as for arrays (ADR 0008). The
// push that fails is the second one of the last iteration.
func TestHeapElementLimit(t *testing.T) {
	prog, info := load(t, "VAR h Heap[Int]᛬ VAR i Int᛬ FOR i < 6 { push(h᛫ i)᛬ x := pop(h)᛬ push(h᛫ x)᛬ i = i + 1 }")
	limits := DefaultLimits
	limits.Elements = 8 + 12
	if _, err := RunLimited(prog, info, "", limits); err != nil {
		t.Errorf("with room for 12 pushes: %v", err)
	}
	limits.Elements--
	_, err := RunLimited(prog, info, "", limits)
	if want := "1:66: array limit exceeded (more than 19 elements made in one run)"; err == nil || err.Error() != want {
		t.Errorf("with room for 11 pushes: %v, want %s", err, want)
	}
}

// TestHeapStringWork: the bytes that the comparisons of one push or pop may
// read count against the call limit, one call for every workUnit bytes.
func TestHeapStringWork(t *testing.T) {
	long := box(strings.Repeat("a", 2*workUnit))
	m := &machine{limits: DefaultLimits}
	h := newArray(ast.String)
	for i, want := range []int{0, 2, 4} { // no comparison, then one each
		if msg := m.heapPush(h, value{s: long}); msg != "" || m.calls != want {
			t.Fatalf("push %d: %d calls, %q; want %d", i+1, m.calls, msg, want)
		}
	}
	// The last String goes to the top and is compared with the one
	// child that is left.
	if msg := m.heapPop(h); msg != "" || m.calls != 6 {
		t.Fatalf("pop: %d calls, %q; want 6", m.calls, msg)
	}
	m.limits.Calls = 7
	if msg := m.heapPush(h, value{s: long}); msg != m.callLimit() {
		t.Errorf("push over the call limit: %q", msg)
	}
	// Short Strings read too little to count.
	m = &machine{limits: DefaultLimits}
	for range 100 {
		m.heapPush(h, value{s: box("short")})
	}
	if m.calls != 0 {
		t.Errorf("short Strings counted %d calls", m.calls)
	}
}

// TestHeapStringWorkExact pins the comparisons of a sift, through the work
// they count, on a heap large enough that pop compares two children. With
// equal Strings a push compares once and stops (an equal parent stays
// above), and a pop compares the two children of the top and then the
// smaller with the moved String, and stops.
func TestHeapStringWorkExact(t *testing.T) {
	long := box(strings.Repeat("a", 2*workUnit))
	m := &machine{limits: DefaultLimits}
	h := newArray(ast.String)
	for range 7 {
		if msg := m.heapPush(h, value{s: long}); msg != "" {
			t.Fatal(msg)
		}
	}
	if m.calls != 12 { // 6 comparisons of 2 calls each
		t.Fatalf("7 equal pushes counted %d calls, want 12", m.calls)
	}
	if msg := m.heapPop(h); msg != "" || m.calls != 16 { // 2 more comparisons
		t.Fatalf("pop: %d calls, %q; want 16", m.calls, msg)
	}
}

// TestHeapPopClearsString: the slot that pop leaves behind no longer holds
// the String, so that the collector can free it (as array.truncate does).
func TestHeapPopClearsString(t *testing.T) {
	m := ran(t, "VAR h Heap[String]᛬ push(h᛫ ᚛c᚜)᛬ push(h᛫ ᚛a᚜)᛬ push(h᛫ ᚛b᚜)᛬ x := pop(h)", "")
	h := m.stack[0].a
	if h.len() != 2 {
		t.Fatalf("the heap holds %d Strings, want 2", h.len())
	}
	if rest := h.strs[:cap(h.strs)]; rest[2] != nil {
		t.Error("pop left the String in the slot it emptied")
	}
}
