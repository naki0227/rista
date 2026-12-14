package ast

import "testing"

// TestKeyedEncoding: a heap, a set and a map of records give back their
// record (and value), are the kind they are and no other, stay below 1<<23
// so that they can be values of maps, read as the parser writes them, and
// are the same Type when made twice in one table.
func TestKeyedEncoding(t *testing.T) {
	tb := &Table{}
	p := tb.RecordOf("KeyedP", []Field{{"x", Int}, {"s", String}})
	q := tb.RecordOf("KeyedQ", []Field{{"p", p}, {"w", Float}, {"b", Bool}})
	if p.Record(tb).Leaves != "is" || q.Record(tb).Leaves != "isii" {
		t.Fatalf("Leaves = %q, %q", p.Record(tb).Leaves, q.Record(tb).Leaves)
	}
	if i, s := q.Record(tb).Offset(1); i != 1 || s != 1 {
		t.Errorf("Offset(1) = %d, %d", i, s)
	}
	for _, r := range []Type{p, q} {
		name := r.Name(tb)
		h, s := HeapOf(r), SetOf(r)
		if !h.IsHeap() || h.IsSet() || h.IsMap() || h.IsArray() || h.IsRecord() || !h.IsRef() || h.HeapElem() != r || h >= 1<<23 {
			t.Fatalf("HeapOf(%s) = %d", name, int(h))
		}
		if !s.IsSet() || s.IsHeap() || s.IsMap() || s.IsArray() || s.IsRecord() || !s.IsRef() || s.SetElem() != r || s >= 1<<23 {
			t.Fatalf("SetOf(%s) = %d", name, int(s))
		}
		if h.Name(tb) != "Heap["+name+"]" || s.Name(tb) != "Set["+name+"]" {
			t.Errorf("names %q, %q", h.Name(tb), s.Name(tb))
		}
		for _, v := range []Type{Int, String, r, ArrayOf(r), h, s, SetOf(Int), ArrayOf(ArrayOf(Float))} {
			m := tb.MapOf(r, v)
			if !m.IsMap() || m.IsSet() || m.IsHeap() || m.IsArray() || !m.IsRef() || m.MapKey(tb) != r || m.MapVal(tb) != v || m >= 1<<23 || m.Base() != m {
				t.Fatalf("MapOf(%s, %s) = %d", name, v.Name(tb), int(m))
			}
			if m != tb.MapOf(r, v) {
				t.Errorf("MapOf(%s, %s) differs when made again", name, v.Name(tb))
			}
			if want := "Map[" + name + "]" + v.Name(tb); m.Name(tb) != want {
				t.Errorf("Name = %q, want %q", m.Name(tb), want)
			}
			if a := ArrayOf(m); !a.IsArray() || a.IsMap() || a.Elem() != m {
				t.Errorf("[]%s", m.Name(tb))
			}
			if tb.MapOf(r, m) != Invalid {
				t.Errorf("MapOf(%s, %s) is a map in a map", name, m.Name(tb))
			}
			// A map of records is a value of another map.
			if o := MapOf(Int, h); !o.IsMap() || o.MapVal(nil) != h {
				t.Errorf("Map[Int]%s", h.Name(tb))
			}
		}
	}
	if HeapOf(Bool) != Invalid || SetOf(ArrayOf(p)) != Invalid || tb.MapOf(HeapOf(p), Int) != Invalid {
		t.Error("an unordered type was accepted")
	}
	if MapOf(p, Int) != Invalid {
		t.Error("a map keyed by a record without a table")
	}
}

// TestRecordTable checks that tables are separate: the same number names
// different records in two tables, a type is "record#n" without its table,
// and one table holds MaxRecords records and MaxRecords pairs.
func TestRecordTable(t *testing.T) {
	a, b := &Table{}, &Table{}
	pa := a.RecordOf("P", []Field{{"x", Int}})
	pb := b.RecordOf("P", []Field{{"s", String}, {"n", Int}})
	if pa != pb || pa.Record(a).Leaves != "i" || pb.Record(b).Leaves != "si" {
		t.Fatalf("records %d, %d", pa, pb)
	}
	ma, mb := a.MapOf(pa, Int), b.MapOf(pb, String)
	if ma != mb || ma.MapVal(a) != Int || mb.MapVal(b) != String {
		t.Fatalf("maps %d, %d", ma, mb)
	}
	for _, tt := range []struct {
		t    Type
		tb   *Table
		want string
	}{
		{pa, nil, "record#1"},
		{pa, &Table{}, "record#1"},
		{ArrayOf(pa), a, "[]P"},
		{ma, a, "Map[P]Int"},
		{ma, nil, "Map[invalid]invalid"},
	} {
		if got := tt.t.Name(tt.tb); got != tt.want {
			t.Errorf("Name = %q, want %q", got, tt.want)
		}
	}
	if pa.Record(nil) != nil || pa.Record(&Table{}) != nil {
		t.Error("Record without the table")
	}
	tb := &Table{}
	var last Type
	for range MaxRecords {
		last = tb.RecordOf("R", []Field{{"v", Int}})
	}
	if !last.IsRecord() || HeapOf(last) >= 1<<23 || tb.RecordOf("R", []Field{{"v", Int}}) != Invalid {
		t.Errorf("record %d of %d", last, MaxRecords)
	}
	r := tb.records
	tb = &Table{records: r}
	for i := range MaxRecords {
		if tb.MapOf(recordHead+Type(i+1)<<mapShift, Int) == Invalid {
			t.Fatalf("pair %d", i)
		}
	}
	if tb.MapOf(recordHead+1<<mapShift, Bool) != Invalid || tb.MapOf(recordHead+1<<mapShift, Int) == Invalid {
		t.Error("pair past MaxRecords")
	}
}

// TestRecordOfForeignField checks that a field whose record type is not in
// the table (made by another table, or a number past its end) gives Invalid
// instead of a nil dereference: a front end that parses pieces with
// separate tables must not crash the compiler.
func TestRecordOfForeignField(t *testing.T) {
	other := &Table{}
	p := other.RecordOf("P", []Field{{"a", Int}})
	tb := &Table{}
	if got := tb.RecordOf("Q", []Field{{"p", p}, {"n", Int}}); got != Invalid {
		t.Errorf("foreign field: %d, want Invalid", got)
	}
	if len(tb.records) != 0 {
		t.Errorf("table has %d records after Invalid", len(tb.records))
	}
	own := tb.RecordOf("P", []Field{{"a", Int}})
	if q := tb.RecordOf("Q", []Field{{"p", own}}); !q.IsRecord() || q.Record(tb).Leaves != "i" {
		t.Errorf("own field: %d", q)
	}
}
