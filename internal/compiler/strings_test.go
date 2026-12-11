package compiler

import (
	"strings"
	"testing"
)

// TestStringErrors covers malformed ᚛…᚜ literals and String type errors
// (ADR 0006).
func TestStringErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"print(᚛abc)", "1:7: unterminated string literal: expected ᚜"},
		{"print(᚛a\\", "1:7: unterminated string literal: expected ᚜"},
		{"print(᚛a\\tb᚜)", `1:9: unknown escape in string literal: use \n, \\ or \᚜`},
		{"print(᚛a\nb᚜)", `1:9: line break in string literal: write \n`},
		{"print(᚛a\rb᚜)", `1:9: line break in string literal: write \n`},
		{"print(᚛a\x01b᚜)", "1:9: control character U+0001 in string literal"},
		{"print(᚛a\x7fb᚜)", "1:9: control character U+007F in string literal"},
		{"print(᚛a\u0085b᚜)", "1:9: control character U+0085 in string literal"},
		{"print(᚛a‮b᚜)", "1:9: bidirectional control character U+202E in string literal"},
		{"print(᚛a⁦b᚜)", "1:9: bidirectional control character U+2066 in string literal"},
		{"print(᚛a\u200eb᚜)", "1:9: bidirectional control character U+200E in string literal"},
		{"print(᚛a\u200fb᚜)", "1:9: bidirectional control character U+200F in string literal"},
		{"print(᚛a\u061cb᚜)", "1:9: bidirectional control character U+061C in string literal"},
		{"print(᚛a\u2028b᚜)", `1:9: line break in string literal: write \n`},
		{"print(᚛a\u2029b᚜)", `1:9: line break in string literal: write \n`},
		{"print(᚛a\xffb᚜)", "1:9: invalid UTF-8 byte 0xFF in string literal"},
		{"print(᚜)", "1:7: unexpected character U+169C, expected an expression"},
		{"print(᚛a᚜ ᚛b᚜)", `1:11: unexpected string literal, expected ")"`},
		{"print(᚛a᚜ + 1)", "1:11: operator + needs two Int, two Float or two String operands, got String and Int"},
		{"print(1 + ᚛a᚜)", "1:9: operator + needs two Int, two Float or two String operands, got Int and String"},
		{"print(᚛a᚜ < 1)", "1:11: operator < needs two Int, two Float, two String or two values of one STRUCT, got String and Int"},
		{"print(᚛a᚜ * 2)", "1:11: operator * needs two Int or two Float operands, got String and Int"},
		{"print(-᚛a᚜)", "1:7: operator - needs an Int or Float operand, got String"},
		{"print(!᚛a᚜)", "1:7: operator ! needs a Bool operand, got String"},
		{"print(᚛a᚜ == 1)", "1:11: operator == needs operands of the same type, got String and Int"},
		{"IF ᚛a᚜ { print(1) }", "1:4: IF condition must be Bool, got String"},
		{"print(len(1))", "1:11: argument 1 of len must be String, an array, a heap, a set or a map, got Int"},
		{"print(len())", "1:7: len takes 1 argument(s), got 0"},
		{"print(len(᚛a᚜᛫ ᚛b᚜))", "1:7: len takes 1 argument(s), got 2"},
		{"len(᚛a᚜)", "1:1: the value of len(...) is not used"},
		{"VAR len Int", "1:5: len is predeclared and cannot be declared"},
		{"FUNC len(s String) Int { RETURN 0 }", "1:6: len is predeclared and cannot be declared"},
		{"s := ᚛a᚜᛬ s = 1", "1:15: cannot assign a Int value to s (String)"},
		{"VAR s String = 1", "1:16: cannot initialize s (String) with a Int value"},
		{"FUNC f(s String) Int { RETURN s }", "1:31: cannot return a String value from f, which returns Int"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestStringLimit: a run may make at most limits.Strings characters of
// Strings, so doubling a string or building one at every level of a
// recursion stops.
func TestStringLimit(t *testing.T) {
	for _, src := range []string{
		"s := ᚛ab᚜᛬ FOR { s = s + s }",
		"FUNC f(s String) Int { RETURN f(s + s + ᚛x᚜) }᛬ print(f(᚛ᚠ᚜))",
	} {
		c, err := Compile(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), "string limit exceeded (more than 16777216 characters of strings made in one run)") {
			t.Errorf("%s: %v", src, err)
		}
	}
	// 1000 iterations of a small join stay well within the limit.
	c, err := Compile("VAR s String᛬ VAR i Int᛬ FOR i < 1000 { i = i + 1᛬ s = s + ᚛ᚠ᚜ }᛬ print(len(s))")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "1000\n" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
}
