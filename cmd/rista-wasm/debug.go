//go:build js && wasm && ristadebug

package main

import (
	"errors"
	"syscall/js"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/compiler"
	"github.com/naki0227/rista/internal/interp"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// The step debugger's entry points (ADR 0018, 段階 2). Only the separate
// build with the tag ristadebug (dist/rista-debug.wasm) has them; the
// page's main build registers nothing (debug_off.go).
//
// The page holds at most one session (ADR 0018, 決定 3), so no call takes
// a handle: ristaDebugStart and ristaDebugStartCircle replace the current
// session, ristaDebugStep, ristaDebugStepOver and ristaDebugStepOut
// (debug_over.go) advance it and ristaDebugStop drops it. Every call
// returns a plain object, {error} for a bad call; none panics.

// maxStep bounds the statements that one ristaDebugStep, ristaDebugStepOver
// or ristaDebugStepOut may start. The page continues 10,000 at a time
// (段階 3); the execution limits (ADR 0005) bound the run itself.
const maxStep = 1_000_000

// frameWidth and frameMost are the arguments of Session.Frames: the
// characters of one value, and the innermost calls shown besides the top
// level. depth tells how many calls there are.
const (
	frameWidth = 80
	frameMost  = 16
)

var session *interp.Session

func registerDebug() {
	js.Global().Set("ristaDebugStart", register(debugStart))
	js.Global().Set("ristaDebugStartCircle", register(debugStartCircle))
	js.Global().Set("ristaDebugStep", register(debugStep))
	js.Global().Set("ristaDebugStepOver", register(debugStepOver))
	js.Global().Set("ristaDebugStepOut", register(debugStepOut))
	js.Global().Set("ristaDebugStop", register(debugStop))
}

// debugStart is ristaDebugStart(source[, input[, options]]), with the
// arguments of ristaEvaluate. It pauses before the first statement.
func debugStart(_ js.Value, args []js.Value) any {
	session, unfinished = nil, nil
	if len(args) < 1 || len(args) > 3 || args[0].Type() != js.TypeString {
		return failure("expected a source string, an optional input string and optional options")
	}
	if err := inputArg(args); err != nil {
		return failure(err.Error())
	}
	pk, err := options(args, 2)
	if err != nil {
		return failure(err.Error())
	}
	program, err := compiler.CompileIn(args[0].String(), pk)
	if err != nil {
		return failure(err.Error())
	}
	return begin(program, input(args), "")
}

// debugStartCircle is ristaDebugStartCircle(circle[, input[, options]]),
// with the arguments of ristaEvaluateCircle. Positions carry segment IDs in
// unit; the result also has the linear text of the circle.
func debugStartCircle(_ js.Value, args []js.Value) any {
	session, unfinished = nil, nil
	if len(args) < 1 || len(args) > 3 {
		return failure("expected one circle object, an optional input string and optional options")
	}
	if err := inputArg(args); err != nil {
		return failure(err.Error())
	}
	pk, err := options(args, 2)
	var prog *ast.Program
	if err == nil {
		var diagram spatial.Diagram
		if diagram, err = diagramFromJS(args[0]); err == nil {
			prog, err = spatial.LowerDiagramIn(diagram, pk)
		}
	}
	if err != nil {
		return failure(err.Error())
	}
	program, err := compiler.CompileAST(prog)
	if err != nil {
		return failure(err.Error())
	}
	return begin(program, input(args), syntax.FormatIn(prog, pk))
}

// debugStep is ristaDebugStep([n]): start at most n statements (1 when
// n is missing), then report where the run is.
func debugStep(_ js.Value, args []js.Value) any {
	n, msg := stepCount(args, 1)
	if msg != "" {
		return failure(msg)
	}
	unfinished = nil
	session.Step(n)
	return state(session)
}

// stepCount reads the optional number of statements of ristaDebugStep,
// ristaDebugStepOver and ristaDebugStepOut, def when it is missing, or
// returns why the call is wrong.
func stepCount(args []js.Value, def int) (int, string) {
	if session == nil {
		return 0, "no debug session: call ristaDebugStart first"
	}
	if len(args) > 1 {
		return 0, "expected an optional number of steps"
	}
	if len(args) == 0 || args[0].Type() == js.TypeUndefined {
		return def, ""
	}
	if args[0].Type() != js.TypeNumber {
		return 0, "steps must be a number"
	}
	f := args[0].Float()
	// NaN fails the first test; the second keeps out fractions.
	if !(f >= 1 && f <= maxStep) || f != float64(int(f)) {
		return 0, "steps must be a whole number from 1 to 1000000"
	}
	return int(f), ""
}

// debugStop is ristaDebugStop(): drop the session, so that its memory can
// be collected. stopped tells whether there was one.
func debugStop(_ js.Value, args []js.Value) any {
	if len(args) != 0 {
		return failure("expected no arguments")
	}
	had := session != nil
	session, unfinished = nil, nil
	return map[string]any{"stopped": had}
}

// inputArg refuses an input that is neither a string nor missing (undefined
// or null, as ristaEvaluate takes it), rather than running with no input.
func inputArg(args []js.Value) error {
	if len(args) >= 2 {
		switch args[1].Type() {
		case js.TypeString, js.TypeUndefined, js.TypeNull:
		case js.TypeObject:
			return nil // options(args, 2) reports it
		default:
			return errors.New("input must be a string")
		}
	}
	return nil
}

// begin starts the session. A run that ends before its first statement
// (a limit of the top level) is a session that is already done. linear is
// the text of a circle, "" for linear source.
func begin(program *compiler.Compiled, in, linear string) any {
	// Debug's error is s.Err() of the session it returns, which state
	// reports with done, so it is not lost. A nil session would be a bug;
	// report it rather than panic in state.
	s, err := program.Debug(in)
	if s == nil {
		if err == nil {
			err = errors.New("debug: no session")
		}
		return failure(err.Error())
	}
	session = s
	r := state(s)
	if linear != "" {
		r["linear"] = linear
	}
	return r
}

// state is the result of a session: {steps, output, done, error?, pos?,
// depth?, frames?}. pos, depth and frames are there while the run is
// paused; error once it has failed.
func state(s *interp.Session) map[string]any {
	r := map[string]any{
		"steps":  s.Steps(),
		"output": s.Output(),
		"done":   s.Done(),
	}
	if err := s.Err(); err != nil {
		r["error"] = err.Error()
	}
	if s.Done() {
		return r
	}
	r["pos"] = posToJS(s.Pos())
	r["depth"] = s.Depth()
	r["call"] = float64(s.Call()) // a number of a call is far below 2^53
	frames := s.Frames(frameWidth, frameMost)
	fs := make([]any, len(frames))
	for i, f := range frames {
		vars := make([]any, len(f.Vars))
		for j, v := range f.Vars {
			vars[j] = map[string]any{"name": v.Name, "type": v.Type, "value": v.Value}
		}
		fs[i] = map[string]any{"func": f.Func, "pos": posToJS(f.Pos), "vars": vars}
	}
	r["frames"] = fs
	return r
}

// posToJS is {unit, line, col}: unit is the segment ID of a circle and ""
// for linear source.
func posToJS(p ast.Pos) map[string]any {
	return map[string]any{"unit": p.Unit, "line": p.Line, "col": p.Col}
}
