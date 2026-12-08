//go:build ristadebug

package interp

import (
	"math/rand"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/text"
)

// TestDebugAppendPause: a run paused in a function that a piece of an
// append calls shows the variable without the pieces before it, as + does
// (ADR 0022): the in-place append changes the variable when the statement
// ends. s has room in its buffer, so ᚛d᚜ is written in place first.
func TestDebugAppendPause(t *testing.T) {
	prog, info := load(t, "FUNC f(n Int) String { RETURN toString(n) }᛬ VAR s String᛬ s = s + ᚛a᚜᛬ s = s + ᚛b᚜᛬ s = s + ᚛c᚜᛬ s = s + ᚛d᚜ + f(1)᛬ print(s)")
	s, _ := Debug(prog, info, "", DefaultLimits)
	paused := false
	for !s.Done() {
		if fs := s.Frames(30, allFrames); len(fs) == 2 {
			paused = true
			top := fs[1]
			if want := show(value{s: box(text.Encode("abc"))}, ast.String, 30); top.Vars[0].Value != want {
				t.Errorf("in f the caller's s is %s, want %s", top.Vars[0].Value, want)
			}
		}
		s.Step(1)
	}
	if !paused || s.Output() != "abcd1\n" || s.Err() != nil {
		t.Errorf("paused in f: %v; %q, %v", paused, s.Output(), s.Err())
	}
}

// TestDebugAppendPrograms: a session runs the generated programs of
// TestAppendDifferential as Run does, at a random batch size.
func TestDebugAppendPrograms(t *testing.T) {
	r := rand.New(rand.NewSource(18))
	for range 100 {
		data := make([]byte, 1+r.Intn(40))
		r.Read(data)
		prog, info := load(t, appendProgram(data))
		want, werr := Run(prog, info, "")
		s, _ := Debug(prog, info, "", DefaultLimits)
		finish(t, s, 1+r.Intn(20))
		if s.Output() != want || errMsg(s.Err()) != errMsg(werr) {
			t.Errorf("%s: session %q, %v; Run %q, %v", appendProgram(data), s.Output(), s.Err(), want, werr)
		}
	}
}
