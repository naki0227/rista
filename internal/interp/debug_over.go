//go:build ristadebug

package interp

import (
	"sort"

	"github.com/naki0227/rista/internal/ast"
)

// Step over and step out (ADR 0018, 段階 4) from the depth of the calls.
// They start one statement at a time and compare the depth at each pause,
// so that their pauses are exactly those of single steps whose depth is
// low enough (TestDebugStepOverFilters).

// StepOver starts statements until the run pauses at Depth() at most what
// it is now, ends or fails. The calls that the statement makes run to
// their return. Only the depth counts, not which call it is: once the
// current call returns, the run can pause in another call at the same
// depth, such as g(2) after g(1) in g(1) + g(2) (TestDebugStepOverGolden). It starts at
// most max statements and reports whether it got there: false when the
// statements ran out first, and the run is paused in a deeper call.
func (s *Session) StepOver(max int) bool { return s.StepTo(s.Depth(), max) }

// StepOut starts statements until the run pauses at Depth() less than it
// is now, ends or fails. That is in the caller only when the caller has a
// statement left; else it can be in another call that a caller's caller
// makes, at the caller's depth. At the top level it runs to the end. max
// is that of StepOver.
func (s *Session) StepOut(max int) bool { return s.StepTo(s.Depth()-1, max) }

// StepTo starts at least one statement and then more until the run
// pauses at Depth() <= depth, ends or fails; a negative depth runs to the
// end. It starts at most max statements and reports whether it got there.
// A step over or out that ran out of statements continues with StepTo
// and the same depth. An ended run reports true and does nothing; a max
// below 1 starts nothing.
func (s *Session) StepTo(depth, max int) bool {
	if s.done {
		return true
	}
	if max <= 0 {
		return false
	}
	// Depth walks every frame, which is slow in a deep recursion at every
	// statement; the bases of the frames follow the run one step at a time.
	chain := s.bases()
	s.m.pacer.Start()
	for range max {
		s.run(1)
		if s.done {
			return true
		}
		chain = s.follow(chain)
		if len(chain)-1 <= depth {
			return true
		}
	}
	return false
}

// bases lists where the variables of each call in progress start, the top
// level first. They grow: a call's frame is above its caller's.
func (s *Session) bases() []int {
	var b []int
	s.walk(func(_ int32, _, base int, _ ast.Pos) { b = append(b, base) })
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return b
}

// follow is bases after one statement, from chain, the bases one statement
// earlier. Between two pauses the run returns from any number of calls but
// enters at most one new call: a function whose body has a statement
// starts with an opStmt (compileWith), and one without returns at once.
// So the frame of the pause is either a frame of chain that is still in
// progress, or a new call made by one of them.
func (s *Session) follow(chain []int) []int {
	b := s.m.base
	i := sort.SearchInts(chain, b)
	if i == 0 && b == chain[0] {
		return chain[:1] // the top level
	}
	caller := int(int32(s.m.stack[b-1].i)) // where the caller's variables start (vm.go)
	if i < len(chain) && chain[i] == b && chain[i-1] == caller {
		// A frame of chain, or a new call in its place from the same
		// caller: the same depth either way.
		return chain[:i+1]
	}
	j := sort.SearchInts(chain, caller)
	if j == len(chain) || chain[j] != caller {
		return s.bases() // not expected (see above); walk all the frames
	}
	return append(chain[:j+1], b)
}
