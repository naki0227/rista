//go:build ristadebug

package interp

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// noBudget is a number of statements that no test program reaches.
const noBudget = 1 << 30 // int has 32 bits in TinyGo's wasm

// pause is where a single step paused: the statements so far, the depth
// and the instruction.
type pause struct{ steps, depth, pc int }

// frameKey is a call in progress as the stack shows it: where its
// variables start and the value below them, where its caller continues
// and where the caller's variables start (vm.go). The top level is {0 0}.
type frameKey struct {
	base int
	link int64
}

// frameKeys lists the calls in progress as the stack shows them, the top
// level first.
func frameKeys(s *Session) []frameKey {
	var ks []frameKey
	s.walk(func(fn int32, _, base int, _ ast.Pos) {
		k := frameKey{base: base}
		if fn != 0 {
			k.link = s.m.stack[base-1].i
		}
		ks = append(ks, k)
	})
	slices.Reverse(ks)
	return ks
}

// singlePauses steps a new session of p one statement at a time and
// returns its pauses with the numbers of the calls in progress at each. At
// every pause it checks the numbers against the stack, which knows
// nothing of them: there is one per frame but the top level, and a frame
// whose callers have kept their numbers keeps its number exactly when its
// place and the value below it are those of the pause before. A new call
// in the place of one that returned, with another return address, gets a
// new number (the g(1) + g(2) case); one with the same return address can
// come only after a pause in its caller, as every jump back in a function
// goes to the opStmt of a FOR (compile.go, loop).
func singlePauses(t *testing.T, name, src, input string) ([]pause, [][]uint64, string) {
	t.Helper()
	prog, info := load(t, src)
	s, _ := Debug(prog, info, input, DefaultLimits)
	var ps []pause
	var calls [][]uint64
	var keys []frameKey
	var ids []uint64
	for !s.Done() {
		ks, now := frameKeys(s), slices.Clone(s.m.callIDs.ids)
		if len(ks)-1 != len(now) || len(now) != s.Depth() {
			t.Fatalf("%s: after %d steps %d frames, %d numbers, depth %d", name, s.Steps(), len(ks), len(now), s.Depth())
		}
		for k := 1; k < len(ks); k++ {
			same := k < len(keys) && ks[k] == keys[k]
			if same != (k-1 < len(ids) && now[k-1] == ids[k-1]) {
				t.Fatalf("%s: after %d steps frame %d is %+v, was %+v; numbers %v, were %v", name, s.Steps(), k, ks[k], keys, now, ids)
			}
			if !same {
				break // the calls above are new as well
			}
		}
		keys, ids = ks, now
		ps = append(ps, pause{s.Steps(), s.Depth(), s.m.pc})
		calls = append(calls, now)
		s.Step(1)
	}
	return ps, calls, fmt.Sprintf("%q %v after %d", s.Output(), s.Err(), s.Steps())
}

// in reports whether a pause with the calls now is in one of the calls of
// a goal: the first d of from, or the end when d < 0.
func in(now, from []uint64, d int) bool {
	n := len(now)
	return d >= 0 && n <= d && (n == 0 || now[n-1] == from[n-1])
}

// TestDebugStepOverFilters: the pauses of StepOver are the single steps
// that pause in the call before or one of its callers, and those of
// StepOut the ones that pause in one of its callers; both end as Run
// does. It runs every example and the programs of the other tests.
func TestDebugStepOverFilters(t *testing.T) {
	for _, p := range debugPrograms(t) {
		singles, calls, end := singlePauses(t, p.name, p.src, p.input)
		prog, info := load(t, p.src)
		for _, out := range []bool{false, true} {
			s, _ := Debug(prog, info, p.input, DefaultLimits)
			at := 0
			for !s.Done() {
				d := singles[at].depth
				if out {
					d--
				}
				next := at + 1
				for next < len(singles) && !in(calls[next], calls[at], d) {
					next++
				}
				var ok bool
				if out {
					ok = s.StepOut(noBudget)
				} else {
					ok = s.StepOver(noBudget)
				}
				if !ok {
					t.Fatalf("%s: the budget ran out", p.name)
				}
				if next == len(singles) {
					if !s.Done() {
						t.Fatalf("%s (out %v): paused after %d steps, single steps end", p.name, out, s.Steps())
					}
					break
				}
				if got, want := (pause{s.Steps(), s.Depth(), s.m.pc}), singles[next]; got != want {
					t.Fatalf("%s (out %v): from %+v to %+v, single steps %+v", p.name, out, singles[at], got, want)
				}
				checkFrames(t, s)
				at = next
			}
			if got := fmt.Sprintf("%q %v after %d", s.Output(), s.Err(), s.Steps()); got != end {
				t.Errorf("%s (out %v): ends %s, single steps %s", p.name, out, got, end)
			}
		}
	}
}

// TestDebugStepOverBudget: a step over or out that runs out of statements
// has started exactly that many, is paused outside its goal, and continued
// by StepTo with the same goal gets where one call with room gets.
func TestDebugStepOverBudget(t *testing.T) {
	for _, p := range debugPrograms(t) {
		prog, info := load(t, p.src)
		for _, budget := range []int{1, 3, 50} {
			for _, out := range []bool{false, true} {
				whole, _ := Debug(prog, info, p.input, DefaultLimits)
				parts, _ := Debug(prog, info, p.input, DefaultLimits)
				for !whole.Done() {
					goal := whole.GoalOver()
					if out {
						goal = whole.GoalOut()
						whole.StepOut(noBudget)
					} else {
						whole.StepOver(noBudget)
					}
					for {
						before := parts.Steps()
						if parts.StepTo(goal, budget) {
							break
						}
						if parts.Done() || parts.Steps()-before != budget || parts.at(goal) {
							t.Fatalf("%s: out of budget after %d of %d statements at depth %d", p.name, parts.Steps()-before, budget, parts.Depth())
						}
					}
					if got, want := where(parts), where(whole); got != want {
						t.Fatalf("%s (budget %d, out %v): %s, in one call %s", p.name, budget, out, got, want)
					}
				}
			}
		}
	}
}

// where is where s is: its statements, depth, instruction, output and
// error. The frames are those of the same instruction (TestDebugScopes).
func where(s *Session) string {
	return fmt.Sprintf("%d %d %d %q %v", s.Steps(), s.Depth(), s.m.pc, s.Output(), s.Err())
}

// TestDebugCallsDeep: the numbers of the calls follow the stack when a
// new call starts where a call that returned had its frame, from another
// caller, and in a recursion 3,000 deep, which a step over passes in one
// call with room.
func TestDebugCallsDeep(t *testing.T) {
	for _, src := range []string{
		// h's frame is where g's was, with no pause between: g and f
		// return, then two values wait below the call of h.
		"FUNC g() Int { RETURN 1 }᛬ FUNC f(a Int) Int { RETURN g() }᛬ FUNC h(a Int) Int { RETURN a }᛬ y := f(1) + (2 + h(1))᛬ print(y)",
		"FUNC r(n Int) Int { IF n == 0 { RETURN 0 } RETURN 1 + r(n - 1) }᛬ x := r(3000)᛬ print(x)",
	} {
		singlePauses(t, src, src, "")
	}
	// The first program does test that case: h's frame starts where g's did.
	prog, info := load(t, "FUNC g() Int { RETURN 1 }᛬ FUNC f(a Int) Int { RETURN g() }᛬ FUNC h(a Int) Int { RETURN a }᛬ y := f(1) + (2 + h(1))᛬ print(y)")
	s, _ := Debug(prog, info, "", DefaultLimits)
	s.Step(2) // y := ..., f's RETURN, then g's
	g, gid := s.m.base, s.m.callIDs.ids[1]
	s.Step(1) // g's RETURN, then h's
	if s.Depth() != 1 || s.m.base != g || s.Frames(5, 1)[0].Func != "h" || s.m.callIDs.ids[0] == gid {
		t.Fatalf("h at depth %d with base %d and number %v, g's %d and %d", s.Depth(), s.m.base, s.m.callIDs.ids, g, gid)
	}
	prog, info = load(t, "FUNC r(n Int) Int { IF n == 0 { RETURN 0 } RETURN 1 + r(n - 1) }᛬ x := r(3000)᛬ print(x)")
	s, _ = Debug(prog, info, "", DefaultLimits)
	if !s.StepOver(noBudget) || s.Depth() != 0 || s.Steps() != 1+2*3000+2 {
		t.Fatalf("step over the recursion: %s", where(s))
	}
}

// overTrace runs src with the moves in ops ('s' a single step, 'o' step
// over, 'u' step out), each with room, and writes where each one paused:
// line:col and depth, then whether it ended, the output and the error.
func overTrace(t *testing.T, src, ops string) string {
	t.Helper()
	prog, info := load(t, src)
	s, _ := Debug(prog, info, "", DefaultLimits)
	var b strings.Builder
	for _, op := range ops {
		switch op {
		case 's':
			s.Step(1)
		case 'o':
			s.StepOver(noBudget)
		case 'u':
			s.StepOut(noBudget)
		}
		if s.Done() {
			break
		}
		fmt.Fprintf(&b, "%c %d:%d d%d\n", op, s.Pos().Line, s.Pos().Col, s.Depth())
	}
	fmt.Fprintf(&b, "done %v %q %v", s.Done(), s.Output(), s.Err())
	return b.String()
}

// TestDebugStepOverGolden pins down step over and out in a recursion, in a
// function called by the condition of a FOR, from a call into the next call
// at the same depth, at a RETURN in nested blocks,
// at a runtime error in a call, and at the top level.
func TestDebugStepOverGolden(t *testing.T) {
	fib := "FUNC fib(n Int) Int {\nIF n < 2 { RETURN n }\nRETURN fib(n - 1) + fib(n - 2)\n}\nx := fib(3)᛬\nprint(x)"
	more := "FUNC more(i Int) Bool {\nRETURN i < 2\n}\ni := 0᛬\nFOR more(i) {\ni = i + 1᛬\n}\nprint(i)"
	nested := "FUNC f(n Int) Int {\nFOR {\nIF n > 1 {\nIF n > 2 { RETURN n }\n}\nn = n + 1᛬\n}\nRETURN 0\n}\nprint(f(1))᛬\nprint(2)"
	// Two calls of g at the same depth: a step over in g(1) does not pause
	// in g(2), another call (ADR 0018, Q2); it goes on to the next pause in
	// f or its callers, here at the top level, as f has no statement left.
	// Single steps do go into g(2). A step out goes past g(2) too.
	twice := "FUNC g(n Int) Int {\nRETURN n\n}\nFUNC f() Int {\nRETURN g(1) + g(2)\n}\nx := f()᛬\nprint(x)"
	empty := "FUNC g(a []Int) Int {\nRETURN pop(a)\n}\nFUNC f() Int {\na := [0᛫ 1᛫ 2]᛬\nFOR g(a) > 0 { }\nRETURN len(a)\n}\nprint(f())"
	nest := "FUNC g(n Int) Int {\nm := n + 1᛬\nRETURN m\n}\nFUNC f() Int {\nRETURN g(g(1))\n}\nprint(f())᛬\nprint(0)"
	fails := "FUNC g(a []Int) Int {\nb := 1᛬\nRETURN a[5]\n}\nprint(1)᛬\nx := g([1])᛬\nprint(x)"
	for _, tt := range []struct{ name, src, ops, want string }{
		{"over the recursion", fib, "oo", "o 6:1 d0\ndone true \"2\\n\" <nil>"},
		{"into, over the calls", fib, "ssoo", "s 2:1 d1\ns 3:1 d1\no 6:1 d0\ndone true \"2\\n\" <nil>"},
		// fib(1) of fib(2) returns, then fib(2) with no pause. The pauses
		// in fib(0) of fib(2) and in fib(1) of fib(3) are in other calls
		// (fib(1) of fib(3) is at the depth of fib(2)), and fib(3) has no
		// statement left: the step out pauses at the top level.
		{"out of a deep call", fib, "sssssu", "s 2:1 d1\ns 3:1 d1\ns 2:1 d2\ns 3:1 d2\ns 2:1 d3\nu 6:1 d0\ndone false \"\" <nil>"},
		{"out to the top level", fib, "ssuu", "s 2:1 d1\ns 3:1 d1\nu 6:1 d0\ndone true \"2\\n\" <nil>"},
		{"a call in a FOR condition", more, "soooo", "s 5:1 d0\no 6:1 d0\no 5:1 d0\no 6:1 d0\no 5:1 d0\ndone false \"\" <nil>"},
		{"into the condition, out", more, "ssuo", "s 5:1 d0\ns 2:1 d1\nu 6:1 d0\no 5:1 d0\ndone false \"\" <nil>"},
		{"out of nested blocks", nested, "ssssssssu", "s 2:1 d1\ns 3:1 d1\ns 6:1 d1\ns 2:1 d1\ns 3:1 d1\ns 4:1 d1\ns 6:1 d1\ns 2:1 d1\nu 11:1 d0\ndone false \"3\\n\" <nil>"},
		{"over a call that fails", fails, "oo", "o 6:1 d0\ndone true \"1\\n\" 3:9: index 5 is out of range for an array of length 1"},
		{"out of a call that fails", fails, "osu", "o 6:1 d0\ns 2:1 d1\ndone true \"1\\n\" 3:9: index 5 is out of range for an array of length 1"},
		{"over past the next call at the same depth", twice, "sso", "s 5:1 d1\ns 2:1 d2\no 8:1 d0\ndone false \"\" <nil>"},
		{"single steps into the next call", twice, "sss", "s 5:1 d1\ns 2:1 d2\ns 2:1 d2\ndone false \"\" <nil>"},
		{"out of g(1), past g(2)", twice, "ssu", "s 5:1 d1\ns 2:1 d2\nu 8:1 d0\ndone false \"\" <nil>"},
		{"out at the top level", fib, "u", "done true \"2\\n\" <nil>"},
		// The same call of g from a FOR with an empty body: f pauses at its
		// FOR before each condition, and each g is a new call, so a step
		// over from g pauses at the FOR, not in the next g.
		{"over a call in an empty FOR", empty, "sssoo", "s 5:1 d1\ns 6:1 d1\ns 2:1 d2\no 6:1 d1\no 6:1 d1\ndone false \"\" <nil>"},
		// g(g(1)): a step over from the inner g does not pause in the outer
		// one, which starts when the inner returns, at the same depth.
		{"over the inner call of g(g(1))", nest, "sssooo", "s 6:1 d1\ns 2:1 d2\ns 3:1 d2\no 9:1 d0\ndone true \"3\\n0\\n\" <nil>"},
	} {
		if got := overTrace(t, tt.src, tt.ops); got != tt.want {
			t.Errorf("%s:\n%s\nwant\n%s", tt.name, got, tt.want)
		}
	}
}

// TestDebugStepOverEdges: after the end StepOver and StepOut report true
// and do nothing; a budget below 1 starts nothing and reports false.
func TestDebugStepOverEdges(t *testing.T) {
	prog, info := load(t, "x := 1᛬ print(x)")
	s, _ := Debug(prog, info, "", DefaultLimits)
	before := snap(s)
	for _, n := range []int{0, -1} {
		if s.StepOver(n) || s.StepOut(n) || s.StepTo(Goal{}, n) || !reflect.DeepEqual(snap(s), before) {
			t.Fatalf("a budget of %d moved the run or reported true", n)
		}
	}
	if !s.StepOut(noBudget) || !s.Done() {
		t.Fatal("StepOut at the top level does not end the run")
	}
	end := snap(s)
	if !s.StepOver(1) || !s.StepOut(1) || !s.StepTo(Goal{}, 0) || !reflect.DeepEqual(snap(s), end) {
		t.Fatal("a step after the end moved the run or reported false")
	}
}
