package interp

import "github.com/naki0227/rista/internal/ast"

// The code of records (record.go).

// field adds f to the fields that instructions name and returns its
// number.
func (c *compiler) field(f field) int32 {
	c.prog.fields = append(c.prog.fields, f)
	return int32(len(c.prog.fields) - 1)
}

// path returns where the field x.f... is in the record below the chain of
// fields, and that record's expression: for p.from.x, where x is in p.
// The chain stops at the first field of an object (object.go), which obj
// is then: for o.p.x, where p is a record field of the object o, the field
// is where x is in o, the expression is o, and obj is the selector o.p,
// where a NIL o is reported.
func (c *compiler) path(e *ast.Selector) (f field, x ast.Expr, obj *ast.Selector) {
	f = field{t: c.info.Types[e]}
	x = e
	for {
		sel, ok := x.(*ast.Selector)
		if !ok {
			return f, x, nil
		}
		if t := c.info.Types[sel.X]; t.IsClass() {
			c.classIndex(t)
			at := c.prog.classes[c.classIndex(t)].layout.fields[c.info.Classes[t.ClassName()].Field(sel.Name)]
			if at.t.IsRecord() || !stored(at.t) {
				f.ints += at.ints
				f.strs += at.strs
			} else { // the whole field, an index in arrs
				f.ints = at.ints
			}
			return f, sel.X, sel
		}
		r := c.info.Types[sel.X].Record()
		ints, strs := r.Offset(r.Field(sel.Name))
		f.ints += int32(ints)
		f.strs += int32(strs)
		x = sel.X
	}
}

// selector compiles x.f, or x.f.g as one read.
func (c *compiler) selector(e *ast.Selector) {
	f, x, obj := c.path(e)
	c.expr(x)
	if obj != nil {
		c.emit(opObjField, c.field(f), obj.Pos)
		return
	}
	c.emit(opField, c.field(f), e.Pos)
}

// construct compiles R(a ᛫ b ...): the values left to right, then one
// instruction that makes the record of them.
func (c *compiler) construct(e *ast.Call, t ast.Type) {
	for _, a := range e.Args {
		c.expr(a)
	}
	c.prog.code = append(c.prog.code, instr{op: opRecord, a: int32(t)})
	c.prog.pos = append(c.prog.pos, e.Pos)
	c.adjust(1 - int32(len(e.Args)))
}

// setField compiles x.f = v. A field of an object is written in place.
// Otherwise the record below the fields is read, the value
// evaluated, and the new record stored where the old one was: in the
// variable, or in the element of the array or the value of the map, whose
// index or key is checked when it is stored, as in a[i] = v.
func (c *compiler) setField(s *ast.SetField) {
	f, x, obj := c.path(s.Target)
	ref := c.field(f)
	if obj != nil { // in place: the object, the value, then the check of NIL
		c.expr(x)
		c.expr(s.Value)
		c.emit(opObjSet, ref, obj.Pos)
		return
	}
	switch x := x.(type) {
	case *ast.Ident:
		c.expr(x)
		c.expr(s.Value)
		c.emit(opWith, ref, s.Target.Pos)
		c.emit(opStore, c.slot(x.Name), s.Target.Pos)
	case *ast.Index:
		c.expr(x.X)
		c.expr(x.Index)
		c.expr(s.Value)
		op := opIndexWith
		if c.info.Types[x.X].IsMap() {
			op = opMapWith
		}
		c.emit(op, ref, x.Pos)
	default:
		panic("interp: a field of a value that is not stored")
	}
}
