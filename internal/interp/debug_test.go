//go:build ristadebug

package interp

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// batches are the numbers of statements that the tests let a session start
// at once: single steps, an odd number and the page's batch for Continue.
var batches = []int{1, 7, 10_000}

// allFrames is a number of frames that Frames never cuts in these tests.
const allFrames = 1 << 30

// debugPrograms are the examples in debugExampleDirs (with their .in files), the programs of
// TestStackBalance, and runs that fail in the middle of a loop or read
// what is not there.
func debugPrograms(t *testing.T) []struct{ name, src, input string } {
	t.Helper()
	files := examplePaths(t, debugExampleDirs)
	var ps []struct{ name, src, input string }
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		in, _ := os.ReadFile(strings.TrimSuffix(f, ".rist") + ".in")
		ps = append(ps, struct{ name, src, input string }{exampleName(f), string(src), string(in)})
	}
	for i, b := range balancePrograms {
		ps = append(ps, struct{ name, src, input string }{fmt.Sprint("balance ", i), b.src, b.input})
	}
	for _, p := range appendPrograms {
		ps = append(ps, struct{ name, src, input string }{"append: " + p.name, p.src, p.input})
	}
	for _, p := range [][2]string{
		{"index error in a loop", "a := [1᛫ 2᛫ 3]᛬ i := 0᛬ FOR { print(a[i])᛬ i = i + 1 }"},
		{"readInt without input", "print(1)᛬ print(readInt())"},
		{"overflow in a call", "FUNC f(n Int) Int { RETURN n * n }᛬ x := 3᛬ FOR { x = f(x)᛬ print(x) }"},
		{"no statements", "FUNC f() {}"},
		// Calls of one function at the same depth (ADR 0018, Q2): from two
		// places, from the condition of a FOR with an empty body, the same
		// call each time, and one as the argument of the next.
		{"siblings", "FUNC g(n Int) Int {\nRETURN n\n}\nFUNC f() Int {\nRETURN g(1) + g(2)\n}\nx := f()᛬\nprint(x)"},
		{"calls in an empty FOR", "FUNC g(a []Int) Int {\nRETURN pop(a)\n}\nFUNC f() Int {\na := [0᛫ 1᛫ 2]᛬\nFOR g(a) > 0 { }\nRETURN len(a)\n}\nprint(f())"},
		{"a call in a call", "FUNC g(n Int) Int {\nm := n + 1᛬\nRETURN m\n}\nFUNC f() Int {\nRETURN g(g(1))\n}\nprint(f())"},
	} {
		ps = append(ps, struct{ name, src, input string }{p[0], p[1], ""})
	}
	return ps
}

// finish steps s to its end, batch statements at a time, checking the
// stack at every pause, and returns the number of Step calls.
func finish(t *testing.T, s *Session, batch int) int {
	t.Helper()
	calls := 0
	for !s.Done() {
		checkFrames(t, s)
		s.Step(batch)
		if calls++; calls > 10_000_000 {
			t.Fatal("the session does not end")
		}
	}
	return calls
}

// checkFrames checks the stack of a paused run: the innermost frame ends
// at sp with no intermediate values, each frame's variables start where
// the value of its call says, and the walk ends at the top level.
func checkFrames(t *testing.T, s *Session) {
	t.Helper()
	m := &s.m
	if m.prog.code[m.pc].op != opStmt {
		t.Fatalf("paused at instruction %d, which is no opStmt", m.pc)
	}
	pc, base := m.pc, m.base
	if f := frameOf(m.prog, fnAt(m.prog, pc)); m.sp-int(f.locals) != base {
		t.Fatalf("paused at %d with sp %d, base %d and %d variables", pc, m.sp, base, f.locals)
	}
	for depth := 0; fnAt(m.prog, pc) != 0; depth++ {
		if base < 1 || depth > len(m.stack) {
			t.Fatalf("the frames do not lead to the top level (base %d)", base)
		}
		caller := m.stack[base-1].i
		pc, base = int(caller>>32)-1, int(int32(caller))
		if op := m.prog.code[pc].op; op != opCall && op != opCallIface {
			t.Fatalf("a frame returns after instruction %d, which is no call", pc)
		}
	}
	if base != 0 {
		t.Fatalf("the top level starts at %d", base)
	}
	if fr := s.Frames(20, allFrames); len(fr) == 0 || fr[len(fr)-1].Func != "" || fr[0].Pos != s.Pos() {
		t.Fatalf("frames %v at %v", fr, s.Pos())
	}
}

// TestDebugStackInvariant: at every pause of a recursion that outgrows the
// first stack (minStack) the frames are where their calls put them, and
// Frames shows one frame per call in progress.
func TestDebugStackInvariant(t *testing.T) {
	prog, info := load(t, "FUNC f(n Int᛫ a []Int) Int { IF n == 0 { RETURN len(a) } push(a᛫ n)᛬ k := f(n - 1᛫ a) + 1᛬ RETURN k }᛬ VAR a []Int᛬ print(f(300᛫ a))")
	for _, n := range []int{1, 5, 97} {
		s, _ := Debug(prog, info, "", DefaultLimits)
		deepest := 0
		for !s.Done() {
			checkFrames(t, s)
			deepest = max(deepest, len(s.Frames(5, allFrames)))
			s.Step(n)
		}
		if s.Output() != "600\n" || s.Err() != nil || len(s.m.stack) <= minStack {
			t.Errorf("%d at once: %q, %v with a stack of %d", n, s.Output(), s.Err(), len(s.m.stack))
		}
		if n == 1 && deepest != 302 { // the top level and 301 calls of f
			t.Errorf("at most %d frames, want 302", deepest)
		}
	}
}

// TestDebugMatchesRun: at every batch size a session writes what Run
// writes and ends with Run's error, position included.
func TestDebugMatchesRun(t *testing.T) {
	for _, p := range debugPrograms(t) {
		prog, info := load(t, p.src)
		want, werr := Run(prog, info, p.input)
		for _, n := range batches {
			s, err := Debug(prog, info, p.input, DefaultLimits)
			if err != nil {
				t.Fatalf("%s: %v", p.name, err)
			}
			finish(t, s, n)
			if s.Output() != want || fmt.Sprint(s.Err()) != fmt.Sprint(werr) {
				t.Errorf("%s, %d at once: got %q, %v; Run %q, %v", p.name, n, s.Output(), s.Err(), want, werr)
			}
			if s.Pos() != (ast.Pos{}) || s.Frames(10, allFrames) != nil {
				t.Errorf("%s: an ended run is at %v", p.name, s.Pos())
			}
		}
	}
}

// TestDebugLimitsMidStep: every limit stops a session where it stops Run,
// with the same diagnostic, after the same statements, at every batch size.
func TestDebugLimitsMidStep(t *testing.T) {
	small := Limits{Iterations: 50, Calls: 40, Output: 30, Stack: 64, Strings: 100, Elements: 100}
	for _, tt := range []struct{ name, src, want string }{
		{"iterations", "i := 0᛬ FOR { i = i + 1 }", "iteration limit"},
		{"calls", "FUNC f(n Int) Int { RETURN n + 1 }᛬ x := 0᛬ FOR x < 45 { x = f(x) }", "call limit"},
		{"stack", "FUNC f(n Int) Int { IF n == 0 { RETURN 0 } RETURN 1 + f(n - 1) }᛬ print(f(30))", "stack limit"},
		{"output", "i := 0᛬ FOR i < 20 { print(i)᛬ i = i + 1 }", "output limit"},
		{"strings", "s := ᚛ab᚜᛬ FOR { s = s + s᛬ print(len(s)) }", "string limit"},
		{"appends", "VAR s String᛬ FOR { s = s + ᚛ab᚜ + ᚛c᚜᛬ print(len(s)) }", "string limit"},
		{"elements", "VAR a []Int᛬ i := 0᛬ FOR i < 30 { push(a᛫ i)᛬ i = i + 1᛬ b := copy(a)᛬ print(len(b)) }", "array limit"},
		{"top level frame", "x := 1᛬ y := x + 2 * 3᛬ print(y)", ""},
	} {
		prog, info := load(t, tt.src)
		limits := small
		if tt.want == "" {
			limits.Stack = 4
		}
		want, werr := RunLimited(prog, info, "", limits)
		if werr == nil || !strings.Contains(werr.Error(), tt.want) || (tt.want == "" && !strings.Contains(werr.Error(), "stack limit")) {
			t.Fatalf("%s: Run gives %v", tt.name, werr)
		}
		steps := -1
		for _, n := range append(batches, 2, 3) {
			s, _ := Debug(prog, info, "", limits)
			finish(t, s, n)
			if s.Output() != want || fmt.Sprint(s.Err()) != werr.Error() {
				t.Errorf("%s, %d at once: got %q, %v; Run %q, %v", tt.name, n, s.Output(), s.Err(), want, werr)
			}
			if steps >= 0 && s.Steps() != steps {
				t.Errorf("%s, %d at once: %d statements, %d at another batch size", tt.name, n, s.Steps(), steps)
			}
			steps = s.Steps()
		}
	}
}

// snapshot is what a paused or ended session shows.
type snapshot struct {
	Steps  int
	Done   bool
	Pos    ast.Pos
	Out    string
	Err    string
	Frames []Frame
}

func snap(s *Session) snapshot {
	return snapshot{s.Steps(), s.Done(), s.Pos(), s.Output(), fmt.Sprint(s.Err()), s.Frames(30, allFrames)}
}

// TestDebugRestartDeterminism: a new session stepped k times in one call,
// or in calls of 1 and k-1, is where a session is after k single steps.
// Stepping back (ADR 0018, 決定 4) relies on it.
func TestDebugRestartDeterminism(t *testing.T) {
	for _, src := range []string{
		balancePrograms[9].src, balancePrograms[10].src,
		"FUNC fib(n Int) Int { IF n < 2 { RETURN n } RETURN fib(n - 1) + fib(n - 2) }᛬ VAR m Map[Int]Int᛬ i := 0᛬ FOR i < 6 { m[i] = fib(i)᛬ i = i + 1 }᛬ print(len(m))",
		"a := [1᛫ 2᛫ 3]᛬ i := 0᛬ FOR { print(a[i])᛬ i = i + 1 }",
		appendPrograms[4].src, appendPrograms[6].src,
	} {
		prog, info := load(t, src)
		s, _ := Debug(prog, info, "", DefaultLimits)
		trace := []snapshot{snap(s)}
		for !s.Done() {
			s.Step(1)
			trace = append(trace, snap(s))
		}
		for k, want := range trace {
			one, _ := Debug(prog, info, "", DefaultLimits)
			one.Step(k)
			split, _ := Debug(prog, info, "", DefaultLimits)
			split.Step(1)
			split.Step(k - 1)
			if k == 0 {
				split, _ = Debug(prog, info, "", DefaultLimits)
			}
			if got := snap(one); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: Step(%d) gives %+v, single steps %+v", src, k, got, want)
			}
			if got := snap(split); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s: Step(1), Step(%d) gives %+v, single steps %+v", src, k-1, got, want)
			}
		}
		if last := trace[len(trace)-1]; last.Steps != len(trace)-1 {
			t.Errorf("%s: %d statements in %d steps", src, last.Steps, len(trace)-1)
		}
	}
}

// TestDebugCircleEqualsLinear: a circle stops where its linear source
// stops, with the same variables and values; only the positions differ,
// and each is a segment or circle of the diagram.
func TestDebugCircleEqualsLinear(t *testing.T) {
	for name, src := range circlePrograms(t, debugExampleDirs) {
		lin, cir, li, ci, d := lowerBoth(t, name, src)
		ids := diagramIDs(d)
		input := "3 4 5 6\n"
		ls, _ := Debug(lin, li, input, DefaultLimits)
		cs, _ := Debug(cir, ci, input, DefaultLimits)
		for !ls.Done() || !cs.Done() {
			if ls.m.pc != cs.m.pc || ls.Done() != cs.Done() {
				t.Fatalf("%s: linear source at %d, the circle at %d", name, ls.m.pc, cs.m.pc)
			}
			lf, cf := ls.Frames(40, allFrames), cs.Frames(40, allFrames)
			for i := range cf {
				if !ids[cf[i].Pos.Unit] || lf[i].Pos.Unit != "" {
					t.Fatalf("%s: frame %d at %v, linear %v", name, i, cf[i].Pos, lf[i].Pos)
				}
				lf[i].Pos, cf[i].Pos = ast.Pos{}, ast.Pos{}
			}
			if !reflect.DeepEqual(lf, cf) {
				t.Fatalf("%s: linear frames %v, circle %v", name, lf, cf)
			}
			ls.Step(1)
			cs.Step(1)
		}
		if ls.Output() != cs.Output() || errMsg(ls.Err()) != errMsg(cs.Err()) || ls.Steps() != cs.Steps() {
			t.Errorf("%s: linear %q, %v after %d, circle %q, %v after %d", name, ls.Output(), ls.Err(), ls.Steps(), cs.Output(), cs.Err(), cs.Steps())
		}
	}
}

// errMsg is the diagnostic of err without its position.
func errMsg(err error) string {
	if e, ok := err.(*RuntimeError); ok {
		return e.Msg
	}
	return fmt.Sprint(err)
}
