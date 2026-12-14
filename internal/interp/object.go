package interp

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// An object (ADR 0024, 段階 1; CLASS) is an array whose elem is the class
// type, which changes in place: its Int, Bool and Float fields in ints,
// its String fields in strs, its arrays, heaps, sets, maps and objects in
// arrs, and a field that is a record flattened into ints and strs as a
// record keeps it (record.go). NIL is the value whose a is nil. A value of
// a class type points to the small array, never into its slices (ADR
// 0013), so the collector frees an object, cycles included, as soon as
// nothing reaches it.
//
// A field of an object is a field (record.go) whose ints is the index in
// arrs when its type is stored and not a record. A record read from an
// object is copied, since the object may change it later; a record read
// from a record shares its leaves, since records never change.

// layout is where the fields of a class are in its objects.
type layout struct {
	fields     []field
	ints, strs int32
	arrs       int32
}

// classLayout returns the layout of the class d.
func classLayout(d *ast.ClassDecl) layout {
	var l layout
	for _, f := range d.Fields {
		at := field{ints: l.ints, strs: l.strs, t: f.Type}
		switch {
		case f.Type.IsRecord():
			r := f.Type.Record()
			l.ints += int32(r.Ints)
			l.strs += int32(r.Strs)
		case f.Type == ast.String:
			l.strs++
		case stored(f.Type):
			at.ints = l.arrs
			l.arrs++
		default:
			l.ints++
		}
		l.fields = append(l.fields, at)
	}
	return l
}

// getObject returns the field f of the object o.
func (f field) getObject(m *machine, o *array) value {
	switch {
	case f.t.IsRecord():
		m.pacer.Step()
		x := f.t.Record()
		i, s := int(f.ints), int(f.strs)
		return value{a: &array{elem: f.t, ints: append([]int64(nil), o.ints[i:i+x.Ints]...), strs: append([]*str(nil), o.strs[s:s+x.Strs]...)}}
	case f.t == ast.String:
		return value{s: o.strs[f.strs]}
	case stored(f.t):
		return value{a: o.arrs[f.ints]}
	}
	return value{i: o.ints[f.ints]}
}

// setObject stores v as the field f of the object o, in place.
func (f field) setObject(o *array, v value) {
	switch {
	case f.t.IsRecord():
		copy(o.ints[f.ints:], v.a.ints)
		copy(o.strs[f.strs:], v.a.strs)
	case f.t == ast.String:
		o.strs[f.strs] = v.s
	case stored(f.t):
		o.arrs[f.ints] = v.a
	default:
		o.ints[f.ints] = v.i
	}
}

// objectOp runs the instructions of objects. It returns the diagnostic of
// a failure, or "".
func (m *machine) objectOp(in instr) string {
	s, sp := m.stack, m.sp
	switch in.op {
	case opNew: // the fields are the top values, the first lowest
		c := &m.prog.classes[in.a]
		n := len(c.layout.fields)
		if msg := m.alloc(n); msg != "" { // 8 + one per field, like an array (ADR 0024, 11)
			return msg
		}
		o := &array{elem: c.t, ints: make([]int64, c.layout.ints), strs: make([]*str, c.layout.strs), arrs: make([]*array, c.layout.arrs)}
		for i, f := range c.layout.fields {
			f.setObject(o, s[sp-n+i])
		}
		clear(s[sp-n : sp])
		s[sp-n] = value{a: o}
		m.sp = sp - n + 1
	case opObjField:
		o := s[sp-1].a
		if o == nil {
			return arrays.NilMessage
		}
		s[sp-1] = m.prog.fields[in.a].getObject(m, o)
	case opObjSet: // the object, then the value; NIL is found after both are evaluated
		m.sp = sp - 2
		o := s[sp-2].a
		if o == nil {
			return arrays.NilMessage
		}
		m.prog.fields[in.a].setObject(o, s[sp-1])
		clear(s[sp-2 : sp])
	default: // opEqObject, opNeObject: the same object, or both NIL
		m.sp = sp - 1
		s[sp-2] = boolean((s[sp-2].a == s[sp-1].a) == (in.op == opEqObject))
		s[sp-1] = value{}
	}
	return ""
}

// class is a class in the code: its type and layout.
type class struct {
	t      ast.Type
	layout layout
}

// classIndex returns the number of the class t in prog.classes, adding it
// the first time.
func (c *compiler) classIndex(t ast.Type) int32 {
	for i, k := range c.prog.classes {
		if k.t == t {
			return int32(i)
		}
	}
	c.prog.classes = append(c.prog.classes, class{t: t, layout: classLayout(c.info.Classes[t.ClassName()])})
	return int32(len(c.prog.classes) - 1)
}

// constructObject compiles C(a ᛫ b ...): the values left to right, then
// one instruction that makes the object of them.
func (c *compiler) constructObject(e *ast.Call, t ast.Type) {
	for _, a := range e.Args {
		c.expr(a)
	}
	c.prog.code = append(c.prog.code, instr{op: opNew, a: c.classIndex(t)})
	c.prog.pos = append(c.prog.pos, e.Pos)
	c.adjust(1 - int32(len(e.Args)))
}
