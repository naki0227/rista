package compiler

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	rejected, limited, failing := 0, 0, 0
	for i := range progs {
		p := &progs[i]
		for try := 0; ; try++ {
			p.seed = seed + int64(i) + int64(try)*1_000_003
			g := &progGen{rng: rand.New(rand.NewSource(p.seed)), classes: true, records: i%3 == 1, collections: i%4 == 2}
			p.src = g.program()
			c, err := Compile(p.src)
			if err != nil {
				if try < 50 && (strings.Contains(err.Error(), "constant integer overflow") || strings.Contains(err.Error(), "division by zero") ||
					strings.Contains(err.Error(), "shift count out of range")) {
					rejected++
					continue
				}
				t.Fatalf("generated program (seed %d) does not compile: %v\n%s", p.seed, err, p.src)
			}
			out, runErr := c.Run()
			if runErr != nil && strings.Contains(runErr.Error(), "limit exceeded") && !strings.Contains(runErr.Error(), "array limit") && try < 50 {
				limited++
				continue
			}
			p.wantOut, p.cpp = out, c.CPP()
			if runErr != nil {
				p.wantErr, p.wantStatus = runErr.Error()+"\n", 1
				failing++
			}
			break
		}
	}
	t.Logf("%d programs compared (%d stopped with a run-time error); replaced: %d rejected at compile time (constant overflow, division by zero or shift count), %d stopped on a limit only the interpreter has",
		n, failing, rejected, limited)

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
