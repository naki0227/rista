//go:build ristadebug

package compiler

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"testing"
)

// TestDebugMatchesRunGenerated runs random well-typed programs (progGen)
// in the step debugger and checks that, whatever the number of statements
// per step, they write what Run writes and end with Run's error (ADR 0018).
// RISTA_DEBUG_GEN sets the number of programs (default 1000) and
// RISTA_DEBUG_GEN_SEED the first seed.
func TestDebugMatchesRunGenerated(t *testing.T) {
	n, err := strconv.Atoi(os.Getenv("RISTA_DEBUG_GEN"))
	if err != nil || n <= 0 {
		n = 1000
	}
	seed, err := strconv.ParseInt(os.Getenv("RISTA_DEBUG_GEN_SEED"), 10, 64)
	if err != nil {
		seed = 1
	}
	ran, failed := 0, 0
	for i := 0; i < n; i++ {
		g := &progGen{rng: rand.New(rand.NewSource(seed + int64(i))), records: i%2 == 1, collections: i%4 >= 2, classes: i%5 == 4}
		src := g.program()
		c, err := Compile(src)
		if err != nil { // constant overflow and the like, as in TestCPPDifferential
			continue
		}
		ran++
		want, werr := c.Run()
		if werr != nil {
			failed++
		}
		for _, batch := range []int{1, 3, 10_000} {
			s, _ := c.Debug("")
			for steps := 0; !s.Done(); steps++ {
				if steps > 2_000_000 {
					t.Fatalf("seed %d: the session does not end\n%s", seed+int64(i), src)
				}
				s.Step(batch)
			}
			if s.Output() != want || fmt.Sprint(s.Err()) != fmt.Sprint(werr) {
				t.Fatalf("seed %d, %d statements per step: got %q, %v; Run %q, %v\n%s",
					seed+int64(i), batch, s.Output(), s.Err(), want, werr, src)
			}
		}
	}
	if ran < n/4 || failed == 0 || failed == ran {
		t.Errorf("%d of %d programs ran, %d of them failed: the generator does not cover both outcomes", ran, n, failed)
	}
	t.Logf("%d programs ran (%d with a runtime error)", ran, failed)
}
