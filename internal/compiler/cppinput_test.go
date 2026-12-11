package compiler

import (
	"bytes"
	"errors"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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
	var stdout, stderr bytes.Buffer
	run := exec.Command(binPath)
	run.Stdin = strings.NewReader(input)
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
		t.Fatalf("input %q differs\nC++: exit %d stdout %q stderr %q\ninterp: exit %d stdout %q stderr %q",
			input, status, stdout.String(), stderr.String(), wantStatus, wantOut, wantErr)
	}
}
