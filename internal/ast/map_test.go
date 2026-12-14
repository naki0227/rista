package ast

import "testing"

// values are the value types of maps that this stage allows: every base
// type that is not a map.
var values = []Type{Int, Bool, String, Float, heapInt, heapFloat, heapString, setInt, setFloat, setString}

// TestMapEncoding: every key type with every value type up to 8 array
// dimensions gives back its key and value, is not an array, and an array
// of it gives back the map; the names read as the parser writes them.
func TestMapEncoding(t *testing.T) {
	for _, k := range []Type{Int, Float, String} {
		for _, base := range values {
			v := base
			for d := 0; d <= 8; d++ {
				m := MapOf(k, v)
				if !m.IsMap() || m.IsArray() || m.IsSet() || m.IsHeap() || !m.IsRef() || m.MapKey(nil) != k || m.MapVal(nil) != v || m.Base() != m {
					t.Fatalf("MapOf(%s, %s) = %d: map %v, key %s, value %s", k, v, int(m), m.IsMap(), m.MapKey(nil), m.MapVal(nil))
				}
				if want := "Map[" + k.String() + "]" + v.String(); m.String() != want {
					t.Errorf("String = %q, want %q", m.String(), want)
				}
				a := m
				for n := 1; n <= 8; n++ {
					a = ArrayOf(a)
					if !a.IsArray() || a.IsMap() || a.Base() != m || !a.IsRef() {
						t.Fatalf("%d dimensions of %s: array %v, map %v, base %s", n, m, a.IsArray(), a.IsMap(), a.Base())
					}
				}
				for n := 8; n >= 1; n-- {
					a = a.Elem()
				}
				if a != m {
					t.Fatalf("Elem of the arrays of %s = %s", m, a)
				}
				v = ArrayOf(v)
			}
		}
	}
}

// TestMapNumbers pins the encoding: the numbers are part of the operands
// of package interp.
func TestMapNumbers(t *testing.T) {
	for _, tt := range []struct {
		t    Type
		want int
		name string
	}{
		{MapOf(Int, Int), 267, "Map[Int]Int"},
		{MapOf(String, Int), 269, "Map[String]Int"},
		{MapOf(Int, ArrayOf(Int)), 4363, "Map[Int][]Int"},
		{ArrayOf(MapOf(Int, Int)), 283, "[]Map[Int]Int"},
		{MapOf(Float, SetOf(Int)), 2060, "Map[Float]Set[Int]"},
		{ArrayOf(ArrayOf(MapOf(String, ArrayOf(HeapOf(Float))))), 13 + 22<<8 + 32, "[][]Map[String][]Heap[Float]"},
	} {
		if int(tt.t) != tt.want || tt.t.String() != tt.name {
			t.Errorf("%s = %d, want %s = %d", tt.t, int(tt.t), tt.name, tt.want)
		}
	}
}

// TestMapInvalid: the key types that have no order, value types that are
// not types, and maps in maps give Invalid.
func TestMapInvalid(t *testing.T) {
	m := MapOf(Int, Int)
	for _, tt := range []struct{ k, v Type }{
		{Bool, Int}, {ArrayOf(Int), Int}, {heapInt, Int}, {setInt, Int}, {m, Int}, {Invalid, Int},
		{Int, Invalid}, {Int, -1}, {Int, 1 << 23},
		{Int, m}, {String, ArrayOf(m)}, {Float, ArrayOf(ArrayOf(MapOf(String, Bool)))},
	} {
		if got := MapOf(tt.k, tt.v); got != Invalid {
			t.Errorf("MapOf(%d, %d) = %d, want Invalid", int(tt.k), int(tt.v), int(got))
		}
	}
}

// TestPlaceholderTypes: package check writes the parameters of the
// functions of sets and maps with the negative types -1 to -6, whose bits
// above the lowest three are all set. None of them is an array, a map, a set or a
// heap, and String ends; with IsArray as t&dimsMask != 0 alone, -1 was an
// array and String recursed without end.
func TestPlaceholderTypes(t *testing.T) {
	for _, p := range []Type{-1, -2, -3, -4, -5, -6} {
		if p.IsArray() || p.IsMap() || p.IsSet() || p.IsHeap() || p.IsRef() {
			t.Errorf("%d: array %v, map %v, set %v, heap %v", int(p), p.IsArray(), p.IsMap(), p.IsSet(), p.IsHeap())
		}
		if s := p.String(); s != "invalid" {
			t.Errorf("%d.String() = %q", int(p), s)
		}
		if b := p.Base(); b.IsArray() || b.IsMap() || b.String() != "invalid" {
			t.Errorf("%d.Base() = %d", int(p), int(b))
		}
	}
}

// TestTypeNames: the types before maps print and nest as they did.
func TestTypeNames(t *testing.T) {
	for _, tt := range []struct {
		t    Type
		name string
	}{
		{Invalid, "invalid"}, {Int, "Int"}, {Bool, "Bool"}, {String, "String"}, {Float, "Float"},
		{HeapOf(String), "Heap[String]"}, {SetOf(Float), "Set[Float]"},
		{ArrayOf(ArrayOf(Bool)), "[][]Bool"}, {ArrayOf(SetOf(Int)), "[]Set[Int]"},
	} {
		if tt.t.String() != tt.name || tt.t.Base() != tt.t%arrayStep || tt.t.IsArray() != (tt.t >= arrayStep) {
			t.Errorf("%d: %q, base %d, array %v", int(tt.t), tt.t.String(), int(tt.t.Base()), tt.t.IsArray())
		}
	}
}
