package compiler

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// TestCPPClassDifferential is TestCPPDifferential for programs with CLASS
// and INTERFACE (ADR 0024, 段階 6; proggen_classes_test.go): fields of
// every kind, constructors, field reads and writes on NIL, methods with
// SELF, dynamic dispatch through interfaces and == on objects. The
// compiled C++ and the interpreter must agree on stdout, stderr and exit
// status. It runs only when RISTA_CPP_DIFF is set; RISTA_CPP_DIFF_SEED
// sets the first seed.
//
// A program the checker rejects (constant overflow, division by zero or
// shift count) is replaced, as in TestCPPDifferential, and so is one that
// stops on a limit only the interpreter has (ADR 0005; the element budget
// is shared and compared). The programs are built and run on all CPUs.
//
// It compares RISTA_CPP_DIFF/2 programs (rounded up): a program with
// classes takes about 1 s of the C++ compiler (the headers of std::deque
// and std::map), and the CI job runs this test with the others at 200
// (about 30 s on 4 CPUs, 2026-12-14).
func TestCPPClassDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	n = (n + 1) / 2
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	seed := int64(1)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed = s
	}
	type prog struct {
		seed                int64
		src, cpp            string
		wantOut, wantErr    string
		wantStatus          int
		out, errOut, failed string
		status              int
	}
	progs := make([]prog, n)
	var st classGenStats
	for i := range progs {
		p := &progs[i]
		var c *Compiled
		var runErr error
		p.seed, p.src, c, p.wantOut, runErr = genClassProgram(t, seed, i, &st)
		p.cpp = c.CPP()
		if runErr != nil {
			p.wantErr, p.wantStatus = runErr.Error()+"\n", 1
		}
	}
	t.Logf("%d programs compared (RISTA_CPP_DIFF/2): %d stopped with a run-time error, %d ran a method of the probe, %d dispatched one call to two classes; replaced: %d rejected at compile time (constant overflow, division by zero or shift count), %d stopped on a limit only the interpreter has",
		n, st.failing, st.probed, st.poly, st.rejected, st.limited)
	st.floor(t, n)

	dir := t.TempDir()
	work := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range work {
				p := &progs[i]
				cppPath, binPath := filepath.Join(dir, fmt.Sprintf("p%d.cpp", i)), filepath.Join(dir, fmt.Sprintf("p%d", i))
				if err := os.WriteFile(cppPath, []byte(p.cpp), 0o644); err != nil {
					p.failed = err.Error()
					continue
				}
				build := exec.Command(cxx, "-std=c++20", "-Wall", "-Wextra", "-Wpedantic", "-Werror",
					"-fsanitize=undefined", "-fno-sanitize-recover=all", cppPath, "-o", binPath)
				if out, err := build.CombinedOutput(); err != nil {
					p.failed = fmt.Sprintf("C++ build failed: %v\n%s", err, out)
					continue
				}
				var err error
				p.out, p.errOut, p.status, err = runBoundedErr(binPath, "", fmt.Sprintf("\nprogram %d, seed %d (the same run again: RISTA_CPP_DIFF_SEED=%d RISTA_CPP_DIFF=%d):\n%s", i, p.seed, seed, 2*(i+1), p.src))
				if err != nil {
					p.failed = err.Error()
				}
				os.Remove(binPath)
			}
		}()
	}
	for i := range progs {
		work <- i
	}
	close(work)
	wg.Wait()
	for i, p := range progs {
		if p.failed != "" {
			t.Fatalf("program %d (seed %d): %s\n%s", i, p.seed, p.failed, p.src)
		}
		if p.out != p.wantOut || p.errOut != p.wantErr || p.status != p.wantStatus {
			t.Fatalf("program %d (seed %d; the same run again: RISTA_CPP_DIFF_SEED=%d RISTA_CPP_DIFF=%d) differs\nsource:\n%s\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
				i, p.seed, seed, 2*(i+1), p.src, p.status, p.out, p.errOut, p.wantStatus, p.wantOut, p.wantErr)
		}
	}
}

// classGenStats counts what genClassProgram made and what the
// interpreter did with it.
type classGenStats struct {
	rejected, limited, failing, probed, poly int
}

// genClassProgram generates program i of a class run from seed, as
// TestCPPClassDifferential compares it, and runs it in the interpreter. A
// program the checker rejects for constant overflow, division by zero or
// shift count, or that stops on a limit only the interpreter has (ADR
// 0005; the array limit is shared), is replaced, at most 50 times.
func genClassProgram(t *testing.T, seed int64, i int, st *classGenStats) (int64, string, *Compiled, string, error) {
	for try := 0; ; try++ {
		s := seed + int64(i) + int64(try)*1_000_003
		g := &progGen{rng: rand.New(rand.NewSource(s)), classes: true, records: i%3 == 1, collections: i%4 == 2}
		src := g.program()
		c, err := Compile(src)
		if err != nil {
			if try < 50 && (strings.Contains(err.Error(), "constant integer overflow") || strings.Contains(err.Error(), "division by zero") ||
				strings.Contains(err.Error(), "shift count out of range")) {
				st.rejected++
				continue
			}
			t.Fatalf("generated program (seed %d) does not compile: %v\n%s", s, err, src)
		}
		out, runErr := c.Run()
		if runErr != nil && strings.Contains(runErr.Error(), "limit exceeded") && !strings.Contains(runErr.Error(), "array limit") && try < 50 {
			st.limited++
			continue
		}
		if runErr != nil {
			st.failing++
		}
		lines := strings.Split(out, "\n")
		if slices.Contains(lines, probeMark) {
			st.probed++
		}
		if slices.Contains(lines, polyMark) {
			st.poly++
		}
		return s, src, c, out, runErr
	}
}

// floor fails when too few of n programs reach class code at run time, so
// that the differential test cannot quietly compare only programs that
// stop before their methods. Over 2,000 programs from each of the seeds 1,
// 100000, 200000 and 3000000 the generator made 53–54% and 10.6–11.3%
// (2026-12-14); the floors are far enough below that a run of 100
// programs from another seed does not fail by chance. Runs of fewer than
// 100 programs are too small to judge.
func (st *classGenStats) floor(t *testing.T, n int) {
	t.Helper()
	if n < 100 {
		return
	}
	if st.probed*100 < n*probeFloor {
		t.Errorf("only %d of %d programs ran a method of the probe (want at least %d%%)", st.probed, n, probeFloor)
	}
	if st.poly*100 < n*polyFloor {
		t.Errorf("only %d of %d programs dispatched one call to two classes (want at least %d%%)", st.poly, n, polyFloor)
	}
}

// probeFloor and polyFloor are the least shares (in %) of compared class
// programs that must run a method of the probe and dispatch one call to
// two classes.
const probeFloor, polyFloor = 35, 3

// TestClassProgramsReachMethods runs the class programs of
// TestCPPClassDifferential in the interpreter only, without a C++
// compiler, and checks that enough of them run methods and interface
// dispatch (review of 2026-12-14: before the probe, one program in eight
// ran a method and polymorphic dispatch almost never ran).
func TestClassProgramsReachMethods(t *testing.T) {
	const n = 300
	var st classGenStats
	for i := 0; i < n; i++ {
		genClassProgram(t, 1, i, &st)
	}
	t.Logf("%d programs: %d stopped with a run-time error, %d ran a method of the probe, %d dispatched one call to two classes", n, st.failing, st.probed, st.poly)
	st.floor(t, n)
}
