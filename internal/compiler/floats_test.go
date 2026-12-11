package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestFloatErrors covers malformed Float literals and Float type errors
// (ADR 0009).
func TestFloatErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"print(1e999)", "1:7: float literal 1e999 exceeds the Float range (about 1.8e308)"},
		{"print(1.0e-400)", "1:7: float literal 1.0e-400 is too small for a Float (about 4.9e-324 or more)"},
		{"print(01.5)", "1:7: float literal 01.5 has a leading zero"},
		{"print(1.)", `1:8: a number has no fields; write a fraction with digits on both sides of the point, as in 1.0 or 0.5`},
		{"print(.5)", `1:7: unexpected ".", expected an expression; write a fraction with digits on both sides of the point, as in 0.5`},
		{"print(1e)", `1:8: unexpected "e", expected ")"`},
		{"print(1.0 + 1)", "1:11: operator + needs two Int, two Float or two String operands, got Float and Int"},
		{"print(1 * 2.0)", "1:9: operator * needs two Int or two Float operands, got Int and Float"},
		{"print(5.0 % 2.0)", "1:11: operator % needs Int operands, got Float and Float"},
		{"print(1.0 < 2)", "1:11: operator < needs two Int, two Float, two String or two values of one STRUCT, got Float and Int"},
		{"print(1.0 == 1)", "1:11: operator == needs operands of the same type, got Float and Int"},
		{"print(-᚛a᚜)", "1:7: operator - needs an Int or Float operand, got String"},
		{"VAR x Float = 1", "1:15: cannot initialize x (Float) with a Int value"},
		{"x := 1.5᛬ x = 2", "1:15: cannot assign a Int value to x (Float)"},
		{"print(toInt(1))", "1:13: argument 1 of toInt must be Float or String, got Int"},
		{"print(toFloat(1.0))", "1:15: argument 1 of toFloat must be Int or String, got Float"},
		{"print(sqrt(4))", "1:12: argument 1 of sqrt must be Float, got Int"},
		{"sqrt(4.0)", "1:1: the value of sqrt(...) is not used"},
		{"print(readFloat(1))", "1:7: readFloat takes 0 argument(s), got 1"},
		{"a := [1.0᛫ 2]", "1:12: array element 2 is Int, but the first element is Float"},
		{"VAR toInt Int", "1:5: toInt is predeclared and cannot be declared"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestFloatFormat: the formatter keeps a literal as written.
func TestFloatFormat(t *testing.T) {
	src := "x := 1.50᛬\ny := 2E+3 * x᛬\nprint([x᛫ y᛫ 0.0e0])᛬\n"
	prog, err := syntax.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); got != src {
		t.Errorf("Format = %q, want %q", got, src)
	}
	c, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "1.5 3000 0\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}
