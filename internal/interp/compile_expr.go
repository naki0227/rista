package interp

import "github.com/naki0227/rista/internal/ast"

// expr compiles e; the code leaves its value on the stack.
func (c *compiler) expr(e ast.Expr) {
	switch e := e.(type) {
	case *ast.IntLit:
		if v := c.info.Ints[e]; int64(int32(v)) == v {
			c.emit(opInt, int32(v), e.Pos)
		} else {
			c.constant(value{i: v}, e.Pos)
		}
	case *ast.FloatLit:
		c.constant(fval(c.info.Floats[e]), e.Pos)
	case *ast.BoolLit:
		c.emit(opInt, int32(boolean(e.Value).i), e.Pos)
	case *ast.NilLit: // value{}, whose a is nil (object.go)
		c.emit(opInt, 0, e.Pos)
	case *ast.StringLit:
		c.constant(value{s: box(c.info.Strs[e])}, e.Pos)
	case *ast.Ident:
		c.load(e)
	case *ast.Unary:
		c.expr(e.X)
		switch e.Op {
		case "!":
			c.emit(opNot, 0, e.Pos)
		case "-":
			if c.info.Types[e] == ast.Float {
				c.emit(opNegFloat, 0, e.Pos)
			} else {
				c.emit(opNeg, 0, e.Pos)
			}
		case "~":
			c.emit(opBitNot, 0, e.Pos)
		}
	case *ast.Binary:
		c.binary(e)
	case *ast.Call:
		c.call(e)
	case *ast.MethodCall:
		c.methodCall(e)
	case *ast.SelfExpr:
		c.emit(opLoad, c.slot(selfSlot), e.Pos)
	case *ast.Index:
		c.read(e.X)
		c.expr(e.Index)
		switch x := c.info.Types[e.X]; {
		case x == ast.String:
			c.emit(opIndexString, 0, e.Pos)
		case x.IsMap():
			c.emit(opMapIndex, 0, e.Pos)
		default:
			c.emit(opIndex, 0, e.Pos)
		}
	case *ast.Selector:
		c.selector(e)
	case *ast.ArrayLit:
		// The elements are put into the array one by one, so a long
		// literal needs no room on the stack; it is counted once they
		// are all evaluated.
		c.emit(opArray, int32(c.info.Types[e].Elem()), e.Pos)
		for _, x := range e.Elems {
			c.expr(x)
			c.emit(opAppend, 0, e.Pos)
		}
		c.emit(opAlloc, int32(len(e.Elems)), e.Pos)
	default:
		panic("interp: unknown expression")
	}
}

func (c *compiler) constant(v value, pos ast.Pos) {
	c.prog.consts = append(c.prog.consts, v)
	c.emit(opConst, int32(len(c.prog.consts)-1), pos)
}

var intOps = map[string]opcode{
	"+": opAdd, "-": opSub, "*": opMul, "/": opDiv, "%": opRem,
	"&": opBitAnd, "|": opBitOr, "^": opBitXor, "<<": opShl, ">>": opShr,
}

var floatOps = map[string]opcode{"+": opFloatAdd, "-": opFloatSub, "*": opFloatMul, "/": opFloatDiv}

var compareOps = map[string]opcode{"==": opEq, "!=": opNe, "<": opLt, ">": opGt, "<=": opLe, ">=": opGe}

// binary compiles x op y. && and || skip y when x decides the result,
// which is then x itself. A comparison only reads its operands (read).
func (c *compiler) binary(e *ast.Binary) {
	if e.Op == "&&" || e.Op == "||" {
		c.expr(e.X)
		op := opAnd
		if e.Op == "||" {
			op = opOr
		}
		skip := c.emit(op, 0, e.Pos)
		c.expr(e.Y)
		c.patch(skip)
		return
	}
	op, ok := compareOps[e.Op]
	if ok {
		c.read(e.X)
		c.read(e.Y)
	} else {
		c.expr(e.X)
		c.expr(e.Y)
	}
	operand := c.info.Types[e.X] // both operands have this type, but NIL
	switch {
	case ok && (operand.IsObject() || operand == ast.Nil): // object.go
		op += opEqObject - opEq
	case ok && operand.IsRecord(): // record.go, record_order.go
		op += opEqRecord - opEq
	case ok && operand == ast.String:
		op += opEqString - opEq
	case ok: // Int, Bool and Float compare as stored
	case operand == ast.String:
		op, ok = opConcat, e.Op == "+"
	case operand == ast.Float:
		op, ok = floatOps[e.Op]
	default:
		op, ok = intOps[e.Op]
	}
	if !ok {
		panic("interp: unknown binary operator " + e.Op)
	}
	c.emit(op, 0, e.Pos)
}

// call compiles a call and reports whether it leaves a value. The call is
// counted before its arguments are evaluated, so the call limit is
// reported at the outermost of the calls that reach it together. The
// result, if any, replaces the value that opCount pushes.
func (c *compiler) call(e *ast.Call) bool {
	i, ok := c.index[e.Name]
	if t, isRecord := c.info.Records[e.Name]; isRecord {
		c.construct(e, t)
		return true
	}
	if d, isClass := c.info.Classes[e.Name]; isClass {
		c.constructObject(e, d.Type)
		return true
	}
	if !ok { // predeclared; no function can take these names
		return c.builtin(e)
	}
	c.emit(opCount, 0, e.Pos)
	for _, a := range e.Args {
		c.expr(a)
	}
	c.emit(opCall, i, e.Pos)
	d := c.info.Funcs[e.Name]
	c.adjust(-int32(len(d.Params)) - 1)
	if d.Result == ast.Invalid {
		return false
	}
	c.adjust(1)
	return true
}

// builtins are the predeclared functions that take one form; builtin
// chooses among the forms of the others by the type of the argument.
var builtins = map[string]opcode{
	"push": opPush, "pop": opPopArray, "copy": opCopy,
	"readInt": opReadInt, "readString": opReadString, "readLine": opReadLine, "readFloat": opReadFloat,
	"sqrt": opSqrt, "min": opMin, "max": opMax, "sort": opSort, "reverse": opReverse,
	"add": opSetAdd, "delete": opSetDelete, "has": opSetHas, "keys": opSetKeys, "first": opSetFirst, "last": opSetLast, "get": opMapGet,
	"slice": opSlice, "chars": opChars, "join": opJoin, "ord": opOrd, "chr": opChr, "toFixed": opToFixed,
}

// builtin compiles a call of a predeclared function: the arguments left
// to right, then one instruction.
func (c *compiler) builtin(e *ast.Call) bool {
	var first ast.Type
	for i, a := range e.Args {
		if reads(e.Name, i) {
			c.read(a)
		} else {
			c.expr(a)
		}
		if i == 0 {
			first = c.info.Types[a]
		}
	}
	op, operand := builtins[e.Name], int32(0)
	switch e.Name {
	case "top": // of a heap (ADR 0015)
		op = opHeapTop
	case "push", "pop":
		if first.IsHeap() {
			op = opHeapPush
			if e.Name == "pop" {
				op = opHeapPop
			}
		}
	case "len":
		op = opLen
		if first == ast.String {
			op = opLenString
		}
	case "atLeast":
		op, operand = opSetBound, atLeast
	case "above":
		op, operand = opSetBound, above
	case "atMost":
		op, operand = opSetBound, atMost
	case "below":
		op, operand = opSetBound, below
	case "fill":
		op, operand = opFill, int32(c.info.Types[e.Args[1]])
	case "abs":
		op = opAbs
		if first == ast.Float {
			op = opAbsFloat
		}
	case "toInt":
		op = opToInt
		if first == ast.String {
			op = opParseInt
		}
	case "toFloat":
		op = opToFloat
		if first == ast.String {
			op = opParseFloat
		}
	case "toString":
		op, operand = opToString, int32(first)
	case "write":
		op, operand = opWrite, int32(first)
	default:
		if _, ok := builtins[e.Name]; !ok {
			panic("interp: unknown predeclared function " + e.Name)
		}
	}
	c.emit(op, operand, e.Pos)
	return op != opPush && op != opHeapPush && op != opSetAdd && op != opSetDelete && op != opSort && op != opReverse && op != opWrite
}
