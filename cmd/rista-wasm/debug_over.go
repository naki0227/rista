//go:build js && wasm && ristadebug

package main

import "syscall/js"

// Step over and step out (ADR 0018, 段階 4). ristaDebugStepOver([n]) runs
// until the run pauses at a depth at most the current one,
// ristaDebugStepOut([n]) until it pauses at a smaller depth (at the top
// level, to the end). Only the depth counts, not which call it is
// (StepTo in internal/interp). Each starts at most n statements (10,000
// when n is missing; n as in ristaDebugStep), so that one call never holds
// the page long, and adds reached to the result: false when the statements
// ran out first.
//
// An unfinished step over or out is kept: the next call of the same kind
// goes on to the depth it was going to, so that the page can continue one
// in parts (試案). Any other call (a step, the other kind, a start or a
// stop) forgets it.

// overBatch is the number of statements when n is missing: the page's
// batch for Continue.
const overBatch = 10_000

// goal is the depth that an unfinished step over or out goes to.
type goal struct {
	out   bool
	depth int
}

var unfinished *goal

func debugStepOver(_ js.Value, args []js.Value) any { return stepToDepth(args, false) }

func debugStepOut(_ js.Value, args []js.Value) any { return stepToDepth(args, true) }

func stepToDepth(args []js.Value, out bool) any {
	n, msg := stepCount(args, overBatch)
	if msg != "" {
		return failure(msg)
	}
	g := unfinished
	unfinished = nil
	if g == nil || g.out != out {
		g = &goal{out: out, depth: session.Depth()}
		if out {
			g.depth--
		}
	}
	reached := session.StepTo(g.depth, n)
	if !reached {
		unfinished = g
	}
	r := state(session)
	r["reached"] = reached
	return r
}
