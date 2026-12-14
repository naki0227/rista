package interp

import "github.com/naki0227/rista/internal/ast"

// A program runs in two steps (ADR 0011): compile turns the checked tree
// into the instructions of a stack machine, and run executes them. The
// machine keeps the variables and intermediate values of every call in
// progress on a stack of its own, so a recursion in the program is as deep
// as Limits.Stack allows and never uses the native stack.

type opcode uint8

const (
	// Control.
	opHalt        opcode = iota // end of the program
	opJump                      // continue at instruction a
	opJumpFalse                 // pop a Bool; continue at a if it is false
	opAnd                       // &&: if the top is false continue at a, else drop it
	opOr                        // ||: if the top is true continue at a, else drop it
	opIter                      // count one FOR iteration
	opCount                     // count one call of a declared function and push the value it keeps of its caller
	opCall                      // call function a; its arguments are on the stack
	opCallIface                 // call the method of interface call site a on the receiver below its arguments (iface.go)
	opReturn                    // leave function a
	opReturnValue               // leave function a with the top as its value
	opNoReturn                  // the end of a function with a value; the checker makes it unreachable

	// Values and variables.
	opInt   // push the Int a, or the Bool a (1 or 0)
	opConst // push constant a
	opLoad  // push variable a
	opStore // pop into variable a
	opPop   // drop the top

	// Appending to a String variable in place (ADR 0022, append.go); the
	// pieces are appended by opAppendPiece. They run in run, next to the
	// other instructions of variables: numbered after the last instruction,
	// they made the benchmarks that use no String 5-10% slower in the Go
	// build, and in textOp they made appending 30% slower in the TinyGo one.
	opLoadShare   // push variable a, which no longer owns its String
	opAppendLoad  // push a builder of variable a
	opAppendStore // pop the builder into variable a

	// Operators. A binary one pops y and replaces x by the result.
	opNot
	opNeg
	opNegFloat
	opBitNot
	opAdd
	opSub
	opMul
	opDiv
	opRem
	opBitAnd
	opBitOr
	opBitXor
	opShl
	opShr
	opFloatAdd
	opFloatSub
	opFloatMul
	opFloatDiv
	opEq // Int, Bool and Float compare as stored (float.go)
	opNe
	opLt
	opGt
	opLe
	opGe
	opIndex    // pop i; replace the array x by x[i]
	opSetIndex // pop v, i and the array x; x[i] = v

	// The rest runs in builtin.
	opArray      // push a new array of element type a; opAlloc counts it
	opAppend     // pop a value onto the end of the array below it
	opAlloc      // count a new array of a elements
	opEmptyArray // push a new array of element type a and count it
	opPrint      // pop a value of type a and print it as a line
	opWrite      // the same without the line feed
	opLen
	opPush
	opPopArray
	opCopy
	opFill // a is the element type
	opReadInt
	opReadString
	opReadLine
	opReadFloat
	opToFloat
	opToInt
	opSqrt
	opMin
	opMax
	opAbs
	opAbsFloat
	opSort
	opReverse
	opHeapPush // heap.go
	opHeapPop
	opHeapTop
	opNewSet // set.go; a is the type, a set or a map type
	opSetAdd
	opSetDelete
	opSetHas
	opSetKeys
	opSetFirst
	opSetLast
	opSetBound // a is the bound (tree.go)
	opMapIndex // map.go; pop k and replace the map m by m[k]
	opMapStore // pop v, k and the map m; m[k] = v
	opMapGet   // pop d and k and replace the map m by get(m᛫ k᛫ d)
	opMapWith  // pop v, k and the map m; m[k] = m[k] with v as field a (record.go)

	// Records (ADR 0015, 4; record.go). The a of opField and the opWiths
	// is a field of prog.fields.
	opRecord    // pop a value for every field of record type a and push the record; the compiler counts its effect
	opField     // replace the record by its field a
	opWith      // pop v; replace the record by a copy with v as field a
	opIndexWith // pop v, i and the array x; x[i] = x[i] with v as field a
	opEqRecord  // the record comparisons, in the order of opEq to opGe
	opNeRecord
	opLtRecord // record_order.go
	opGtRecord
	opLeRecord
	opGeRecord

	// Objects (ADR 0024, 段階 1; object.go). The a of opObjField and
	// opObjSet is a field of prog.fields.
	opNew      // pop a value for every field of class a of prog.classes and push the new object; the compiler counts its effect
	opObjField // replace the object by its field a, or fail on NIL
	opObjSet   // pop v and the object; set its field a to v, or fail on NIL
	opEqObject // the same object
	opNeObject
	opCheckNil // fail if the receiver of a method call, below a arguments, is NIL (段階 2)

	opStmt // a statement starts; only in code for the step debugger, where builtin may pause the run (debug_tables.go)

	// Strings (ADR 0006, ADR 0012); they run in textOp.
	opConcat
	opEqString // the comparisons, in the order of opEq to opGe
	opNeString
	opLtString
	opGtString
	opLeString
	opGeString
	opIndexString // pop i; replace the String s by its character i
	opLenString
	opSlice
	opChars
	opJoin
	opOrd
	opChr
	opToString // of a value of type a
	opToFixed
	opParseInt   // toInt of a String
	opParseFloat // toFloat of a String

	opAppendPiece // pop a String and append it to the builder (ADR 0022, append.go)

	lastOp = opAppendPiece
)

// effect is the number of values that op adds to the stack (negative when
// it removes some). The compiler adds them up to know how much room a
// function needs. opAnd and opOr are counted as they fall through, and
// opReturn as the code after it finds the stack; opCall depends on the
// function and is counted by the compiler.
func effect(op opcode) int32 {
	switch op {
	case opCount, opInt, opConst, opLoad, opLoadShare, opAppendLoad, opArray, opEmptyArray, opNewSet, opReadInt, opReadString, opReadLine, opReadFloat:
		return 1
	case opHalt, opStmt, opJump, opIter, opField, opObjField, opCheckNil, opReturn, opNoReturn, opNot, opNeg, opNegFloat, opBitNot, opAlloc,
		opLen, opPopArray, opCopy, opHeapPop, opHeapTop, opSetKeys, opSetFirst, opSetLast, opToFloat, opToInt, opSqrt, opAbs, opAbsFloat,
		opLenString, opChars, opOrd, opChr, opToString, opParseInt, opParseFloat:
		return 0
	case opJumpFalse, opAnd, opOr, opReturnValue, opStore, opPop, opAppendPiece, opAppendStore,
		opAdd, opSub, opMul, opDiv, opRem, opBitAnd, opBitOr, opBitXor, opShl, opShr,
		opFloatAdd, opFloatSub, opFloatMul, opFloatDiv,
		opEq, opNe, opLt, opGt, opLe, opGe, opIndex, opMapIndex,
		opAppend, opPrint, opWrite, opFill, opMin, opMax, opSort, opReverse, opSetHas,
		opConcat, opEqString, opNeString, opLtString, opGtString, opLeString, opGeString,
		opIndexString, opJoin, opToFixed, opWith, opEqObject, opNeObject, opEqRecord, opNeRecord, opLtRecord, opGtRecord, opLeRecord, opGeRecord:
		return -1
	case opPush, opHeapPush, opSetAdd, opSetDelete, opSetBound, opMapGet, opSlice, opObjSet:
		return -2
	case opSetIndex, opMapStore, opMapWith, opIndexWith:
		return -3
	}
	panic("interp: no stack effect for the instruction")
}

// instr is one instruction; what a means depends on op.
type instr struct {
	op opcode
	a  int32
}

// function is a declared function, or the top level, in the code.
type function struct {
	entry  int32 // its first instruction
	params int32 // parameters; they are its first variables
	locals int32 // variables in scope at once, parameters included
	frame  int32 // values it needs room for: locals and the most intermediate values at once
}

// program is the code of a whole program.
type program struct {
	code    []instr
	pos     []ast.Pos // pos[i] is where a failure of code[i] is reported
	consts  []value
	fields  []field    // the fields that opField, the opWiths, opObjField and opObjSet name (record.go)
	classes []class    // the classes that opNew makes (object.go)
	sites   []site     // the interface calls of opCallIface (iface.go)
	impls   [][]impl   // impls[k-1] are the interfaces that the objects of class k are converted to, with their methods
	table   *ast.Table // the records and keyed maps of the program (check.Info.Table)
	funcs   []function
	main    function // the top level; it starts at instruction 0
}
