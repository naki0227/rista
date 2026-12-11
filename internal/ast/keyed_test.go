package ast

import "testing"

// TestKeyedEncoding: a heap, a set and a map of records give back their
// record (and value), are the kind they are and no other, stay below 1<<23
// so that they can be values of maps, read as the parser writes them, and
// are the same Type when made twice.
func TestKeyedEncoding(t *testing.T) {
	p := RecordOf("KeyedP", []Field{{"x", Int}, {"s", String}})
	q := RecordOf("KeyedQ", []Field{{"p", p}, {"w", Float}, {"b", Bool}})
	if p.Record().Leaves != "is" || q.Record().Leaves != "isii" {
		t.Fatalf("Leaves = %q, %q", p.Record().Leaves, q.Record().Leaves)
	}
	for _, r := range []Type{p, q} {
		h, s := HeapOf(r), SetOf(r)
		if !h.IsHeap() || h.IsSet() || h.IsMap() || h.IsArray() || h.IsRecord() || !h.IsRef() || h.HeapElem() != r || h >= 1<<23 {
			t.Fatalf("HeapOf(%s) = %d", r, int(h))
		}
		if !s.IsSet() || s.IsHeap() || s.IsMap() || s.IsArray() || s.IsRecord() || !s.IsRef() || s.SetElem() != r || s >= 1<<23 {
			t.Fatalf("SetOf(%s) = %d", r, int(s))
		}
		if h.String() != "Heap["+r.String()+"]" || s.String() != "Set["+r.String()+"]" {
			t.Errorf("names %q, %q", h.String(), s.String())
		}
		for _, v := range []Type{Int, String, r, ArrayOf(r), h, s, SetOf(Int), ArrayOf(ArrayOf(Float))} {
			m := MapOf(r, v)
			if !m.IsMap() || m.IsSet() || m.IsHeap() || m.IsArray() || !m.IsRef() || m.MapKey() != r || m.MapVal() != v || m >= 1<<23 || m.Base() != m {
				t.Fatalf("MapOf(%s, %s) = %d", r, v, int(m))
			}
			if m != MapOf(r, v) {
				t.Errorf("MapOf(%s, %s) differs when made again", r, v)
			}
			if want := "Map[" + r.String() + "]" + v.String(); m.String() != want {
				t.Errorf("String = %q, want %q", m.String(), want)
			}
			if a := ArrayOf(m); !a.IsArray() || a.IsMap() || a.Elem() != m {
				t.Errorf("[]%s", m)
			}
			if MapOf(r, m) != Invalid {
				t.Errorf("MapOf(%s, %s) is a map in a map", r, m)
			}
			// A map of records is a value of another map.
			if o := MapOf(Int, h); !o.IsMap() || o.MapVal() != h {
				t.Errorf("Map[Int]%s", h)
			}
		}
	}
	if HeapOf(Bool) != Invalid || SetOf(ArrayOf(p)) != Invalid || MapOf(HeapOf(p), Int) != Invalid {
		t.Error("an unordered type was accepted")
	}
}
