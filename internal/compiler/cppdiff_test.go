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
)

// TestCPPDifferential generates random well-typed programs and checks that
// the compiled C++ and the interpreter agree on stdout, stderr and exit
// status. It needs a C++ compiler and is skipped unless RISTA_CPP_DIFF is set
// to the number of programs (CI runs it in the cpp job).
func TestCPPDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	seed := int64(1)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed = s
	}
	dir := t.TempDir()
	skipped, failing := 0, 0
	defer func() {
		t.Logf("%d programs compared (%d stopped with a run-time error); %d generated programs were rejected at compile time (constant overflow, division by zero or shift count) and replaced", n, failing, skipped)
	}()
	for i := 0; i < n; i++ {
		// A program the checker rejects is replaced by another with a derived seed, so that every one of
		// the n slots reaches the comparison. The seed in a failure message is the one that was compared.
		var src string
		var c *Compiled
		var err error
		ps := seed + int64(i)
		for try := 0; ; try++ {
			ps = seed + int64(i) + int64(try)*1_000_003
			g := &progGen{rng: rand.New(rand.NewSource(ps)), records: i%2 == 1, collections: i%4 >= 2}
			src = g.program()
			c, err = Compile(src)
			if err != nil && try < 50 && (strings.Contains(err.Error(), "constant integer overflow") || strings.Contains(err.Error(), "division by zero") ||
				strings.Contains(err.Error(), "shift count out of range")) {
				skipped++
				continue
			}
			break
		}
		if err != nil {
			t.Fatalf("generated program (seed %d) does not compile: %v\n%s", ps, err, src)
		}
		wantOut, runErr := c.Run()
		wantErr, wantStatus := "", 0
		if runErr != nil {
			wantErr, wantStatus = runErr.Error()+"\n", 1
			failing++
		}

		cppPath := filepath.Join(dir, fmt.Sprintf("p%d.cpp", i))
		binPath := filepath.Join(dir, fmt.Sprintf("p%d", i))
		if err := os.WriteFile(cppPath, []byte(c.CPP()), 0o644); err != nil {
			t.Fatal(err)
		}
		build := exec.Command(cxx, "-std=c++20", "-Wall", "-Wextra", "-Wpedantic", "-Werror",
			"-fsanitize=undefined", "-fno-sanitize-recover=all", cppPath, "-o", binPath)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("C++ build failed: %v\n%s\n%s", err, out, src)
		}
		var stdout, stderr bytes.Buffer
		run := exec.Command(binPath)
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
			t.Fatalf("program %d (seed %d) differs\nsource:\n%s\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
				i, ps, src, status, stdout.String(), stderr.String(), wantStatus, wantOut, wantErr)
		}
	}
}
