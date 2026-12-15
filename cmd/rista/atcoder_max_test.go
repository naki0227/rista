package main

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/naki0227/rista/internal/interp"
)

// atcoderMaxEnv gates TestAtCoderMax: the inputs are megabytes and the
// test takes seconds, so it is not part of the default go test or CI.
const atcoderMaxEnv = "RISTA_ATCODER_MAX"

// maxCases is where each examples/atcoder program stands on a max-size
// input under rista run with the default limits (docs/atcoder-gaps.md,
// G-1). stop is "" when the program finishes, or the start of the
// diagnostic after the position: the limit it stops at. next is the same
// with only that limit raised (RISTA_ATCODER_MAX=next): the next blocker.
// The position is logged but not checked: the iteration limit counts the
// whole run, so it stops in whichever FOR is running when the count passes
// the limit, and that depends on the input.
// Each row's input comes from a seed derived from its name, so adding a
// row does not change the other rows' inputs.
// When a change to the interpreter or its limits moves a row, update this
// table and the table in docs/atcoder-gaps.md together.
var maxCases = []struct {
	name       string
	gen        func(*rand.Rand) (in, want string)
	stop, next string
}{
	{"bit_inversions", maxBITInversions, iterLimit, ""},
	{"bsearch_answer", maxBsearchAnswer, iterLimit, ""},
	{"components", maxComponents, "", ""},
	{"compress", maxCompress, iterLimit, outLimit},
	{"dijkstra_map", maxDijkstra, "", ""},
	{"editdist", maxEditDist, arrayLimit, iterLimit},
	{"grid_bfs", maxGridBFS, iterLimit, ""},
	{"knapsack", maxKnapsack, iterLimit, ""},
	{"lis", maxLIS, iterLimit, ""},
	{"ncr", maxNCR, outLimit, ""},
	{"prefix2d", maxPrefix2D, iterLimit, outLimit},
	{"segtree_rmq", maxSegtreeRMQ, iterLimit, outLimit},
	{"segtree_rmq_class", maxSegtreeRMQ, iterLimit, outLimit},
	{"segtree_monoid", maxSegtreeRMQ, iterLimit, callLimit},
	{"sortpairs", maxSortPairs, outLimit, ""},
	{"toposort", maxToposort, outLimit, ""},
	{"tsp_bitdp", maxTSP, iterLimit, ""},
	{"unionfind", maxUnionFind, "", ""},
	{"unionfind_class", maxUnionFind, "", ""},
}

const (
	iterLimit  = "iteration limit exceeded"
	outLimit   = "output limit exceeded"
	arrayLimit = "array limit exceeded"
	callLimit  = "call limit exceeded"
	big        = 1 << 40
)

// raise returns l with the limit that the diagnostic stop names raised so
// far that no program reaches it.
func raise(t *testing.T, l interp.Limits, stop string) interp.Limits {
	switch stop {
	case iterLimit:
		l.Iterations = big
	case outLimit:
		l.Output = big
	case arrayLimit:
		l.Elements = big
	default:
		t.Fatalf("raise: no limit for %q", stop)
	}
	return l
}

// seedOf derives a row's seed from its name.
func seedOf(name string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(name))
	return h.Sum64()
}

// TestAtCoderMax runs examples/atcoder on max-size inputs (N = 2×10^5 and
// the like) generated here from fixed seeds, as rista run does, and checks
// that each one finishes with the output a Go solution gives or stops at
// the limit maxCases names. The output before a stop must be a prefix of
// the expected output.
//
//	RISTA_ATCODER_MAX=1 go test ./cmd/rista -run TestAtCoderMax -v
//
// With RISTA_ATCODER_MAX=nolimits the limits are raised so far that no
// program reaches them, and every program must finish with the expected
// output: the limits are then the only thing in the way. With
// RISTA_ATCODER_MAX=next only the limit in stop is raised, and each
// program that stops must reach next. Programs that print nothing before
// an iteration-limit stop are only checked against the Go solution in the
// nolimits and next modes. The Calls, Stack and Strings limits are not
// reached by any of the 16, so a change to them is not caught here.
func TestAtCoderMax(t *testing.T) {
	mode := os.Getenv(atcoderMaxEnv)
	switch mode {
	case "":
		t.Skip("max-size inputs take seconds; run with " + atcoderMaxEnv + "=1 go test ./cmd/rista -run TestAtCoderMax -v (or =next, =nolimits)")
	case "1", "next":
	case "nolimits":
	default:
		t.Fatalf("%s=%q; want 1, next or nolimits", atcoderMaxEnv, mode)
	}
	saved := interp.DefaultLimits
	t.Cleanup(func() { interp.DefaultLimits = saved })
	for _, c := range maxCases {
		t.Run(c.name, func(t *testing.T) {
			stop := c.stop
			switch {
			case mode == "nolimits":
				interp.DefaultLimits = interp.Limits{Iterations: big, Calls: big, Output: big, Stack: big, Strings: 1 << 28, Elements: big}
				stop = ""
			case mode == "next" && stop == "":
				t.Skip("finishes with the default limits")
			case mode == "next":
				interp.DefaultLimits = raise(t, saved, stop)
				stop = c.next
			default:
				interp.DefaultLimits = saved
			}
			start := time.Now()
			in, want := c.gen(rand.New(rand.NewPCG(seedOf(c.name), 0x415443)))
			gen := time.Since(start)
			path := "../../examples/atcoder/" + c.name + ".rist"
			code, out, errOut := call(t, in, "run", path)
			t.Logf("input %d bytes, output %d bytes; generate %v, run %v", len(in), len(out), gen.Round(time.Millisecond), (time.Since(start) - gen).Round(time.Millisecond))
			got, diag := "finishes", ""
			if code != 0 || errOut != "" {
				diag = strings.TrimPrefix(strings.TrimSuffix(errOut, "\n"), path+":")
				got = "stops at " + diag
				t.Logf("stops at %s", diag)
				if _, rest, ok := strings.Cut(diag, ": "); ok {
					diag = rest // without the line:column
				}
			}
			switch {
			case stop == "" && got != "finishes":
				t.Errorf("want it to finish, but it %s\n%s", got, hint)
			case stop != "" && !strings.HasPrefix(diag, stop):
				t.Errorf("want it to stop at %q, but it %s\n%s", stop, got, hint)
			case stop == "" && out != want:
				t.Errorf("finishes, but the output differs from the Go solution: %s", diffAt(out, want))
			case !strings.HasPrefix(want, out):
				t.Errorf("the output before the stop is not a prefix of the expected output: %s", diffAt(out, want))
			}
		})
	}
}

const hint = "If this change is meant (a limit or the interpreter changed), update maxCases in cmd/rista/atcoder_max_test.go and the max-size table in docs/atcoder-gaps.md (G-1)."

// diffAt describes where got and want first differ.
func diffAt(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	line := strings.Count(got[:i], "\n") + 1
	clip := func(s string) string {
		s = s[i:]
		if len(s) > 40 {
			s = s[:40] + "…"
		}
		return fmt.Sprintf("%q", s)
	}
	return fmt.Sprintf("line %d (byte %d of %d, want %d bytes): got %s, want %s", line, i, len(got), len(want), clip(got), clip(want))
}

// minHeap is a binary heap ordered by less.
type minHeap[T any] struct {
	a    []T
	less func(x, y T) bool
}

func (h *minHeap[T]) push(x T) {
	h.a = append(h.a, x)
	for i := len(h.a) - 1; i > 0; {
		p := (i - 1) / 2
		if !h.less(h.a[i], h.a[p]) {
			break
		}
		h.a[i], h.a[p] = h.a[p], h.a[i]
		i = p
	}
}

func (h *minHeap[T]) pop() T {
	top, n := h.a[0], len(h.a)-1
	h.a[0] = h.a[n]
	h.a = h.a[:n]
	for i := 0; ; {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && h.less(h.a[c+1], h.a[c]) {
			c++
		}
		if !h.less(h.a[c], h.a[i]) {
			break
		}
		h.a[i], h.a[c] = h.a[c], h.a[i]
		i = c
	}
	return top
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
