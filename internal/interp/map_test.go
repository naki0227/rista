package interp

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// mapRun runs one instruction of maps on the machine m with the given
// arguments, the map first, and returns the value it leaves (if any) and
// its diagnostic.
func mapRun(m *machine, op opcode, a int32, args ...value) (value, string) {
	copy(m.stack, args)
	m.sp = len(args)
	msg := m.setOp(instr{op: op, a: a})
	return m.stack[0], msg
}

// FuzzMap runs random stores, overwrites, deletes, reads, gets, bounds and
// copies on a Map[Int]String and a Map[String][]Int through the
// instructions of the machine, and compares them with Go maps. After each
// operation it checks the tree (checkTree), that the value column has a
// value for every slot, that a free slot holds no String or array that the
// collector could not free, and that every key has its value; a read of a
// missing key gives its diagnostic and adds nothing. A copy replaces the
// map, so that compact maps are worked on too. The ops come two bytes each:
// the operation and the key, from a small range so that keys repeat and
// slots are reused.
func FuzzMap(f *testing.F) {
	// The operation of a pair is its first byte mod 8: 0 to 2 store, 3
	// delete, 4 m[k], 5 get, 6 copy and 7 has and the bounds.
	f.Add([]byte{0, 5, 0, 3, 0, 5, 3, 5, 0, 5, 4, 5, 4, 6, 5, 3, 7, 4})
	f.Add([]byte{0, 1, 0, 2, 0, 3, 3, 2, 3, 1, 0, 9, 0, 10, 6, 0, 3, 3, 0, 11, 4, 11, 7, 2})
	many := make([]byte, 0, 400)
	for i := byte(0); i < 100; i++ {
		many = append(many, 0, i, 1, i)
	}
	for i := byte(0); i < 100; i += 3 {
		many = append(many, 3, i, 4, i, 6, i, 0, i+1)
	}
	f.Add(many)
	f.Fuzz(func(t *testing.T, ops []byte) {
		m := &machine{limits: DefaultLimits, stack: make([]value, 4)}
		ints := value{a: newCollection(ast.MapOf(ast.Int, ast.String), nil)}
		strs := value{a: newCollection(ast.MapOf(ast.String, ast.ArrayOf(ast.Int)), nil)}
		wantInts := map[int64]string{}
		wantStrs := map[string]int64{} // the one element of the array of the key
		for i := 0; i+1 < len(ops); i += 2 {
			op, k := ops[i]%8, ops[i+1]
			ik := int64(k%64) - 32
			if k >= 250 {
				ik = []int64{-1 << 63, 1<<63 - 1, -1<<63 + 1, 1<<63 - 2, 0, 1}[k-250]
			}
			sk := strings.Repeat("a", int(k%4)) + string(rune('a'+k/4%16))
			iv, sv := value{i: ik}, value{s: box(sk)}
			_, ifound := wantInts[ik]
			_, sfound := wantStrs[sk]
			switch op {
			case 0, 1, 2:
				text := "v" + strconv.Itoa(i)
				row := &array{elem: ast.Int, ints: []int64{int64(i)}}
				if _, msg := mapRun(m, opMapStore, 0, ints, iv, value{s: box(text)}); msg != "" {
					t.Fatal(msg)
				}
				if _, msg := mapRun(m, opMapStore, 0, strs, sv, value{a: row}); msg != "" {
					t.Fatal(msg)
				}
				wantInts[ik], wantStrs[sk] = text, int64(i)
			case 3:
				mapRun(m, opSetDelete, 0, ints, iv)
				mapRun(m, opSetDelete, 0, strs, sv)
				delete(wantInts, ik)
				delete(wantStrs, sk)
			case 4:
				got, msg := mapRun(m, opMapIndex, 0, ints, iv)
				if want := arrays.MapKeyMessage(ik); !ifound && msg != want || ifound && (msg != "" || got.s.get() != wantInts[ik]) {
					t.Fatalf("op %d: m[%d] = %v, %q", i/2, ik, got, msg)
				}
				got, msg = mapRun(m, opMapIndex, 0, strs, sv)
				if !sfound && msg != arrays.MapKeyHidden || sfound && (msg != "" || got.a.ints[0] != wantStrs[sk]) {
					t.Fatalf("op %d: m[%q] = %v, %q", i/2, sk, got, msg)
				}
			case 5:
				none := &array{elem: ast.Int}
				got, _ := mapRun(m, opMapGet, 0, ints, iv, value{s: box("none")})
				if want, ok := wantInts[ik]; !ok && got.s.get() != "none" || ok && got.s.get() != want {
					t.Fatalf("op %d: get(m, %d) = %q", i/2, ik, got.s.get())
				}
				got, _ = mapRun(m, opMapGet, 0, strs, sv, value{a: none})
				if want, ok := wantStrs[sk]; !ok && got.a != none || ok && got.a.ints[0] != want {
					t.Fatalf("op %d: get(m, %q) is wrong", i/2, sk)
				}
			case 6:
				var msg string
				if ints.a, msg = m.copySet(ints.a); msg != "" {
					t.Fatal(msg)
				}
				if strs.a, msg = m.copySet(strs.a); msg != "" {
					t.Fatal(msg)
				}
				if ints.a.tree.free != nilSlot || len(ints.a.tree.height) != len(wantInts) || strs.a.tree.vals.len() != len(wantStrs) {
					t.Fatalf("op %d: a copy is not compact", i/2)
				}
			default:
				if got, _ := mapRun(m, opSetHas, 0, ints, iv); got.truth() != ifound {
					t.Fatalf("op %d: has(m, %d) is wrong", i/2, ik)
				}
				keys := slices.Sorted(func(yield func(int64) bool) {
					for k := range wantInts {
						if !yield(k) {
							return
						}
					}
				})
				for mode := int32(atLeast); mode <= below; mode++ {
					got, _ := mapRun(m, opSetBound, mode, ints, iv, value{i: 99})
					want := wantBound(keys, ik, mode)
					if want == "none" {
						want = "99"
					}
					if strconv.FormatInt(got.i, 10) != want {
						t.Fatalf("op %d: bound %d of %d in %v: %d, want %s", i/2, mode, ik, keys, got.i, want)
					}
				}
			}
			checkMap(t, ints.a, len(wantInts))
			checkMap(t, strs.a, len(wantStrs))
		}
		// Every key has its value, and the copy that a copy of a copy
		// makes has the same values in new arrays.
		for k, v := range wantInts {
			if got, msg := mapRun(m, opMapIndex, 0, ints, value{i: k}); msg != "" || got.s.get() != v {
				t.Fatalf("m[%d] = %q, %q; want %q", k, got.s.get(), msg, v)
			}
		}
		c, _ := m.copySet(strs.a)
		for k, v := range wantStrs {
			got, msg := mapRun(m, opMapIndex, 0, value{a: c}, value{s: box(k)})
			orig, _ := mapRun(m, opMapIndex, 0, strs, value{s: box(k)})
			if msg != "" || got.a.ints[0] != v || got.a == orig.a {
				t.Fatalf("copy[%q] is wrong or shared", k)
			}
		}
	})
}

// checkMap checks the tree of a map and its value column: a value for
// every slot, and no String or array in a free slot.
func checkMap(t *testing.T, a *array, want int) {
	t.Helper()
	checkTree(t, a, want)
	v := a.tree.vals
	if v.len() != len(a.tree.height) {
		t.Fatalf("%d values for %d slots", v.len(), len(a.tree.height))
	}
	for n := a.tree.free; n >= 0; n = a.tree.links[2*n] {
		if v.elem == ast.String && v.strs[n] != nil || v.elem.IsRef() && v.arrs[n] != nil {
			t.Fatalf("the free slot %d keeps its value", n)
		}
	}
}

// TestMapElementLimit: a new map counts 8 elements and every new key 3; a
// store under a key that is there counts nothing, and a delete gives
// nothing back (ADR 0015). The store that fails is the last one of the last
// iteration.
func TestMapElementLimit(t *testing.T) {
	prog, info := load(t, "VAR m Map[Int]Int᛬ VAR i Int᛬ FOR i < 5 { m[i] = 1᛬ m[i] = 2᛬ delete(m᛫ i)᛬ m[i] = 3᛬ i = i + 1 }")
	limits := DefaultLimits
	limits.Elements = 8 + 5*2*mapKeyCost
	if _, err := RunLimited(prog, info, "", limits); err != nil {
		t.Errorf("with room for 10 new keys: %v", err)
	}
	limits.Elements--
	_, err := RunLimited(prog, info, "", limits)
	if want := "1:78: array limit exceeded (more than 37 elements made in one run)"; err == nil || err.Error() != want {
		t.Errorf("with room for 9 new keys: %v, want %s", err, want)
	}
}

// TestMapCopyCounts: keys(m) counts as an array of len(m) elements, a copy
// as a new map with its keys, however many keys the map has lost, and with
// what the copies of its values make; reads, get and has make nothing.
func TestMapCopyCounts(t *testing.T) {
	base := "VAR m Map[Int][]Int᛬ VAR i Int᛬ FOR i < 10 { m[i] = [i᛫ i]᛬ i = i + 1 }᛬ i = 0᛬ FOR i < 7 { delete(m᛫ i)᛬ i = i + 1 }᛬ "
	b := ran(t, base+"print(1)", "")
	for _, tt := range []struct {
		src  string
		want int
	}{
		{"k := keys(m)", 3 + arrayCost},
		{"c := copy(m)", 3*mapKeyCost + arrayCost + 3*(2+arrayCost)},
		{"a := fill(2᛫ m)", 2 + arrayCost + 2*(3*mapKeyCost+arrayCost+3*(2+arrayCost))},
		{"m[9] = m[8]", 0},
		{"x := m[9][0] + get(m᛫ 1᛫ m[8])[1] + first(m) + atLeast(m᛫ 0᛫ 0)᛬ y := has(m᛫ 1)᛬ z := len(m)", 0},
	} {
		got := ran(t, base+tt.src, "")
		if n := got.elements - b.elements; n != tt.want {
			t.Errorf("%s counted %d elements, want %d", tt.src, n, tt.want)
		}
	}
	c := ran(t, base+"c := copy(m)", "").stack[2].a.tree
	if len(c.height) != 3 || c.free != nilSlot || c.vals.len() != 3 {
		t.Errorf("the copy has %d slots and %d values for 3 keys", len(c.height), c.vals.len())
	}
}

// TestMapReleasesValues: a delete clears the String or array of its slot,
// so that the map keeps nothing that it no longer holds, and the next new
// key takes the slot with its own value. A read and get of a missing key
// add nothing.
func TestMapReleasesValues(t *testing.T) {
	m := ran(t, "VAR a Map[Int]String᛬ VAR b Map[String][]Int᛬ a[1] = ᚛x᚜᛬ a[2] = ᚛y᚜᛬ b[᚛k᚜] = [1]᛬ b[᚛l᚜] = [2]᛬ "+
		"delete(a᛫ 1)᛬ delete(b᛫ ᚛k᚜)᛬ x := get(a᛫ 1᛫ ᚛none᚜)᛬ y := get(b᛫ ᚛k᚜᛫ [0])", "")
	a, b := m.stack[0].a.tree, m.stack[1].a.tree
	if a.vals.strs[0] != nil || b.vals.arrs[0] != nil || b.vals.strs != nil {
		t.Errorf("a deleted slot keeps its value: %v %v", a.vals.strs[0], b.vals.arrs[0])
	}
	if a.count != 1 || b.count != 1 || a.free != 0 || b.free != 0 {
		t.Errorf("get added a key: %d and %d keys", a.count, b.count)
	}
	m = ran(t, "VAR a Map[Int]String᛬ a[1] = ᚛x᚜᛬ a[2] = ᚛y᚜᛬ delete(a᛫ 1)᛬ a[5] = ᚛z᚜᛬ print(a[5] + a[2])", "")
	if got := m.out.String(); got != "zy\n" || len(m.stack[0].a.tree.height) != 2 {
		t.Errorf("a new key after a delete: %q, %d slots", got, len(m.stack[0].a.tree.height))
	}
}

// TestMapMissingKey: m[k] of a missing key, and m[k][j] = v of one, fail
// where the [ of the map is, with the key as print writes it, and add no
// key.
func TestMapMissingKey(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"VAR m Map[Int]Int᛬ m[1] = 1᛬ x := m[-5]", "1:36: key -5 is not in the map"},
		{"VAR m Map[Float]Int᛬ x := m[-0.0]", "1:28: key 0 is not in the map"},
		{"VAR m Map[Float]Int᛬ x := m[1.5e-7]", "1:28: key 1.5e-07 is not in the map"},
		{"VAR m Map[String]Int᛬ x := m[᚛k᚜]", "1:29: the key is not in the map"},
		{"VAR m Map[Int][]Int᛬ m[3][0] = 1", "1:23: key 3 is not in the map"},
		{"VAR m Map[Int]Int᛬ x := first(m)", "1:25: the map is empty"},
		{"VAR m Map[Int]Int᛬ m[1] = 1᛬ delete(m᛫ 1)᛬ x := last(m)", "1:49: the map is empty"},
	} {
		prog, info := load(t, tt.src)
		if _, err := Run(prog, info, ""); err == nil || err.Error() != tt.want {
			t.Errorf("%s: %v, want %s", tt.src, err, tt.want)
		}
	}
}
