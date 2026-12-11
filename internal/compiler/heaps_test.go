package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestHeapErrors covers the syntax and type errors of heaps (ADR 0015).
func TestHeapErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"VAR q Heap[Bool]", "1:12: the element type of Heap must be Int, Float, String or a STRUCT, not Bool"},
		{"VAR q Heap[[]Int]", "1:12: the element type of Heap must be Int, Float, String or a STRUCT, not an array"},
		{"VAR q Heap[Heap[Int]]", "1:12: the element type of Heap must be Int, Float, String or a STRUCT, not a Heap"},
		{"VAR q Heap", `1:11: unexpected end of input, expected "[": write the element type, as in Heap[Int]`},
		{"VAR q Heap Int", `1:12: unexpected "Int", expected "[": write the element type, as in Heap[Int]`},
		{"VAR q Heap[]", `1:12: unexpected "]", expected the element type of Heap: Int, Float, String or a STRUCT`},
		{"VAR q Heap[Int", `1:15: unexpected end of input, expected "]"`},
		{"FUNC f(q []Heap) {}", `1:16: unexpected ")", expected "[": write the element type, as in Heap[Int]`},
		{"VAR Heap Int", `1:5: unexpected "Heap", expected identifier`},
		{"VAR top Int", "1:5: top is predeclared and cannot be declared"},
		{"FUNC top() {}", "1:6: top is predeclared and cannot be declared"},
		{"VAR h Heap[Int]᛬ print(h[0])", "1:25: a heap has no index; use top(h) or pop(h)"},
		{"VAR h Heap[Int]᛬ h[0] = 1", "1:19: a heap has no index; use top(h) or pop(h)"},
		{"VAR h Heap[Int]᛬ g := h᛬ print(h == g)", "1:34: operator == cannot compare heaps"},
		{"VAR h Heap[String]᛬ print(h != h)", "1:29: operator != cannot compare heaps"},
		{"VAR h Heap[Int]᛬ print(1 == h)", "1:26: operator == cannot compare heaps"},
		{"VAR h Heap[Int]᛬ print(h)", "1:24: cannot print Heap[Int]; take its values out with pop"},
		{"VAR h Heap[Float]᛬ write(h)", "1:26: cannot write Heap[Float]; take its values out with pop"},
		{"VAR h []Heap[String]᛬ print(h)", "1:29: cannot print []Heap[String]; take its values out with pop"},
		{"VAR h []Heap[String]᛬ write(h)", "1:29: cannot write []Heap[String]; take its values out with pop"},
		{"VAR h Heap[Int]᛬ sort(h)", "1:23: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got Heap[Int]"},
		{"VAR h []Heap[Int]᛬ sort(h)", "1:25: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got []Heap[Int]"},
		{"VAR h Heap[Int]᛬ reverse(h)", "1:26: argument 1 of reverse must be an array, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ push(h᛫ ᚛x᚜)", "1:26: cannot push a String value onto Heap[Int]"},
		{"VAR h Heap[Float]᛬ push(h᛫ 1)", "1:28: cannot push a Int value onto Heap[Float]"},
		{"VAR h Heap[Int]᛬ push(h)", "1:18: push takes 2 argument(s), got 1"},
		{"VAR h Heap[Int]᛬ print(push(h᛫ 1))", "1:24: push(...) has no value"},
		{"VAR h Heap[Int]᛬ top(h)", "1:18: the value of top(...) is not used"},
		{"VAR h Heap[Int]᛬ len(h)", "1:18: the value of len(...) is not used"},
		{"VAR h Heap[Int]᛬ copy(h)", "1:18: the value of copy(...) is not used"},
		{"VAR a []Int᛬ print(top(a))", "1:24: argument 1 of top must be a heap, got []Int"},
		{"print(top())", "1:7: top takes 1 argument(s), got 0"},
		{"VAR h Heap[Int]᛬ print(top(h᛫ 1))", "1:24: top takes 1 argument(s), got 2"},
		{"VAR h Heap[Int]᛬ VAR g Heap[Float]᛬ g = h", "1:41: cannot assign a Heap[Int] value to g (Heap[Float])"},
		{"FUNC f(h Heap[String]) {}᛬ VAR h Heap[Int]᛬ f(h)", "1:47: argument 1 of f must be Heap[String], got Heap[Int]"},
		{"FUNC f() Heap[Int] { RETURN [1] }", "1:29: cannot return a []Int value from f, which returns Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(h + h)", "1:26: operator + needs two Int, two Float or two String operands, got Heap[Int] and Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(h < h)", "1:26: operator < needs two Int, two Float, two String or two values of one STRUCT, got Heap[Int] and Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(-h)", "1:24: operator - needs an Int or Float operand, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(toString(h))", "1:33: argument 1 of toString must be Int, Float or Bool, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(min(h᛫ h))", "1:28: argument 1 of min must be Int or Float, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ x := [h᛫ [1]]", "1:27: array element 2 is []Int, but the first element is Heap[Int]"},
		{"VAR h Heap[Int]᛬ IF h { }", "1:21: IF condition must be Bool, got Heap[Int]"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestHeapFormat: Parse(Format(p)) is p for every heap form, and the
// formatted program runs.
func TestHeapFormat(t *testing.T) {
	src := "VAR q Heap[Int]᛬\nVAR g [][]Heap[String]᛬\nFUNC f(h Heap[Float]᛫ a []Heap[Int]) Heap[Float] {\n    push(h᛫ 1.5)᛬\n    RETURN h᛬\n}\npush(q᛫ 2)᛬\nVAR p Heap[Float]᛬\nr := f(fill(1᛫ p)[0]᛫ [q])᛬\nprint(top(r) + toFloat(pop(q) + len(g)))᛬\n"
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
	if out, err := c.Run(); out != "3.5\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestHeapLimit: pushes count against the element limit like the pushes of
// an array, and the String comparisons of a heap against the call limit:
// pushing one long String again and again makes nothing new.
func TestHeapLimit(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"VAR h Heap[Int]᛬ VAR i Int᛬ FOR i < 900000 { push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ push(h᛫ i)᛬ i = i + 1 }", "array limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR h Heap[String]᛬ FOR { push(h᛫ s) }", "call limit exceeded"},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: error = %v, want %q", tt.src, err, tt.want)
		}
	}
}
