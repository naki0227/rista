package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// TestMethodErrors covers the syntax and type errors of methods and SELF
// (ADR 0024, 段階 2): SELF outside a method or assigned, duplicate
// methods and methods named like a field, unknown methods, NIL and other
// values as receivers, wrong arguments, and a body that tries to see a
// field or a method without SELF, or a top-level variable.
func TestMethodErrors(t *testing.T) {
	const n = "CLASS N { v Int᛬ next N᛬ FUNC get() Int { RETURN SELF.v } FUNC set(x Int) { SELF.v = x } }᛬ "
	tests := []struct{ src, want string }{
		{"print(SELF)", "1:7: SELF is only allowed inside a method of a CLASS"},
		{"FUNC f() Int { RETURN SELF.v }", "1:23: SELF is only allowed inside a method of a CLASS"},
		{n + "x := SELF", "1:98: SELF is only allowed inside a method of a CLASS"},
		{n + "SELF.v = 1", "1:93: SELF is only allowed inside a method of a CLASS"},
		{n + "CLASS M { v Int᛬ FUNC f() { SELF = NIL } }", "1:121: cannot assign to SELF: it is the object the method was called on"},
		{n + "CLASS M { v Int᛬ FUNC f() { SELF := NIL } }", "1:121: cannot assign to SELF: it is the object the method was called on"},
		{n + "CLASS M { v Int᛬ FUNC f(SELF Int) {} }", "1:117: unexpected \"SELF\", expected parameter name"},
		{n + "VAR SELF Int", "1:97: unexpected \"SELF\", expected identifier"},
		{n + "CLASS M { v Int᛬ FUNC f() { SELF } }", "1:126: unexpected \"}\", expected \".\" after SELF"},
		{n + "CLASS M { v Int᛬ FUNC f() {} FUNC f() {} }", "1:127: duplicate method f in M"},
		{n + "CLASS M { v Int᛬ FUNC v() {} }", "1:115: M has a field v; a method cannot have the name of a field"},
		{n + "CLASS M { FUNC f() {} v Int }", "1:115: the fields of a CLASS come before its methods"},
		{n + "a := N(1᛫ NIL)᛬ a.nope()", "1:110: N has no method nope"},
		{n + "a := N(1᛫ NIL)᛬ print(a.v())", "1:116: v is a field of N, not a method; read it as x.v"},
		{n + "a := N(1᛫ NIL)᛬ print(a.get)", "1:116: get is a method of N; call it as x.get(...)"},
		{n + "a := N(1᛫ NIL)᛬ a.get(1)", "1:110: N.get takes 0 argument(s), got 1"},
		{n + "a := N(1᛫ NIL)᛬ a.set()", "1:110: N.set takes 1 argument(s), got 0"},
		{n + "a := N(1᛫ NIL)᛬ a.set(TRUE)", "1:115: argument 1 of N.set must be Int, got Bool"},
		{n + "a := N(1᛫ NIL)᛬ x := a.set(1)", "1:115: N.set(...) has no value"},
		{n + "a := N(1᛫ NIL)᛬ a.get() = 3", "1:117: cannot assign to the result of a method call"},
		{n + "print(NIL.get())", "1:102: NIL has no methods"},
		{n + "x := 3᛬ print(x.get())", "1:108: a Int value has no methods"},
		{n + "a := [N(1᛫ NIL)]᛬ print(a.get())", "1:118: a []N value has no methods"},
		{n + "CLASS M { v Int᛬ FUNC f() Int { RETURN v } }", "1:132: undefined: v"},
		{n + "y := 1᛬ CLASS M { v Int᛬ FUNC f() Int { RETURN y } }", "1:140: undefined: y"},
		{n + "CLASS M { v Int᛬ FUNC f() Int { RETURN g() } FUNC g() Int { RETURN 1 } }", "1:132: undefined: g (a method of M is called as SELF.g(...))"},
		{n + "CLASS M { v Int᛬ FUNC f() Int { RETURN SELF.w } }", "1:136: M has no field w"},
		{n + "CLASS M { v Int᛬ FUNC f() Int { print(1) } }", "1:110: missing RETURN at the end of M.f, which returns Int"},
		{n + "CLASS M { v Int᛬ FUNC f() Int { RETURN TRUE } }", "1:132: cannot return a Bool value from M.f, which returns Int"},
		{n + "CLASS M { v Int᛬ FUNC f() { RETURN 1 } }", "1:128: M.f returns no value"},
		{n + "CLASS M { v Int᛬ FUNC f(x Q) {} }", "1:119: undefined type Q (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{n + "CLASS M { v Int᛬ FUNC f(x Int᛫ x Int) {} }", "1:124: duplicate parameter x"},
		{n + "CLASS M { v Int᛬ FUNC f() { CLASS K { v Int } } }", "1:121: CLASS is only allowed at the top level, not inside a block"},
		{n + "CLASS M { v Int᛬ FUNC f() { FUNC g() {} } }", "1:121: FUNC is only allowed at the top level, not inside a block"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// methodFormat is a program with every form of methods, in the canonical
// text: a class with fields and methods, one with methods only, method
// calls as expressions and statements, on SELF, on an element, on a
// field and on the result of a call, and a method named like a
// predeclared function and like a top-level function.
const methodFormat = "CLASS Node {\n    val Int᛬\n    next Node᛬\n" +
	"    FUNC sum() Int {\n        s := 0᛬\n        p := SELF᛬\n        FOR p != NIL {\n            s = s + p.val᛬\n            p = p.next᛬\n        }\n        RETURN s᛬\n    }\n" +
	"    FUNC push(v Int) Node {\n        RETURN Node(v᛫ SELF)᛬\n    }\n" +
	"    FUNC bump() {\n        SELF.val = SELF.val + 1᛬\n        IF SELF.next != NIL {\n            SELF.next.bump()᛬\n        }\n    }\n}\n" +
	"CLASS Tool {\n    FUNC twice(n Int) Int {\n        RETURN twice(n)᛬\n    }\n}\n" +
	"FUNC twice(n Int) Int {\n    RETURN n * 2᛬\n}\n" +
	"FUNC make() Node {\n    RETURN Node(1᛫ NIL)᛬\n}\n" +
	"VAR head Node᛬\nhead = Node(3᛫ head)᛬\nhead = head.push(5)᛬\nhead.bump()᛬\nhead.next.bump()᛬\nmake().bump()᛬\n" +
	"nodes := [head᛫ make()]᛬\nnodes[0].bump()᛬\nprint(head.sum() + nodes[1].push(2).sum() + Tool().twice(head.next.val))᛬\n"

// TestMethodFormat: Format(Parse(p)) is p and both run alike; latin ->
// younger -> latin is the identity, SELF is ᛋᛁᛅᛚᚠᛦ in the younger pack
// (D0024-13, ADR 0016 段階 4), and the younger text runs alike.
func TestMethodFormat(t *testing.T) {
	prog, err := syntax.Parse(methodFormat)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); got != methodFormat {
		t.Errorf("Format = %q, want %q", got, methodFormat)
	}
	const want = "28\n"
	c, err := Compile(methodFormat)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != want || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
	runic, _ := lexicon.Get("younger")
	text, err := syntax.Convert(methodFormat, lexicon.Latin(), runic)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "SELF") || !strings.Contains(text, "ᛋᛁᛅᛚᚠᛦ.val = ᛋᛁᛅᛚᚠᛦ.val + 1᛬") {
		t.Errorf("younger text:\n%s", text)
	}
	back, err := syntax.Convert(text, runic, lexicon.Latin())
	if err != nil || back != methodFormat {
		t.Errorf("round trip = %q, %v", back, err)
	}
	rc, err := CompileIn(text, runic)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := rc.Run(); out != want || err != nil {
		t.Errorf("Run in younger = %q, %v", out, err)
	}
	// An identifier spelled like the new word cannot stay one there.
	if _, err := syntax.Convert("sialfʀ := 1᛬ print(1)", lexicon.Latin(), runic); err == nil {
		t.Errorf("an identifier like SELF converted")
	}
}

// TestMethodLimits: a method counts toward the call limit and the stack
// limit like a function (ADR 0024, 4 and 11). The generated C++ has
// neither limit (ADR 0005), so these are not C++ goldens.
func TestMethodLimits(t *testing.T) {
	const callMsg = "call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)"
	for _, tt := range []struct{ src, out, want string }{
		{"CLASS T { n Int᛬ FUNC f(k Int) Int { IF k == 0 { RETURN 1 }᛬ RETURN SELF.f(k - 1) + SELF.f(k - 1) } }᛬ t := T(0)᛬ print(t.f(10))᛬ print(t.f(40))",
			"1024\n", "1:89: " + callMsg},
		// Exactly the limit, method calls and function calls together.
		{"CLASS T { FUNC g() {} }᛬ FUNC h() {}᛬ t := T()᛬ VAR i Int᛬ FOR i < 500000 { t.g()᛬ h()᛬ i = i + 1 }᛬ print(i)", "500000\n", ""},
		{"CLASS T { FUNC g() {} }᛬ FUNC h() {}᛬ t := T()᛬ VAR i Int᛬ FOR i < 500000 { t.g()᛬ h()᛬ i = i + 1 }᛬ print(i)᛬ t.g()", "500000\n", "1:113: " + callMsg},
		{"CLASS T { FUNC down(k Int) Int { RETURN SELF.down(k + 1) } }᛬ print(T().down(0))", "", "1:45: stack limit exceeded"},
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

// TestMethodNilOrder: the receiver, then the arguments left to right,
// then the check of NIL (ADR 0024, 6): an argument that prints prints
// before the error, at the "." of the call. The C++ golden
// class_method_nil checks the same in the other back end.
func TestMethodNilOrder(t *testing.T) {
	src := "CLASS N { v Int᛬ FUNC f(a Int᛫ b Int) Int { RETURN a + b } }᛬ FUNC say(s String) Int { print(s)᛬ RETURN 1 }᛬ VAR z N᛬ print(z.f(say(᚛a᚜)᛫ say(᚛b᚜)))"
	c, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.Run()
	if out != "a\nb\n" || err == nil || err.Error() != "1:126: the object is NIL" {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestMethodSelfNotShadowed: in the younger pack SELF is spelled ᛋᛁᛅᛚᚠᛦ,
// so the ASCII word SELF is an ordinary identifier there. A parameter or
// a local of that name must not take the place of the receiver in the
// interpreter (review of 段階 2: it gave wrong values, "the object is
// NIL" and a Go panic). The outputs are those of the generated C++, where
// SELF is this.
func TestMethodSelfNotShadowed(t *testing.T) {
	p, ok := lexicon.Get("younger")
	if !ok {
		t.Fatal("no younger pack")
	}
	const cls = "ᚴᚢᚾ M { w ᚼᛅᛁᛚᛏᛅᛚᛅ᛬ }᛬ ᚴᚢᚾ E { }᛬ ᚴᚢᚾ N { a ᚼᛅᛁᛚᛏᛅᛚᛅ᛬ v ᚼᛅᛁᛚᛏᛅᛚᛅ᛬ " +
		"ᚢᛁᚱᚴ get(SELF M) ᚼᛅᛁᛚᛏᛅᛚᛅ { ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.a + SELF.w }᛬ " +
		"ᚢᛁᚱᚴ get2(SELF E) ᚼᛅᛁᛚᛏᛅᛚᛅ { ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.v }᛬ " +
		"ᚢᛁᚱᚴ geti(SELF ᚼᛅᛁᛚᛏᛅᛚᛅ) ᚼᛅᛁᛚᛏᛅᛚᛅ { ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.v + SELF }᛬ " +
		"ᚢᛁᚱᚴ loc() ᚼᛅᛁᛚᛏᛅᛚᛅ { SELF := 100᛬ ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.v + SELF }᛬ " +
		"ᚢᛁᚱᚴ obj() ᚼᛅᛁᛚᛏᛅᛚᛅ { SELF := N(5᛫ 6)᛬ ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.a * 10 + SELF.a }᛬ " +
		"ᚢᛁᚱᚴ arr() ᚼᛅᛁᛚᛏᛅᛚᛅ { SELF := [1᛫ 2᛫ 3]᛬ ᛋᛁᛅᛚᚠᛦ.v = 99᛬ ᛋᚴᛁᛚᛅ ᛋᛁᛅᛚᚠᛦ.v + len(SELF) } }᛬ "
	for _, tt := range []struct{ call, out string }{
		{"print(n.get(M(99)))", "100\n"},
		{"print(n.get2(E()))", "2\n"},
		{"print(n.geti(10))", "12\n"},
		{"print(n.loc())", "102\n"},
		{"print(n.obj())", "15\n"},
		{"print(n.arr())᛬ print(n.v)", "102\n99\n"},
	} {
		src := cls + "n := N(1᛫ 2)᛬ " + tt.call
		c, err := CompileIn(src, p)
		if err != nil {
			t.Fatalf("%s: %v", tt.call, err)
		}
		out, err := c.Run()
		if out != tt.out || err != nil {
			t.Errorf("%s: Run = %q, %v; want %q", tt.call, out, err, tt.out)
		}
	}
}
