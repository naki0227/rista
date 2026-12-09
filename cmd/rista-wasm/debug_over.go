//go:build js && wasm && ristadebug

package main

import (
	"syscall/js"

	"github.com/naki0227/rista/internal/interp"
)

// Step over and step out (ADR 0018, 段階 4). ristaDebugStepOver([n]) runs
// until the run pauses in the current call or one of its callers,
// ristaDebugStepOut([n]) until it pauses in one of the callers (at the top
// level, to the end). Another call at the same depth does not count
// (Session.StepTo in internal/interp). Each starts at most n statements
// (10,000 when n is missing; n as in ristaDebugStep), so that one call
// never holds the page long, and adds reached to the result: false when
// the statements ran out first.
//
// An unfinished step over or out is kept: the next call of the same kind
// goes on to the calls it was going to, so that the page can continue one
// in parts (試案). Any other call (a step, the other kind, a start or a
// stop) forgets it.

// overBatch is the number of statements when n is missing: the page's
// batch for Continue.
const overBatch = 10_000

// unfinishedGoal is where an unfinished step over or out goes.
type unfinishedGoal struct {
	out  bool
	goal interp.Goal
}

var unfinished *unfinishedGoal

func debugStepOver(_ js.Value, args []js.Value) any { return stepToGoal(args, false) }

func debugStepOut(_ js.Value, args []js.Value) any { return stepToGoal(args, true) }

func stepToGoal(args []js.Value, out bool) any {
	n, msg := stepCount(args, overBatch)
	if msg != "" {
		return failure(msg)
	}
	g := unfinished
	unfinished = nil
	if g == nil || g.out != out {
		g = &unfinishedGoal{out: out, goal: session.GoalOver()}
		if out {
			g.goal = session.GoalOut()
		}
	}
	reached := session.StepTo(g.goal, n)
	if !reached {
		unfinished = g
	}
	r := state(session)
	r["reached"] = reached
	return r
}
