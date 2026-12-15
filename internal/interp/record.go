package interp

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A record (ADR 0015, 4; STRUCT) is a value, kept as an array whose elem
// is the record type: its Int, Bool and Float leaves in ints and its String
// leaves in strs, the fields in the order of the STRUCT and a field that is
// a record flattened in place (ast.Record.Offset). A record never changes
// once made: `p.x = v` makes a new record and stores it where p was, so
// assignment, arguments and elements of arrays can share one record, as
// they share a String, and copy and fill need not copy it. A field that is
// a record is read as a record that shares the leaves of the whole one.

// field is where a field, or a field of a field, is in its record: the
// first of its leaves in ints and in strs, and its type.
type field struct {
	ints, strs int32
	t          ast.Type
}

// stored reports whether the elements of an array of t are kept in arrs:
// arrays, heaps, sets, maps and objects by reference, and records.
func stored(t ast.Type) bool { return t.IsRef() || t.IsRecord() || t.IsObject() }

// zeroRecord returns the record of type t, whose program's table is tb,
// whose fields are all 0, FALSE and the empty String.
func zeroRecord(t ast.Type, tb *ast.Table) *array {
	r := t.Record(tb)
	return &array{elem: t, ints: make([]int64, r.Ints), strs: make([]*str, r.Strs)}
}

// get returns the field f of the record r; tb is the table of the program.
func (f field) get(r *array, tb *ast.Table) value {
	switch {
	case f.t.IsRecord():
		x := f.t.Record(tb)
		i, s := int(f.ints), int(f.strs)
		return value{a: &array{elem: f.t, ints: r.ints[i : i+x.Ints : i+x.Ints], strs: r.strs[s : s+x.Strs : s+x.Strs]}}
	case f.t == ast.String:
		return value{s: r.strs[f.strs]}
	}
	return value{i: r.ints[f.ints]}
}

// with returns a copy of the record r with v as its field f.
func (m *machine) with(r *array, f field, v value) *array {
	m.pacer.Step()
	n := &array{elem: r.elem, ints: append([]int64(nil), r.ints...), strs: append([]*str(nil), r.strs...)}
	switch {
	case f.t.IsRecord():
		copy(n.ints[f.ints:], v.a.ints)
		copy(n.strs[f.strs:], v.a.strs)
	case f.t == ast.String:
		n.strs[f.strs] = v.s
	default:
		n.ints[f.ints] = v.i
	}
	return n
}

// sameRecord reports whether two records of one type have equal fields,
// and adds to *read what comparing their Strings read, as == of two
// Strings counts it (text.go). The Floats compare as they are stored, as
// == compares them (float.go).
func sameRecord(x, y *array, read *int) bool {
	for i, v := range x.ints {
		if y.ints[i] != v {
			return false
		}
	}
	for i, v := range x.strs {
		a, b := v.get(), y.strs[i].get()
		if len(a) == len(b) {
			*read += len(a)
		}
		if a != b {
			return false
		}
	}
	return true
}

// recordOp runs the instructions of records. It returns the diagnostic of
// a failure, or "".
func (m *machine) recordOp(in instr) string {
	s, sp := m.stack, m.sp
	switch in.op {
	case opRecord: // the fields are the top values, the first lowest
		t := ast.Type(in.a)
		rec := t.Record(m.prog.table)
		n := len(rec.Fields)
		m.pacer.Step()
		r := &array{elem: t, ints: make([]int64, 0, rec.Ints), strs: make([]*str, 0, rec.Strs)}
		for i, f := range rec.Fields {
			v := s[sp-n+i]
			switch {
			case f.Type.IsRecord():
				r.ints = append(r.ints, v.a.ints...)
				r.strs = append(r.strs, v.a.strs...)
			case f.Type == ast.String:
				r.strs = append(r.strs, v.s)
			default:
				r.ints = append(r.ints, v.i)
			}
		}
		clear(s[sp-n : sp])
		s[sp-n] = value{a: r}
		m.sp = sp - n + 1
	case opField:
		f := m.prog.fields[in.a]
		if f.t.IsRecord() { // a new array that shares the leaves
			m.pacer.Step()
		}
		s[sp-1] = f.get(s[sp-1].a, m.prog.table)
	case opWith: // the record, then the value
		m.sp = sp - 1
		s[sp-2] = value{a: m.with(s[sp-2].a, m.prog.fields[in.a], s[sp-1])}
		s[sp-1] = value{}
	case opIndexWith: // the array, the index, then the value of the field
		m.sp = sp - 3
		a, i := s[sp-3].a, s[sp-2].i
		if n := a.len(); i < 0 || i >= int64(n) {
			return arrays.IndexMessage(i, n)
		}
		a.arrs[i] = m.with(a.arrs[i], m.prog.fields[in.a], s[sp-1])
	default: // opEqRecord, opNeRecord
		m.sp = sp - 1
		read := 0
		s[sp-2] = boolean(sameRecord(s[sp-2].a, s[sp-1].a, &read) == (in.op == opEqRecord))
		s[sp-1] = value{}
		return m.work(read / workUnit)
	}
	return ""
}
