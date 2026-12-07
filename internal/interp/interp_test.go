package interp_test

import (
	"testing"

	"github.com/naki0227/rista/internal/compiler"
)

// TestScopes covers the variable stack: arguments must not hide the
// caller's variables while the other arguments are evaluated, functions see
// only their parameters, and a block's variables end with the block.
func TestScopes(t *testing.T) {
	tests := []struct{ src, want string }{
		{"FUNC f(a Int᛫ b Int) Int { RETURN a - b }᛬ a := 5᛬ b := 10᛬ print(f(b᛫ a))᛬ print(a)᛬ print(b)", "5\n5\n10\n"},
		{"FUNC g(n Int) Int { x := n * 2᛬ RETURN x }᛬ x := 1᛬ print(g(g(x) + x))᛬ print(x)", "6\n1\n"},
		{"VAR i Int᛬ FOR i < 3 { i = i + 1᛬ v := i * 10᛬ { w := v + 1᛬ print(w) } }᛬ print(i)", "11\n21\n31\n3\n"},
		{"FUNC h(n Int) Int { IF n == 0 { RETURN 0 } k := n᛬ RETURN k + h(n - 1) }᛬ print(h(4))", "10\n"},
	}
	for _, tt := range tests {
		c, err := compiler.Compile(tt.src)
		if err != nil {
			t.Fatalf("%s: %v", tt.src, err)
		}
		if out, err := c.Run(); err != nil || out != tt.want {
			t.Errorf("%s: got %q, %v; want %q", tt.src, out, err, tt.want)
		}
	}
}
