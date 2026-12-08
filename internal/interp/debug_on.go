//go:build ristadebug

package interp

// debugBuild is set in the build of the step debugger (ADR 0018). Only that
// build compiles code that stops before statements and keeps the Session.
const debugBuild = true

// errPause is how run leaves a paused program; Session never returns it.
var errPause error = &RuntimeError{Msg: pauseMsg}
