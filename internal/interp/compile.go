package interp

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
)

// compiler turns a checked program into code. A variable becomes a
// numbered slot in the frame of its function: the checker allows no
// shadowing, a function sees only its own variables, and a block's
// variables end with the block, so the variables in scope are numbered in
// the order they are declared and blocks that follow each other share
// slots. Evaluation order and the position of every diagnostic are those
// of the tree: operands and arguments left to right, then the operation.
type compiler struct {
	info  *check.Info
	prog  *program
	index map[string]int32 // declared functions, by name
	// decls are the functions of prog.funcs, then the methods (ADR 0024,
	// 段階 2), and selfs[i] the class of decls[i] when it is a method,
	// whose first parameter is SELF, or Invalid.
	decls []*ast.FuncDecl
	selfs []ast.Type

	// The function being compiled.
	fn     int32            // its index in prog.funcs; unused at the top level
	slots  map[string]int32 // variables in scope
	scope  []string         // their names in slot order
	locals int32            // most variables in scope at once
	depth  int32            // intermediate values on the stack at this point
	peak   int32            // and the most at any point
	loops  []*loop          // enclosing FORs, innermost last
	owners map[string]bool  // its String variables that it appends to (compile_append.go)

	dbg *debugInfo // the tables of the step debugger, or nil (debug_tables.go)
}

// loop is a FOR being compiled.
type loop struct {
	start  int32 // where CONTINUE goes: the condition
	breaks []int // the jumps of its BREAKs, which go to its end
}

// compile returns the code of prog: the top level first, then every
// function.
func compile(prog *ast.Program, info *check.Info) *program { return compileWith(prog, info, nil) }

// compileWith is compile, for the step debugger as well when dbg is not nil
// (compileDebug).
func compileWith(prog *ast.Program, info *check.Info, dbg *debugInfo) *program {
	c := &compiler{info: info, prog: &program{table: info.Table}, index: map[string]int32{}}
	if debugBuild {
		c.dbg = dbg
	}
	for _, s := range prog.Stmts {
		if d, ok := s.(*ast.FuncDecl); ok {
			c.index[d.Name] = int32(len(c.decls))
			c.decls = append(c.decls, d)
			c.selfs = append(c.selfs, ast.Invalid)
			if debugBuild && c.dbg != nil {
				c.dbg.funcs = append(c.dbg.funcs, d.Name)
			}
		}
	}
	for _, s := range prog.Stmts { // the methods follow the functions
		if k, ok := s.(*ast.ClassDecl); ok {
			for _, d := range k.Methods {
				c.decls = append(c.decls, d)
				c.selfs = append(c.selfs, k.Type)
				if debugBuild && c.dbg != nil { // the frame of a method shows as Node.sum
					c.dbg.funcs = append(c.dbg.funcs, k.Name+"."+d.Name)
				}
			}
		}
	}
	decls := c.decls
	c.prog.funcs = make([]function, len(decls))

	c.begin(0)
	c.findOwners(prog.Stmts)
	c.block(prog.Stmts)
	c.emit(opHalt, 0, ast.Pos{})
	c.prog.main = function{locals: c.locals, frame: c.locals + c.peak}

	for i, d := range decls {
		c.begin(int32(i))
		entry := c.here()
		if debugBuild && c.dbg != nil {
			c.dbg.fn = int32(i) + 1
		}
		params := d.Params
		if t := c.selfs[i]; t != ast.Invalid { // SELF is argument 0 of a method (ADR 0024, 8)
			params = append([]ast.Param{{Name: selfSlot, Type: t}}, params...)
		}
		for _, p := range params {
			slot := c.declare(p.Name)
			if debugBuild && c.dbg != nil { // in scope from the entry on
				name := p.Name
				if name == selfSlot {
					name = selfName
				}
				c.dbg.declare(slot, entry, name, p.Type)
			}
		}
		c.findOwners(d.Body.Stmts)
		c.block(d.Body.Stmts)
		if d.Result == ast.Invalid {
			c.emit(opReturn, c.fn, d.Pos)
		} else {
			c.emit(opNoReturn, 0, d.Pos)
		}
		if debugBuild && c.dbg != nil {
			c.dbg.end(0, c.here())
		}
		c.prog.funcs[i] = function{entry: entry, params: int32(len(params)), locals: c.locals, frame: c.locals + c.peak}
	}
	return c.prog
}

// begin starts a function (or the top level) with no variables.
func (c *compiler) begin(fn int32) {
	c.fn, c.slots, c.scope, c.locals, c.depth, c.peak = fn, map[string]int32{}, c.scope[:0], 0, 0, 0
}

// here is the index of the next instruction.
func (c *compiler) here() int32 { return int32(len(c.prog.code)) }

// emit adds an instruction, reported at pos if it fails, and returns its
// index.
func (c *compiler) emit(op opcode, a int32, pos ast.Pos) int {
	if op != opCall {
		c.adjust(effect(op))
	}
	c.prog.code = append(c.prog.code, instr{op: op, a: a})
	c.prog.pos = append(c.prog.pos, pos)
	return len(c.prog.code) - 1
}

// adjust records that the next instruction leaves n more values on the
// stack.
func (c *compiler) adjust(n int32) {
	c.depth += n
	if c.depth < 0 {
		panic("interp: the compiler pops an empty stack")
	}
	c.peak = max(c.peak, c.depth)
}

// patch makes the jump at index at continue at the next instruction.
func (c *compiler) patch(at int) { c.prog.code[at].a = c.here() }

// declare gives the next slot to a new variable.
func (c *compiler) declare(name string) int32 {
	slot := int32(len(c.scope))
	c.slots[name] = slot
	c.scope = append(c.scope, name)
	c.locals = max(c.locals, slot+1)
	return slot
}

// slot is the slot of a variable in scope; the checker guarantees one.
func (c *compiler) slot(name string) int32 {
	slot, ok := c.slots[name]
	if !ok {
		panic("interp: undefined variable " + name)
	}
	return slot
}

// block compiles stmts in a new scope.
func (c *compiler) block(stmts []ast.Stmt) {
	mark := len(c.scope)
	for _, s := range stmts {
		c.stmt(s)
		if c.depth != 0 {
			panic("interp: a statement leaves values on the stack")
		}
	}
	for _, name := range c.scope[mark:] {
		delete(c.slots, name)
	}
	c.scope = c.scope[:mark]
	if debugBuild && c.dbg != nil {
		c.dbg.end(int32(mark), c.here())
	}
}

func (c *compiler) stmt(s ast.Stmt) {
	at := -1
	if debugBuild && c.dbg != nil {
		switch s.(type) {
		case *ast.Block, *ast.FuncDecl, *ast.StructDecl, *ast.ClassDecl, *ast.For: // a FOR stops at its condition (loop)
		default:
			at = c.stop(s.StmtPos())
		}
	}
	switch s := s.(type) {
	case *ast.VarDecl:
		switch {
		case s.Init != nil:
			c.expr(s.Init)
		case s.Type.IsArray(): // the zero value is a new array each time
			c.emit(opEmptyArray, int32(s.Type.Elem()), s.Pos)
		case s.Type.IsHeap(): // and a new heap, which is an array (heap.go)
			c.emit(opEmptyArray, int32(s.Type.HeapElem()), s.Pos)
		case s.Type.IsSet() || s.Type.IsMap():
			c.emit(opNewSet, int32(s.Type), s.Pos)
		case s.Type.IsRecord(): // one record of zeros serves all: records never change
			c.constant(value{a: zeroRecord(s.Type, c.info.Table)}, s.Pos)
		default: // 0, FALSE and the empty String are the same value
			c.emit(opInt, 0, s.Pos)
		}
		// Declared after its initial value, which cannot use it.
		slot := c.declare(s.Name)
		if debugBuild && c.dbg != nil { // in scope after the store
			c.dbg.declare(slot, c.here()+1, s.Name, s.Type)
		}
		c.emit(opStore, slot, s.Pos)
	case *ast.Assign:
		if sums := c.appends(s); sums != nil {
			c.appendTo(s, sums)
			break
		}
		c.expr(s.Value)
		c.emit(opStore, c.slot(s.Name), s.Pos)
	case *ast.SetIndex:
		// The array and the index are evaluated, then the value; the
		// index is checked when the element is stored. A map takes the
		// key and the value in the same order (map.go).
		c.expr(s.Target.X)
		c.expr(s.Target.Index)
		c.expr(s.Value)
		op := opSetIndex
		if c.info.Types[s.Target.X].IsMap() {
			op = opMapStore
		}
		c.emit(op, 0, s.Target.Pos)
	case *ast.SetField:
		c.setField(s)
	case *ast.StructDecl, *ast.ClassDecl:
		// A STRUCT or a CLASS makes no code.
	case *ast.Print:
		c.read(s.Value)
		c.emit(opPrint, int32(c.info.Types[s.Value]), s.Pos)
	case *ast.Block:
		c.block(s.Stmts)
	case *ast.If:
		c.expr(s.Cond)
		skip := c.emit(opJumpFalse, 0, s.Pos)
		c.block(s.Then.Stmts)
		if s.Else == nil {
			c.patch(skip)
			break
		}
		end := c.emit(opJump, 0, s.Pos)
		c.patch(skip)
		c.stmt(s.Else)
		c.patch(end)
	case *ast.For:
		c.loop(s)
	case *ast.Branch:
		l := c.loops[len(c.loops)-1]
		if s.Continue {
			c.emit(opJump, l.start, s.Pos)
		} else {
			l.breaks = append(l.breaks, c.emit(opJump, 0, s.Pos))
		}
	case *ast.FuncDecl:
		// Declarations have no effect when reached; compile emits them.
	case *ast.Return:
		if s.Value == nil {
			c.emit(opReturn, c.fn, s.Pos)
			break
		}
		c.expr(s.Value)
		c.emit(opReturnValue, c.fn, s.Pos)
	case *ast.CallStmt:
		if c.call(s.Call) {
			c.emit(opPop, 0, s.Call.Pos)
		}
	case *ast.MethodCallStmt:
		if c.methodCall(s.Call) {
			c.emit(opPop, 0, s.Call.Pos)
		}
	default:
		panic("interp: unknown statement")
	}
	if debugBuild && at >= 0 {
		c.startAt(at)
	}
}

// loop compiles a FOR: the condition, the count of the iteration (the
// iteration limit is reported at the FOR), the body and the jump back.
// The jump back and CONTINUE go to l.start, which in the code of the step
// debugger is the FOR's opStmt: every jump back in a function pauses
// before the condition is evaluated again, so no call is made twice from
// the same place without a pause between (debug_over_test.go,
// singlePauses, checks the numbers of the calls against this).
func (c *compiler) loop(s *ast.For) {
	l := &loop{start: c.here()}
	at := -1
	if debugBuild && c.dbg != nil { // every iteration and CONTINUE stop here
		at = c.stop(s.Pos)
	}
	exit := -1
	if s.Cond != nil {
		c.expr(s.Cond)
		exit = c.emit(opJumpFalse, 0, s.Pos)
	}
	c.emit(opIter, 0, s.Pos)
	if debugBuild && at >= 0 {
		c.startAt(at)
	}
	c.loops = append(c.loops, l)
	c.block(s.Body.Stmts)
	c.loops = c.loops[:len(c.loops)-1]
	c.emit(opJump, l.start, s.Pos)
	if exit >= 0 {
		c.patch(exit)
	}
	for _, at := range l.breaks {
		c.patch(at)
	}
}
