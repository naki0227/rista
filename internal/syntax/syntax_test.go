package syntax

import (
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

func TestLexerPositions(t *testing.T) {
	l := NewLexer("", "x := 1᛬\n  print(x>=2)")
	want := []Token{
		{Ident, "x", ast.Pos{Line: 1, Col: 1}},
		{Op, ":=", ast.Pos{Line: 1, Col: 3}},
		{Int, "1", ast.Pos{Line: 1, Col: 6}},
		{StmtEnd, "᛬", ast.Pos{Line: 1, Col: 7}},
		{Ident, "print", ast.Pos{Line: 2, Col: 3}},
		{Op, "(", ast.Pos{Line: 2, Col: 8}},
		{Ident, "x", ast.Pos{Line: 2, Col: 9}},
		{Op, ">=", ast.Pos{Line: 2, Col: 10}},
		{Int, "2", ast.Pos{Line: 2, Col: 12}},
		{Op, ")", ast.Pos{Line: 2, Col: 13}},
		{EOF, "", ast.Pos{Line: 2, Col: 14}},
	}
	for i, w := range want {
		if got := l.Next(); got != w {
			t.Fatalf("token %d = %+v, want %+v", i, got, w)
		}
	}
}

// TestLexerOperators checks that the longest operator is read: `<<` and
// `<=` both start with `<`, and `&&` is not two `&`.
func TestLexerOperators(t *testing.T) {
	l := NewLexer("", "a<<b>>c<=d>=e&f&&g|h||i^~j<k>l")
	want := []string{"a", "<<", "b", ">>", "c", "<=", "d", ">=", "e", "&", "f", "&&", "g", "|", "h", "||", "i", "^", "~", "j", "<", "k", ">", "l"}
	for i, w := range want {
		got := l.Next()
		if got.Text != w || (got.Kind != Op && got.Kind != Ident) {
			t.Fatalf("token %d = %+v, want %q", i, got, w)
		}
	}
	if got := l.Next(); got.Kind != EOF {
		t.Fatalf("got %+v, want EOF", got)
	}
}

// TestBinaryLevels checks that every binary operator has exactly one
// precedence level.
func TestBinaryLevels(t *testing.T) {
	seen := map[string]bool{}
	for level, ops := range binaryLevels {
		for _, op := range ops {
			if seen[op] {
				t.Errorf("operator %s is listed twice", op)
			}
			seen[op] = true
			if got, ok := binaryLevel(op); !ok || got != level {
				t.Errorf("binaryLevel(%q) = %d, %v; want %d", op, got, ok, level)
			}
		}
	}
	for _, op := range []string{"", "!", "~", "=", ":=", "(", "<<<"} {
		if _, ok := binaryLevel(op); ok {
			t.Errorf("binaryLevel(%q) succeeded", op)
		}
	}
}

func TestLexerInvalidUTF8(t *testing.T) {
	l := NewLexer("", "\xff1")
	if got := l.Next(); got.Kind != Illegal || got.Text != "\xff" {
		t.Fatalf("got %+v", got)
	}
	if got := l.Next(); got.Kind != Int || got.Pos.Col != 2 {
		t.Fatalf("got %+v", got)
	}
}

func TestFormat(t *testing.T) {
	tests := []struct{ src, want string }{
		{"print(7-3)", "print(7 - 3)᛬\n"},
		{"print(7 - (3 - 1))", "print(7 - (3 - 1))᛬\n"},
		{"print((7 - 3) - 1)", "print(7 - 3 - 1)᛬\n"},
		{"print(-(-x))", "print(--x)᛬\n"},
		{"print(-(x + 1))", "print(-(x + 1))᛬\n"},
		{"print(!(a && b) || c == (d != e))", "print(!(a && b) || c == (d != e))᛬\n"},
		{"VAR x Int᛬VAR b Bool = TRUE᛬y := x᛬x = 1", "VAR x Int᛬\nVAR b Bool = TRUE᛬\ny := x᛬\nx = 1᛬\n"},
		{"IF a{print(1)}ELSE IF b{}ELSE{x=1᛬{}}᛬print(2)", "IF a {\n    print(1)᛬\n} ELSE IF b {} ELSE {\n    x = 1᛬\n    {}\n}\nprint(2)᛬\n"},
		{"print(a+b*c-(d-e)/f%(g*h))", "print(a + b * c - (d - e) / f % (g * h))᛬\n"},
		{"print((a*b)*c - -a*-b)", "print(a * b * c - -a * -b)᛬\n"},
		{"FUNC f(a Int᛫b Bool)Int{RETURN g(a᛫-a)}FUNC g(){RETURN}᛬g()", "FUNC f(a Int᛫ b Bool) Int {\n    RETURN g(a᛫ -a)᛬\n}\nFUNC g() {\n    RETURN᛬\n}\ng()᛬\n"},
		{"FOR{FOR i<3{BREAK᛬CONTINUE}}", "FOR {\n    FOR i < 3 {\n        BREAK᛬\n        CONTINUE᛬\n    }\n}\n"},
		// Bit operators (ADR 0010): tighter than comparisons, looser than + -.
		{"print(((a&b)==c)||(d<(e|f)))", "print(a & b == c || d < e | f)᛬\n"},
		{"print(a&(b==c))", "print(a & (b == c))᛬\n"},
		{"print(1<<(n-1))", "print(1 << n - 1)᛬\n"},
		{"print((1<<n)-1)", "print((1 << n) - 1)᛬\n"},
		{"print(a|(b^(c&(d<<e))))", "print(a | b ^ c & d << e)᛬\n"},
		{"print(((a|b)^c)&d)", "print(((a | b) ^ c) & d)᛬\n"},
		{"print((a<<b)>>c)", "print(a << b >> c)᛬\n"},
		{"print(a<<(b>>c))", "print(a << (b >> c))᛬\n"},
		{"print(~-~x&~(y|z))", "print(~-~x & ~(y | z))᛬\n"},
	}
	for _, tt := range tests {
		prog, err := Parse(tt.src)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.src, err)
		}
		if got := Format(prog); got != tt.want {
			t.Errorf("Format(%q) = %q, want %q", tt.src, got, tt.want)
		}
	}
}

func TestParseStmt(t *testing.T) {
	s, err := ParseStmt("seg-1", "x := 1 + 2᛬")
	if err != nil || FormatStmt(s) != "x := 1 + 2" || s.StmtPos().String() != "seg-1:1:1" {
		t.Fatalf("ParseStmt = %v, %v", s, err)
	}
	if s, err := ParseStmt("seg-2", "IF x { print(1) }"); err != nil || FormatStmt(s) != "IF x {\n    print(1)᛬\n}" {
		t.Fatalf("ParseStmt(IF) = %v, %v", s, err)
	}
	for _, src := range []string{"", "x := 1᛬y := 2", "x := 1᛬᛬", "IF x {} print(1)"} {
		if _, err := ParseStmt("s", src); err == nil {
			t.Errorf("ParseStmt(%q) succeeded", src)
		}
	}
}

// FuzzParseFormat checks that formatting is a fixed point:
// Format(Parse(Format(Parse(x)))) == Format(Parse(x)).
func FuzzParseFormat(f *testing.F) {
	for _, s := range []string{"print(7 - 3)", "x := -(1 - -2) <= 3 && !TRUE᛬print(x)", "VAR b Bool᛬b = (b == b) != b",
		"IF a {print(1)} ELSE IF b {} ELSE {FOR x < 2 {BREAK}}", "{{x := 1}᛬FOR {CONTINUE᛬}}",
		"FUNC f(a Int᛫ b Bool) Int { RETURN f(a᛫ b) * 2 }᛬print(f(1᛫ TRUE))", "FUNC g() { RETURN }",
		"print(a & b | c ^ ~d << 2 >> (e + 1) == f)",
		"VAR q Heap[Int]᛬push(q᛫ 2)᛬print(top(q))", "FUNC h(a []Heap[String]᛫ b Heap[Float]) [][]Heap[Int] { RETURN [[pop(a[0])]] }",
		"VAR q Heap[Bool]", "VAR q Heap[Heap[Int]]",
		"VAR s Set[Int]᛬add(s᛫ 2)᛬print(atLeast(s᛫ 1᛫ -1) + len(keys(s)))", "FUNC h(a []Set[String]᛫ b Set[Float]) [][]Set[Int] { delete(a[0]᛫ ᚛x᚜)᛬ RETURN [[copy(c)]] }",
		"VAR s Set[Bool]", "VAR s Set[Set[Int]]", "VAR s Set[Heap[Int]]", "VAR s Set",
		"VAR m Map[Int][]Int᛬m[1] = [2]᛬m[1][0] = get(m᛫ 1᛫ [0])[0]᛬print(has(m᛫ 1))", "FUNC h(a []Map[String]Float᛫ b Map[Float]Set[Int]) [][]Map[Int]Bool { RETURN [[copy(c)]] }",
		"VAR m Map[Bool]Int", "VAR m Map[Int]Map[Int]Int", "VAR m Map[Int][]Map[Int]Int", "VAR m Map[Int]", "VAR m Map[]Int", "VAR m Map"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		prog, err := Parse(src)
		if err != nil {
			return
		}
		once := Format(prog)
		again, err := Parse(once)
		if err != nil {
			t.Fatalf("Parse(Format(%q)) = %v\n%s", src, err, once)
		}
		if twice := Format(again); twice != once {
			t.Fatalf("format not stable for %q:\n%s\n%s", src, once, twice)
		}
	})
}
