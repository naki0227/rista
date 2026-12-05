// Package compiler implements the minimal Rista compiler prototype.
package compiler

// Program represents printing the result of a single integer subtraction.
// Parse constructs a Program with both operands in [0, math.MaxInt64].
// The zero value represents printing 0 - 0.
type Program struct {
	left, right int64
}

// Evaluate returns the integer printed by the program.
func (p Program) Evaluate() int64 {
	return p.left - p.right
}
