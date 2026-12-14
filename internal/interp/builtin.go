package interp

import (
	"math"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/intops"
	"github.com/naki0227/rista/internal/text"
)

// builtin runs the instructions that run leaves out: making arrays,
// output and the predeclared functions (ADR 0006 to ADR 0010). Their
// arguments are the top values of the stack, the first one lowest. It
// returns the diagnostic of a failure, or "".
func (m *machine) builtin(in instr) string {
	s, sp := m.stack, m.sp
	switch in.op {
	case opArray:
		s[sp] = value{a: newArray(ast.Type(in.a))}
		m.sp = sp + 1
	case opAppend:
		s[sp-2].a.push(s[sp-1])
		m.sp = sp - 1
	case opAlloc:
		return m.alloc(int(in.a))
	case opEmptyArray:
		s[sp] = value{a: newArray(ast.Type(in.a))}
		m.sp = sp + 1
		return m.alloc(0)
	case opPrint, opWrite:
		m.sp = sp - 1
		return m.output(ast.Type(in.a), s[sp-1], in.op == opPrint)
	case opLen:
		a := s[sp-1].a
		n := a.len()
		if a.tree != nil {
			n = a.tree.count
		}
		s[sp-1] = value{i: int64(n)}
	case opPush:
		m.sp = sp - 2
		if msg := m.alloc(1 - arrayCost); msg != "" { // one more element, no new array
			return msg
		}
		s[sp-2].a.push(s[sp-1])
	case opPopArray:
		a := s[sp-1].a
		n := a.len()
		if n == 0 {
			return arrays.PopEmptyMessage
		}
		s[sp-1] = a.get(n - 1)
		a.truncate()
	case opCopy:
		c, msg := m.deepCopy(s[sp-1].a)
		s[sp-1] = value{a: c}
		return msg
	case opFill:
		m.sp = sp - 1
		a, msg := m.fill(s[sp-2].i, s[sp-1], ast.Type(in.a))
		s[sp-2] = value{a: a}
		return msg
	case opReadInt:
		n, msg := m.in.readInt()
		s[sp] = value{i: n}
		m.sp = sp + 1
		return msg
	case opReadString:
		m.pacer.Step()
		w, msg := m.in.word("readString")
		s[sp] = value{s: box(text.Encode(w))}
		m.sp = sp + 1
		return msg
	case opReadLine:
		m.pacer.Step()
		l, msg := m.in.readLine()
		s[sp] = value{s: box(text.Encode(l))}
		m.sp = sp + 1
		return msg
	case opReadFloat:
		w, msg := m.in.word("readFloat")
		if msg != "" {
			return msg
		}
		x, msg := floats.Parse(w)
		s[sp] = fval(x)
		m.sp = sp + 1
		return msg
	case opToFloat:
		s[sp-1] = fval(float64(s[sp-1].i))
	case opToInt:
		n, ok := floats.ToInt(s[sp-1].float())
		if !ok {
			return floats.IntRangeMessage
		}
		s[sp-1] = value{i: n}
	case opSqrt:
		x := s[sp-1].float()
		if x < 0 {
			return floats.SqrtMessage
		}
		s[sp-1] = fval(math.Sqrt(x))
	case opMin, opMax:
		// A Float is stored so that its int64 orders it (float.go).
		m.sp = sp - 1
		if (s[sp-2].i <= s[sp-1].i) != (in.op == opMin) {
			s[sp-2] = s[sp-1]
		}
	case opAbs:
		v, ok := intops.Abs(s[sp-1].i)
		if !ok {
			return intops.OverflowMessage
		}
		s[sp-1] = value{i: v}
	case opAbsFloat:
		s[sp-1] = fval(math.Abs(s[sp-1].float()))
	case opSort:
		m.sp = sp - 1
		return m.sort(s[sp-1].a)
	case opReverse:
		m.sp = sp - 1
		return m.reverse(s[sp-1].a)
	case opHeapPush, opHeapPop, opHeapTop:
		return m.heapOp(in.op)
	case opRecord, opField, opWith, opIndexWith, opEqRecord, opNeRecord:
		return m.recordOp(in)
	case opNew, opObjField, opObjSet, opEqObject, opNeObject, opCheckNil:
		return m.objectOp(in)
	case opLtRecord, opGtRecord, opLeRecord, opGeRecord:
		return m.orderRecords(in.op)
	case opNewSet, opSetAdd, opSetDelete, opSetHas, opSetKeys, opSetFirst, opSetLast, opSetBound, opMapIndex, opMapStore, opMapGet, opMapWith:
		return m.setOp(in)
	default:
		if debugBuild && in.op == opStmt { // in code for the step debugger only (debug_tables.go)
			if m.steps--; m.steps < 0 {
				m.steps = 0
				return pauseMsg
			}
			return ""
		}
		panic("interp: unknown instruction")
	}
	return ""
}
