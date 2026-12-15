package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/arrays"
)

// budgetGen builds random programs that make arrays, heaps, sets, maps and
// objects in every way that counts against the element budget (ADR 0008;
// ADR 0024, D0024-17 (b)) and keeps its own count of them, with the costs
// of package arrays. The program ends with fill(n ᛫ FALSE), n chosen so
// that the run ends a few elements below, at or above the budget: the
// interpreter must stop exactly when the count says so, and the generated
// C++ must stop at the same place with the same diagnostic.
type budgetGen struct {
	rng   *rand.Rand
	b     strings.Builder
	names int
	cost  int
	arrs  []string       // []Int
	lens  map[string]int // the length of every []Int and Heap[Int]
	heaps []string       // Heap[Int]
	sets  []string
	maps  []string
	keys  map[string]map[int]bool // the keys of every set and map
	grids map[string][]int        // the lengths of the rows of every [][]Int
	gs    []string                // [][]Int, in the order made
}

const budgetClass = "CLASS C { a []Int }\n"

func (g *budgetGen) name(p string) string {
	g.names++
	return p + strconv.Itoa(g.names)
}

func (g *budgetGen) line(format string, args ...any) {
	fmt.Fprintf(&g.b, format+"᛬\n", args...)
}

func (g *budgetGen) pick(xs []string) string { return xs[g.rng.Intn(len(xs))] }

// newArray declares a []Int of n elements made by what (already counted).
func (g *budgetGen) newArray(what string, n int) {
	a := g.name("a")
	g.line("%s := %s", a, what)
	g.arrs = append(g.arrs, a)
	g.lens[a] = n
}

func (g *budgetGen) stmt() {
	ac, sk, mk := arrays.ArrayCost, arrays.SetKeyCost, arrays.MapKeyCost
	switch k := g.rng.Intn(16); {
	case k == 0 || len(g.arrs) == 0:
		n := 1 + g.rng.Intn(5)
		elems := make([]string, n)
		for i := range elems {
			elems[i] = strconv.Itoa(g.rng.Intn(10))
		}
		g.cost += n + ac
		g.newArray("["+strings.Join(elems, "᛫ ")+"]", n)
	case k == 1:
		a := g.name("a")
		g.line("VAR %s []Int", a)
		g.cost += ac
		g.arrs, g.lens[a] = append(g.arrs, a), 0
	case k == 2:
		h := g.name("h")
		g.line("VAR %s Heap[Int]", h)
		g.cost += ac
		g.heaps, g.lens[h] = append(g.heaps, h), 0
	case k == 3:
		s := g.name("s")
		g.line("VAR %s Set[Int]", s)
		g.cost += ac
		g.sets, g.keys[s] = append(g.sets, s), map[int]bool{}
	case k == 4:
		m := g.name("m")
		g.line("VAR %s Map[Int]Int", m)
		g.cost += ac
		g.maps, g.keys[m] = append(g.maps, m), map[int]bool{}
	case k == 5:
		a := g.pick(g.arrs)
		g.line("push(%s᛫ %d)", a, g.rng.Intn(10))
		g.cost++
		g.lens[a]++
	case k == 6 && len(g.heaps) > 0:
		h := g.pick(g.heaps)
		g.line("push(%s᛫ %d)", h, g.rng.Intn(10))
		g.cost++
		g.lens[h]++
	case k == 7 && len(g.sets) > 0:
		s, key := g.pick(g.sets), g.rng.Intn(5)
		g.line("add(%s᛫ %d)", s, key)
		if !g.keys[s][key] {
			g.cost += sk
			g.keys[s][key] = true
		}
	case k == 8 && len(g.maps) > 0:
		m, key := g.pick(g.maps), g.rng.Intn(5)
		g.line("%s[%d] = %d", m, key, g.rng.Intn(10))
		if !g.keys[m][key] {
			g.cost += mk
			g.keys[m][key] = true
		}
	case k == 9 && len(g.sets)+len(g.maps) > 0:
		c := g.pick(append(append([]string(nil), g.sets...), g.maps...))
		n := len(g.keys[c])
		g.cost += n + ac
		g.newArray("keys("+c+")", n)
	case k == 10:
		n := g.rng.Intn(7)
		g.cost += n + ac
		g.line("%s := chars(᚛%s᚜)", g.name("t"), strings.Repeat("ᚱ", n)) // a []String
	case k == 11:
		a := g.pick(g.arrs)
		g.cost += g.lens[a] + ac
		g.newArray("copy("+a+")", g.lens[a])
	case k == 12 && len(g.sets)+len(g.maps) > 0:
		c := g.pick(append(append([]string(nil), g.sets...), g.maps...))
		per := sk
		if strings.HasPrefix(c, "m") {
			per = mk
		}
		g.cost += per*len(g.keys[c]) + ac
		g.line("%s := copy(%s)", g.name("x"), c)
	case k == 13:
		a, n := g.pick(g.arrs), g.rng.Intn(4)
		rows := make([]int, n)
		g.cost += n + ac
		for i := range rows {
			rows[i] = g.lens[a]
			g.cost += g.lens[a] + ac
		}
		v := g.name("g")
		g.line("%s := fill(%d᛫ %s)", v, n, a)
		g.grids[v], g.gs = rows, append(g.gs, v)
	case k == 14 && len(g.gs) > 0:
		v := g.pick(g.gs)
		g.cost += len(g.grids[v]) + ac
		for _, r := range g.grids[v] {
			g.cost += r + ac
		}
		g.line("%s := copy(%s)", g.name("x"), v)
	case k == 15:
		n := g.rng.Intn(4)
		g.cost += n + ac + 1 + ac
		g.line("%s := C(fill(%d᛫ 0))", g.name("o"), n)
	default:
		g.line("print(len(%s))", g.pick(g.arrs))
	}
}

// program returns the program and whether it must stop at its last line.
func (g *budgetGen) program() (string, bool) {
	g.lens, g.keys, g.grids = map[string]int{}, map[string]map[int]bool{}, map[string][]int{}
	g.b.WriteString(budgetClass)
	for i := 5 + g.rng.Intn(20); i > 0; i-- {
		g.stmt()
	}
	delta := g.rng.Intn(5) - 2
	n := arrays.DefaultElements - arrays.ArrayCost - g.cost + delta
	g.line("print(len(fill(%d᛫ FALSE)))", n)
	return g.b.String(), delta > 0
}

// TestCPPDifferentialBudget runs budgetGen programs in the interpreter
// and as C++: both stop at the same place with the same diagnostic, and
// the interpreter stops exactly when the generator's count passes the
// budget. Like TestCPPDifferential it runs only when RISTA_CPP_DIFF is
// set; it runs at most 40 programs, as each makes about 2^24 elements.
func TestCPPDifferentialBudget(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	n = min(n, 40)
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	seed := int64(77)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed += s
	}
	dir := t.TempDir()
	stopped := 0
	for i := 0; i < n; i++ {
		g := &budgetGen{rng: rand.New(rand.NewSource(seed + int64(i)))}
		src, over := g.program()
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("generated program does not compile: %v\n%s", err, src)
		}
		wantOut, runErr := c.Run()
		wantErr, wantStatus := "", 0
		if runErr != nil {
			wantErr, wantStatus = runErr.Error()+"\n", 1
			stopped++
		}
		last := strings.Count(src, "\n")
		if want := ""; over {
			want = fmt.Sprintf("%d:11: %s\n", last, arrays.ElementLimitMessage(arrays.DefaultElements))
			if wantErr != want {
				t.Fatalf("program %d: interpreter error %q, want %q\n%s", i, wantErr, want, src)
			}
		} else if wantErr != "" {
			t.Fatalf("program %d: interpreter error %q, want none\n%s", i, wantErr, src)
		}
		bin := filepath.Join(dir, fmt.Sprintf("b%d", i))
		if err := os.WriteFile(bin+".cpp", []byte(c.CPP()), 0o644); err != nil {
			t.Fatal(err)
		}
		build := exec.Command(cxx, "-std=c++20", "-O1", "-Wall", "-Wextra", "-Wpedantic", "-Werror",
			"-fsanitize=undefined", "-fno-sanitize-recover=all", bin+".cpp", "-o", bin)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("C++ build failed: %v\n%s\n%s", err, out, src)
		}
		var stdout, stderr bytes.Buffer
		run := exec.Command(bin)
		run.Stdout, run.Stderr = &stdout, &stderr
		status := 0
		if err := run.Run(); err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatal(err)
			}
			status = exit.ExitCode()
		}
		if stdout.String() != wantOut || stderr.String() != wantErr || status != wantStatus {
			t.Fatalf("program %d differs\nsource:\n%s\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
				i, src, status, stdout.String(), stderr.String(), wantStatus, wantOut, wantErr)
		}
	}
	t.Logf("%d programs, %d stopped by the budget", n, stopped)
}
