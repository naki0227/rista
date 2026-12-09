//go:build ristadebug

package interp

import "slices"

// Step over and step out (ADR 0018, 段階 4) by the calls in progress, not
// only their depth. They start one statement at a time and look at the
// calls at each pause, so that their pauses are exactly those single steps
// that pause in the call they started in or in one of its callers
// (TestDebugStepOverFilters). Every call of a run has its own number
// (callIDs, debug_on.go), so another call at the same depth, such as g(2)
// after g(1) in g(1) + g(2), is not mistaken for the first (試案, Q2).

// Goal is where a step over or out goes: the calls that were in progress
// when it began, up to the one it may pause in. A pause in one of them
// reaches it. The zero Goal and that of a step out at the top level run
// to the end.
type Goal struct {
	calls []uint64 // the numbers of the calls, the outermost first
	ok    bool     // false: to the end
}

// GoalOver is the goal of a step over from here: a pause in the current
// call or in one of its callers.
func (s *Session) GoalOver() Goal { return s.goal(s.Depth()) }

// GoalOut is the goal of a step out from here: a pause in one of the
// callers of the current call. At the top level, the end.
func (s *Session) GoalOut() Goal { return s.goal(s.Depth() - 1) }

func (s *Session) goal(depth int) Goal {
	if s.done || depth < 0 {
		return Goal{}
	}
	return Goal{calls: slices.Clone(s.m.callIDs.ids[:depth]), ok: true}
}

// at reports whether the run is paused in one of the calls of g.
func (s *Session) at(g Goal) bool {
	ids := s.m.callIDs.ids
	d := len(ids)
	if !g.ok || d > len(g.calls) {
		return false
	}
	// Numbers are not reused, so the innermost call alone tells.
	return d == 0 || ids[d-1] == g.calls[d-1]
}

// StepOver starts statements until the run pauses in the current call or
// one of its callers, ends or fails. The calls that the statement makes
// run to their return, and so do other calls at the same depth that start
// before the run gets back: in g(1) + g(2), a step over from the last
// statement of g(1) does not pause in g(2), but at the next pause in their
// caller or its callers (TestDebugStepOverGolden). It starts at most max statements and reports
// whether it got there: false when the statements ran out first, and the
// run is paused in another call; StepTo with GoalOver taken before goes
// on.
func (s *Session) StepOver(max int) bool { return s.StepTo(s.GoalOver(), max) }

// StepOut starts statements until the run pauses in a caller of the
// current call, ends or fails. That is the caller only when the caller has
// a statement left; else one of its callers. At the top level it runs to
// the end. max is that of StepOver.
func (s *Session) StepOut(max int) bool { return s.StepTo(s.GoalOut(), max) }

// StepTo starts at least one statement and then more until the run
// pauses in one of the calls of g, ends or fails. It starts at most max
// statements and reports whether it got there. An ended run reports true
// and does nothing; a max below 1 starts nothing.
func (s *Session) StepTo(g Goal, max int) bool {
	if s.done {
		return true
	}
	if max <= 0 {
		return false
	}
	s.m.pacer.Start()
	for range max {
		s.run(1)
		if s.done || s.at(g) {
			return true
		}
	}
	return false
}
