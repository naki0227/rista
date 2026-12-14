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

// classLayout returns the layout of the class d of the program whose table
// is tb.
func classLayout(d *ast.ClassDecl, tb *ast.Table) layout {
	var l layout
	for _, f := range d.Fields {
		at := field{ints: l.ints, strs: l.strs, t: f.Type}
		switch {
		case f.Type.IsRecord():
			r := f.Type.Record(tb)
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
		x := f.t.Record(m.prog.table)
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
	case opCheckNil: // the receiver of a method, below its a arguments
		if s[sp-1-int(in.a)].a == nil {
			return arrays.NilMessage
		}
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
	c.prog.classes = append(c.prog.classes, class{t: t, layout: classLayout(c.info.Class(t), c.info.Table)})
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

// selfSlot is the name of the variable of SELF in a method: argument 0.
// It starts with NUL, which no identifier of any pack can contain: the
// ASCII word SELF is a keyword only in the latin pack and an ordinary
// identifier in the others (younger spells SELF ᛋᛁᛅᛚᚠᛦ), so a slot named
// "SELF" was taken over by a parameter or local of that name. The step
// debugger shows the slot as selfName.
const selfSlot = "\x00SELF"

// selfName is how the step debugger names the variable of SELF.
const selfName = "SELF"

// methodCall compiles x.m(a ᛫ b) and reports whether it leaves a value:
// the call is counted (as a call of a function), then the receiver and
// the arguments are evaluated left to right, then the receiver is checked
// for NIL, then the method is called with the receiver as its argument 0
// (ADR 0024, 6 and 8). SELF is never NIL, so a call on SELF is not
// checked.
//
// On a value of an interface type (段階 4; iface.go) the call is
// opCallIface of a new interface call site instead.
func (c *compiler) methodCall(e *ast.MethodCall) bool {
	t := c.info.Types[e.X]
	op, a := opCall, int32(0)
	var d *ast.FuncDecl
	if t.IsInterface() {
		op = opCallIface
		a, d = c.site(e, t)
	} else {
		d = c.info.Class(t).Method(e.Name)
		a = c.method(d)
	}
	c.emit(opCount, 0, e.Pos)
	c.expr(e.X)
	for _, a := range e.Args {
		c.expr(a)
	}
	if _, self := e.X.(*ast.SelfExpr); !self {
		c.emit(opCheckNil, int32(len(e.Args)), e.Pos)
	}
	c.emit(op, a, e.Pos)
	c.adjust(-int32(len(d.Params)) - 2)
	if d.Result == ast.Invalid {
		return false
	}
	c.adjust(1)
	return true
}

// method is the number of the method d in prog.funcs.
func (c *compiler) method(d *ast.FuncDecl) int32 {
	for i, f := range c.decls {
		if f == d {
			return int32(i)
		}
	}
	panic("interp: a method that compile did not number")
}
