package compiler

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// TestRecordErrors covers the syntax and type errors of records (ADR 0015,
// 4): the declaration, the names a STRUCT takes, fields, R(...), the order
// of records (stage 3) and what a record can never do (print, len, copy).
func TestRecordErrors(t *testing.T) {
	const p = "STRUCT P { x Int }᛬ "
	tests := []struct{ src, want string }{
		{p + "STRUCT P { y Int }", "1:28: STRUCT P is already declared"},
		{"STRUCT P { x Int᛬ x Int }", "1:19: duplicate field x"},
		{"STRUCT P { }", "1:12: STRUCT P needs at least one field"},
		{"STRUCT P { a []Int }", "1:14: a field cannot be []Int: a STRUCT holds Int, Bool, String, Float and other STRUCTs only"},
		{"STRUCT P { m Map[Int]Int }", "1:14: a field cannot be Map[Int]Int: a STRUCT holds Int, Bool, String, Float and other STRUCTs only"},
		{"STRUCT P { p P }", "1:14: a field cannot have the type of its own STRUCT P"},
		{"STRUCT P { x Int y Int }", "1:18: unexpected \"y\", expected ᛬ or \"}\""},
		{"STRUCT { x Int }", "1:8: unexpected \"{\", expected record name"},
		{p + "VAR P Int", "1:25: P is already declared as a STRUCT"},
		{p + "FUNC P() {}", "1:26: P is already declared as a STRUCT"},
		{p + "FUNC f(P Int) {}", "1:28: P is already declared as a STRUCT"},
		{"STRUCT len { x Int }", "1:8: len is predeclared and cannot be declared"},
		{"IF TRUE { STRUCT P { x Int } }", "1:11: STRUCT is only allowed at the top level, not inside a block"},
		{"FUNC f() { STRUCT P { x Int } }", "1:12: STRUCT is only allowed at the top level, not inside a block"},
		{"VAR p P᛬ STRUCT P { x Int }", "1:7: undefined type P (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{p + "VAR p P᛬ print(p)", "1:36: cannot print P; print its fields, such as p.x"},
		{p + "VAR p []P᛬ print(p)", "1:38: cannot print []P; print its fields, such as p.x"},
		{p + "VAR p P᛬ write(p)", "1:36: cannot write P; write its fields, such as p.x"},
		{p + "VAR p P᛬ print(p.y)", "1:37: P has no field y"},
		{p + "VAR p P᛬ p.y = 1", "1:31: P has no field y"},
		{p + "VAR p P᛬ p.x = 1.5", "1:36: cannot assign a Float value to field x (Int)"},
		{p + "x := 3᛬ print(x.y)", "1:36: a Int value has no fields"},
		{p + "print(P(1᛫ 2))", "1:27: P has 1 field(s), got 2 value(s)"},
		{p + "print(P(1.5).x)", "1:29: field x of P is Int, got Float"},
		{p + "P(1)", "1:21: the value of P(...) is not used"},
		{p + "print(P.x)", "1:27: P is a STRUCT; make a value of it with P(...)"},
		{p + "P(1).x = 2", "1:25: cannot assign to a field of this value: assign to a field of a variable, of an element or of an object"},
		{p + "STRUCT Q { x Int }᛬ print(P(1) == Q(1))", "1:52: operator == needs operands of the same type, got P and Q"},
		{p + "VAR p P᛬ print(toString(p))", "1:45: argument 1 of toString must be Int, Float or Bool, got P"},
		{p + "VAR p P᛬ q := copy(p)", "1:40: argument 1 of copy must be an array, a heap, a set or a map, got P"},
		{p + "VAR p P᛬ print(len(p))", "1:40: argument 1 of len must be String, an array, a heap, a set or a map, got P"},
		{"STRUCT P { s String }᛬ VAR p P᛬ p.s[0] = ᚛a᚜", "1:36: cannot assign to a character of a String: a String does not change (make a new one with + or join)"},
		{p + "VAR p P᛬ print(p.)", "1:38: unexpected \")\", expected field name"},
		{p + "STRUCT Q { x Int }᛬ print(P(1) < Q(1))", "1:52: operator < needs two Int, two Float, two String or two values of one STRUCT, got P and Q"},
		{p + "VAR a [][]P᛬ sort(a)", "1:39: argument 1 of sort must be []Int, []Float, []String or an array of a STRUCT, got [][]P"},
		{p + "VAR h Heap[[]P]", "1:32: the element type of Heap must be Int, Float, String or a STRUCT, not an array"},
		{p + "VAR s Set[Q]", "1:31: undefined type Q (declare it with STRUCT before it is used, or with CLASS or INTERFACE)"},
		{p + "VAR m Map[P]Map[P]Int", "1:33: a map value cannot be a map yet"},
		{p + "VAR s Set[P]᛬ print(first(s))", "1:41: cannot print P; print its fields, such as p.x"},
		{p + "VAR h Heap[P]᛬ push(h᛫ 1)", "1:44: cannot push a Int value onto Heap[P]"},
		{p + "VAR m Map[P]Int᛬ print(m[1])", "1:46: map key must be P, got Int"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// recordFormat is a program with every form of records, in the canonical
// text.
const recordFormat = "STRUCT P {\n    x Int᛬\n    s String᛬\n}\nSTRUCT E {\n    p P᛬\n    w Float᛬\n    ok Bool᛬\n}\n" +
	"FUNC f(e E) P {\n    e.p.x = e.p.x * 2᛬\n    RETURN e.p᛬\n}\n" +
	"VAR z E᛬\ne := E(P(3᛫ ᚛a᚜)᛫ 0.5᛫ TRUE)᛬\nps := [f(e)᛫ z.p]᛬\nps[1].s = ps[0].s + ᚛b᚜᛬\n" +
	"VAR m Map[Int][]P᛬\nm[0] = ps᛬\nm[0][1].x = 5᛬\n" +
	"print(ps[1].s + toString(ps[1].x + e.p.x))᛬\nprint(f(e) == ps[0] && e != z)᛬\n"

// TestRecordFormat: Parse(Format(p)) is p, in the Latin pack and in the
// runic one, and both run alike.
func TestRecordFormat(t *testing.T) {
	prog, err := syntax.Parse(recordFormat)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); got != recordFormat {
		t.Errorf("Format = %q, want %q", got, recordFormat)
	}
	runic, _ := lexicon.Get("younger")
	text := syntax.FormatIn(prog, runic)
	if !strings.HasPrefix(text, "ᛋᛘᛁᚦ P {\n    x ᚼᛅᛁᛚᛏᛅᛚᛅ᛬\n") {
		t.Errorf("runic text starts %q", text[:min(len(text), 60)])
	}
	for _, c := range []struct {
		src  string
		pack *lexicon.Pack
	}{{recordFormat, lexicon.Latin()}, {text, runic}} {
		r, err := CompileIn(c.src, c.pack)
		if err != nil {
			t.Fatal(err)
		}
		if out, err := r.Run(); out != "ab8\ntrue\n" || err != nil {
			t.Errorf("%s: Run = %q, %v", c.pack.ID, out, err)
		}
	}
}

// TestRecordLimit: == of two records counts what it reads of their
// Strings against the call limit, as == of the Strings does, and records
// made in a loop are garbage that the element limit does not count.
func TestRecordLimit(t *testing.T) {
	long := "s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ "
	c, err := Compile("STRUCT P { x Int᛬ s String }᛬ " + long + "p := P(1᛫ s)᛬ q := P(1᛫ s + ᚛᚜)᛬ FOR { b := p == q }")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), "call limit exceeded") {
		t.Errorf("error = %v, want the call limit", err)
	}
	c, err = Compile("STRUCT P { x Int᛬ y Int }᛬ VAR p P᛬ VAR i Int᛬ FOR i < 999990 { p.x = p.x + 1᛬ p = P(p.y᛫ p.x)᛬ i = i + 1 }᛬ print(p.x + p.y)")
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "999990\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
}

// TestRecordOrderLimit: comparing records reads their Strings, which
// counts against the call limit in sort, heaps, sets and <, as it does for
// Strings.
func TestRecordOrderLimit(t *testing.T) {
	long := "STRUCT P { x Int᛬ s String }᛬ s := ᚛ab᚜᛬ VAR i Int᛬ FOR i < 18 { s = s + s᛬ i = i + 1 }᛬ "
	for _, src := range []string{
		long + "a := fill(3000᛫ P(1᛫ s))᛬ sort(a)",
		long + "VAR h Heap[P]᛬ FOR { push(h᛫ P(1᛫ s)) }",
		long + "VAR q Set[P]᛬ add(q᛫ P(1᛫ s))᛬ k := P(1᛫ s + ᚛᚜)᛬ FOR { b := has(q᛫ k) }",
		long + "p := P(1᛫ s)᛬ k := P(1᛫ s + ᚛᚜)᛬ FOR { b := p < k }",
	} {
		c, err := Compile(src)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := c.Run(); err == nil || !strings.Contains(err.Error(), "call limit exceeded") {
			t.Errorf("%q: error = %v, want the call limit", src, err)
		}
	}
}
