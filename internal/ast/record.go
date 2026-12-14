package ast

import "strconv"

// A record type (ADR 0015, 4; STRUCT) is a value made of named fields. Its
// Type keeps the head recordHead and, from bit mapShift on, the number of
// its definition in the table of its program (Table). The parser numbers
// the STRUCTs of a program 1, 2, ... in their order, so a Type stays an
// integer that == compares, and two programs, or two runs of a page, may
// give one number to different records, or one name different fields.
// Nothing is kept between compilations, so a long-lived process (the page
// while the user types STRUCT P { x Int } → { x Int᛬ y Int } …, or a test
// runner) never runs out of record numbers; only one program is bounded,
// to MaxRecords. A record type in the value of a map must stay below
// 1<<23 (map.go), and so must a heap or a set of records (keyed.go), which
// sets that bound.
//
// A field is a scalar (Int, Bool, String, Float) or a record: a record is
// "plain data" and holds no array, heap, set or map, so copying it never
// copies a container, and two records are equal when their fields are.

const recordHead = 14

// MaxRecords is the number of STRUCTs one program can declare, and the
// number of different maps keyed by a record it can name (keyed.go).
const MaxRecords = 1<<(23-kindShift) - 1

// Field is a field of a record.
type Field struct {
	Name string
	Type Type
}

// Record describes a record type.
type Record struct {
	Name   string
	Fields []Field
	Ints   int // its Int, Bool and Float leaves, nested records included
	Strs   int // its String leaves
	// Leaves has a byte for every leaf in the order of the fields, a
	// field that is a record flattened in place: 's' for a String and
	// 'i' for the others. Records are ordered by their leaves in this
	// order (ADR 0015, stage 3).
	Leaves string
	starts [][2]int // starts[i] is Offset(i)
}

// Table holds the types of one program that a Type alone cannot say: the
// names of its classes (object.go), its records, and the pairs (R, V) of
// its maps keyed by a record (keyed.go). The parser fills it, and nothing
// changes it once the program is parsed, so a compiled program may run in
// several goroutines at once. A nil *Table is the table of a program
// without classes, records or maps keyed by a record.
type Table struct {
	// Classes[n-1] is the name of class n of the program, and
	// Interfaces[n-1] that of interface n (iface.go).
	Classes    []string
	Interfaces []string
	records    []*Record // records[n-1] is record n
	pairs      [][2]Type // pairs[n-1] is the key and value of keyed map n
	maps       map[[2]Type]Type
}

// RecordOf adds the record with this name and these fields to the table
// and returns its type. It returns Invalid when the table already holds
// MaxRecords records, a field type is not allowed (FieldAllowed) or a
// field is a record that is not in the table (made by another table).
func (tb *Table) RecordOf(name string, fields []Field) Type {
	if len(tb.records) >= MaxRecords {
		return Invalid
	}
	r := &Record{Name: name, Fields: append([]Field(nil), fields...)}
	for _, f := range fields {
		if !FieldAllowed(f.Type) {
			return Invalid
		}
		r.starts = append(r.starts, [2]int{r.Ints, r.Strs})
		switch {
		case f.Type.IsRecord():
			x := f.Type.Record(tb)
			if x == nil {
				return Invalid
			}
			r.Ints += x.Ints
			r.Strs += x.Strs
			r.Leaves += x.Leaves
		case f.Type == String:
			r.Strs++
			r.Leaves += "s"
		default:
			r.Ints++
			r.Leaves += "i"
		}
	}
	tb.records = append(tb.records, r)
	return recordHead + Type(len(tb.records))<<mapShift
}

// FieldAllowed reports whether a field can have type t: a scalar or a
// record, not an array, heap, set or map.
func FieldAllowed(t Type) bool {
	return t == Int || t == Bool || t == String || t == Float || t.IsRecord()
}

// IsRecord reports whether t is a record type. An array of records is an
// array.
func (t Type) IsRecord() bool { return t > 0 && t&dimsMask == 0 && t&headMask == recordHead }

// recordNumber returns n for record n.
func (t Type) recordNumber() int { return int(t >> mapShift) }

// Record returns the description of the record type t in tb, the table of
// its program, or nil when tb does not have it.
func (t Type) Record(tb *Table) *Record {
	if n := t.recordNumber(); tb != nil && n >= 1 && n <= len(tb.records) {
		return tb.records[n-1]
	}
	return nil
}

// recordName is the name of record type t in tb, or "record#n" when tb
// does not have it.
func (t Type) recordName(tb *Table) string {
	if r := t.Record(tb); r != nil {
		return r.Name
	}
	return "record#" + strconv.Itoa(t.recordNumber())
}

// Field returns the index of the field called name, or -1.
func (r *Record) Field(name string) int {
	for i, f := range r.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// Offset returns where field i starts among the record's Int leaves and
// among its String leaves (package interp keeps a record as these two
// lists).
func (r *Record) Offset(i int) (ints, strs int) { return r.starts[i][0], r.starts[i][1] }
