package compiler

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite testdata/*.cpp.golden")

// TestGolden runs every testdata/*.rist through the interpreter and the C++
// generator. scripts/check-cpp.sh compiles the same goldens and checks that
// the C++ program prints the same .out and .err.
func TestGolden(t *testing.T) {
	sources, err := filepath.Glob("testdata/*.rist")
	if err != nil || len(sources) == 0 {
		t.Fatalf("no golden sources: %v", err)
	}
	for _, path := range sources {
		base := strings.TrimSuffix(path, ".rist")
		t.Run(filepath.Base(base), func(t *testing.T) {
			src := readFile(t, path)
			c, err := Compile(src)
			if err != nil {
				t.Fatal(err)
			}
			out, runErr := c.Run()
			if want := readFile(t, base+".out"); out != want {
				t.Errorf("stdout = %q, want %q", out, want)
			}
			wantErr := ""
			if b, err := os.ReadFile(base + ".err"); err == nil {
				wantErr = string(b)
			}
			gotErr := ""
			if runErr != nil {
				gotErr = runErr.Error() + "\n"
			}
			if gotErr != wantErr {
				t.Errorf("runtime error = %q, want %q", gotErr, wantErr)
			}

			cpp := c.CPP()
			if *update {
				if err := os.WriteFile(base+".cpp.golden", []byte(cpp), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if want := readFile(t, base+".cpp.golden"); cpp != want {
				t.Errorf("generated C++ differs from %s.cpp.golden (run go test -update)", base)
			}
		})
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCompileErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"", "1:1: empty input"},
		{" \t\r\n", "2:1: empty input"},
		{"print(7 - 3);", `1:13: unexpected character ";"`},
		{"print(7 - )", `1:11: unexpected ")", expected an expression`},
		{"print(07 - 3)", "1:7: integer literal 07 has a leading zero"},
		{"print(9223372036854775808 - 0)", "1:7: integer literal 9223372036854775808 exceeds the Int range"},
		{"print(-9223372036854775808)", "1:8: integer literal 9223372036854775808 exceeds the Int range"},
		{"print(9223372036854775807 + 1)", "1:27: constant integer overflow"},
		{"print(0 - 9223372036854775807 - 2)", "1:31: constant integer overflow"},
		{"print(1 + 9223372036854775807 + 1 < 0)", "1:9: constant integer overflow"},
		{"print(x)", "1:7: undefined: x"},
		{"x = 1", "1:1: undefined: x"},
		{"x := x + 1", "1:6: undefined: x"},
		{"VAR b Bool = !b", "1:15: undefined: b"},
		{"x := 1᛬x := 2", "1:8: x is already declared"},
		{"print := 1", "1:1: print is predeclared"},
		{"VAR b Bool = 1", "1:14: cannot initialize b (Bool) with a Int value"},
		{"b := TRUE᛬b = 1", "1:15: cannot assign a Int value to b (Bool)"},
		{"print(TRUE + 1)", "1:12: operator + needs Int operands, got Bool and Int"},
		{"print(1 == TRUE)", "1:9: operator == needs operands of the same type"},
		{"print(!1)", "1:7: operator ! needs a Bool operand, got Int"},
		{"print(-TRUE)", "1:7: operator - needs a Int operand, got Bool"},
		{"print(1 && TRUE)", "1:9: operator && needs Bool operands"},
		{"print(1)᛬᛬", `1:10: unexpected "᛬", expected a statement`},
		{"print(1) print(2)", `1:10: unexpected "print", expected ᛬ or end of input`},
		{"print(1)\u3000", "1:9: unexpected character U+3000"},
		{"print(1)\xff", "1:9: unexpected invalid UTF-8 byte 0xFF"},
		{"x := print(1)", "1:6: print(...) cannot be used as a value"},
		{"VAR x Float", `1:7: unexpected "Float", expected type Int or Bool`},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, err := Compile(tt.src)
			if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
				t.Errorf("Compile(%q) error = %v, want prefix %q", tt.src, err, tt.want)
			}
		})
	}
}
