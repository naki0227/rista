package interp

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
)

// The step debugger (ADR 0018) runs code that the compiler makes with an
// opStmt before every statement. opStmt goes to builtin, which pauses the
// run when the steps that Session.Step allowed are used up; the loop of run
// gets no case for it. Everything here is used only where debugBuild is
// set (debug_on.go): the compiler and the machine guard it with
// `if debugBuild`, so that the build without the tag runs the code it ran
// before. The tables are here and not behind the tag because the compiler
// fills them.

// pauseMsg is what builtin returns at an opStmt that pauses the run. No
// diagnostic starts with a NUL.
const pauseMsg = "\x00pause"

// debugInfo is what the debugger knows of the code beyond what run needs.
type debugInfo struct {
	stmts []stmtStart // by the a of their opStmt, in the order of the code
	vars  []debugVar  // in the order they are declared
	open  []int       // indices in vars of the variables in scope, by slot
	funcs []string    // the names of the declared functions, by index
	fn    int32       // the function being compiled: 0 the top level, i+1 funcs[i]
	// classes[n-1] is the name of class n of the program, which shows
	// types and objects (check.Info.ClassNames; ast/object.go).
	classes []string
}

// stmtStart is the opStmt at pc, before the statement at pos.
type stmtStart struct {
	pc  int32
	pos ast.Pos
}

// debugVar is the variable name of type typ in slot of function fn (as in
// debugInfo.fn), in scope at the instructions from to to-1.
type debugVar struct {
	fn, slot, from, to int32
	name               string
	typ                ast.Type
}

// compileDebug is compile with an opStmt before every statement; it fills
// dbg.
func compileDebug(prog *ast.Program, info *check.Info, dbg *debugInfo) *program {
	dbg.classes = info.ClassNames
	return compileWith(prog, info, dbg)
}

// stop emits the opStmt of a statement at pos and returns its index. Its
// pos is set to that of the statement's first instruction afterwards
// (startAt), so that run reports what it reports without the debugger.
func (c *compiler) stop(pos ast.Pos) int {
	d := c.dbg
	d.stmts = append(d.stmts, stmtStart{pc: c.here(), pos: pos})
	return c.emit(opStmt, int32(len(d.stmts)-1), pos)
}

// startAt gives the opStmt at the position of the instruction after it.
func (c *compiler) startAt(at int) { c.prog.pos[at] = c.prog.pos[at+1] }

// declare records a variable of the function being compiled, in scope
// from the instruction from on.
func (d *debugInfo) declare(slot, from int32, name string, typ ast.Type) {
	d.open = append(d.open, len(d.vars))
	d.vars = append(d.vars, debugVar{fn: d.fn, slot: slot, from: from, to: -1, name: name, typ: typ})
}

// end ends the scope of the variables from slot mark on at pc.
func (d *debugInfo) end(mark, pc int32) {
	k := len(d.open)
	for k > 0 && d.vars[d.open[k-1]].slot >= mark {
		k--
		d.vars[d.open[k]].to = pc
	}
	d.open = d.open[:k]
}

// fnAt is the function of the instruction at pc, numbered as in
// debugInfo.fn. The top level comes first in the code and its function has
// no entry; the declared functions follow in order.
func fnAt(p *program, pc int) int32 {
	lo, hi := 0, len(p.funcs) // the first function that starts after pc
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		if int(p.funcs[mid].entry) <= pc {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return int32(lo)
}

// frameOf is the function numbered fn as in debugInfo.fn.
func frameOf(p *program, fn int32) function {
	if fn == 0 {
		return p.main
	}
	return p.funcs[fn-1]
}
