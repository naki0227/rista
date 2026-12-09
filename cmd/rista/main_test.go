package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func call(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRun(t *testing.T) {
	code, out, errOut := call(t, "x := 7 - 3᛬print(x)᛬print(x > 3)", "run", "-")
	if code != 0 || out != "4\ntrue\n" || errOut != "" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestRunRuntimeError(t *testing.T) {
	code, out, errOut := call(t, "m := 9223372036854775807᛬print(m)᛬print(m + 1)", "run", "-")
	if code != 1 || out != "9223372036854775807\n" || errOut != "<stdin>:1:43: integer overflow: the result is outside the Int range\n" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestRunInput(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sum.rist")
	if err := os.WriteFile(path, []byte("print(readInt() + readInt())᛬print(readLine())"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := call(t, "2 3\nrune line\n", "run", path)
	if code != 0 || out != "5\nrune line\n" || errOut != "" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
	// With the source on standard input, the program's input is empty.
	code, out, errOut = call(t, "print(1)᛬print(readInt())", "run", "-")
	if code != 1 || out != "1\n" || errOut != "<stdin>:1:16: readInt: no more input\n" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.rist")
	if err := os.WriteFile(path, []byte("print(1 +)"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := call(t, "", "check", path)
	if code != 1 || errOut != path+":1:10: unexpected \")\", expected an expression\n" {
		t.Errorf("got %d %q", code, errOut)
	}
	if code, _, errOut := call(t, "", "run", filepath.Join(t.TempDir(), "missing.rist")); code != 1 || errOut == "" {
		t.Errorf("missing file: %d %q", code, errOut)
	}
}

func TestFmtAndCPP(t *testing.T) {
	if code, out, _ := call(t, "print((1-2)-3)", "fmt", "-"); code != 0 || out != "print(1 - 2 - 3)᛬\n" {
		t.Errorf("fmt: %d %q", code, out)
	}
	if code, out, _ := call(t, "print(1)", "cpp", "-"); code != 0 || !strings.Contains(out, "int main()") {
		t.Errorf("cpp: %d %q", code, out)
	}
	if code, out, _ := call(t, "print(TRUE + 1)", "fmt", "-"); code != 0 || out != "print(TRUE + 1)᛬\n" {
		t.Errorf("fmt does not type-check: %d %q", code, out)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{nil, {"run"}, {"build", "-"}, {"run", "a", "b"}} {
		if code, _, errOut := call(t, "", args...); code != 2 || !strings.HasPrefix(errOut, "usage:") {
			t.Errorf("%v: %d %q", args, code, errOut)
		}
	}
}

func TestSourceLimit(t *testing.T) {
	code, _, errOut := call(t, strings.Repeat(" ", maxSource+1), "check", "-")
	if code != 1 || !strings.Contains(errOut, "larger than") {
		t.Errorf("got %d %q", code, errOut)
	}
}

// TestExamples keeps examples/*.rist canonically formatted and runnable.
func TestExamples(t *testing.T) {
	paths, err := filepath.Glob("../../examples/*.rist")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if code, out, errOut := call(t, "", "fmt", path); code != 0 || out != string(src) {
			t.Errorf("%s is not canonically formatted (%d %q)", path, code, errOut)
		}
		input, _ := os.ReadFile(strings.TrimSuffix(path, ".rist") + ".in")
		if code, _, errOut := call(t, string(input), "run", path); code != 0 {
			t.Errorf("%s: %d %q", path, code, errOut)
		}
	}
}
