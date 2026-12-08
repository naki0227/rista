//go:build ristadebug

package interp

import (
	"fmt"
	"reflect"
	"testing"
)

// TestDebugStepAfterDone: once a run has ended, by its end or by an error,
// Step does nothing; it does not start the program again. Step(0) and a
// negative count do nothing on a paused run either.
func TestDebugStepAfterDone(t *testing.T) {
	for _, src := range []string{
		"x := 1᛬ print(x)᛬ print(x + 1)",
		"a := [1]᛬ print(a[0])᛬ print(a[3])",
	} {
		prog, info := load(t, src)
		s, _ := Debug(prog, info, "", DefaultLimits)
		before := snap(s)
		for _, n := range []int{0, -1} {
			if s.Step(n); !reflect.DeepEqual(snap(s), before) {
				t.Fatalf("%s: Step(%d) moved the run: %+v, was %+v", src, n, snap(s), before)
			}
		}
		s.Step(1)
		s.Step(100)
		if !s.Done() {
			t.Fatalf("%s: not done", src)
		}
		end := snap(s)
		for _, n := range []int{5, 5, 1, 0, -1} {
			if s.Step(n); !reflect.DeepEqual(snap(s), end) {
				t.Fatalf("%s: Step(%d) after the end gives %+v, was %+v", src, n, snap(s), end)
			}
		}
	}
}

// TestDebugFramesDepth: Frames(width, most) shows at most the innermost
// most calls and the top level, however deep the recursion; Depth counts
// them all.
func TestDebugFramesDepth(t *testing.T) {
	prog, info := load(t, "FUNC f(n Int) Int { IF n == 0 { RETURN 0 } RETURN 1 + f(n - 1) }᛬ x := 2᛬ print(f(5000))")
	s, _ := Debug(prog, info, "", DefaultLimits)
	for s.Depth() < 5000 && !s.Done() {
		s.Step(100)
	}
	depth := s.Depth()
	if s.Done() || depth < 5000 {
		t.Fatalf("depth %d, done %v", depth, s.Done())
	}
	for _, most := range []int{0, 1, 3} {
		fr := s.Frames(10, most)
		if len(fr) != most+1 {
			t.Fatalf("Frames(10, %d) gives %d frames", most, len(fr))
		}
		top := fr[len(fr)-1]
		if top.Func != "" || fmt.Sprint(top.Vars) != "[{x Int 2}]" {
			t.Errorf("Frames(10, %d) ends with %+v, not the top level", most, top)
		}
		for _, f := range fr[:most] {
			if f.Func != "f" || len(f.Vars) != 1 {
				t.Errorf("Frames(10, %d) has %+v", most, f)
			}
		}
	}
	if all := s.Frames(10, depth+5); len(all) != depth+1 {
		t.Errorf("Frames with room for all gives %d of %d calls and the top level", len(all), depth)
	}
	if got := s.Frames(10, depth); len(got) != depth+1 {
		t.Errorf("Frames(10, Depth()) gives %d frames, want %d", len(got), depth+1)
	}
	if got := s.Frames(10, depth-1); len(got) != depth {
		t.Errorf("Frames(10, Depth()-1) gives %d frames, want %d", len(got), depth)
	}
	for !s.Done() {
		s.Step(10_000)
	}
	if s.Depth() != 0 || s.Frames(10, 5) != nil {
		t.Errorf("an ended run has depth %d", s.Depth())
	}
}
