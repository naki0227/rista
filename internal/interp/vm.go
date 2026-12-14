package interp

import (
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/intops"
)

// The stack starts with minStack values and doubles when a call needs
// more; from maxDoubled on it grows fourfold. Every step leaves the old
// stack behind as a hole in the heap that the next, larger one does not
// fit in, and the TinyGo heap, which only grows, would end up several
// times the size of the stack (measured in docs/work-logs/2026-12-07-vm.md).
const (
	minStack   = 256
	maxDoubled = 1 << 16
)

// floatSigns are the operators of opFloatAdd to opFloatDiv, as package
// floats names them.
var floatSigns = [...]string{"+", "-", "*", "/"}

func bit(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// fail is the runtime error of the instruction before pc.
func (m *machine) fail(pc int, msg string) error {
	return &RuntimeError{Pos: m.prog.pos[pc-1], Msg: msg}
}

// room returns a stack with the values below sp and room for size values,
// which the caller has checked against the limit.
func (m *machine) room(sp, size int) []value {
	if debugBuild && m.paused { // the stack of a paused run of the step debugger
		return m.stack
	}
	n := 2 * len(m.stack)
	if n >= 2*maxDoubled {
		n *= 2
	}
	n = min(max(n, size, minStack), m.limits.Stack)
	s := make([]value, n)
	copy(s, m.stack[:sp])
	m.stack = s
	return s
}

// run executes the program. The stack holds, for every call in progress,
// the variables of the function from base on and above them its
// intermediate values, up to sp. A call turns its arguments, the top
// values of the caller, into the first variables of the new frame; the
// value below them, which opCount put there, keeps where the caller
// continues and where its variables start, and a return puts the result in
// its place.
func (m *machine) run() error {
	p := m.prog
	m.limits.Stack = min(m.limits.Stack, math.MaxInt32) // a call keeps base in 32 bits
	if int(p.main.frame) > m.limits.Stack {
		return &RuntimeError{Pos: p.pos[0], Msg: m.stackLimit()}
	}
	code, stack := p.code, m.room(0, int(p.main.frame))
	pc, base, sp := 0, 0, int(p.main.locals)
	if debugBuild && m.paused {
		// A paused run of the step debugger continues where it was (debug.go);
		// room kept its stack, and the check above passed when it started.
		// The lines above stay as they are without the debugger: every other
		// shape that was tried made the benchmarks 3-10% slower (ADR 0018).
		m.paused = false
		pc, base, sp = m.pc, m.base, m.sp
	}
	for {
		in := code[pc]
		pc++
		switch in.op {
		case opHalt:
			m.sp = sp
			return nil
		case opJump:
			pc = int(in.a)
		case opJumpFalse:
			sp--
			if stack[sp].i == 0 {
				pc = int(in.a)
			}
		case opAnd:
			if stack[sp-1].i == 0 {
				pc = int(in.a)
			} else {
				sp--
			}
		case opOr:
			if stack[sp-1].i != 0 {
				pc = int(in.a)
			} else {
				sp--
			}
		case opIter:
			if m.iterations++; m.iterations > m.limits.Iterations {
				return m.fail(pc, "iteration limit exceeded (more than "+strconv.Itoa(m.limits.Iterations)+" FOR iterations)")
			}
		case opCount:
			if m.calls++; m.calls > m.limits.Calls {
				return m.fail(pc, m.callLimit())
			}
			stack[sp] = value{} // for opCall
			sp++
		case opCallIface: // the method of the receiver's class, then as opCall
			in.a = p.dispatch(stack, sp, in.a)
			fallthrough
		case opCall:
			f := &p.funcs[in.a]
			callee := sp - int(f.params)
			top := callee + int(f.frame)
			if top > m.limits.Stack {
				return m.fail(pc, m.stackLimit())
			}
			if top > len(stack) {
				stack = m.room(sp, top)
			}
			stack[callee-1].i = int64(pc)<<32 | int64(base)
			pc, base, sp = int(f.entry), callee, callee+int(f.locals)
			if debugBuild {
				m.callIDs.enter()
			}
		case opReturn, opReturnValue:
			// The frame is cleared so that it keeps nothing alive.
			var v value
			if in.op == opReturnValue {
				v = stack[sp-1]
			}
			sp = base - 1
			caller := stack[sp].i
			clear(stack[sp : base+int(p.funcs[in.a].frame)])
			if in.op == opReturnValue {
				stack[sp] = v
				sp++
			}
			pc, base = int(caller>>32), int(int32(caller))
			if debugBuild {
				m.callIDs.leave()
			}
		case opNoReturn:
			panic("interp: a function ended without RETURN")

		case opInt:
			stack[sp] = value{i: int64(in.a)}
			sp++
		case opConst:
			stack[sp] = p.consts[in.a]
			sp++
		case opLoad:
			stack[sp] = stack[base+int(in.a)]
			sp++
		case opStore:
			sp--
			stack[base+int(in.a)] = stack[sp]
		case opPop:
			sp--
		case opLoadShare:
			stack[sp] = share(&stack[base+int(in.a)])
			sp++
		case opAppendLoad:
			stack[sp] = appendLoad(stack[base+int(in.a)])
			sp++
		case opAppendStore:
			sp--
			stack[base+int(in.a)] = appendStore(stack[sp])

		case opNot:
			stack[sp-1].i ^= 1
		case opNeg:
			v, ok := intops.Neg(stack[sp-1].i)
			if !ok {
				return m.fail(pc, intops.OverflowMessage)
			}
			stack[sp-1].i = v
		case opNegFloat:
			stack[sp-1].i = negFloat(stack[sp-1].i)
		case opBitNot:
			stack[sp-1].i = ^stack[sp-1].i
		case opAdd, opSub, opMul:
			sp--
			x, y := stack[sp-1].i, stack[sp].i
			var v int64
			var ok bool
			switch in.op {
			case opAdd:
				v, ok = intops.Add(x, y)
			case opSub:
				v, ok = intops.Sub(x, y)
			default:
				v, ok = intops.Mul(x, y)
			}
			if !ok {
				return m.fail(pc, intops.OverflowMessage)
			}
			stack[sp-1].i = v
		case opDiv, opRem, opShl, opShr:
			sp--
			x, y := stack[sp-1].i, stack[sp].i
			var v int64
			var fault intops.Fault
			switch in.op {
			case opDiv:
				v, fault = intops.Div(x, y)
			case opRem:
				v, fault = intops.Rem(x, y)
			case opShl:
				v, fault = intops.Shl(x, y)
			default:
				v, fault = intops.Shr(x, y)
			}
			if fault != intops.OK {
				return m.fail(pc, fault.Message())
			}
			stack[sp-1].i = v
		case opBitAnd:
			sp--
			stack[sp-1].i &= stack[sp].i
		case opBitOr:
			sp--
			stack[sp-1].i |= stack[sp].i
		case opBitXor:
			sp--
			stack[sp-1].i ^= stack[sp].i
		case opFloatAdd, opFloatSub, opFloatMul, opFloatDiv:
			sp--
			v, msg := floats.Arith(floatSigns[in.op-opFloatAdd], stack[sp-1].float(), stack[sp].float())
			if msg != "" {
				return m.fail(pc, msg)
			}
			stack[sp-1] = fval(v)
		case opEq:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i == stack[sp].i)
		case opNe:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i != stack[sp].i)
		case opLt:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i < stack[sp].i)
		case opGt:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i > stack[sp].i)
		case opLe:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i <= stack[sp].i)
		case opGe:
			sp--
			stack[sp-1].i = bit(stack[sp-1].i >= stack[sp].i)
		case opIndex:
			sp--
			a, i := stack[sp-1].a, stack[sp].i
			if n := a.len(); i < 0 || i >= int64(n) {
				return m.fail(pc, arrays.IndexMessage(i, n))
			}
			stack[sp-1] = a.get(int(i))
		case opSetIndex:
			sp -= 3
			a, i := stack[sp].a, stack[sp+1].i
			if n := a.len(); i < 0 || i >= int64(n) {
				return m.fail(pc, arrays.IndexMessage(i, n))
			}
			a.set(int(i), stack[sp+2])

		default:
			m.sp = sp
			var msg string
			if in.op >= opConcat {
				msg = m.textOp(in)
			} else {
				msg = m.builtin(in)
			}
			if msg != "" {
				if debugBuild && msg == pauseMsg { // before the statement of the opStmt at pc-1
					m.pc, m.base, m.paused = pc-1, base, true
					return errPause
				}
				return m.fail(pc, msg)
			}
			sp = m.sp
		}
	}
}

// callLimit is the diagnostic of a run that makes too many calls. Without
// the limit a recursion that needs no FOR, such as f(n - 1) + f(n - 1),
// would run for days. The predeclared functions and operators whose time
// is not bounded by what they make or print count as calls too: sort and
// reverse of a long array, and comparing or parsing a long String (see
// work).
func (m *machine) callLimit() string {
	return "call limit exceeded (more than " + strconv.Itoa(m.limits.Calls) + " function calls; sorting or reversing a long array and comparing long strings count as calls)"
}

// stackLimit is the diagnostic of a recursion that is too deep, reported
// at the call that has no room.
func (m *machine) stackLimit() string {
	return "stack limit exceeded (the calls in progress hold more than " + strconv.Itoa(m.limits.Stack) + " values; recursion too deep)"
}
