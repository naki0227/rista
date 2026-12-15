package compiler

import (
	"bytes"
	"context"
	"errors"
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

// TestCPPInputDifferential feeds random inputs to one compiled program and
// checks that the C++ input helpers agree with the interpreter on UTF-8
// validation, word splitting, readLine and integer parsing (ADR 0007).
// Like TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPInputDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	src := "print(readInt())᛬ print(readLine())᛬ s := readString()᛬ print(s)᛬ print(len(s))᛬ print(readLine())᛬ print(readInt())"
	c, binPath := buildCPP(t, src)
	rng := rand.New(rand.NewSource(1))
	// Pieces that hit the edges: signs, digits near the Int range, spaces
	// and line ends, and bytes around every UTF-8 boundary.
	pieces := []string{"0", "7", "-", "+", "9223372036854775807", "9223372036854775808",
		"-9223372036854775808", "-9223372036854775809", "99999999999999999999", "000000000000000000000", "x", "ᚠ", " ", "\t", "\n", "\r\n", "\r",
		"\x7f", "\x80", "\xbf", "\xc1\xbf", "\xc2\x80", "\xdf\xbf", "\xe0\x9f\xbf", "\xe0\xa0\x80",
		"\xed\x9f\xbf", "\xed\xa0\x80", "\xef\xbf\xbf", "\xf0\x8f\xbf\xbf", "\xf0\x90\x80\x80",
		"\xf4\x8f\xbf\xbf", "\xf4\x90\x80\x80", "\xf5", "\xff", "\xe2\x82"}
	for i := 0; i < n*10; i++ {
		var in bytes.Buffer
		for k := rng.Intn(12); k >= 0; k-- {
			in.WriteString(pieces[rng.Intn(len(pieces))])
		}
		sameAsInterp(t, c, binPath, in.String())
	}
}

// buildCPP compiles src and builds its C++ with the C++ compiler in CXX.
func buildCPP(t *testing.T, src string) (*Compiled, string) {
	t.Helper()
	cxx := os.Getenv("CXX")
	if cxx == "" {
		cxx = "c++"
	}
	c, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cppPath, binPath := filepath.Join(dir, "p.cpp"), filepath.Join(dir, "p")
	if err := os.WriteFile(cppPath, []byte(c.CPP()), 0o644); err != nil {
		t.Fatal(err)
	}
	build := exec.Command(cxx, "-std=c++20", "-Wall", "-Wextra", "-Wpedantic", "-Werror",
		"-fsanitize=address,undefined", "-fno-sanitize-recover=all", cppPath, "-o", binPath)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("C++ build failed: %v\n%s", err, out)
	}
	return c, binPath
}

// sameAsInterp runs the built program on input and fails unless it prints,
// reports and exits like the interpreter.
func sameAsInterp(t *testing.T, c *Compiled, binPath, input string) {
	t.Helper()
	wantOut, runErr := c.RunInput(input)
	wantErr, wantStatus := "", 0
	if runErr != nil {
		wantErr, wantStatus = runErr.Error()+"\n", 1
	}
	stdout, stderr, status := runBounded(t, binPath, input, "")
	if stdout != wantOut || stderr != wantErr || status != wantStatus {
		t.Fatalf("input %q differs\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
			input, status, stdout, stderr, wantStatus, wantOut, wantErr)
	}
}

// runLimit bounds one run of a built program. A run of these tests takes
// milliseconds; a run that reaches the limit is reported with its input, so
// that a hang names the program and the input instead of ending in the CI
// job's timeout (a CI run on 2026-12-14 stopped for 8 minutes in one test).
const runLimit = 60 * time.Second

// runBounded runs binPath on input and returns what it printed and its exit status. what names
// the program in a failure (the seed and source of a generated one), so that a hang can be run again.
func runBounded(t *testing.T, binPath, input, what string) (string, string, int) {
	t.Helper()
	stdout, stderr, status, err := runBoundedErr(binPath, input, what)
	if err != nil {
		t.Fatal(err)
	}
	return stdout, stderr, status
}

// runBoundedErr is runBounded for another goroutine than the test's: it
// returns the failure instead of reporting it.
func runBoundedErr(binPath, input, what string) (string, string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runLimit)
	defer cancel()
	var stdout, stderr bytes.Buffer
	run := exec.CommandContext(ctx, binPath)
	run.Stdin = strings.NewReader(input)
	run.Stdout, run.Stderr = &stdout, &stderr
	start := time.Now()
	err := run.Run()
	if ctx.Err() != nil {
		return "", "", 0, fmt.Errorf("the C++ program ran longer than %v (stopped after %v) on input %q%s", runLimit, time.Since(start), input, what)
	}
	status := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return "", "", 0, err
		}
		status = exit.ExitCode()
	}
	return stdout.String(), stderr.String(), status, nil
}
