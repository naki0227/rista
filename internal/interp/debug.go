//go:build ristadebug

package interp

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
)

// Session is a run of the step debugger (ADR 0018). It stops before every
// statement and before the condition of every FOR iteration. Its output
// and its errors are those of Run at every number of steps: the code is
// that of Run with an opStmt before each statement, the limits count the
// same things, and a paused run keeps its stack, its counters and its
// pacer. A session runs only while Step runs; it needs no goroutine.
type Session struct {
	m     machine
	dbg   debugInfo
	steps int   // statements started
	err   error // the error that ended the run
	done  bool
}

// Frame is a call in progress. Pos is the statement of the innermost call,
// and the call for the others. Func is "" for the top level.
type Frame struct {
	Func string
	Pos  ast.Pos
	Vars []Var
}

// Var is a variable in scope, its value shown by its static type (show).
type Var struct{ Name, Type, Value string }

// Debug starts prog with limits and the given standard input, and pauses
// it before its first statement. It returns the session, and the error
// that ended the run before that statement, if any (Err returns it too):
// the limits are checked as Run checks them.
func Debug(prog *ast.Program, info *check.Info, input string, limits Limits) (*Session, error) {
	s := &Session{}
	s.m = machine{prog: compileDebug(prog, info, &s.dbg), limits: limits, in: reader{src: input}}
	s.m.pacer.Start()
	s.run(0)
	return s, s.err
}

// Step starts at most n statements: the run pauses before the next one,
// ends or fails. The collections while the run was paused were not its own,
// so the pacer (ADR 0014) starts counting again.
func (s *Session) Step(n int) {
	if s.done || n <= 0 {
		return
	}
	s.m.pacer.Start()
	s.run(n)
}

func (s *Session) run(n int) {
	s.m.steps = n
	err := s.m.run()
	s.steps += n - s.m.steps // a pause leaves no steps
	if err != errPause {
		s.done, s.err = true, err
	}
}

// Done reports whether the run has ended, by its end or by an error.
func (s *Session) Done() bool { return s.done }

// Err is the error that ended the run, as Run returns it, or nil.
func (s *Session) Err() error { return s.err }

// Output is the standard output so far.
func (s *Session) Output() string { return s.m.out.String() }

// Steps is the number of statements started so far. A new session that
// steps this many times is where this one is (ADR 0018, step back).
func (s *Session) Steps() int { return s.steps }

// Pos is the statement before which the run is paused: line and column in
// linear source, and for a circle (package spatial) the ID of the segment
// in Unit. It is the zero Pos when the run has ended.
func (s *Session) Pos() ast.Pos {
	if s.done {
		return ast.Pos{}
	}
	return s.dbg.stmts[s.m.prog.code[s.m.pc].a].pos
}

// Frames returns the innermost most calls in progress, innermost first,
// and the top level last; nil when the run has ended. A recursion can be
// deep (200,000 calls within the default stack limit), so the panel asks
// for a few: Depth tells how many there are. A value is shown in at most
// width characters.
func (s *Session) Frames(width, most int) []Frame {
	if s.done {
		return nil
	}
	var frames []Frame
	s.walk(func(fn int32, pc, base int, pos ast.Pos) {
		if fn > 0 && len(frames) >= most {
			return // calls between the innermost and the top level
		}
		f := Frame{Pos: pos}
		if fn > 0 {
			f.Func = s.dbg.funcs[fn-1]
		}
		for _, v := range s.dbg.vars {
			// The ranges of the functions do not overlap, so pc alone
			// picks the function; v.fn keeps that from being assumed.
			if v.fn == fn && v.from <= int32(pc) && int32(pc) < v.to {
				f.Vars = append(f.Vars, Var{Name: v.name, Type: v.typ.Name(s.dbg.classes), Value: showIn(s.m.stack[base+int(v.slot)], v.typ, width, s.dbg.classes)})
			}
		}
		frames = append(frames, f)
	})
	return frames
}

// Call is the number of the innermost call in progress: 0 at the top
// level and when the run has ended; otherwise a number that no other call
// of the run has (callIDs, debug_on.go).
func (s *Session) Call() uint64 {
	if ids := s.m.callIDs.ids; !s.done && len(ids) > 0 {
		return ids[len(ids)-1]
	}
	return 0
}

// Depth is the number of calls in progress, 0 at the top level and when
// the run has ended.
func (s *Session) Depth() int {
	if s.done {
		return 0
	}
	return len(s.m.callIDs.ids) // the frames that walk visits, but the top level (TestDebugStepOverFilters)
}

// walk calls visit for each frame of the paused run, innermost first, the
// top level (fn 0) last, with the frame's function, its pc, where its
// variables start and its position.
func (s *Session) walk(visit func(fn int32, pc, base int, pos ast.Pos)) {
	m := &s.m
	pc, base, pos := m.pc, m.base, s.Pos()
	for {
		fn := fnAt(m.prog, pc)
		visit(fn, pc, base, pos)
		if fn == 0 {
			return
		}
		// The value below the frame keeps where the caller continues,
		// after its opCall, and where its variables start (vm.go).
		caller := m.stack[base-1].i
		pc, base = int(caller>>32)-1, int(int32(caller))
		pos = m.prog.pos[pc]
	}
}
