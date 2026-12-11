package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestSetErrors covers the syntax and type errors of sets (ADR 0015): the
// key types, the predeclared names, what a set cannot do, the functions of
// sets on other values and the functions of arrays and heaps on sets.
func TestSetErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"VAR s Set[Bool]", "1:11: the key type of Set must be Int, Float, String or a STRUCT, not Bool"},
		{"VAR s Set[[]Int]", "1:11: the key type of Set must be Int, Float, String or a STRUCT, not an array"},
		{"VAR s Set[Set[Int]]", "1:11: the key type of Set must be Int, Float, String or a STRUCT, not a Set"},
		{"VAR s Set[Heap[Int]]", "1:11: the key type of Set must be Int, Float, String or a STRUCT, not a Heap"},
		{"VAR q Heap[Set[Int]]", "1:12: the element type of Heap must be Int, Float, String or a STRUCT, not a Set"},
		{"VAR s Set", "1:10: unexpected end of input, expected \"[\": write the key type, as in Set[Int]"},
		{"VAR s Set Int", "1:11: unexpected \"Int\", expected \"[\": write the key type, as in Set[Int]"},
		{"VAR s Set[]", "1:11: unexpected \"]\", expected the key type of Set: Int, Float, String or a STRUCT"},
		{"VAR s Set[Int", "1:14: unexpected end of input, expected \"]\""},
		{"FUNC f(s []Set) {}", "1:15: unexpected \")\", expected \"[\": write the key type, as in Set[Int]"},
		{"VAR Set Int", "1:5: unexpected \"Set\", expected identifier"},
		{"VAR add Int", "1:5: add is predeclared and cannot be declared"},
		{"VAR has Int", "1:5: has is predeclared and cannot be declared"},
		{"FUNC delete() {}", "1:6: delete is predeclared and cannot be declared"},
		{"VAR keys []Int", "1:5: keys is predeclared and cannot be declared"},
		{"FUNC first(x Int) Int { RETURN x }", "1:6: first is predeclared and cannot be declared"},
		{"VAR last Bool", "1:5: last is predeclared and cannot be declared"},
		{"VAR atLeast Int", "1:5: atLeast is predeclared and cannot be declared"},
		{"FUNC above() {}", "1:6: above is predeclared and cannot be declared"},
		{"VAR atMost Int", "1:5: atMost is predeclared and cannot be declared"},
		{"VAR below Int", "1:5: below is predeclared and cannot be declared"},
		{"VAR s Set[Int]᛬ print(s[0])", "1:24: a set has no index; use has(s᛫ k) or keys(s)"},
		{"VAR s Set[Int]᛬ s[0] = 1", "1:18: a set has no index; use has(s᛫ k) or keys(s)"},
		{"VAR s Set[Int]᛬ t := s᛬ print(s == t)", "1:33: operator == cannot compare sets"},
		{"VAR s Set[String]᛬ print(s != s)", "1:28: operator != cannot compare sets"},
		{"VAR s Set[Int]᛬ print(1 == s)", "1:25: operator == cannot compare sets"},
		{"VAR s Set[Int]᛬ VAR h Heap[Int]᛬ print(s == h)", "1:42: operator == cannot compare heaps"},
		{"VAR s Set[Int]᛬ print(s)", "1:23: cannot print Set[Int]; print keys(s)"},
		{"VAR s Set[Float]᛬ write(s)", "1:25: cannot write Set[Float]; write keys(s)"},
		{"VAR s []Set[String]᛬ print(s)", "1:28: cannot print []Set[String]; print the keys of each set"},
		{"VAR s []Set[String]᛬ write(s)", "1:28: cannot write []Set[String]; write the keys of each set"},
		{"VAR s Set[Int]᛬ sort(s)", "1:22: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got Set[Int]"},
		{"VAR s []Set[Int]᛬ sort(s)", "1:24: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got []Set[Int]"},
		{"VAR s Set[Int]᛬ reverse(s)", "1:25: argument 1 of reverse must be an array, got Set[Int]"},
		{"x := copy(1)", "1:11: argument 1 of copy must be an array, a heap, a set or a map, got Int"},
		{"VAR s Set[Int]᛬ push(s᛫ 1)", "1:22: argument 1 of push must be an array or a heap, got Set[Int]; add a key with add(s᛫ k)"},
		{"VAR s Set[Int]᛬ print(pop(s))", "1:27: argument 1 of pop must be an array or a heap, got Set[Int]; read a key with first(s) or last(s)"},
		{"VAR s Set[Int]᛬ print(top(s))", "1:27: argument 1 of top must be a heap, got Set[Int]; read a key with first(s) or last(s)"},
		{"VAR h Heap[Int]᛬ add(h᛫ 1)", "1:22: argument 1 of add must be a set, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(has(h᛫ 1))", "1:28: argument 1 of has must be a set or a map, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ delete(h᛫ 1)", "1:25: argument 1 of delete must be a set or a map, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(keys(h))", "1:29: argument 1 of keys must be a set or a map, got Heap[Int]"},
		{"VAR h Heap[Int]᛬ print(first(h))", "1:30: argument 1 of first must be a set or a map, got Heap[Int]"},
		{"VAR a []Int᛬ print(last(a))", "1:25: argument 1 of last must be a set or a map, got []Int"},
		{"print(atLeast(1᛫ 2᛫ 3))", "1:15: argument 1 of atLeast must be a set or a map, got Int"},
		{"VAR s Set[Int]᛬ add(s᛫ ᚛x᚜)", "1:24: argument 2 of add must be Int, got String"},
		{"VAR s Set[Float]᛬ add(s᛫ 1)", "1:26: argument 2 of add must be Float, got Int"},
		{"VAR s Set[String]᛬ print(has(s᛫ 1))", "1:33: argument 2 of has must be String, got Int"},
		{"VAR s Set[Int]᛬ delete(s᛫ 1.5)", "1:27: argument 2 of delete must be Int, got Float"},
		{"VAR s Set[Int]᛬ print(atLeast(s᛫ 1.0᛫ 0))", "1:34: argument 2 of atLeast must be Int, got Float"},
		{"VAR s Set[Int]᛬ print(above(s᛫ 1᛫ 0.0))", "1:35: argument 3 of above must be Int, got Float"},
		{"VAR s Set[String]᛬ print(atMost(s᛫ ᚛a᚜᛫ 0))", "1:41: argument 3 of atMost must be String, got Int"},
		{"VAR s Set[Float]᛬ print(below(s᛫ 1.0᛫ TRUE))", "1:39: argument 3 of below must be Float, got Bool"},
		{"VAR s Set[Int]᛬ add(s)", "1:17: add takes 2 argument(s), got 1"},
		{"VAR s Set[Int]᛬ add(s᛫ 1᛫ 2)", "1:17: add takes 2 argument(s), got 3"},
		{"VAR s Set[Int]᛬ print(has(s))", "1:23: has takes 2 argument(s), got 1"},
		{"VAR s Set[Int]᛬ print(keys())", "1:23: keys takes 1 argument(s), got 0"},
		{"VAR s Set[Int]᛬ print(first(s᛫ 1))", "1:23: first takes 1 argument(s), got 2"},
		{"VAR s Set[Int]᛬ print(atLeast(s᛫ 1))", "1:23: atLeast takes 3 argument(s), got 2"},
		{"VAR s Set[Int]᛬ print(below(s᛫ 1᛫ 2᛫ 3))", "1:23: below takes 3 argument(s), got 4"},
		{"VAR s Set[Int]᛬ has(s᛫ 1)", "1:17: the value of has(...) is not used"},
		{"VAR s Set[Int]᛬ keys(s)", "1:17: the value of keys(...) is not used"},
		{"VAR s Set[Int]᛬ first(s)", "1:17: the value of first(...) is not used"},
		{"VAR s Set[Int]᛬ last(s)", "1:17: the value of last(...) is not used"},
		{"VAR s Set[Int]᛬ atLeast(s᛫ 1᛫ 0)", "1:17: the value of atLeast(...) is not used"},
		{"VAR s Set[Int]᛬ above(s᛫ 1᛫ 0)", "1:17: the value of above(...) is not used"},
		{"VAR s Set[Int]᛬ atMost(s᛫ 1᛫ 0)", "1:17: the value of atMost(...) is not used"},
		{"VAR s Set[Int]᛬ below(s᛫ 1᛫ 0)", "1:17: the value of below(...) is not used"},
		{"VAR s Set[Int]᛬ len(s)", "1:17: the value of len(...) is not used"},
		{"VAR s Set[Int]᛬ copy(s)", "1:17: the value of copy(...) is not used"},
		{"VAR s Set[Int]᛬ print(add(s᛫ 1))", "1:23: add(...) has no value"},
		{"VAR s Set[Int]᛬ x := delete(s᛫ 1)", "1:22: delete(...) has no value"},
		{"VAR s Set[Int]᛬ VAR t Set[Float]᛬ t = s", "1:39: cannot assign a Set[Int] value to t (Set[Float])"},
		{"FUNC f(s Set[String]) {}᛬ VAR s Set[Int]᛬ f(s)", "1:45: argument 1 of f must be Set[String], got Set[Int]"},
		{"FUNC f() Set[Int] { RETURN [1] }", "1:28: cannot return a []Int value from f, which returns Set[Int]"},
		{"VAR s Set[Int]᛬ VAR h Heap[Int]᛬ h = s", "1:38: cannot assign a Set[Int] value to h (Heap[Int])"},
		{"VAR s Set[Int]᛬ print(s + s)", "1:25: operator + needs two Int, two Float or two String operands, got Set[Int] and Set[Int]"},
		{"VAR s Set[Int]᛬ print(s < s)", "1:25: operator < needs two Int, two Float, two String or two values of one STRUCT, got Set[Int] and Set[Int]"},
		{"VAR s Set[Int]᛬ print(-s)", "1:23: operator - needs an Int or Float operand, got Set[Int]"},
		{"VAR s Set[Int]᛬ print(toString(s))", "1:32: argument 1 of toString must be Int, Float or Bool, got Set[Int]"},
		{"VAR s Set[Int]᛬ print(min(s᛫ s))", "1:27: argument 1 of min must be Int or Float, got Set[Int]"},
		{"VAR s Set[Int]᛬ x := [s᛫ [1]]", "1:26: array element 2 is []Int, but the first element is Set[Int]"},
		{"VAR s Set[Int]᛬ IF s { }", "1:20: IF condition must be Bool, got Set[Int]"},
		{"VAR s Set[Int]᛬ print(len(keys(s)) + has(s᛫ 1))", "1:36: operator + needs two Int, two Float or two String operands, got Int and Bool"},
		{"VAR s Set[String]᛬ print(join(s᛫ ᚛,᚜))", "1:31: argument 1 of join must be []String, got Set[String]"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestSetFormat: Parse(Format(p)) is p for every set form, and the
// formatted program runs.
func TestSetFormat(t *testing.T) {
	src := "VAR s Set[Int]᛬\nVAR g [][]Set[String]᛬\nFUNC f(s Set[Float]᛫ a []Set[Int]) Set[Float] {\n    add(s᛫ 1.5)᛬\n    delete(a[0]᛫ 3)᛬\n    RETURN s᛬\n}\nadd(s᛫ 2)᛬\nVAR p Set[Float]᛬\nr := f(fill(1᛫ p)[0]᛫ [s])᛬\nprint(atLeast(r᛫ 0.0᛫ -1.0) + toFloat(len(keys(s)) + len(g)))᛬\nprint(has(s᛫ 2) || first(s) < last(s))᛬\n"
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
	if out, err := c.Run(); out != "2.5\ntrue\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestSetLimit: keys and copies count against the element limit (the
// count of each new key is pinned in package interp), keys that are there
// already make nothing, and the String comparisons of a set count against
// the call limit: adding one long String again and again makes nothing.
func TestSetLimit(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"VAR s Set[Int]᛬ VAR i Int᛬ FOR i < 1000 { add(s᛫ i)᛬ i = i + 1 }᛬ FOR { k := keys(s) }", "array limit exceeded"},
		{"VAR s Set[String]᛬ VAR i Int᛬ FOR i < 1000 { add(s᛫ toString(i))᛬ i = i + 1 }᛬ FOR { c := copy(s) }", "array limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR t Set[String]᛬ add(t᛫ s)᛬ FOR { add(t᛫ s) }", "call limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR t Set[String]᛬ add(t᛫ s)᛬ FOR { x := atLeast(t᛫ s᛫ s) }", "call limit exceeded"},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: error = %v, want %q", tt.src, err, tt.want)
		}
	}
	// A million adds of keys that are there make nothing.
	c, err := Compile("VAR s Set[Int]᛬ VAR i Int᛬ FOR i < 999990 { add(s᛫ i % 7)᛬ i = i + 1 }᛬ print(len(s))")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "7\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}
