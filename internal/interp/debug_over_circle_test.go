//go:build ristadebug

package interp

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestDebugStepOverCircle: a magic circle steps over and out through the
// same statements, at the same depths, as its linear source, and every
// pause of the circle is at a segment of the drawing. Circles compile to
// the same instructions (TestCircleCodeEqualsLinear); this checks the
// step-over path on them too.
func TestDebugStepOverCircle(t *testing.T) {
	for name, src := range circlePrograms(t, debugExampleDirs) {
		lin, cir, li, ci, d := lowerBoth(t, name, src)
		ids := diagramIDs(d)
		in := circleInput(t, name)
		for _, out := range []bool{false, true} {
			trace := func(circle bool) string {
				prog, info := lin, li
				if circle {
					prog, info = cir, ci
				}
				s, _ := Debug(prog, info, in, DefaultLimits)
				var b strings.Builder
				for !s.Done() {
					if circle && !ids[s.Pos().Unit] {
						t.Fatalf("%s: paused at %q, which is not in the diagram", name, s.Pos().Unit)
					}
					fmt.Fprintf(&b, "%d/%d ", s.Steps(), s.Depth())
					var ok bool
					if out {
						ok = s.StepOut(noBudget)
					} else {
						ok = s.StepOver(noBudget)
					}
					if !ok {
						t.Fatalf("%s: the budget ran out", name)
					}
				}
				fmt.Fprintf(&b, "| %q %v", s.Output(), s.Err())
				return b.String()
			}
			if l, c := trace(false), trace(true); l != c {
				t.Errorf("%s (out %v): the circle steps\n%s\nthe linear source\n%s", name, out, c, l)
			}
		}
	}
}

// circleInput is the .in file next to the example name (empty if none).
func circleInput(t *testing.T, name string) string {
	t.Helper()
	for _, f := range examplePaths(t, debugExampleDirs) {
		if exampleName(f) == name {
			b, _ := os.ReadFile(strings.TrimSuffix(f, ".rist") + ".in")
			return string(b)
		}
	}
	return ""
}
