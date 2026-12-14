package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestMapErrors covers the syntax and type errors of maps (ADR 0015): the
// key and value types, a map in a map, the predeclared get, the key of
// m[k], the arguments of get, the functions of sets on maps and of arrays
// and heaps on maps, and what a map cannot do.
func TestMapErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"VAR m Map[Bool]Int", "1:11: the key type of Map must be Int, Float, String or a STRUCT, not Bool"},
		{"VAR m Map[[]Int]Int", "1:11: the key type of Map must be Int, Float, String or a STRUCT, not an array"},
		{"VAR m Map[Set[Int]]Int", "1:11: the key type of Map must be Int, Float, String or a STRUCT, not a Set"},
		{"VAR m Map[Map[Int]Int]Int", "1:11: the key type of Map must be Int, Float, String or a STRUCT, not a Map"},
		{"VAR q Heap[Map[Int]Int]", "1:12: the element type of Heap must be Int, Float, String or a STRUCT, not a Map"},
		{"VAR s Set[Map[Int]Int]", "1:11: the key type of Set must be Int, Float, String or a STRUCT, not a Map"},
		{"VAR m Map[Int]Map[Int]Int", "1:15: a map value cannot be a map yet"},
		{"VAR m Map[Int][]Map[Int]Int", "1:17: a map value cannot be a map yet"},
		{"VAR m Map[Int]", "1:15: Map needs a value type: Map[K]V"},
		{"VAR m Map[Int]᛬ print(1)", "1:15: Map needs a value type: Map[K]V"},
		{"VAR m Map[]Int", "1:11: unexpected \"]\", expected the key type of Map: Int, Float, String or a STRUCT"},
		{"VAR m Map Int", "1:11: unexpected \"Int\", expected \"[\": write the key type, as in Map[Int]Int"},
		{"VAR m Map", "1:10: unexpected end of input, expected \"[\": write the key type, as in Map[Int]Int"},
		{"VAR m Map[Int Int", "1:15: unexpected \"Int\", expected \"]\""},
		{"VAR m Map[Int][]", "1:17: unexpected end of input, expected type Int, Float, Bool, String, Heap[T], Set[K], Map[K]V, []T or a STRUCT or CLASS name"},
		{"VAR m Map[Int][][][][][][][][][]Int", "1:33: too many array dimensions (more than 8)"},
		{"VAR m [][][][][][][][][]Map[Int]Int", "1:25: too many array dimensions (more than 8)"},
		{"VAR Map Int", "1:5: unexpected \"Map\", expected identifier"},
		{"VAR get Int", "1:5: get is predeclared and cannot be declared"},
		{"FUNC get() {}", "1:6: get is predeclared and cannot be declared"},
		{"VAR m Map[Int]Int᛬ print(m[᚛a᚜])", "1:28: map key must be Int, got String"},
		{"VAR m Map[String]Int᛬ print(m[1])", "1:31: map key must be String, got Int"},
		{"VAR m Map[Float]Int᛬ print(m[1])", "1:30: map key must be Float, got Int"},
		{"VAR m Map[Float]Int᛬ m[1] = 2", "1:24: map key must be Float, got Int"},
		{"VAR m Map[Int]Float᛬ m[1] = 2", "1:29: cannot assign a Int value to an element of type Float"},
		{"VAR m Map[Int][]Int᛬ m[1] = [1.5]", "1:29: cannot assign a []Float value to an element of type []Int"},
		{"VAR m Map[Int][]Int᛬ m[1][0] = ᚛a᚜", "1:32: cannot assign a String value to an element of type Int"},
		{"VAR m Map[Int]Int᛬ print(m[1][0])", "1:30: cannot index a Int value"},
		{"VAR m Map[Int]String᛬ m[1][0] = ᚛a᚜", "1:27: cannot assign to a character of a String: a String does not change (make a new one with + or join)"},
		{"VAR a []Int᛬ print(get(a᛫ 0᛫ 0))", "1:24: argument 1 of get must be a map, got []Int"},
		{"VAR s Set[Int]᛬ print(get(s᛫ 0᛫ 0))", "1:27: argument 1 of get must be a map, got Set[Int]"},
		{"VAR m Map[Int]Int᛬ print(get(m᛫ ᚛a᚜᛫ 0))", "1:33: argument 2 of get must be Int, got String"},
		{"VAR m Map[Int]Int᛬ print(get(m᛫ 1᛫ 1.0))", "1:36: argument 3 of get must be Int, got Float"},
		{"VAR m Map[Float]Int᛬ print(get(m᛫ 1᛫ 0))", "1:35: argument 2 of get must be Float, got Int"},
		{"VAR m Map[Int]Int᛬ print(get(m᛫ 1))", "1:26: get takes 3 argument(s), got 2"},
		{"VAR m Map[Int]Int᛬ get(m᛫ 1᛫ 0)", "1:20: the value of get(...) is not used"},
		{"VAR m Map[Int]Int᛬ has(m᛫ 1)", "1:20: the value of has(...) is not used"},
		{"VAR m Map[Int]Int᛬ keys(m)", "1:20: the value of keys(...) is not used"},
		{"VAR m Map[Int]Int᛬ print(has(m᛫ ᚛a᚜))", "1:33: argument 2 of has must be Int, got String"},
		{"VAR m Map[String]Int᛬ delete(m᛫ 1)", "1:33: argument 2 of delete must be String, got Int"},
		{"VAR m Map[Int]Int᛬ print(atLeast(m᛫ 1᛫ 1.0))", "1:40: argument 3 of atLeast must be Int, got Float"},
		{"VAR m Map[Int]Int᛬ add(m᛫ 1)", "1:24: argument 1 of add must be a set, got Map[Int]Int; set a value with m[k] = v"},
		{"VAR m Map[Int]Int᛬ push(m᛫ 1)", "1:25: argument 1 of push must be an array or a heap, got Map[Int]Int; set a value with m[k] = v"},
		{"VAR m Map[Int]Int᛬ print(pop(m))", "1:30: argument 1 of pop must be an array or a heap, got Map[Int]Int; read a key with first(m) or last(m)"},
		{"VAR m Map[Int]Int᛬ print(top(m))", "1:30: argument 1 of top must be a heap, got Map[Int]Int; read a key with first(m) or last(m)"},
		{"VAR m Map[Int]Int᛬ print(m)", "1:26: cannot print Map[Int]Int; print keys(m)"},
		{"VAR m Map[Int]Int᛬ write(m)", "1:26: cannot write Map[Int]Int; write keys(m)"},
		{"VAR m []Map[Int]Int᛬ print(m)", "1:28: cannot print []Map[Int]Int; print the keys of each map"},
		{"VAR m Map[Int][]Int᛬ print(m)", "1:28: cannot print Map[Int][]Int; print keys(m)"},
		{"VAR m Map[Int]Int᛬ print(m == m)", "1:28: operator == cannot compare maps"},
		{"VAR m Map[Int]Int᛬ VAR s Set[Int]᛬ print(s != m)", "1:44: operator != cannot compare sets"},
		{"VAR m Map[Int]Int᛬ sort(m)", "1:25: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ reverse(m)", "1:28: argument 1 of reverse must be an array, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ VAR n Map[Int]Bool᛬ m = n", "1:44: cannot assign a Map[Int]Bool value to m (Map[Int]Int)"},
		{"VAR m Map[Int]Int᛬ VAR s Set[Int]᛬ s = m", "1:40: cannot assign a Map[Int]Int value to s (Set[Int])"},
		{"FUNC f(m Map[String]Int) {}᛬ VAR m Map[Int]Int᛬ f(m)", "1:51: argument 1 of f must be Map[String]Int, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ print(toString(m))", "1:35: argument 1 of toString must be Int, Float or Bool, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ print(len(m) + m)", "1:33: operator + needs two Int, two Float or two String operands, got Int and Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ len(m)", "1:20: the value of len(...) is not used"},
		{"VAR m Map[Int]Int᛬ copy(m)", "1:20: the value of copy(...) is not used"},
		{"VAR m Map[Int]Int᛬ IF m { }", "1:23: IF condition must be Bool, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ x := [m᛫ [1]]", "1:29: array element 2 is []Int, but the first element is Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ print(join(m᛫ ᚛,᚜))", "1:31: argument 1 of join must be []String, got Map[Int]Int"},
		{"VAR m Map[Int]Int᛬ print(len(m[1]))", "1:31: argument 1 of len must be String, an array, a heap, a set or a map, got Int"},
		{"VAR m Map[Int]Int᛬ m[1] = get(m)", "1:27: get takes 3 argument(s), got 1"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestMapFormat: Parse(Format(p)) is p for every map form, and the
// formatted program runs.
func TestMapFormat(t *testing.T) {
	src := "VAR m Map[Int][]Int᛬\nVAR g []Map[String]Float᛬\nVAR s Map[Float]Set[Int]᛬\n" +
		"FUNC f(m Map[String]Float᛫ k String) Map[String]Float {\n    m[k] = get(m᛫ k᛫ 0.5) + 1.0᛬\n    RETURN m᛬\n}\n" +
		"m[1] = [2᛫ 3]᛬\nm[1][0] = m[1][1]᛬\nVAR h Map[String]Float᛬\nr := f(fill(1᛫ h)[0]᛫ ᚛a᚜)᛬\n" +
		"VAR e Set[Int]᛬\ns[0.5] = e᛬\nadd(s[0.5]᛫ 4)᛬\n" +
		"print(r[᚛a᚜] + toFloat(len(m) + len(g) + m[1][0] + first(s[0.5])))᛬\nprint(has(m᛫ 1) && !has(s᛫ 1.0))᛬\n"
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
	if out, err := c.Run(); out != "9.5\ntrue\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestMapLimit: keys and copies count against the element limit (the
// count of each new key is pinned in package interp), values replaced or
// read make nothing, and the String comparisons of a map count against
// the call limit: storing under one long String key again and again makes
// nothing but reads it.
func TestMapLimit(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"VAR m Map[Int]Int᛬ VAR i Int᛬ FOR i < 1000 { m[i] = i᛬ i = i + 1 }᛬ FOR { k := keys(m) }", "array limit exceeded"},
		{"VAR m Map[String]Int᛬ VAR i Int᛬ FOR i < 1000 { m[toString(i)] = i᛬ i = i + 1 }᛬ FOR { c := copy(m) }", "array limit exceeded"},
		{"VAR m Map[Int][]Int᛬ m[0] = [1]᛬ FOR { c := copy(m) }", "array limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR m Map[String]Int᛬ m[s] = 1᛬ FOR { m[s] = 2 }", "call limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR m Map[String]Int᛬ m[s] = 1᛬ FOR { x := m[s] }", "call limit exceeded"},
		{"s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ VAR m Map[String]Int᛬ m[s] = 1᛬ FOR { x := get(m᛫ s᛫ 0) }", "call limit exceeded"},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%q: error = %v, want %q", tt.src, err, tt.want)
		}
	}
	// A million stores under keys that are there and reads make nothing.
	c, err := Compile("VAR m Map[Int]Int᛬ m[0] = 0᛬ VAR i Int᛬ FOR i < 999990 { m[i % 7] = get(m᛫ i % 7᛫ 0) + m[0] % 2 + 1᛬ i = i + 1 }᛬ print(len(m))")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "7\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}
