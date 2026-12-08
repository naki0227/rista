package compiler

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// speedCases are programs that the generated C++ once ran far too slowly
// for a contest judge (G-3, G-4 and G-8 of docs/atcoder-gaps.md), with
// their input, made here, and a limit. The times of 2026-12-08 (g++ 13.3
// -O2, one machine) before and after the fix are in the comments; the
// limits leave room for a slower machine and still fail the old code.
var speedCases = []struct {
	name  string
	src   string // the program, or a path under examples/ when it ends in .rist
	input func(r *rand.Rand) string
	want  func(input string) string // the output; the inputs are past the interpreter's limits
	limit time.Duration
}{
	// Breadth-first search on a 100×10,000 grid of []String, g[ny][nx]:
	// every read copied the row. 4.35 s → 0.11 s.
	{"grid_bfs", "../../examples/atcoder/grid_bfs.rist", func(r *rand.Rand) string {
		var b strings.Builder
		b.WriteString("100 10000\n")
		for y := 0; y < 100; y++ {
			for x := 0; x < 10000; x++ {
				c := byte('.')
				if r.Intn(5) == 0 && x+y > 0 && x+y < 10098 {
					c = '#'
				}
				b.WriteByte(c)
			}
			b.WriteByte('\n')
		}
		return b.String()
	}, bfsAnswer, 2 * time.Second},
	// Every character of a 100,000-character row through g[0][c]:
	// 18 s (4.5 s for 50,000) → 0.01 s.
	{"row_scan", `VAR g []String᛬
push(g᛫ readString())᛬
n := 0᛬
VAR c Int᛬
FOR c < len(g[0]) {
    IF g[0][c] == ᚛#᚜ { n = n + 1 }᛬
    c = c + 1᛬
}
print(n)᛬`, func(r *rand.Rand) string { return randomWord(r, "#.", 100000) + "\n" }, countOf('#'), 2 * time.Second},
	// The same with predeclared functions in the index, g[0][min(c, len(g[0]) - 1)],
	// on 200,000 characters: more than 60 s before the fix, 4.7 s while
	// every call (len and min too) made the C++ copy the row, now 0.01 s.
	{"row_scan_builtin", `VAR g []String᛬
push(g᛫ readString())᛬
n := 0᛬
VAR c Int᛬
FOR c < len(g[0]) {
    IF g[0][min(c᛫ len(g[0]) - 1)] == ᚛#᚜ { n = n + 1 }᛬
    c = c + 1᛬
}
print(n)᛬`, func(r *rand.Rand) string { return randomWord(r, "#.", 200000) + "\n" }, countOf('#'), 2 * time.Second},
	// A String parameter, 200,000 calls with a 200,000-character String:
	// every call copied it. About 4.8 s (0.30 s for 50,000) → 0.01 s.
	{"string_param", `FUNC isA(s String᛫ i Int) Bool { RETURN s[i] == ᚛a᚜᛬ }
s := readString()᛬
n := 0᛬
VAR i Int᛬
FOR i < len(s) {
    IF isA(s᛫ i) { n = n + 1 }᛬
    i = i + 1᛬
}
print(n)᛬`, func(r *rand.Rand) string { return randomWord(r, "ab", 200000) + "\n" }, countOf('a'), 2 * time.Second},
}

// readSumProgram reads 2×10^6 Ints and prints their sum. readSumRef does
// the same in plain C++ with fread; the generated C++ must take at most
// readSumFactor times as long, plus readSumSlack. On 2026-12-08: the
// reference 0.04 s, the generated C++ 0.60 s before (std::cout and
// std::cin synchronized with stdio, a std::string for every word) and
// 0.14-0.18 s after; the new code with stdio still synchronized takes
// 0.60 s. The limit (about 0.5 s) leaves about 3 times the new time for a
// noisy machine and still fails a lost sync_with_stdio(false). It cannot
// leave more: the old code is only about 4 times slower.
const readSumProgram = `n := readInt()᛬
s := 0᛬
VAR i Int᛬
FOR i < n {
    s = s + readInt()᛬
    i = i + 1᛬
}
print(s)᛬`

const readSumRef = `#include <cstdint>
#include <cstdio>
int main() {
    static char buf[1 << 16];
    std::int64_t sum = 0, cur = 0;
    bool neg = false, in = false, first = true;
    std::size_t got;
    while ((got = std::fread(buf, 1, sizeof buf, stdin)) > 0) {
        for (std::size_t i = 0; i < got; ++i) {
            const char c = buf[i];
            if (c == '-') {
                neg = in = true;
            } else if (c >= '0' && c <= '9') {
                cur = cur * 10 + (c - '0');
                in = true;
            } else if (in) {
                if (!first) {
                    sum += neg ? -cur : cur;
                }
                first = false;
                cur = 0;
                neg = in = false;
            }
        }
    }
    std::printf("%lld\n", static_cast<long long>(sum));
}
`

const (
	readSumCount  = 2000000
	readSumFactor = 10
	readSumSlack  = 100 * time.Millisecond
)

// countOf returns the number of c in the input, as a line.
func countOf(c byte) func(string) string {
	return func(input string) string { return fmt.Sprintln(strings.Count(input, string(c))) }
}

// bfsAnswer returns what grid_bfs.rist prints: the distance from the top
// left to the bottom right cell, or -1.
func bfsAnswer(input string) string {
	lines := strings.Fields(input)
	h, _ := strconv.Atoi(lines[0])
	w, _ := strconv.Atoi(lines[1])
	g := lines[2:]
	dist := make([]int, h*w)
	for i := range dist {
		dist[i] = -1
	}
	var q []int
	if g[0][0] == '.' {
		dist[0] = 0
		q = append(q, 0)
	}
	for head := 0; head < len(q); head++ {
		y, x := q[head]/w, q[head]%w
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			ny, nx := y+d[0], x+d[1]
			if ny >= 0 && ny < h && nx >= 0 && nx < w && g[ny][nx] == '.' && dist[ny*w+nx] < 0 {
				dist[ny*w+nx] = dist[q[head]] + 1
				q = append(q, ny*w+nx)
			}
		}
	}
	return fmt.Sprintln(dist[h*w-1])
}

func randomWord(r *rand.Rand, alphabet string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

// TestCPPSpeed builds the generated C++ of speedCases with -O2, as a
// contest judge does, and fails when a run takes longer than its limit or
// prints a wrong answer. Like TestCPPDifferential it
// runs only when RISTA_CPP_DIFF is set; the best of three runs counts.
func TestCPPSpeed(t *testing.T) {
	if n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF")); n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	dir := t.TempDir()
	r := rand.New(rand.NewSource(1))
	for _, tc := range speedCases {
		src := tc.src
		if strings.HasSuffix(src, ".rist") {
			src = readFile(t, src)
		}
		input := tc.input(r)
		c, err := Compile(src)
		if err != nil {
			t.Fatal(err)
		}
		bin := buildFast(t, dir, tc.name, c.CPP())
		got, took := timeRun(t, bin, input, tc.limit)
		t.Logf("%s: %v (limit %v)", tc.name, took, tc.limit)
		if took > tc.limit {
			t.Errorf("%s: the generated C++ took %v, more than %v", tc.name, took, tc.limit)
		} else if want := tc.want(input); got != want {
			t.Errorf("%s: C++ printed %q, want %q", tc.name, got, want)
		}
	}

	var in strings.Builder
	in.WriteString(strconv.Itoa(readSumCount) + "\n")
	sum := int64(0)
	for i := 0; i < readSumCount; i++ {
		v := r.Int63n(2000000001) - 1000000000
		sum += v
		in.WriteString(strconv.FormatInt(v, 10) + "\n")
	}
	c, err := Compile(readSumProgram)
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintln(sum)
	refOut, ref := timeRun(t, buildFast(t, dir, "readsum_ref", readSumRef), in.String(), time.Minute)
	limit := readSumFactor*ref + readSumSlack
	got, took := timeRun(t, buildFast(t, dir, "readsum", c.CPP()), in.String(), limit)
	t.Logf("read %d Ints: %v, plain C++ %v (limit %v)", readSumCount, took, ref, limit)
	if took > limit {
		t.Errorf("reading %d Ints took %v, more than %v", readSumCount, took, limit)
	} else if got != want || refOut != want {
		t.Errorf("read %d Ints: C++ printed %q, plain C++ %q, want %q", readSumCount, got, refOut, want)
	}
}

// buildFast compiles a C++ source with -O2 and no sanitizers.
func buildFast(t *testing.T, dir, name, src string) string {
	t.Helper()
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	cppPath, binPath := filepath.Join(dir, name+".cpp"), filepath.Join(dir, name)
	if err := os.WriteFile(cppPath, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(cxx, "-std=c++20", "-O2", cppPath, "-o", binPath).CombinedOutput(); err != nil {
		t.Fatalf("%s: C++ build failed: %v\n%s", name, err, out)
	}
	return binPath
}

// timeRun runs bin on input three times and returns its standard output
// and the shortest time. A run is stopped at three times limit, so that
// a slow program fails soon.
func timeRun(t *testing.T, bin, input string, limit time.Duration) (string, time.Duration) {
	t.Helper()
	best := time.Duration(1<<63 - 1)
	out := ""
	for k := 0; k < 3; k++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*limit)
		cmd := exec.CommandContext(ctx, bin)
		cmd.Stdin = strings.NewReader(input)
		var stdout strings.Builder
		cmd.Stdout = &stdout
		start := time.Now()
		err := cmd.Run()
		took := time.Since(start)
		cancel()
		if ctx.Err() != nil {
			return stdout.String(), took
		}
		if err != nil {
			t.Fatalf("%s: %v", filepath.Base(bin), err)
		}
		out = stdout.String()
		best = min(best, took)
	}
	return out, best
}
