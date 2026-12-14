// Package interp runs a checked program directly. It is the reference
// semantics that the generated C++ must reproduce: same standard output,
// same runtime diagnostic, evaluation strictly left to right with
// short-circuit && and ||.
package interp

import (
	"strings"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/pace"
)

// RuntimeError stops a program. Output printed before it is kept.
type RuntimeError struct {
	Pos ast.Pos
	Msg string
}

func (e *RuntimeError) Error() string { return e.Pos.String() + ": " + e.Msg }

// Limits bound a run. They protect the page and the CLI from programs that
// loop forever, recurse without end or print without end; they are limits
// of this execution environment, not part of the language (the generated
// C++ has none).
type Limits struct {
	Iterations int // FOR iterations in the whole run
	Calls      int // calls of declared functions in the whole run; long work on arrays and Strings counts too (machine.work)
	Output     int // bytes of standard output
	Stack      int // values on the stack: what the calls in progress hold (see DefaultLimits)
	Strings    int // characters of Strings made in the whole run (ADR 0006, ADR 0012); above 357,913,941 an append copies as + does (ADR 0022)
	Elements   int // array elements made in the whole run (ADR 0008)
}

// DefaultLimits are used by Run. Stack bounds recursion (ADR 0011): every
// call in progress holds the variables of its function, its intermediate
// values and one value for the call itself. A value takes 16 bytes in the
// TinyGo WASM build (size_tinygo.go), so the stack stays within 16 MB; a
// recursion with a few variables can be some hundred thousand calls deep.
var DefaultLimits = Limits{Iterations: 1_000_000, Calls: 1_000_000, Output: 1 << 20, Stack: 1_000_000, Strings: 16 << 20, Elements: arrays.DefaultElements}

// Run executes prog with DefaultLimits and the given standard input.
func Run(prog *ast.Program, info *check.Info, input string) (string, error) {
	return RunLimited(prog, info, input, DefaultLimits)
}

// RunLimited executes prog and returns its standard output (each print adds
// one line). On a runtime error it returns the output so far and the error.
func RunLimited(prog *ast.Program, info *check.Info, input string, limits Limits) (string, error) {
	m := &machine{prog: compile(prog, info), limits: limits, in: reader{src: input}}
	m.pacer.Start()
	err := m.run()
	return m.out.String(), err
}

// value holds an Int, a Bool (in i: 1 or 0), a Float (float.go), a String
// (str.go) or an array; the checker guarantees which. The other fields are
// zero, so that a value keeps nothing else alive, except that a String
// variable that owns its String keeps the size of its buffer in i
// (append.go).
type value struct {
	i int64
	s *str
	a *array
}

func boolean(b bool) value { return value{i: bit(b)} }

func (v value) truth() bool { return v.i != 0 }

// machine is the state of a run.
type machine struct {
	callIDs callIDs // the calls in progress, for the step debugger only; empty otherwise (debug_on.go)

	prog       *program
	stack      []value // variables and intermediate values of the calls in progress
	sp         int     // values on the stack; run keeps its own count while it runs
	out        strings.Builder
	in         reader
	limits     Limits
	iterations int
	calls      int   // calls counted against limits.Calls
	strings    int   // characters of Strings made, against limits.Strings
	elements   int   // array elements made, against limits.Elements
	pages      pages // the one-character Strings of this run

	// Where a paused run of the step debugger continues, and how many
	// statements it may start before it pauses (debug.go).
	pc, base, steps int
	paused          bool

	pacer pace.Pacer // keeps the collector of the TinyGo build from running too often
}
