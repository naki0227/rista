package compiler

import (
	"strings"
	"testing"
)

// TestBuiltinErrors covers type errors of the functions of ADR 0010.
func TestBuiltinErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"print(min(1))", "1:7: min takes 2 argument(s), got 1"},
		{"print(max(1᛫ 2.0))", "1:14: argument 2 of max must be Int like argument 1, got Float"},
		{"print(min(᚛a᚜᛫ ᚛b᚜))", "1:11: argument 1 of min must be Int or Float, got String"},
		{"print(abs(TRUE))", "1:11: argument 1 of abs must be Int or Float, got Bool"},
		{"abs(1)", "1:1: the value of abs(...) is not used"},
		{"VAR a []Bool᛬ sort(a)", "1:20: argument 1 of sort must be []Int, []Float or []String, got []Bool"},
		{"VAR a [][]Int᛬ sort(a)", "1:21: argument 1 of sort must be []Int, []Float or []String, got [][]Int"},
		{"sort(1)", "1:6: argument 1 of sort must be []Int, []Float or []String, got Int"},
		{"VAR a []Int᛬ print(sort(a))", "1:20: sort(...) has no value"},
		{"x := write(1)", "1:6: write(...) has no value"},
		{"write()", "1:1: write takes 1 argument(s), got 0"},
		{"VAR a [][]Int᛬ write(a)", "1:22: cannot write [][]Int; write each row"},
		{"print(bitAnd(1᛫ 2.0))", "1:17: argument 2 of bitAnd must be Int, got Float"},
		{"print(shl(1))", "1:7: shl takes 2 argument(s), got 1"},
		{"bitXor(1᛫ 2)", "1:1: the value of bitXor(...) is not used"},
		{"VAR min Int", "1:5: min is predeclared and cannot be declared"},
		{"FUNC sort(a []Int) { }", "1:6: sort is predeclared and cannot be declared"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}
