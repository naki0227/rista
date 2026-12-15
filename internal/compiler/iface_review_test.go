package compiler

import (
	"strings"
	"testing"
)

// Regression tests for the review of INTERFACE (ADR 0024 stage 4).

// TestInterfaceLiteralNoPlace: an array literal whose place gives no type
// takes the type of its first element, and the other elements must have
// that type (ast.Assignable): an object converts to an interface only
// where the place says so, whatever the order of the elements.
func TestInterfaceLiteralNoPlace(t *testing.T) {
	pre := ifacePre + "VAR x Shape = Sq(1)᛬ "
	tests := []struct{ src, want string }{
		{"print(len([x᛫ Sq(2)]))", "1:452: array element 2 is Sq, but the first element is Shape"},
		{"print(len([NIL᛫ x᛫ Sq(2)]))", "1:457: array element 3 is Sq, but the first element is Shape"},
		{"print(len([Sq(2)᛫ x]))", "1:456: array element 2 is Shape, but the first element is Sq"},
	}
	for _, tt := range tests {
		_, err := Compile(pre + tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
	// Where the place gives []Shape, the same literals convert.
	for _, src := range []string{"VAR a []Shape = [x᛫ Sq(2)]᛬ print(a[1].area())", "VAR a []Shape = [NIL᛫ x᛫ Sq(2)]᛬ print(a[2].area())", "VAR a []Shape = [Sq(2)᛫ x]᛬ print(a[0].area())"} {
		c, err := Compile(pre + src)
		if err != nil {
			t.Errorf("Compile(%q) = %v", src, err)
			continue
		}
		if out, err := c.Run(); err != nil || out != "2\n" {
			t.Errorf("Run(%q) = %q, %v", src, out, err)
		}
	}
}

// TestInterfaceGetDefaultLiteral: the default of get is a place whose type
// the map gives, so an array literal there is typed by it like an argument.
func TestInterfaceGetDefaultLiteral(t *testing.T) {
	for _, tt := range []struct{ src, out string }{
		{"VAR m Map[Int][]Shape᛬ print(len(get(m᛫ 1᛫ [Sq(1)])))", "1\n"},
		{"VAR m Map[Int][]Shape᛬ print(get(m᛫ 1᛫ [Sq(4)᛫ NIL])[0].area())", "4\n"},
		{"VAR m Map[Int][]Sq᛬ print(len(get(m᛫ 1᛫ [NIL᛫ NIL])))", "2\n"},
	} {
		c, err := Compile(ifacePre + tt.src)
		if err != nil {
			t.Errorf("Compile(%q) = %v", tt.src, err)
			continue
		}
		if out, err := c.Run(); err != nil || out != tt.out {
			t.Errorf("Run(%q) = %q, %v, want %q", tt.src, out, err, tt.out)
		}
		if !strings.Contains(c.CPP(), "int main") {
			t.Errorf("CPP(%q) has no main", tt.src)
		}
	}
	src := "VAR m Map[Int][]Shape᛬ print(len(get(m᛫ 1᛫ [Bad(1)])))"
	want := "1:461: array element 1 is Bad, but the array holds Shape" + notShape
	if _, err := Compile(ifacePre + src); err == nil || err.Error() != want {
		t.Errorf("Compile(%q) error = %v, want %q", src, err, want)
	}
}

// TestInterfaceParamNames: the parameters of a method of an INTERFACE
// follow the rule of every other parameter: no name of a STRUCT, CLASS,
// INTERFACE, function or predeclared function.
func TestInterfaceParamNames(t *testing.T) {
	tests := []struct{ src, want string }{
		{"INTERFACE I { FUNC f(I Int) Int }", "1:22: I is already declared as an INTERFACE"},
		{"CLASS D { }᛬ INTERFACE I { FUNC g(D Int) Int }", "1:35: D is already declared as a CLASS"},
		{"STRUCT P { x Int }᛬ INTERFACE I { FUNC g(P Int) }", "1:42: P is already declared as a STRUCT"},
		{"FUNC h() {}᛬ INTERFACE I { FUNC g(h Int) }", "1:35: parameter h has the name of a function"},
		{"INTERFACE I { FUNC g(len Int) }", "1:22: parameter len has the name of a function"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
	if _, err := Compile("INTERFACE I { FUNC g(n Int) Int }᛬ CLASS D { FUNC g(n Int) Int { RETURN n } }᛬ VAR i I = D()᛬ print(i.g(3))"); err != nil {
		t.Error(err)
	}
}

// TestInterfaceEmptyNoFields: a class without fields that converts only to
// interfaces without methods is no aggregate in C++ either: it has a
// constructor, so T{} never initializes the base, whose destructor is
// protected (clang rejects that aggregate initialization).
func TestInterfaceEmptyNoFields(t *testing.T) {
	c, err := Compile("INTERFACE E {}᛬ CLASS A {}᛬ CLASS B { FUNC m() Int { RETURN 1 } }᛬ VAR e E = A()᛬ VAR f E = B()᛬ print(e == NIL)᛬ print(f != NIL)")
	if err != nil {
		t.Fatal(err)
	}
	cpp := c.CPP()
	for _, want := range []string{"struct c_A final : i_E {\n    c_A() {}\n", "struct c_B final : i_E {\n    c_B() {}\n"} {
		if !strings.Contains(cpp, want) {
			t.Errorf("C++ lacks %q:\n%s", want, cpp)
		}
	}
	if out, err := c.Run(); err != nil || out != "false\ntrue\n" {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestInterfaceNamesLaterClass: an INTERFACE may name in its signatures a
// CLASS declared after it (ADR 0024, 3: CLASS and INTERFACE names are all
// recorded before any body is checked). The checker used to look the
// classes up before it had recorded them and reported "undefined type";
// found by the random programs of TestCPPClassDifferential. A class that
// is really missing is still an error.
func TestInterfaceNamesLaterClass(t *testing.T) {
	for _, src := range []string{
		"INTERFACE I { FUNC f(a K) Int }᛬ CLASS K { v Int᛬ FUNC f(a K) Int { RETURN a.v } }᛬ VAR i I = K(4)᛬ print(i.f(K(5)))",
		"INTERFACE I { FUNC f() K }᛬ CLASS K { v Int᛬ FUNC f() K { RETURN SELF } }᛬ VAR i I = K(5)᛬ print(i.f().v)",
	} {
		c, err := Compile(src)
		if err != nil {
			t.Errorf("Compile(%q) = %v", src, err)
			continue
		}
		if out, err := c.Run(); err != nil || out != "5\n" {
			t.Errorf("Run(%q) = %q, %v", src, out, err)
		}
	}
	if _, err := Compile("INTERFACE I { FUNC f(a Q) Int }᛬ CLASS K { v Int }"); err == nil || !strings.Contains(err.Error(), "1:24: undefined type Q") {
		t.Errorf("Compile error = %v, want undefined type Q", err)
	}
}
