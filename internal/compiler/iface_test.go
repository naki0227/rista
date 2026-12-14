package compiler

import (
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// ifacePre declares an interface Shape, a class Sq that satisfies it, a
// class Bad that lacks a method, Wrong whose method has another parameter
// list, Res whose method has another result, and an interface Other.
const ifacePre = "INTERFACE Shape { FUNC area() Int᛬ FUNC name() String }᛬ CLASS Sq { n Int᛬ FUNC area() Int { RETURN SELF.n } FUNC name() String { RETURN ᚛sq᚜ } }᛬ CLASS Bad { n Int᛬ FUNC area() Int { RETURN 1 } }᛬ CLASS Wrong { n Int᛬ FUNC area(k Int) Int { RETURN k } FUNC name() String { RETURN ᚛w᚜ } }᛬ CLASS Res { n Int᛬ FUNC area() Float { RETURN 1.0 } FUNC name() String { RETURN ᚛r᚜ } }᛬ INTERFACE Other { FUNC area() Int }᛬ "

const notShape = " (Bad does not satisfy Shape: it has no method name)"

// TestInterfaceConversionSites: every place that converts an object to an
// interface goes through the one test of the checker (assignable; ADR
// 0024, 5), so a class that does not satisfy the interface is refused at
// each of them with the reason.
func TestInterfaceConversionSites(t *testing.T) {
	tests := []struct{ src, want string }{
		{"VAR s Shape = Bad(1)", "1:431: cannot initialize s (Shape) with a Bad value" + notShape},
		{"VAR s Shape᛬ s = Bad(1)", "1:434: cannot assign a Bad value to s (Shape)" + notShape},
		{"FUNC f(s Shape) {}᛬ f(Bad(1))", "1:439: argument 1 of f must be Shape, got Bad" + notShape},
		{"CLASS H { FUNC take(s Shape) {} }᛬ H().take(Bad(1))", "1:461: argument 1 of H.take must be Shape, got Bad" + notShape},
		{"VAR m Map[Int]Shape᛬ print(get(m᛫ 1᛫ Bad(1)) == NIL)", "1:454: argument 3 of get must be Shape, got Bad" + notShape},
		{"FUNC f() Shape { RETURN Bad(1) }", "1:441: cannot return a Bad value from f, which returns Shape" + notShape},
		{"CLASS H { s Shape }᛬ h := H(NIL)᛬ h.s = Bad(1)", "1:457: cannot assign a Bad value to field s (Shape)" + notShape},
		{"CLASS H { s Shape }᛬ h := H(Bad(1))", "1:445: field s of H is Shape, got Bad" + notShape},
		{"VAR a []Shape᛬ push(a᛫ Sq(1))᛬ a[0] = Bad(1)", "1:455: cannot assign a Bad value to an element of type Shape" + notShape},
		{"VAR a []Shape᛬ push(a᛫ Bad(1))", "1:440: cannot push a Bad value onto []Shape" + notShape},
		{"VAR m Map[Int]Shape᛬ m[1] = Bad(1)", "1:445: cannot assign a Bad value to an element of type Shape" + notShape},
		{"VAR a []Shape = [Sq(1)᛫ Bad(1)]", "1:441: array element 2 is Bad, but the array holds Shape" + notShape},
		{"VAR a []Shape = [Sq(1)᛫ 3]", "1:441: array element 2 is Int, but the array holds Shape"},
		{"VAR a [][]Shape = [[Sq(1)]᛫ [Bad(1)]]", "1:446: array element 1 is Bad, but the array holds Shape" + notShape},
	}
	for _, tt := range tests {
		_, err := Compile(ifacePre + tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
	// The same places accept an object of a class that satisfies Shape.
	for _, tt := range tests[:12] {
		src := strings.ReplaceAll(tt.src, "Bad(", "Sq(")
		if _, err := Compile(ifacePre + src); err != nil {
			t.Errorf("Compile(%q) = %v", src, err)
		}
	}
}

// TestInterfaceErrors covers the other errors of interfaces: a signature
// that differs, comparisons of a class with an interface, no downcast,
// fields, unknown methods, output, copy, order, STRUCT fields, names
// that are taken, and the form of an INTERFACE.
func TestInterfaceErrors(t *testing.T) {
	const s = "VAR s Shape = Sq(1)᛬ "
	tests := []struct{ src, want string }{
		{"VAR s Shape = Wrong(1)", "1:431: cannot initialize s (Shape) with a Wrong value (Wrong does not satisfy Shape: it has a method area of other parameter or result types)"},
		{"VAR s Shape = Res(1)", "1:431: cannot initialize s (Shape) with a Res value (Res does not satisfy Shape: it has a method area of other parameter or result types)"},
		{s + "t := Sq(1)᛬ print(s == t)", "1:458: operator == cannot compare a CLASS with an INTERFACE (Shape and Sq): compare two values of one CLASS or of one INTERFACE, or a value with NIL"},
		{s + "t := Sq(1)᛬ print(t != s)", "1:458: operator != cannot compare a CLASS with an INTERFACE (Sq and Shape): compare two values of one CLASS or of one INTERFACE, or a value with NIL"},
		{s + "VAR t Sq = s", "1:449: cannot initialize t (Sq) with a Shape value (an INTERFACE value never converts back to a CLASS: there is no downcast, ADR 0024)"},
		{s + "VAR t Other = s", "1:452: cannot initialize t (Other) with a Shape value (only an object of a CLASS converts to an INTERFACE)"},
		{s + "print(s.n)", "1:445: Shape is an INTERFACE and has no fields; call its methods, such as x.m(...)"},
		{s + "s.n = 3", "1:439: Shape is an INTERFACE and has no fields; call its methods, such as x.m(...)"},
		{s + "print(s.nope())", "1:445: Shape has no method nope"},
		{s + "print(s.area(1))", "1:445: Shape.area takes 0 argument(s), got 1"},
		{"INTERFACE I { FUNC f() }᛬ VAR i I᛬ x := i.f()", "1:458: I.f(...) has no value"},
		{s + "print(s)", "1:444: cannot print Shape; print what its methods return, such as x.m()"},
		{s + "t := copy(s)", "1:448: copy cannot copy an object of Shape: objects are shared, never copied (ADR 0024)"},
		{"x := Shape(1)", "1:422: Shape is an INTERFACE and makes no objects; make an object of a CLASS that has its methods"},
		{"x := Shape", "1:422: Shape is an INTERFACE, not a value"},
		{"VAR h Heap[Shape]", "1:428: the element type of Heap must be Int, Float, String or a STRUCT, not an INTERFACE"},
		{"VAR h Set[Shape]", "1:427: the key type of Set must be Int, Float, String or a STRUCT, not an INTERFACE"},
		{"VAR h Map[Shape]Int", "1:427: the key type of Map must be Int, Float, String or a STRUCT, not an INTERFACE"},
		{"VAR a []Shape᛬ sort(a)", "1:437: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got []Shape"},
		{"STRUCT P { s Shape }", "1:430: a STRUCT cannot hold Shape: an INTERFACE is a reference, and a STRUCT holds plain data only (ADR 0024)"},
		{"STRUCT P { s []Shape }", "1:430: a STRUCT cannot hold []Shape: an INTERFACE is a reference, and a STRUCT holds plain data only (ADR 0024)"},
		{"STRUCT Shape { x Int }", "1:424: Shape is already declared as an INTERFACE"},
		{"CLASS Shape { x Int }", "1:423: INTERFACE Shape is already declared"},
		{"FUNC Shape() {}", "1:422: Shape is already declared as an INTERFACE"},
		{"Shape := 1", "1:417: Shape is already declared as an INTERFACE"},
		{"FUNC f(Shape Int) {}", "1:424: Shape is already declared as an INTERFACE"},
		{"INTERFACE Shape { FUNC g() }", "1:427: INTERFACE Shape is already declared"},
		{"INTERFACE Sq { FUNC g() }", "1:427: CLASS Sq is already declared"},
		{"INTERFACE print { FUNC f() }", "1:427: print is predeclared and cannot be declared"},
		{"INTERFACE I { FUNC f()᛬ FUNC f() }", "1:446: duplicate method f in I"},
		{"INTERFACE I { FUNC f() { } }", "1:440: a method of an INTERFACE has no body: write only FUNC f(...) and give the body in a CLASS"},
		{"INTERFACE I { x Int }", `1:431: unexpected "x", expected FUNC or "}"`},
		{"INTERFACE I { FUNC f(a Int᛫ a Int) }", "1:445: duplicate parameter a"},
		{"INTERFACE I { FUNC f(a Q) }", "1:440: undefined type Q (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{"IF TRUE { INTERFACE I { FUNC f() } }", "1:427: INTERFACE is only allowed at the top level, not inside a block"},
		{"FUNC g() { INTERFACE I { FUNC f() } }", "1:428: INTERFACE is only allowed at the top level, not inside a block"},
		{"INTERFACE I { FUNC f() Int }᛬ VAR x I = NIL᛬ VAR y Shape = x", "1:476: cannot initialize y (Shape) with a I value (only an object of a CLASS converts to an INTERFACE)"},
		{"x := NIL᛬ VAR s Shape = x", "1:422: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{"VAR a []Sq᛬ VAR b []Shape = a", "1:445: cannot initialize b ([]Shape) with a []Sq value"},
		{"VAR a []Shape = fill(2᛫ Sq(1))", "1:433: cannot initialize a ([]Shape) with a []Sq value"},
	}
	for _, tt := range tests {
		_, err := Compile(ifacePre + tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// ifaceFormat has every form of interfaces in the canonical text: an
// interface declared before and after the classes that satisfy it, one
// whose methods take and return interfaces and records, a class that
// satisfies two, and interface values in variables, parameters, results,
// fields, arrays, array literals and maps.
const ifaceFormat = "STRUCT P {\n    x Int᛬\n}\n" +
	"INTERFACE Shape {\n    FUNC area() Int᛬\n    FUNC scale(k Int᛫ p P) Shape᛬\n}\n" +
	"CLASS Sq {\n    s Int᛬\n    FUNC area() Int {\n        RETURN SELF.s * SELF.s᛬\n    }\n    FUNC scale(k Int᛫ p P) Shape {\n        RETURN Sq(SELF.s * k + p.x)᛬\n    }\n    FUNC label() String {\n        RETURN ᚛sq᚜᛬\n    }\n}\n" +
	"CLASS Pair {\n    a Shape᛬\n    b Labeled᛬\n}\n" +
	"INTERFACE Labeled {\n    FUNC label() String᛬\n}\n" +
	"INTERFACE Empty {}\n" +
	"FUNC sum(a []Shape) Int {\n    t := 0᛬\n    VAR i Int᛬\n    FOR i < len(a) {\n        t = t + a[i].area()᛬\n        i = i + 1᛬\n    }\n    RETURN t᛬\n}\n" +
	"VAR s Shape = Sq(2)᛬\nVAR all []Shape = [s᛫ s.scale(2᛫ P(1))᛫ NIL]᛬\nall[2] = Sq(1)᛬\n" +
	"VAR m Map[Int]Labeled᛬\nm[1] = Sq(3)᛬\nVAR e Empty = Sq(0)᛬\npr := Pair(s᛫ m[1])᛬\n" +
	"print(sum(all) + pr.a.area())᛬\nprint(pr.b.label() + m[1].label())᛬\nprint(e != NIL && all[0] == s)᛬\n"

// TestInterfaceFormat: Format(Parse(p)) is p and both run alike; latin ->
// younger -> latin is the identity, INTERFACE is ᚢᛁᚦᛘᚢᛏ in the younger pack
// (D0024-13, ADR 0016 段階 4), and the younger text runs alike.
func TestInterfaceFormat(t *testing.T) {
	prog, err := syntax.Parse(ifaceFormat)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); got != ifaceFormat {
		t.Errorf("Format = %q, want %q", got, ifaceFormat)
	}
	const want = "34\nsqsq\ntrue\n"
	c, err := Compile(ifaceFormat)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != want || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
	runic, _ := lexicon.Get("younger")
	text, err := syntax.Convert(ifaceFormat, lexicon.Latin(), runic)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "INTERFACE") || !strings.Contains(text, "ᚢᛁᚦᛘᚢᛏ Shape {") {
		t.Errorf("younger text:\n%s", text)
	}
	back, err := syntax.Convert(text, runic, lexicon.Latin())
	if err != nil || back != ifaceFormat {
		t.Errorf("round trip = %q, %v", back, err)
	}
	rc, err := CompileIn(text, runic)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := rc.Run(); out != want || err != nil {
		t.Errorf("Run in younger = %q, %v", out, err)
	}
	if _, err := syntax.Convert("uiþmut := 1᛬ print(1)", lexicon.Latin(), runic); err == nil {
		t.Errorf("an identifier like INTERFACE converted")
	}
}

// TestInterfaceLimits: a call on an interface counts toward the call limit
// and the stack limit like a call of a method (ADR 0024, 11), and the
// receiver, the arguments and the NIL check come in that order (ADR
// 0024, 6). The C++ golden iface_nil_call checks the order there.
func TestInterfaceLimits(t *testing.T) {
	const callMsg = "call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)"
	const i = "INTERFACE I { FUNC f(k Int) Int }᛬ "
	for _, tt := range []struct{ src, out, want string }{
		{i + "CLASS T { FUNC f(k Int) Int { IF k == 0 { RETURN 1 }᛬ VAR me I = SELF᛬ RETURN me.f(k - 1) + me.f(k - 1) } }᛬ VAR x I = T()᛬ print(x.f(10))᛬ print(x.f(40))",
			"1024\n", "1:130: " + callMsg},
		{i + "CLASS T { FUNC f(k Int) Int { RETURN k } }᛬ VAR x I = T()᛬ VAR n Int᛬ FOR n < 1000000 { n = n + x.f(1) }᛬ print(n)", "1000000\n", ""},
		{i + "CLASS T { FUNC f(k Int) Int { RETURN k } }᛬ VAR x I = T()᛬ VAR n Int᛬ FOR n < 1000000 { n = n + x.f(1) }᛬ print(n)᛬ print(x.f(0))", "1000000\n", "1:159: " + callMsg},
		{i + "CLASS T { FUNC f(k Int) Int { VAR me I = SELF᛬ RETURN me.f(k + 1) } }᛬ VAR x I = T()᛬ print(x.f(0))", "", "1:92: stack limit exceeded"},
		{i + "CLASS T { n Int᛬ FUNC f(k Int) Int { RETURN k } }᛬ FUNC say(s String) Int { print(s)᛬ RETURN 1 }᛬ VAR z I᛬ print(z.f(say(᚛a᚜)))", "a\n", "1:150: the object is NIL"},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatal(err)
		}
		out, err := c.Run()
		got := ""
		if err != nil {
			got = err.Error()
		}
		if out != tt.out || !strings.HasPrefix(got, tt.want) || (tt.want == "") != (got == "") {
			t.Errorf("%q: got %q, %q; want %q, %q", tt.src, out, got, tt.out, tt.want)
		}
	}
}

// TestInterfaceTable: a program may declare ast.MaxInterfaces interfaces
// as well as ast.MaxClasses classes (the bit 0 of the number of a keyed
// object type tells them apart; ast/iface.go), and one more interface is
// reported. The numbers belong to the program, so nothing is left
// between compilations.
func TestInterfaceTable(t *testing.T) {
	var b strings.Builder
	for k := range ast.MaxInterfaces {
		b.WriteString("INTERFACE I" + strconv.Itoa(k) + " { FUNC f() Int }᛬ ")
	}
	b.WriteString("CLASS C { FUNC f() Int { RETURN 7 } }᛬ VAR x I4094 = C()᛬ print(x.f())")
	for range 2 {
		c, err := Compile(b.String())
		if err != nil {
			t.Fatalf("%d interfaces: %v", ast.MaxInterfaces, err)
		}
		if out, err := c.Run(); err != nil || out != "7\n" {
			t.Fatalf("Run = %q, %v", out, err)
		}
	}
	src := strings.Replace(b.String(), "CLASS C", "INTERFACE Z { FUNC f() Int }᛬ CLASS C", 1)
	_, err := Compile(src)
	if want := "too many INTERFACEs in one program (at most " + strconv.Itoa(ast.MaxInterfaces) + ")"; err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Errorf("%d interfaces: error = %v, want %q", ast.MaxInterfaces+1, err, want)
	}
	_, err = Compile("VAR z Z᛬ " + src)
	if want := "1:7: too many INTERFACEs in one program"; err == nil || !strings.HasPrefix(err.Error(), want) {
		t.Errorf("used before: error = %v, want %q", err, want)
	}
}

// TestInterfaceVtables: a class derives in C++ from the interfaces that
// the program converts it to, and only from them; a class that satisfies
// an interface but is never converted has no base and so no vtable.
func TestInterfaceVtables(t *testing.T) {
	c, err := Compile("INTERFACE I { FUNC f() Int }᛬ INTERFACE J { FUNC f() Int }᛬ CLASS A { FUNC f() Int { RETURN 1 } }᛬ CLASS B { FUNC f() Int { RETURN 2 } }᛬ CLASS N { v Int }᛬ VAR x I = A()᛬ VAR y J = A()᛬ b := B()᛬ print(x.f() + y.f() + b.f())")
	if err != nil {
		t.Fatal(err)
	}
	cpp := c.CPP()
	for _, want := range []string{"struct c_A final : i_I, i_J {\n", "struct c_B {\n", "struct c_N {\n", "    virtual std::int64_t f_f() = 0;\n", "protected:\n    ~i_I() = default;\n"} {
		if !strings.Contains(cpp, want) {
			t.Errorf("C++ lacks %q:\n%s", want, cpp)
		}
	}
	if out, err := c.Run(); err != nil || out != "4\n" {
		t.Errorf("Run = %q, %v", out, err)
	}
}
