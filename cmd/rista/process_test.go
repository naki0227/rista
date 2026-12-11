package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// asCommand, set to asCommandToken, makes the test binary act as the rista
// command, so that the tests below run it as a separate process: the real
// standard streams and exit status of the OS, without go build
// (docs/adr/0023-ci-browser-and-platforms.md). The token, not just "1", keeps
// a variable inherited from a developer's shell from turning go test into
// the command.
const (
	asCommand      = "RISTA_TEST_AS_COMMAND"
	asCommandToken = "run-main-of-cmd-rista-test"
)

func TestMain(m *testing.M) {
	if os.Getenv(asCommand) == asCommandToken {
		main()
	}
	os.Exit(m.Run())
}

// runProcess runs the test binary as rista with args and stdin (a file, or
// empty when stdinPath is "") and returns the exit status and the bytes of
// standard output and standard error.
func runProcess(t *testing.T, stdinPath string, args ...string) (int, []byte, []byte) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), asCommand+"="+asCommandToken)
	if stdinPath != "" {
		f, err := os.Open(stdinPath)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		cmd.Stdin = f
	}
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, out.Bytes(), errOut.Bytes()
	case errors.As(err, &exit):
		return exit.ExitCode(), out.Bytes(), errOut.Bytes()
	}
	t.Fatalf("rista %v: %v", args, err)
	return 0, nil, nil
}

// TestExamplesProcess runs every example as TestExamples does, but as a
// process: standard output must be <name>.out byte for byte (no CRLF on
// any OS), standard error empty and the exit status 0.
func TestExamplesProcess(t *testing.T) {
	for _, path := range examplePaths(t) {
		base := strings.TrimSuffix(path, ".rist")
		input := ""
		if _, err := os.Stat(base + ".in"); err == nil {
			input = base + ".in"
		}
		want, err := os.ReadFile(base + ".out")
		if err != nil {
			t.Fatal(err)
		}
		code, out, errOut := runProcess(t, input, "run", path)
		if code != 0 || len(errOut) != 0 || !bytes.Equal(out, want) {
			t.Errorf("%s: exit %d, stderr %q, stdout %q; want 0, empty and %s.out", path, code, errOut, out, base)
		}
	}
}

// TestExitStatusProcess checks the documented exit statuses as the OS
// reports them: 1 for compile and runtime errors, 2 for usage errors.
func TestExitStatusProcess(t *testing.T) {
	file := filepath.Join(t.TempDir(), "overflow.rist")
	if err := os.WriteFile(file, []byte("m := 9223372036854775807᛬print(m)᛬print(m + 1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runProcess(t, "", "run", file); code != 1 || string(out) != "9223372036854775807\n" ||
		string(errOut) != file+":1:43: integer overflow: the result is outside the Int range\n" {
		t.Errorf("runtime error: %d %q %q", code, out, errOut)
	}
	if code, _, errOut := runProcess(t, "", "run", "-pack", "no-such-pack", file); code != 2 || len(errOut) == 0 {
		t.Errorf("unknown pack: %d %q", code, errOut)
	}
	if code, _, errOut := runProcess(t, ""); code != 2 || !strings.HasPrefix(string(errOut), "usage:") {
		t.Errorf("no arguments: %d %q", code, errOut)
	}
}
