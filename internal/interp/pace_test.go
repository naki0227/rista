//go:build !tinygo

package interp

import "testing"

// TestAllocationsCallThePacer checks that every way in which a program makes
// a String, an array, a heap, a set, a map or a record calls the pacer first (internal/pace): the collector
// of the TinyGo build is only kept from running at every allocation where
// the run does that. Each program is run without the operation and with it.
func TestAllocationsCallThePacer(t *testing.T) {
	steps := func(src, input string) int {
		t.Helper()
		return ran(t, src, input).pacer.Steps()
	}
	for _, tt := range []struct{ name, without, with, input string }{
		{"an array literal", "print(1)", "a := [1᛫ 2]᛬ print(1)", ""},
		{"an empty array", "print(1)", "VAR a []Int᛬ print(1)", ""},
		{"push", "VAR a []Int᛬ print(1)", "VAR a []Int᛬ push(a᛫ 1)᛬ print(1)", ""},
		{"copy", "a := [1]᛬ print(1)", "a := [1]᛬ b := copy(a)᛬ print(1)", ""},
		{"copy of the arrays inside", "a := [[1]]᛬ b := copy(a[0])᛬ print(1)", "a := [[1]]᛬ b := copy(a)᛬ print(1)", ""},
		{"fill", "print(1)", "a := fill(3᛫ 0)᛬ print(1)", ""},
		{"fill with one array for each element", "a := fill(1᛫ [0])᛬ print(1)", "a := fill(2᛫ [0])᛬ print(1)", ""},
		{"an empty heap", "print(1)", "VAR h Heap[Int]᛬ print(1)", ""},
		{"push onto a heap", "VAR h Heap[String]᛬ print(1)", "VAR h Heap[String]᛬ push(h᛫ ᚛a᚜)᛬ print(1)", ""},
		{"copy of a heap", "VAR h Heap[Float]᛬ print(1)", "VAR h Heap[Float]᛬ g := copy(h)᛬ print(1)", ""},
		{"fill with one heap for each element", "VAR h Heap[Int]᛬ a := fill(1᛫ h)᛬ print(1)", "VAR h Heap[Int]᛬ a := fill(2᛫ h)᛬ print(1)", ""},
		{"an empty set", "print(1)", "VAR s Set[Int]᛬ print(1)", ""},
		{"add to a set", "VAR s Set[String]᛬ print(1)", "VAR s Set[String]᛬ add(s᛫ ᚛a᚜)᛬ print(1)", ""},
		{"add, which asks before it knows that the key is there", "VAR s Set[Int]᛬ add(s᛫ 1)᛬ print(1)", "VAR s Set[Int]᛬ add(s᛫ 1)᛬ add(s᛫ 1)᛬ print(1)", ""},
		{"keys", "VAR s Set[Int]᛬ add(s᛫ 1)᛬ print(1)", "VAR s Set[Int]᛬ add(s᛫ 1)᛬ k := keys(s)᛬ print(1)", ""},
		{"copy of a set", "VAR s Set[Float]᛬ print(1)", "VAR s Set[Float]᛬ t := copy(s)᛬ print(1)", ""},
		{"fill with one set for each element", "VAR s Set[Int]᛬ a := fill(1᛫ s)᛬ print(1)", "VAR s Set[Int]᛬ a := fill(2᛫ s)᛬ print(1)", ""},
		{"an empty map", "print(1)", "VAR m Map[Int]Int᛬ print(1)", ""},
		{"a new key of a map", "VAR m Map[String]Int᛬ print(1)", "VAR m Map[String]Int᛬ m[᚛a᚜] = 1᛬ print(1)", ""},
		{"m[k] = v, which asks before it knows that the key is there", "VAR m Map[Int]Int᛬ m[1] = 1᛬ print(1)", "VAR m Map[Int]Int᛬ m[1] = 1᛬ m[1] = 2᛬ print(1)", ""},
		{"copy of a map", "VAR m Map[Float]Bool᛬ print(1)", "VAR m Map[Float]Bool᛬ c := copy(m)᛬ print(1)", ""},
		{"fill with one map for each element", "VAR m Map[Int]Int᛬ a := fill(1᛫ m)᛬ print(1)", "VAR m Map[Int]Int᛬ a := fill(2᛫ m)᛬ print(1)", ""},
		{"a record", "STRUCT P { x Int }᛬ print(1)", "STRUCT P { x Int }᛬ p := P(1)᛬ print(1)", ""},
		{"a field of a record changed", "STRUCT P { x Int }᛬ VAR p P᛬ print(1)", "STRUCT P { x Int }᛬ VAR p P᛬ p.x = 2᛬ print(1)", ""},
		{"a field that is a record read", "STRUCT P { x Int }᛬ STRUCT Q { p P }᛬ VAR q Q᛬ print(1)", "STRUCT P { x Int }᛬ STRUCT Q { p P }᛬ VAR q Q᛬ p := q.p᛬ print(1)", ""},
		{"a field of an element changed", "STRUCT P { x Int }᛬ VAR p P᛬ a := fill(1᛫ p)᛬ print(1)", "STRUCT P { x Int }᛬ VAR p P᛬ a := fill(1᛫ p)᛬ a[0].x = 1᛬ print(1)", ""},
		{"a field of a map value changed", "STRUCT P { x Int }᛬ VAR m Map[Int]P᛬ VAR p P᛬ m[0] = p᛬ print(1)", "STRUCT P { x Int }᛬ VAR m Map[Int]P᛬ VAR p P᛬ m[0] = p᛬ m[0].x = 1᛬ print(1)", ""},
		{"+ of Strings", "s := ᚛a᚜᛬ print(1)", "s := ᚛a᚜᛬ t := s + s᛬ print(1)", ""},
		{"a part of a String", "s := ᚛abc᚜᛬ print(1)", "s := ᚛abc᚜᛬ t := slice(s᛫ 0᛫ 2)᛬ print(1)", ""},
		{"join", "a := [᚛a᚜᛫ ᚛b᚜]᛬ print(1)", "a := [᚛a᚜᛫ ᚛b᚜]᛬ t := join(a᛫ ᚛᚜)᛬ print(1)", ""},
		{"chars", "s := ᚛ab᚜᛬ print(1)", "s := ᚛ab᚜᛬ a := chars(s)᛬ print(1)", ""},
		{"toString", "print(1)", "t := toString(12)᛬ print(1)", ""},
		{"toFixed", "print(1)", "t := toFixed(1.5᛫ 2)᛬ print(1)", ""},
		{"readString", "print(1)", "readString()᛬ print(1)", "word"},
		{"readLine", "print(1)", "readLine()᛬ print(1)", "a line"},
	} {
		if without, with := steps(tt.without, tt.input), steps(tt.with, tt.input); with != without+1 {
			t.Errorf("%s: %d calls of the pacer with it, %d without, want one more", tt.name, with, without)
		}
	}
}
