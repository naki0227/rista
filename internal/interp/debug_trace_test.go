//go:build ristadebug

package interp

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/text"
)

// debugTrace steps src one statement at a time and writes, for every
// pause, each frame's position, function and variables, innermost first.
func debugTrace(t *testing.T, src string) string {
	t.Helper()
	prog, info := load(t, src)
	s, _ := Debug(prog, info, "", DefaultLimits)
	var b strings.Builder
	for !s.Done() {
		for i, f := range s.Frames(20, allFrames) {
			if i > 0 {
				b.WriteString(" / ")
			}
			fmt.Fprint(&b, f.Pos)
			if f.Func != "" {
				fmt.Fprint(&b, " ", f.Func)
			}
			for _, v := range f.Vars {
				fmt.Fprintf(&b, " %s:%s=%s", v.Name, v.Type, v.Value)
			}
		}
		b.WriteString("\n")
		s.Step(1)
	}
	fmt.Fprintf(&b, "end %q %v", s.Output(), s.Err())
	return b.String()
}

// TestDebugTraceGolden pins down where a session stops and what it shows:
// a FOR at its condition on every iteration and after CONTINUE, IF with
// ELSE IF (a stop of its own) and an empty THEN, blocks that share a slot
// without showing the name of the earlier one, a variable from the
// statement after its declaration on, parameters from the entry of the
// function on, and the n of every call of a recursion with the position
// of its call.
func TestDebugTraceGolden(t *testing.T) {
	for _, tt := range []struct{ src, want string }{
		{"i := 0᛬\nFOR i < 4 {\n  i = i + 1᛬\n  IF i == 2 { CONTINUE }\n  IF i == 3 { BREAK }\n  print(i)᛬\n}\nprint(i)", `
1:1
2:1 i:Int=0
3:3 i:Int=0
4:3 i:Int=1
5:3 i:Int=1
6:3 i:Int=1
2:1 i:Int=1
3:3 i:Int=1
4:3 i:Int=2
4:15 i:Int=2
2:1 i:Int=2
3:3 i:Int=2
4:3 i:Int=3
5:3 i:Int=3
5:15 i:Int=3
8:1 i:Int=3
end "1\n3\n" <nil>`},
		{"x := 2᛬\nIF x == 1 { print(1) } ELSE IF x == 2 { print(2) } ELSE { print(3) }\nIF x > 5 { } ELSE { y := 1᛬ print(y) }", `
1:1
2:1 x:Int=2
2:29 x:Int=2
2:41 x:Int=2
3:1 x:Int=2
3:21 x:Int=2
3:29 x:Int=2 y:Int=1
end "2\n1\n" <nil>`},
		{"{ a := 1᛬ print(a) }\n{ b := ᚛s᚜᛬ print(b) }\nVAR c Float᛬\nc = 1.5᛬\nVAR h Heap[Int]᛬ push(h᛫ 4)᛬ print(c)", `
1:3
1:11 a:Int=1
2:3
2:13 b:String=᚛s᚜
3:1
4:1 c:Float=0
5:1 c:Float=1.5
5:18 c:Float=1.5 h:Heap[Int]=(size 0)
5:30 c:Float=1.5 h:Heap[Int]=(size 1)
end "1\ns\n1.5\n" <nil>`},
		{"FUNC fib(n Int) Int {\n  IF n < 2 { RETURN n }\n  RETURN fib(n - 1) + fib(n - 2)᛬\n}\nprint(fib(2))", `
5:1
2:3 fib n:Int=2 / 5:7
3:3 fib n:Int=2 / 5:7
2:3 fib n:Int=1 / 3:10 fib n:Int=2 / 5:7
2:14 fib n:Int=1 / 3:10 fib n:Int=2 / 5:7
2:3 fib n:Int=0 / 3:23 fib n:Int=2 / 5:7
2:14 fib n:Int=0 / 3:23 fib n:Int=2 / 5:7
end "1\n" <nil>`},
		{"FUNC f(a Int᛫ b []Int) { k := a᛬ print(k) }᛬ v := 7᛬ f(v᛫ [v᛫ 8])᛬ w := v", `
1:46
1:54 v:Int=7
1:26 f a:Int=7 b:[]Int=[7 8] / 1:54 v:Int=7
1:34 f a:Int=7 b:[]Int=[7 8] k:Int=7 / 1:54 v:Int=7
1:68 v:Int=7
end "7\n" <nil>`},
	} {
		if got := debugTrace(t, tt.src); got != strings.TrimPrefix(tt.want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", tt.src, got, tt.want)
		}
	}
}

// TestShow: values by their static type, cut at the width.
func TestShow(t *testing.T) {
	strv := func(s string) value { return value{s: box(text.Encode(s))} }
	ints := func(xs ...int64) value { return value{a: &array{elem: ast.Int, ints: xs}} }
	set := &array{elem: ast.Int, ints: []int64{5, 0, 7}, tree: &tree{count: 2}} // one freed slot
	long := strings.Repeat("ᚠ", 1000)
	nested := &array{elem: ast.ArrayOf(ast.Int), arrs: []*array{ints(1, 2).a, ints().a}}
	for _, tt := range []struct {
		v     value
		t     ast.Type
		width int
		want  string
	}{
		{value{i: -42}, ast.Int, 10, "-42"},
		{value{i: math.MinInt64}, ast.Int, 30, "-9223372036854775808"},
		{value{i: math.MinInt64}, ast.Int, 5, "-922…"},
		{boolean(true), ast.Bool, 10, "true"},
		{value{}, ast.Bool, 10, "false"},
		{fval(math.Copysign(0, -1)), ast.Float, 10, "0"},
		{fval(-2.5), ast.Float, 10, "-2.5"},
		{value{}, ast.String, 10, "᚛᚜"},
		{strv("héllo"), ast.String, 7, "᚛héllo᚜"},
		{strv("héllo"), ast.String, 6, "᚛héll…"},
		{strv(long), ast.String, 5, "᚛ᚠᚠᚠ…"},
		// What would move or break the text of the panel, and what Rista
		// writes with an escape, is escaped; an escape is cut as a whole.
		{strv("a\u202eb\nc\x1b[31m"), ast.String, 40, `᚛a\u{202E}b\nc\u{1B}[31m᚜`},
		{strv("x᚜y\\z"), ast.String, 20, `᚛x\᚜y\\z᚜`},
		{strv("\t\x7f\u0085\u2028\u2029\u061c\u200e\u200f\u202a\u2066\u2069"), ast.String, 99, `᚛\u{9}\u{7F}\u{85}\u{2028}\u{2029}\u{61C}\u{200E}\u{200F}\u{202A}\u{2066}\u{2069}᚜`},
		{strv("ab\u202e"), ast.String, 12, `᚛ab\u{202E}᚜`},
		{strv("ab\u202e"), ast.String, 11, "᚛ab…"},
		{strv("ab\u202e"), ast.String, 6, "᚛ab…"},
		{strv("ab\n"), ast.String, 5, "᚛ab…"},
		{strv("ab\ncd"), ast.String, 6, `᚛ab\n…`},
		{strv(`a\b`), ast.String, 4, "᚛a…"},
		{strv("\u202e"), ast.String, 1, "…"},
		{ints(), ast.ArrayOf(ast.Int), 10, "[]"},
		{ints(1, 22, 333), ast.ArrayOf(ast.Int), 10, "[1 22 333]"},
		{ints(1, 22, 333), ast.ArrayOf(ast.Int), 9, "[1 22 33…"},
		{value{a: nested}, ast.ArrayOf(ast.ArrayOf(ast.Int)), 20, "[[1 2] []]"},
		{value{a: &array{elem: ast.String, strs: []*str{box(text.Encode("a")), nil}}}, ast.ArrayOf(ast.String), 20, "[᚛a᚜ ᚛᚜]"},
		{value{a: &array{elem: ast.Int, ints: []int64{3, 1}}}, ast.HeapOf(ast.Int), 20, "(size 2)"},
		{value{a: set}, ast.SetOf(ast.Int), 20, "(size 2)"},
		{value{a: set}, ast.MapOf(ast.Int, ast.Int), 20, "(size 2)"},
		{value{a: set}, ast.MapOf(ast.Int, ast.Int), 4, "(si…"},
		{value{i: 5}, ast.Int, 0, "5"},
		{value{i: 55}, ast.Int, 0, "…"},
	} {
		if got := show(tt.v, tt.t, tt.width); got != tt.want {
			t.Errorf("show(%v, %v, %d) = %q, want %q", tt.v, tt.t, tt.width, got, tt.want)
		}
	}
	// A long array: only the elements that fit are visited.
	big := ints(make([]int64, 1<<20)...)
	if got := show(big, ast.ArrayOf(ast.Int), 8); got != "[0 0 0 …" {
		t.Errorf("show of a long array = %q", got)
	}
}
