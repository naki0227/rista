//go:build ristadebug

package interp

// debugBuild is set in the build of the step debugger (ADR 0018). Only that
// build compiles code that stops before statements and keeps the Session.
const debugBuild = true

// errPause is how run leaves a paused program; Session never returns it.
var errPause error = &RuntimeError{Msg: pauseMsg}

// callIDs numbers the calls of a run: ids holds the number of each call in
// progress, the outermost first, and a call gets a number that no other
// call of the run had. Two calls at the same depth, such as g(1) and g(2)
// in g(1) + g(2), are then told apart (debug_over.go). The top level has
// no number.
type callIDs struct {
	ids  []uint64
	last uint64
}

func (c *callIDs) enter() {
	c.last++
	c.ids = append(c.ids, c.last)
}

func (c *callIDs) leave() { c.ids = c.ids[:len(c.ids)-1] }
