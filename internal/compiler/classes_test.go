package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// TestClassErrors covers the syntax and type errors of classes (ADR 0024,
// 段階 1): the declaration, the names a CLASS takes, fields, C(...), NIL
// without a type, what an object can never do (order, print, copy) and a
// STRUCT that would hold one.
func TestClassErrors(t *testing.T) {
	const n = "CLASS N { v Int᛬ next N }᛬ "
	tests := []struct{ src, want string }{
		{"x := NIL", "1:6: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{n + "x := NIL", "1:33: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{"STRUCT P { n N }᛬ CLASS N { v Int }", "1:14: a STRUCT cannot hold N: a CLASS is a reference, and a STRUCT holds plain data only (ADR 0024)"},
		{"CLASS N { v Int }᛬ STRUCT P { n []N }", "1:33: a STRUCT cannot hold []N: a CLASS is a reference, and a STRUCT holds plain data only (ADR 0024)"},
		{n + "a := N(1᛫ NIL)᛬ print(a < a)", "1:52: operator < needs two Int, two Float, two String or two values of one STRUCT, got N and N"},
		{n + "VAR a []N᛬ sort(a)", "1:44: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got []N"},
		{n + "VAR h Heap[N]", "1:39: the element type of Heap must be Int, Float, String or a STRUCT, not a CLASS"},
		{n + "VAR s Set[N]", "1:38: the key type of Set must be Int, Float, String or a STRUCT, not a CLASS"},
		{n + "VAR m Map[N]Int", "1:38: the key type of Map must be Int, Float, String or a STRUCT, not a CLASS"},
		{n + "a := N(1᛫ NIL)᛬ b := copy(a)", "1:54: copy cannot copy an object of N: objects are shared, never copied (ADR 0024); make a new one with N(...)"},
		{"VAR x Node", "1:7: undefined type Node (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{"CLASS N { next Node }", "1:16: undefined type Node (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{n + "a := N(1᛫ NIL)᛬ print(a)", "1:50: cannot print N; print its fields, such as o.x"},
		{n + "a := N(1᛫ NIL)᛬ print(toString(a))", "1:59: argument 1 of toString must be Int, Float or Bool, got N"},
		{n + "a := N(1᛫ NIL)᛬ write(a)", "1:50: cannot write N; write its fields, such as o.x"},
		{n + "print(NIL == NIL)", "1:38: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{n + "a := N(1᛫ NIL)᛬ print(a == 1)", "1:52: operator == needs operands of the same type, got N and Int"},
		{"CLASS A { v Int }᛬ CLASS B { v Int }᛬ print(A(1) == B(1))", "1:50: operator == needs operands of the same type, got A and B"},
		{n + "print(NIL.v)", "1:37: NIL has no fields"},
		{n + "a := N(1᛫ NIL)᛬ print(a.w)", "1:51: N has no field w"},
		{n + "a := N(1)", "1:33: N has 2 field(s), got 1 value(s)"},
		{n + "a := N(TRUE᛫ NIL)", "1:35: field v of N is Int, got Bool"},
		{n + "a := N(1᛫ 2)", "1:38: field next of N is N, got Int"},
		{"IF TRUE { CLASS N { v Int } }", "1:11: CLASS is only allowed at the top level, not inside a block"},
		{"FUNC f() { CLASS N { v Int } }", "1:12: CLASS is only allowed at the top level, not inside a block"},
		{n + "CLASS N { w Int }", "1:34: CLASS N is already declared"},
		{n + "VAR N Int", "1:32: N is already declared as a CLASS"},
		{n + "FUNC N() {}", "1:33: N is already declared as a CLASS"},
		{n + "STRUCT N { v Int }", "1:35: N is already declared as a CLASS"},
		{"STRUCT N { v Int }᛬ CLASS N { v Int }", "1:8: N is already declared as a CLASS"},
		{"CLASS N { v Int᛬ v Int }", "1:18: duplicate field v"},
		{"CLASS len { v Int }", "1:7: len is predeclared and cannot be declared"},
		{n + "a := [NIL᛫ NIL]", "1:33: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{n + "a := fill(3᛫ NIL)", "1:41: NIL needs a type: declare the variable with VAR name C, or compare an object with NIL"},
		{n + "N(1᛫ NIL)", "1:28: the value of N(...) is not used"},
		{n + "print(N)", "1:34: N is a CLASS; make an object of it with N(...)"},
		{n + "a := N(1᛫ NIL)᛬ a.v = TRUE", "1:50: cannot assign a Bool value to field v (Int)"},
		{n + "VAR a N = 3", "1:38: cannot initialize a (N) with a Int value"},
		{n + "a := N(1᛫ NIL)᛬ print(len(a))", "1:54: argument 1 of len must be String, an array, a heap, a set or a map, got N"},
		{n + "print(NIL)", "1:34: cannot print NIL"},
		{n + "x := 3᛬ x = NIL", "1:40: cannot assign a NIL value to x (Int)"},
		{n + "VAR a []Int᛬ push(a᛫ NIL)", "1:49: cannot push a NIL value onto []Int"},
		{n + "a := N(1᛫ NIL)᛬ print(a + a)", "1:52: operator + needs two Int, two Float or two String operands, got N and N"},
		{n + "a := [N(1᛫ NIL)᛫ NIL᛫ 3]", "1:50: array element 3 is Int, but the first element is N"},
		{n + "FUNC f() N { RETURN 3 }", "1:48: cannot return a Int value from f, which returns N"},
		{n + "VAR m Map[Int]N᛬ print(m)", "1:51: cannot print Map[Int]N; print keys(m)"},
		{n + "a := N(1᛫ NIL)᛬ print(-a)", "1:50: operator - needs an Int or Float operand, got N"},
		{n + "a := N(1᛫ NIL)᛬ print(a[0])", "1:51: cannot index a N value"},
		{n + "a := N(1᛫ NIL)᛬ IF a { print(1) }", "1:47: IF condition must be Bool, got N"},
		{"CLASS N { v Int }᛬ CLASS N { w Int }", "1:26: CLASS N is already declared"},
		{"CLASS { v Int }", "1:7: unexpected \"{\", expected class name"},
		{"CLASS N { v Int w Int }", "1:17: unexpected \"w\", expected ᛬ or \"}\""},
		{"CLASS N v Int", "1:9: unexpected \"v\", expected \"{\""},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// classFormat is a program with every form of classes, in the canonical
// text: a class that names itself and a class declared after it, NIL,
// fields written through an element, a map value and a call, and a class
// without fields.
const classFormat = "CLASS Node {\n    val Int᛬\n    next Node᛬\n    tag Tag᛬\n    kids []Node᛬\n}\nCLASS Tag {}\n" +
	"STRUCT P {\n    x Int᛬\n}\nCLASS Box {\n    p P᛬\n    m Map[Int]Node᛬\n}\n" +
	"FUNC same(n Node) Node {\n    RETURN n᛬\n}\n" +
	"VAR none Node᛬\nn := Node(1᛫ NIL᛫ Tag()᛫ [none])᛬\nn.kids[0] = n᛬\nn.kids[0].next = Node(2᛫ n᛫ NIL᛫ n.kids)᛬\n" +
	"same(n).val = same(n).val + n.next.val᛬\nVAR m Map[Int]Node᛬\nb := Box(P(4)᛫ m)᛬\nb.m[7] = n.next᛬\nb.m[7].val = b.m[7].val * 10᛬\nb.p.x = b.p.x + 1᛬\n" +
	"print(n.val + n.next.val + b.p.x)᛬\nprint(n.next.next == n && n.next.tag == NIL && NIL != n.tag)᛬\n"

// TestClassFormat: Format(Parse(p)) is p and both run alike. The younger
// pack spells CLASS ᚴᚢᚾ and NIL ᛁᚴᛁ (2026-12-14, D0024-13), so latin ->
// younger -> latin is the identity for a program with classes, and the
// younger text runs alike. A pack that marks a word pending still refuses
// a program that needs it.
func TestClassFormat(t *testing.T) {
	prog, err := syntax.Parse(classFormat)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); got != classFormat {
		t.Errorf("Format = %q, want %q", got, classFormat)
	}
	c, err := Compile(classFormat)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "28\ntrue\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
	runic, _ := lexicon.Get("younger")
	for _, src := range []string{classFormat, "CLASS N { v Int }᛬ print(1)", "CLASS N { n N }᛬ VAR x N = NIL᛬ print(x == NIL)",
		"STRUCT P { x Int }᛬ VAR q P᛬ print(q.x == 0 && TRUE)᛬ x := 1"} {
		text, err := syntax.Convert(src, lexicon.Latin(), runic)
		if err != nil {
			t.Fatalf("Convert(%q) = %v", src, err)
		}
		if strings.Contains(text, "CLASS") || strings.Contains(text, "NIL") {
			t.Errorf("the younger text still has a Latin word:\n%s", text)
		}
		back, err := syntax.Convert(text, runic, lexicon.Latin())
		want, _ := syntax.Convert(src, lexicon.Latin(), lexicon.Latin())
		if err != nil || back != want {
			t.Errorf("round trip = %q, %v, want %q", back, err, want)
		}
	}
	text, err := syntax.Convert(classFormat, lexicon.Latin(), runic)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(text, "ᚴᚢᚾ Node {\n") || !strings.Contains(text, "n := Node(1᛫ ᛁᚴᛁ᛫ Tag()᛫ [none])᛬") {
		t.Errorf("younger text:\n%s", text)
	}
	rc, err := CompileIn(text, runic)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := rc.Run(); out != "28\ntrue\n" || err != nil {
		t.Errorf("Run in younger = %q, %v", out, err)
	}

	// A pack with no spelling of CLASS and NIL yet (a pending row) refuses.
	var forms [lexicon.NumMeanings]string
	for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
		if m != lexicon.MClass && m != lexicon.MNil {
			forms[m] = runic.Form(m)
		}
	}
	gap := lexicon.NewPack("gap", lexicon.ScriptYounger, false, forms)
	if _, err := syntax.Convert("CLASS N { n N }᛬ VAR x N = NIL", lexicon.Latin(), gap); err == nil || err.Error() != "1:1: cannot convert to pack gap: CLASS has no spelling there yet (no spelling yet: the pack marks the word pending)" || !syntax.NoSpellingYet(err) {
		t.Errorf("Convert error = %v", err)
	}
	if _, err := syntax.Convert("VAR x []Int᛬ print(len(x) == 0 && NIL == NIL)", lexicon.Latin(), gap); err == nil || !strings.Contains(err.Error(), "1:35: cannot convert to pack gap: NIL has no spelling") {
		t.Errorf("Convert error = %v", err)
	}
	// A String whose text is the Latin spelling of such a word is not the
	// word: the program converts (review of the stage 1 branch).
	for _, src := range []string{"print(᚛NIL᚜)᛬ print(᚛CLASS᚜)", "VAR s String = ᚛NIL᚜᛬ print(s)"} {
		if _, err := syntax.Convert(src, lexicon.Latin(), gap); err != nil {
			t.Errorf("Convert(%q) = %v", src, err)
		}
	}
	// A Latin identifier that transliterates like the new words cannot stay
	// one in the younger pack: it would read as the reserved word.
	for _, src := range []string{"kun := 1᛬ print(kun)", "VAR iki Int᛬ print(iki)"} {
		if _, err := syntax.Convert(src, lexicon.Latin(), runic); err == nil || !strings.Contains(err.Error(), "transliterates like the reserved word") {
			t.Errorf("Convert(%q) error = %v, want a clash with a reserved word", src, err)
		}
	}
}

// TestClassRecordCopy is the regression of ADR 0024 (決定 8): a record read
// from an object is a copy, so changing the object later does not change
// it, and a record stored into an object is copied in.
func TestClassRecordCopy(t *testing.T) {
	src := "STRUCT P { x Int᛬ s String }᛬ CLASS O { p P }᛬ o := O(P(1᛫ ᚛a᚜))᛬ p := o.p᛬ o.p.x = 9᛬ o.p.s = ᚛b᚜᛬ print(p.x)᛬ print(p.s)᛬ " +
		"q := P(2᛫ ᚛c᚜)᛬ o.p = q᛬ q.x = 3᛬ print(o.p.x)᛬ r := [o.p]᛬ o.p.x = 4᛬ print(r[0].x)"
	c, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "1\na\n2\n2\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestClassNilArrayLiteral: an array literal of NIL takes the class from
// where its type is known (VAR with a type, assignment, argument, return
// value, push), also inside another array literal; with nothing to say the
// class, it is still an error (review of the stage 1 branch).
func TestClassNilArrayLiteral(t *testing.T) {
	const n = "CLASS C { x Int᛬ k []C }᛬ "
	src := n + "VAR a []C = [NIL]᛬ a = [NIL᛫ NIL]᛬ FUNC f(a []C) Int { RETURN len(a) }᛬ FUNC g() [][]C { RETURN [[NIL]] }᛬ " +
		"b := [[C(1᛫ [NIL])]᛫ [NIL]]᛬ VAR d [][]C᛬ push(d᛫ [NIL᛫ NIL᛫ NIL])᛬ d[0] = [NIL]᛬ b[0][0].k = [NIL᛫ NIL]᛬ " +
		"VAR m Map[Int][]C᛬ m[1] = [NIL]᛬ print(len(a) + f([NIL]) + len(g()[0]) + len(b[1]) + len(d[0]) + len(b[0][0].k) + len(m[1]))᛬ print(b[1][0] == NIL)"
	c, err := Compile(src)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "9\ntrue\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
	for _, tc := range []struct{ src, want string }{
		{n + "a := [[NIL]]", "1:32: NIL needs a type"},
		{n + "VAR a []Int = [NIL]", "1:41: NIL needs a type"},
		{n + "VAR a [][]Int = [[NIL]]", "1:44: NIL needs a type"},
	} {
		if _, err := Compile(tc.src); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("Compile(%q) = %v, want %s", tc.src, err, tc.want)
		}
	}
}
