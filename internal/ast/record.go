package ast

import (
	"strconv"
	"strings"
)

// A record type (ADR 0015, 4; STRUCT) is a value made of named fields. Its
// Type keeps the head recordHead and, from bit mapShift on, the number of
// its definition in a table that every program shares. The table is keyed
// by the whole definition (the name and every field's name and type), so
// the same STRUCT in two programs, or in two runs of one page, is one
// entry, and a Type stays an integer that == compares. A record type in
// the value of a map must stay below 1<<23 (map.go), and so must a heap or
// a set of records (keyed.go), which bounds the table to MaxRecords
// definitions.
//
// A field is a scalar (Int, Bool, String, Float) or a record: a record is
// "plain data" and holds no array, heap, set or map, so copying it never
// copies a container, and two records are equal when their fields are.

const recordHead = 14

// MaxRecords is the number of record definitions the table can hold.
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
}

var records struct {
	lock  recordLock // record_lock.go
	byKey map[string]Type
	list  []*Record // list[n-1] is record n
	maps  map[[2]Type]Type
	pairs [][2]Type // pairs[n-1] is the key and value of keyed map n (keyed.go)

	classes    map[string]Type // the number of each class name (object.go)
	classNames []string        // classNames[n-1] is the name of class n
}

// RecordOf returns the type of the record with this name and these fields,
// adding the definition to the table if it is new. It returns Invalid when
// the table is full or a field type is not allowed (FieldAllowed).
func RecordOf(name string, fields []Field) Type {
	var key strings.Builder
	key.WriteString(name)
	r := &Record{Name: name, Fields: append([]Field(nil), fields...)}
	for _, f := range fields {
		if !FieldAllowed(f.Type) {
			return Invalid
		}
		key.WriteString("\x00" + f.Name + "\x00" + strconv.Itoa(int(f.Type)))
		switch {
		case f.Type.IsRecord():
			x := f.Type.Record()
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
	records.lock.lock()
	t, ok := records.byKey[key.String()]
	switch {
	case ok:
	case len(records.list) >= MaxRecords:
		t = Invalid
	default:
		if records.byKey == nil {
			records.byKey = map[string]Type{}
		}
		records.list = append(records.list, r)
		t = recordHead + Type(len(records.list))<<mapShift
		records.byKey[key.String()] = t
	}
	records.lock.unlock()
	return t
}

// FieldAllowed reports whether a field can have type t: a scalar or a
// record, not an array, heap, set or map.
func FieldAllowed(t Type) bool {
	return t == Int || t == Bool || t == String || t == Float || t.IsRecord()
}

// IsRecord reports whether t is a record type. An array of records is an
// array.
func (t Type) IsRecord() bool { return t > 0 && t&dimsMask == 0 && t&headMask == recordHead }

// Record returns the description of a record type.
func (t Type) Record() *Record {
	records.lock.lock()
	r := records.list[t>>mapShift-1]
	records.lock.unlock()
	return r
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
func (r *Record) Offset(i int) (ints, strs int) {
	for _, f := range r.Fields[:i] {
		switch {
		case f.Type.IsRecord():
			x := f.Type.Record()
			ints += x.Ints
			strs += x.Strs
		case f.Type == String:
			strs++
		default:
			ints++
		}
	}
	return ints, strs
}
