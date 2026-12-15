package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestArrayErrors covers array syntax and type errors (ADR 0008).
func TestArrayErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"a := []", "1:6: empty array literal: declare an empty array with VAR name []T"},
		{"a := [1᛫ TRUE]", "1:10: array element 2 is Bool, but the first element is Int"},
		{"a := [1 2]", `1:9: unexpected "2", expected ᛫ or "]"`},
		{"a := [1", `1:8: unexpected end of input, expected ᛫ or "]"`},
		{"VAR a [Int", `1:8: unexpected "Int", expected "]"`},
		{"VAR a []", "1:9: unexpected end of input, expected type Int, Float, Bool, String, Heap[T], Set[K], Map[K]V, []T or a STRUCT or CLASS name"},
		{"VAR a [][][][][][][][][]Int", "1:25: too many array dimensions (more than 8)"},
		{"x := 1᛬ print(x[0])", "1:16: cannot index a Int value"},
		{"b := TRUE᛬ print(b[0])", "1:19: cannot index a Bool value"},
		{"a := [1]᛬ print(a[TRUE])", "1:19: array index must be Int, got Bool"},
		{"a := [1]᛬ a[0] = ᚛x᚜", "1:18: cannot assign a String value to an element of type Int"},
		{"a := [[1]]᛬ a[0] = 1", "1:20: cannot assign a Int value to an element of type []Int"},
		{"a := [1]᛬ a = [TRUE]", "1:15: cannot assign a []Bool value to a ([]Int)"},
		{"a := [1]᛬ b := [1]᛬ print(a == b)", "1:29: operator == cannot compare arrays; compare their elements"},
		{"a := [[1]]᛬ print(a)", "1:19: cannot print [][]Int; print each row"},
		{"a := [1]᛬ push(a᛫ ᚛x᚜)", "1:19: cannot push a String value onto []Int"},
		{"push(1᛫ 2)", "1:6: argument 1 of push must be an array or a heap, got Int"},
		{"print(pop(1))", "1:11: argument 1 of pop must be an array or a heap, got Int"},
		{"a := [1]᛬ print(push(a᛫ 1))", "1:17: push(...) has no value"},
		// A call with no value is refused wherever an expression is read, so
		// it never becomes the element type of an array.
		{"a := [1]᛬ b := [push(a᛫ 1)]", "1:17: push(...) has no value"},
		{"a := [1]᛬ b := fill(3᛫ push(a᛫ 1))", "1:24: push(...) has no value"},
		{"a := [1]᛬ copy(a)", "1:11: the value of copy(...) is not used"},
		{"fill(1᛫ 1)", "1:1: the value of fill(...) is not used"},
		{"a := fill(TRUE᛫ 1)", "1:11: argument 1 of fill must be Int (the length), got Bool"},
		{"a := fill(1)", "1:6: fill takes 2 argument(s), got 1"},
		{"VAR push Int", "1:5: push is predeclared and cannot be declared"},
		{"a := [1]᛬ a[0] := 2", `1:16: unexpected ":=", expected "="`},
		{"a[0] = 1", "1:1: undefined: a"},
		{"FUNC f() []Int { RETURN [TRUE] }", "1:25: cannot return a []Bool value from f, which returns []Int"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestArrayFormat: Parse(Format(p)) is p for every array form.
func TestArrayFormat(t *testing.T) {
	src := "VAR a [][]Int᛬\nb := [[1᛫ 2]᛫ [3]]᛬\nb[0][1] = b[1][0] + len(b)᛬\npush(a᛫ b[0])᛬\nFUNC f(x []String) [][]Bool {\n    RETURN [[len(x) > 0]]᛬\n}\nprint(f([᚛ᚱ᚜])[0])᛬\n"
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
	if out, err := c.Run(); out != "true\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestArrayLimit: arrays may hold at most limits.Elements elements made in
// one run, whether by fill, push, copy or literals.
func TestArrayLimit(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"a := fill(20000000᛫ 0)", "1:6: array limit exceeded (more than 16777216 elements made in one run)"},
		{"a := fill(9223372036854775807᛫ TRUE)", "1:6: array limit exceeded"},
		{"a := fill(5000᛫ fill(5000᛫ 0))", "1:6: array limit exceeded"},
		// An empty array counts too (8 elements), so many small arrays stop.
		{"VAR e []Int᛬ a := fill(2000000᛫ e)", "1:19: array limit exceeded"},
		{"a := fill(8000000᛫ [1])", "1:6: array limit exceeded"},
		{"VAR a []Int᛬ FOR { push(a᛫ 1)᛬ x := pop(a)᛬ push(a᛫ x) }", "1:14: iteration limit exceeded"},
		{"a := fill(1000000᛫ 0)᛬ VAR i Int᛬ FOR i < 20 { a = copy(a)᛬ i = i + 1 }", "1:52: array limit exceeded"},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("%q: error = %v, want %q", tt.src, err, tt.want)
		}
	}
	// A long array prints only up to the output limit.
	c, err := Compile("print(fill(1000000᛫ 12345))")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); len(out) > 1<<20 || err == nil || !strings.Contains(err.Error(), "output limit exceeded") {
		t.Errorf("print of a long array: %d bytes, %v", len(out), err)
	}
}
