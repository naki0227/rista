//go:build ristadebug

package interp

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/syntax"
)

// TestDebugScopes (from the review of stage 1) runs generated programs
// with random limits and inputs, single steps, random steps of 1 to 9 and a
// mix of 1, 2, 50 and 10,000. A session writes what RunLimited writes and
// ends with its error, after the same statements at every schedule; one
// Step past the end is the same. At every pause each frame, the callers
// too, is at a statement of its function and shows exactly the variables
// in scope there. RISTA_DEBUG_SCOPES sets the number of programs (default
// 100) and RISTA_DEBUG_SCOPES_SEED the first seed.

func TestDebugScopes(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_DEBUG_SCOPES"))
	if n == 0 {
		n = 100
	}
	seed0, _ := strconv.Atoi(os.Getenv("RISTA_DEBUG_SCOPES_SEED"))
	ran, failed, limitHit := 0, 0, 0
	for i := 0; i < n; i++ {
		seed := int64(seed0 + i)
		g := &rg{r: rand.New(rand.NewSource(seed)), scope: map[int][]string{}, fnOf: map[int]string{}}
		src := g.program()
		prog, info, ok := tryLoad(src)
		if !ok {
			if os.Getenv("RISTA_DEBUG_SCOPES_SHOW") != "" {
				_, e := syntax.Parse(src)
				if e == nil {
					p, _ := syntax.Parse(src)
					_, e = check.Check(p)
				}
				t.Logf("%v\n%s", e, src)
			}
			continue
		}
		ran++
		limits := DefaultLimits
		limits.Iterations, limits.Calls = 3000, 3000
		if g.r.Intn(3) == 0 {
			limits = Limits{Iterations: 1 + g.r.Intn(60), Calls: 1 + g.r.Intn(60), Output: 1 + g.r.Intn(200), Stack: 1 + g.r.Intn(400), Strings: 1 + g.r.Intn(200), Elements: 1 + g.r.Intn(100)}
		}
		input := ""
		for j := g.r.Intn(6); j > 0; j-- {
			input += strconv.Itoa(g.r.Intn(9)-2) + " "
		}
		want, werr := RunLimited(prog, info, input, limits)
		if werr != nil {
			failed++
			if strings.Contains(werr.Error(), "limit") {
				limitHit++
			}
		}
		var stepsAt []int
		for sched := 0; sched < 3; sched++ {
			s, _ := Debug(prog, info, input, limits)
			calls := 0
			for !s.Done() {
				checkFrames(t, s)
				for fi, f := range s.Frames(12, allFrames) {
					exp, has := g.scope[f.Pos.Line]
					if !has {
						t.Fatalf("seed %d: frame %d at line %d, which has no statement\n%s", seed, fi, f.Pos.Line, src)
					}
					if g.fnOf[f.Pos.Line] != f.Func {
						t.Fatalf("seed %d: frame %d func %q at line %d of %q", seed, fi, f.Func, f.Pos.Line, g.fnOf[f.Pos.Line])
					}
					var got []string
					for _, v := range f.Vars {
						got = append(got, v.Name)
					}
					sort.Strings(got)
					if strings.Join(got, ",") != strings.Join(exp, ",") {
						t.Fatalf("seed %d: frame %d at %v shows %v, in scope %v\n%s", seed, fi, f.Pos, got, exp, src)
					}
				}
				k := 1
				switch sched {
				case 1:
					k = 1 + g.r.Intn(9)
				case 2:
					k = []int{1, 2, 50, 10000}[g.r.Intn(4)]
				}
				s.Step(k)
				if calls++; calls > 3_000_000 {
					t.Fatalf("seed %d: no end", seed)
				}
			}
			if s.Output() != want || fmt.Sprint(s.Err()) != fmt.Sprint(werr) {
				t.Fatalf("seed %d sched %d: got %q, %v; Run %q, %v\n%s", seed, sched, s.Output(), s.Err(), want, werr, src)
			}
			stepsAt = append(stepsAt, s.Steps())
		}
		if stepsAt[0] != stepsAt[1] || stepsAt[1] != stepsAt[2] {
			t.Fatalf("seed %d: steps %v differ by schedule", seed, stepsAt)
		}
		// One big step to the end equals stepping.
		s, _ := Debug(prog, info, input, limits)
		s.Step(stepsAt[0] + 1)
		if !s.Done() || s.Steps() != stepsAt[0] || s.Output() != want {
			t.Fatalf("seed %d: Step(%d) done=%v steps=%d", seed, stepsAt[0]+1, s.Done(), s.Steps())
		}
	}
	t.Logf("%d of %d ran, %d failed, %d limits", ran, n, failed, limitHit)
	if ran < n/5 {
		t.Errorf("only %d ran", ran)
	}
}

// tryLoad parses and checks src, and reports whether it is a program.
func tryLoad(src string) (*ast.Program, *check.Info, bool) {
	prog, err := syntax.Parse(src)
	if err != nil {
		return nil, nil, false
	}
	info, err := check.Check(prog)
	if err != nil {
		return nil, nil, false
	}
	return prog, info, true
}
