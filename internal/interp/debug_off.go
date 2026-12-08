//go:build !ristadebug

package interp

// debugBuild is false outside the build of the step debugger (ADR 0018):
// the compiler drops every branch that it guards, so this build runs the
// code it ran before the debugger existed.
const debugBuild = false

// errPause is never returned in this build.
var errPause error
