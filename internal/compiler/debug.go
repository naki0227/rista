//go:build ristadebug

package compiler

import "github.com/naki0227/rista/internal/interp"

// Debug starts the program in the step debugger with the given standard
// input and DefaultLimits; see interp.Debug (ADR 0018). A circle that
// package spatial lowered runs the same way, with segment IDs in the
// positions.
func (c *Compiled) Debug(input string) (*interp.Session, error) {
	return interp.Debug(c.Program, c.Info, input, interp.DefaultLimits)
}
