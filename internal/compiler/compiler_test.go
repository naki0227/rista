package compiler

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

var update = flag.Bool("update", false, "rewrite testdata/*.cpp.golden")

// TestGolden runs every testdata/*.rist through the interpreter and the C++
// generator, with testdata/*.in as standard input when it exists. scripts/check-cpp.sh compiles the same goldens and checks that
// the C++ program prints the same .out and .err.
func TestGolden(t *testing.T) {
	sources, err := filepath.Glob("testdata/*.rist")
	if err != nil || len(sources) == 0 {
		t.Fatalf("no golden sources: %v", err)
	}
	for _, path := range sources {
		base := strings.TrimSuffix(path, ".rist")
		t.Run(filepath.Base(base), func(t *testing.T) {
			src := readFile(t, path)
			c, err := Compile(src)
			if err != nil {
				t.Fatal(err)
			}
			input := "" // standard input, when the test has one
			if b, err := os.ReadFile(base + ".in"); err == nil {
				input = string(b)
			}
			out, runErr := c.RunInput(input)
			if want := readFile(t, base+".out"); out != want {
				t.Errorf("stdout = %q, want %q", out, want)
			}
			wantErr := ""
			if b, err := os.ReadFile(base + ".err"); err == nil {
				wantErr = string(b)
			}
			gotErr := ""
			if runErr != nil {
				gotErr = runErr.Error() + "\n"
			}
			if gotErr != wantErr {
				t.Errorf("runtime error = %q, want %q", gotErr, wantErr)
			}

			cpp := c.CPP()
			if *update {
				if err := os.WriteFile(base+".cpp.golden", []byte(cpp), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if want := readFile(t, base+".cpp.golden"); cpp != want {
				t.Errorf("generated C++ differs from %s.cpp.golden (run go test -update)", base)
			}
		})
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCompileErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"", "1:1: empty input"},
		{" \t\r\n", "2:1: empty input"},
		{"print(7 - 3);", `1:13: unexpected character ";"`},
		{"print(7 - )", `1:11: unexpected ")", expected an expression`},
		{"print(07 - 3)", "1:7: integer literal 07 has a leading zero"},
		{"print(9223372036854775808 - 0)", "1:7: integer literal 9223372036854775808 exceeds the Int range"},
		{"print(-9223372036854775808)", "1:8: integer literal 9223372036854775808 exceeds the Int range"},
		{"print(9223372036854775807 + 1)", "1:27: constant integer overflow"},
		{"print(0 - 9223372036854775807 - 2)", "1:31: constant integer overflow"},
		{"print(1 + 9223372036854775807 + 1 < 0)", "1:9: constant integer overflow"},
		{"print(x)", "1:7: undefined: x"},
		{"x = 1", "1:1: undefined: x"},
		{"x := x + 1", "1:6: undefined: x"},
		{"VAR b Bool = !b", "1:15: undefined: b"},
		{"x := 1᛬x := 2", "1:8: x is already declared"},
		{"print := 1", "1:1: print is predeclared"},
		{"VAR b Bool = 1", "1:14: cannot initialize b (Bool) with a Int value"},
		{"b := TRUE᛬b = 1", "1:15: cannot assign a Int value to b (Bool)"},
		{"print(TRUE + 1)", "1:12: operator + needs two Int, two Float or two String operands, got Bool and Int"},
		{"print(1 == TRUE)", "1:9: operator == needs operands of the same type"},
		{"print(!1)", "1:7: operator ! needs a Bool operand, got Int"},
		{"print(-TRUE)", "1:7: operator - needs an Int or Float operand, got Bool"},
		{"print(1 && TRUE)", "1:9: operator && needs Bool operands"},
		{"print(1)᛬᛬", `1:10: unexpected "᛬", expected a statement`},
		{"print(1) print(2)", `1:10: unexpected "print", expected ᛬ or end of input`},
		{"print(1)\u3000", "1:9: unexpected character U+3000"},
		{"print(1)\xff", "1:9: unexpected invalid UTF-8 byte 0xFF"},
		{"x := print(1)", "1:6: print(...) cannot be used as a value"},
		{"VAR x Flt", `1:7: unexpected "Flt", expected type Int, Float, Bool, String, Heap[T], Set[K], Map[K]V or []T`},
		// Phase 2: functions.
		{"FUNC f() Int { print(1) }", "1:1: missing RETURN at the end of f, which returns Int"},
		{"FUNC f(x Int) Int { IF x > 0 { RETURN 1 } }", "1:1: missing RETURN at the end of f"},
		{"FUNC f() Int { FOR { BREAK } }", "1:1: missing RETURN at the end of f"},
		{"FUNC f() {}᛬FUNC f() {}", "1:18: function f is already declared"},
		{"FUNC print() {}", "1:6: print is predeclared"},
		{"FUNC f(a Int᛫ a Bool) {}", "1:15: duplicate parameter a"},
		{"FUNC f(f Int) {}", "1:8: parameter f has the name of a function"},
		{"x := 1᛬FUNC x() {}", "1:1: x is already declared as a function"},
		{"x := 1᛬FUNC f() Int { RETURN x }", "1:30: undefined: x"},
		{"FUNC f() {}᛬print(f)", "1:19: f is a function; call it as f(...)"},
		{"FUNC f() {}᛬print(f())", "1:19: f(...) has no value"},
		{"FUNC f() {}᛬x := f()", "1:18: f(...) has no value"},
		{"FUNC f(a Int) {}᛬f()", "1:18: f takes 1 argument(s), got 0"},
		{"FUNC f(a Int) {}᛬f(TRUE)", "1:20: argument 1 of f must be Int, got Bool"},
		{"x := 1᛬x(2)", "1:8: x is a variable, not a function"},
		{"g(1)", "1:1: undefined: g"},
		{"FUNC f() Int { RETURN }", "1:16: RETURN needs a Int value in f"},
		{"FUNC f() { RETURN 1 }", "1:19: f returns no value"},
		{"FUNC f() Int { RETURN TRUE }", "1:23: cannot return a Bool value from f, which returns Int"},
		{"RETURN", "1:1: RETURN is not inside a FUNC"},
		{"IF TRUE { FUNC f() {} }", "1:11: FUNC is only allowed at the top level"},
		{"FUNC f() { FOR { BREAK } ᛬ CONTINUE }", "1:28: CONTINUE is not inside a FOR loop"},
		{"FUNC f() { BREAK }᛬FOR { f() }", "1:12: BREAK is not inside a FOR loop"},
		{"FUNC f(a Int b Int) {}", `1:14: unexpected "b", expected ᛫ or ")"`},
		{"FUNC f(a Int) {}᛬f(1 2)", `1:22: unexpected "2", expected ᛫ or ")"`},
		{"FUNC f(a Int) {}᛬f(9223372036854775807 + 1)", "1:40: constant integer overflow"},
		// Phase 2: * / % (ADR 0004).
		{"print(TRUE * 2)", "1:12: operator * needs two Int or two Float operands, got Bool and Int"},
		{"print(3037000500 * 3037000500)", "1:18: constant integer overflow"},
		{"print((0 - 9223372036854775807 - 1) / -1)", "1:37: constant integer overflow"},
		{"print(1 / 0)", "1:9: integer division by zero"},
		{"x := 5᛬print(x % (2 - 2))", "1:16: integer division by zero"},
		{"x := 5᛬print(x / x * 0 % (3 - 3))", "1:24: integer division by zero"},
		{"print(1 */ 2)", `1:10: unexpected "/", expected an expression`},
		// Phase 2: blocks, IF, FOR and scopes.
		{"IF 1 { print(1) }", "1:4: IF condition must be Bool, got Int"},
		{"FOR 1 - 1 { BREAK }", "1:7: FOR condition must be Bool, got Int"},
		{"BREAK", "1:1: BREAK is not inside a FOR loop"},
		{"IF TRUE { CONTINUE }", "1:11: CONTINUE is not inside a FOR loop"},
		{"FOR { IF TRUE {} } ᛬ BREAK", "1:22: BREAK is not inside a FOR loop"},
		{"{ x := 1 }᛬print(x)", "1:18: undefined: x"},
		{"IF TRUE { x := 1 } ELSE { x = 2 }", "1:27: undefined: x"},
		{"x := 1᛬{ x := 2 }", "1:10: x is already declared in an enclosing block"},
		{"FOR { VAR i Int᛬ VAR i Bool }", "1:22: i is already declared"},
		{"IF TRUE print(1)", `1:9: unexpected "print", expected "{"`},
		{"IF TRUE { print(1) print(2) }", `1:20: unexpected "print", expected ᛬ or "}"`},
		{"FOR { print(1)", `1:15: unexpected end of input, expected ᛬ or "}"`},
		{"FOR {", `1:6: unexpected end of input, expected "}"`},
		{"IF TRUE {} ELSE print(1)", `1:17: unexpected "print", expected IF or "{"`},
		{"}", `1:1: unexpected "}", expected a statement`},
		{"ELSE {}", `1:1: unexpected "ELSE", expected a statement`},
		{"IF := 1", `1:4: unexpected ":=", expected an expression`},
		{"FOR {}᛬᛬", `1:8: unexpected "᛬", expected a statement`},
		{strings.Repeat("{", 201) + strings.Repeat("}", 201), "1:201: nesting is too deep"},
		{"print(" + strings.Repeat("(", 201) + "1" + strings.Repeat(")", 201) + ")", "1:207: nesting is too deep"},
		{"print(" + strings.Repeat("-", 201) + "1)", "1:207: nesting is too deep"},
		// The limit is on the height of the tree, so chains at different
		// precedence levels and a deep parenthesised operand add up.
		{"print(" + strings.Repeat("1+", 200) + "1<1)", "1:408: nesting is too deep"},
		{"print(" + strings.Repeat("1+", 150) + strings.Repeat("1<", 60) + "1)", "1:408: nesting is too deep"},
		{"print(" + strings.Repeat("1*", 150) + "1" + strings.Repeat("+1", 60) + ")", "1:408: nesting is too deep"},
		{"FUNC f(x Int) Int { RETURN x }᛬print(f(" + strings.Repeat("(", 150) + "1" + strings.Repeat(")", 151) + strings.Repeat("+1", 60) + ")", "1:440: nesting is too deep"},
		{"print(" + strings.Repeat("(", 150) + "1" + strings.Repeat(")", 150) + strings.Repeat("+1", 60) + ")", "1:408: nesting is too deep"},
		{"print(-" + strings.Repeat("(", 100) + strings.Repeat("1+", 100) + "1" + strings.Repeat(")", 100) + ")", "1:307: nesting is too deep"},
		{strings.Repeat("{", 100) + "print(" + strings.Repeat("1+", 101) + "1)" + strings.Repeat("}", 100), "1:308: nesting is too deep"},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			_, err := Compile(tt.src)
			if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
				t.Errorf("Compile(%q) error = %v, want prefix %q", tt.src, err, tt.want)
			}
		})
	}
}

func TestNestingLimitAccepts200(t *testing.T) {
	for _, src := range []string{
		strings.Repeat("{", 200) + "print(1)" + strings.Repeat("}", 200),
		"print(" + strings.Repeat("1+", 199) + "1<1)",
		"print(" + strings.Repeat("(", 150) + "1" + strings.Repeat(")", 150) + strings.Repeat("+1", 50) + ")",
		"print(" + strings.Repeat("(1+1)+", 190) + "(1+1))", // siblings do not add up
		strings.Repeat("{", 100) + "print(" + strings.Repeat("1+", 100) + "1)" + strings.Repeat("}", 100),
	} {
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("%.40q...: %v", src, err)
		}
		if _, err := c.Run(); err != nil {
			t.Fatalf("%.40q...: %v", src, err)
		}
	}
}

func TestRunLimits(t *testing.T) {
	c, err := Compile("i := 0᛬FOR { i = i + 1 }")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Run(); err == nil || err.Error() != "1:8: iteration limit exceeded (more than 1000000 FOR iterations)" {
		t.Errorf("infinite loop: %v", err)
	}
	c, err = Compile("FOR { print(9223372036854775807) }")
	if err != nil {
		t.Fatal(err)
	}
	out, err := c.Run()
	if err == nil || err.Error() != "1:7: output limit exceeded (more than 1048576 bytes)" {
		t.Errorf("endless output: %v", err)
	}
	if len(out) > 1<<20 || len(out)%20 != 0 {
		t.Errorf("output kept %d bytes, want whole lines within the limit", len(out))
	}
}

// TestCallLimit: a recursion that needs no FOR, and sort in a loop, stop at
// the call limit instead of running for days.
func TestCallLimit(t *testing.T) {
	const msg = "call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)"
	for _, tt := range []struct{ src, out, want string }{
		{"FUNC f(n Int) Int { IF n == 0 { RETURN 1 }᛬ RETURN f(n - 1) + f(n - 1) }᛬ print(f(10))᛬ print(f(40))", "1024\n", "1:63: " + msg},
		// Exactly the limit is allowed; one more call is not.
		{"FUNC g() { }᛬ VAR i Int᛬ FOR i < 500000 { g()᛬ g()᛬ i = i + 1 }᛬ print(i)", "500000\n", ""},
		{"FUNC g() { }᛬ VAR i Int᛬ FOR i < 500000 { g()᛬ g()᛬ i = i + 1 }᛬ print(i)᛬ g()", "500000\n", "1:76: " + msg},
		// 16 sorts of a million elements are allowed, the next is not.
		{"a := fill(1000000᛫ 0)᛬ VAR i Int᛬ FOR i < 16 { sort(a)᛬ i = i + 1 }᛬ print(i)", "16\n", ""},
		{"a := fill(1000000᛫ 0)᛬ FOR { sort(a) }", "", "1:30: " + msg},
		// Long equal strings: the bytes that the comparisons read count too
		// (three for a character). The array is cheap to build because its
		// elements share one string.
		{"s := ᚛x᚜᛬ VAR i Int᛬ FOR i < 10 { s = s + s᛬ i = i + 1 }᛬ a := fill(400000᛫ s)᛬ sort(a)᛬ print(len(a))᛬ sort(a)", "400000\n", "1:105: " + msg},
		{"a := [᚛b᚜ ᛫ ᚛a᚜ ᛫ ᚛c᚜]᛬ VAR i Int᛬ FOR i < 100000 { sort(a)᛬ i = i + 1 }᛬ print(a)", "a b c\n", ""},
		// Predeclared functions other than sort are not counted.
		{"VAR i Int᛬ VAR s Int᛬ FOR i < 1000000 { s = s + min(i᛫ abs(3))᛬ i = i + 1 }᛬ print(s)", "2999994\n", ""},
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
		if out != tt.out || got != tt.want {
			t.Errorf("%q: got %q, %q; want %q, %q", tt.src, out, got, tt.out, tt.want)
		}
	}
}

// An inner BREAK does not end the outer loop, so f never falls off its end.
func TestTerminatingLoop(t *testing.T) {
	if _, err := Compile("FUNC f() Int { FOR { FOR { BREAK } } }᛬print(1)"); err != nil {
		t.Fatal(err)
	}
}

// TestDeepRecursion: the interpreter keeps the calls in progress on a stack
// of its own (ADR 0011), so a recursion may be far deeper than the native
// stack would allow, whatever shape it has.
func TestDeepRecursion(t *testing.T) {
	tests := []struct{ src, want string }{
		{"FUNC sum(n Int) Int { IF n == 0 { RETURN 0 } RETURN n + sum(n - 1) }᛬print(sum(100000))", "5000050000\n"},
		{"FUNC down(n Int) Int { IF n == 0 { RETURN 0 } RETURN down(n - 1) }᛬print(down(499000))", "0\n"},
		{"FUNC even(n Int) Bool { IF n == 0 { RETURN TRUE } RETURN odd(n - 1) }᛬FUNC odd(n Int) Bool { IF n == 0 { RETURN FALSE } RETURN even(n - 1) }᛬print(even(100001))", "false\n"},
		// Through arguments, blocks, loops and predeclared functions.
		{"FUNC e(x Int) Int { RETURN x }᛬FUNC d(n Int) Int { IF n == 0 { RETURN 0 } RETURN e(e(e(e(1 + d(n - 1))))) }᛬print(d(50000))", "50000\n"},
		{"FUNC d(n Int) Int { IF n > 0 { { FOR { RETURN abs(min(0 - 1᛫ 0 - 1 - d(n - 1))) } } } RETURN 0 }᛬print(d(50000))", "50000\n"},
		{"FUNC walk(a []Int᛫ i Int) Int { IF i == len(a) { RETURN 0 } RETURN a[i] + walk(a᛫ i + 1) }᛬print(walk(fill(100000᛫ 3)᛫ 0))", "300000\n"},
		{"FUNC grow(a []String᛫ n Int) { IF n > 0 { push(a᛫ ᚛x᚜)᛬ grow(a᛫ n - 1) } }᛬VAR a []String᛬grow(a᛫ 100000)᛬print(len(a))", "100000\n"},
	}
	for _, tt := range tests {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatalf("%s: %v", tt.src, err)
		}
		if out, err := c.Run(); out != tt.want || err != nil {
			t.Errorf("%s: got %q, %v; want %q", tt.src, out, err, tt.want)
		}
	}
}

// TestStackLimit: a recursion without end stops at the stack limit, with
// the output so far and at the call that has no room. It is reached
// before the call limit even by a function that holds nothing.
func TestStackLimit(t *testing.T) {
	const stack = "stack limit exceeded (the calls in progress hold more than 1000000 values; recursion too deep)"
	tests := []struct{ src, want string }{
		{"FUNC f(a Int᛫ b Int᛫ c Int) Int { d := a᛬ RETURN f(b᛫ c᛫ d) + d }᛬print(1)᛬print(f(1᛫ 2᛫ 3))", "1:50: " + stack},
		{"FUNC f(a []Int) { g(a᛫ len(a)) }᛬FUNC g(a []Int᛫ n Int) { x := n᛬ y := x᛬ z := y᛬ f(a) }᛬print(1)᛬f([1])", "1:19: " + stack},
		{"FUNC f() { f() }᛬print(1)᛬f()", "1:12: " + stack},
		{"FUNC f(n Int) Int { RETURN f(n + 1) }᛬print(1)᛬print(f(0))", "1:28: " + stack},
	}
	for _, tt := range tests {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatalf("%s: %v", tt.src, err)
		}
		if out, err := c.Run(); out != "1\n" || err == nil || err.Error() != tt.want {
			t.Errorf("%s: got %q, %v; want %s", tt.src, out, err, tt.want)
		}
	}
}

// Front ends other than the linear parser may build any AST; the checker
// still rejects a function inside a block.
func TestCheckRejectsNestedFunc(t *testing.T) {
	fn := &ast.FuncDecl{Name: "f", Body: &ast.Block{}}
	prog := &ast.Program{Stmts: []ast.Stmt{&ast.Block{Stmts: []ast.Stmt{fn}}}}
	if _, err := CompileAST(prog); err == nil || !strings.Contains(err.Error(), "FUNC is only allowed at the top level") {
		t.Errorf("error = %v", err)
	}
}
