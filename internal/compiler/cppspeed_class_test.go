package compiler

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// classSpeedPairs are the AtCoder examples written with functions and the
// same programs written with a CLASS and methods (ADR 0024, 段階 2, 9),
// with a max-size input (N = Q = 2×10^5) made here and the answer worked
// out in Go. The work log docs/work-logs/2026-12-14-class-methods.md has
// the times measured when this test was added.
var classSpeedPairs = []struct {
	name       string
	funcs, cls string
	input      func(r *rand.Rand) (in, out string)
}{
	{"unionfind", "../../examples/atcoder/unionfind.rist", "../../examples/atcoder/unionfind_class.rist",
		func(r *rand.Rand) (string, string) { return unionFindCase(r, 200000, 200000) }},
	{"segtree_rmq", "../../examples/atcoder/segtree_rmq.rist", "../../examples/atcoder/segtree_rmq_class.rist",
		func(r *rand.Rand) (string, string) { return segtreeCase(r, 200000, 200000) }},
	// The operation of the tree through an INTERFACE (段階 4): a virtual
	// call for every op.
	{"segtree_monoid", "../../examples/atcoder/segtree_rmq.rist", "../../examples/atcoder/segtree_monoid.rist",
		func(r *rand.Rand) (string, string) { return segtreeCase(r, 200000, 200000) }},
}

// Limits of the comparison: the class version may take at most
// classSpeedFactor times as long as the function version, plus
// classSpeedSlack for a noisy machine, and at most classSpeedLimit.
const (
	classSpeedFactor = 2
	classSpeedSlack  = 50 * time.Millisecond
	classSpeedLimit  = 2 * time.Second
)

// TestCPPSpeedClasses builds both versions with -O2, as TestCPPSpeed does,
// and checks that the class version prints the right answer and is not
// much slower than the function version. Like TestCPPSpeed it runs only
// when RISTA_CPP_DIFF is set.
func TestCPPSpeedClasses(t *testing.T) {
	if n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF")); n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	dir := t.TempDir()
	r := rand.New(rand.NewSource(1))
	for _, p := range classSpeedPairs {
		input, want := p.input(r)
		var times [2]time.Duration
		for i, path := range []string{p.funcs, p.cls} {
			c, err := Compile(readFile(t, path))
			if err != nil {
				t.Fatal(err)
			}
			bin := buildFast(t, dir, p.name+strconv.Itoa(i), c.CPP())
			got, took := timeRun(t, bin, input, classSpeedLimit)
			if got != want {
				t.Fatalf("%s: C++ printed %d bytes, want %d", path, len(got), len(want))
			}
			times[i] = took
		}
		limit := min(classSpeedLimit, classSpeedFactor*times[0]+classSpeedSlack)
		t.Logf("%s: functions %v, class %v (limit %v)", p.name, times[0], times[1], limit)
		if times[1] > limit {
			t.Errorf("%s: the class version took %v, more than %v", p.name, times[1], limit)
		}
	}
}

// unionFindCase is an input of unionfind.rist and its output.
func unionFindCase(r *rand.Rand, n, q int) (string, string) {
	par := make([]int, n)
	for i := range par {
		par[i] = -1
	}
	var find func(x int) int
	find = func(x int) int {
		for par[x] >= 0 {
			if par[par[x]] >= 0 {
				par[x] = par[par[x]]
			}
			x = par[x]
		}
		return x
	}
	var in, out strings.Builder
	in.WriteString(strconv.Itoa(n) + " " + strconv.Itoa(q) + "\n")
	var answers []string
	for i := 0; i < q; i++ {
		t, u, v := r.Intn(2), r.Intn(n), r.Intn(n)
		in.WriteString(strconv.Itoa(t) + " " + strconv.Itoa(u) + " " + strconv.Itoa(v) + "\n")
		a, b := find(u), find(v)
		switch {
		case t == 1 && a == b:
			answers = append(answers, "Yes")
		case t == 1:
			answers = append(answers, "No")
		case a != b:
			if par[a] > par[b] {
				a, b = b, a
			}
			par[a] += par[b]
			par[b] = a
		}
	}
	if len(answers) > 0 {
		out.WriteString(strings.Join(answers, "\n") + "\n")
	}
	return in.String(), out.String()
}

// segtreeCase is an input of segtree_rmq.rist and its output: point
// updates and range minimums, worked out with a segment tree.
func segtreeCase(r *rand.Rand, n, q int) (string, string) {
	size := 1
	for size < n {
		size *= 2
	}
	const inf = int64(9223372036854775807)
	t := make([]int64, 2*size)
	for i := range t {
		t[i] = inf
	}
	var in strings.Builder
	in.WriteString(strconv.Itoa(n) + " " + strconv.Itoa(q) + "\n")
	for i := 0; i < n; i++ {
		v := r.Int63n(1000000001)
		t[size+i] = v
		in.WriteString(strconv.FormatInt(v, 10) + " ")
	}
	in.WriteString("\n")
	for i := size - 1; i >= 1; i-- {
		t[i] = min(t[2*i], t[2*i+1])
	}
	var answers []string
	for i := 0; i < q; i++ {
		if r.Intn(2) == 0 {
			k, x := r.Intn(n), r.Int63n(1000000001)
			in.WriteString("1 " + strconv.Itoa(k) + " " + strconv.FormatInt(x, 10) + "\n")
			k += size
			t[k] = x
			for k > 1 {
				k >>= 1
				t[k] = min(t[2*k], t[2*k+1])
			}
			continue
		}
		l := r.Intn(n)
		rr := l + 1 + r.Intn(n-l)
		in.WriteString("2 " + strconv.Itoa(l) + " " + strconv.Itoa(rr) + "\n")
		res := inf
		for a, b := l+size, rr+size; a < b; a, b = a>>1, b>>1 {
			if a&1 == 1 {
				res = min(res, t[a])
				a++
			}
			if b&1 == 1 {
				b--
				res = min(res, t[b])
			}
		}
		answers = append(answers, strconv.FormatInt(res, 10))
	}
	return in.String(), strings.Join(answers, "\n") + "\n"
}
