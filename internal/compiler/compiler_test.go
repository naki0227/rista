package compiler

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestEvaluate(t *testing.T) {
	tests := []struct {
		input string
		want  int64
	}{
		{"print(7 - 3)", 4},
		{"\tprint (\r\n7-3 )\n", 4},
		{"print(0-0)", 0},
		{"print(9223372036854775807-0)", math.MaxInt64},
		{"print(0-9223372036854775807)", -math.MaxInt64},
		{"print(9223372036854775807-9223372036854775807)", 0},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			program, err := Parse(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := program.Evaluate(); got != tt.want {
				t.Errorf("Evaluate() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestParseRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"", "empty input"},
		{" \t\r\n", "empty input"},
		{"print(7 - 3);", "expected exactly one"},
		{"print(7 - 3)\nprint(7 - 3)", "expected exactly one"},
		{"print(7 - 3 - 1)", "expected exactly one"},
		{"print(-7 - 3)", "expected exactly one"},
		{"print(07 - 3)", "expected exactly one"},
		{"print(7 - )", "expected exactly one"},
		{"print(9223372036854775808 - 0)", "left operand exceeds"},
		{"print(0 - 9223372036854775808)", "right operand exceeds"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := Parse(tt.input)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Parse() error = %v, want diagnostic containing %q", err, tt.want)
			}
		})
	}
}

func TestGenerateCPP(t *testing.T) {
	program, err := Parse("print(7 - 3)")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/subtraction.cpp.golden")
	if err != nil {
		t.Fatal(err)
	}
	if got := GenerateCPP(program); got != string(want) {
		t.Errorf("GenerateCPP() = %q, want %q", got, want)
	}
}
