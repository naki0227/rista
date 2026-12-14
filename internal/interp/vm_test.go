package interp

import (
	"math"
	"strconv"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/syntax"
)

func load(t *testing.T, src string) (*ast.Program, *check.Info) {
	t.Helper()
	prog, err := syntax.Parse(src)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	info, err := check.Check(prog)
	if err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return prog, info
}

// balancePrograms use every instruction, the ones of the predeclared
// functions at the top level, where their intermediate values are the last
// values of the stack.
var balancePrograms = []struct{ src, input, want string }{
	{"VAR i Int᛬ VAR b Bool᛬ VAR s String᛬ VAR x Float᛬ VAR a []Int᛬ print(i)᛬ print(b)᛬ print(s)᛬ print(x)᛬ print(a)", "", "0\nfalse\n\n0\n\n"},
	{"i := 9223372036854775807᛬ j := -3᛬ print(i - 7 + j * 2 / 4 % 5)᛬ print(~j & 6 | 1 ^ 2)᛬ print(1 << 4 >> 2)᛬ print(-j)᛬ print(+j)", "", "9223372036854775799\n3\n4\n3\n-3\n"},
	{"x := 1.5᛬ print(x + 2.0 - 0.5 * 4.0 / 8.0)᛬ print(-x)᛬ print(x < 2.0 && !(x >= 2.0) || x == 0.0)", "", "3.25\n-1.5\ntrue\n"},
	{"s := ᚛ab᚜᛬ t := s + ᚛c᚜᛬ print(t)᛬ print(t == ᚛abc᚜)᛬ print(t != s)᛬ print(len(t))", "", "abc\ntrue\ntrue\n3\n"},
	{"i := 3᛬ print(i == 3)᛬ print(i != 3)᛬ print(i < 3)᛬ print(i > 3)᛬ print(i <= 3)᛬ print(i >= 3)᛬ print(i > 5 && 1 / (i - 3) > 0)᛬ print(i < 5 || 1 / (i - 3) > 0)", "", "true\nfalse\nfalse\nfalse\ntrue\ntrue\nfalse\ntrue\n"},
	{"a := [3᛫ 1᛫ 2]᛬ b := copy(a)᛬ push(b᛫ 9)᛬ a[1] = pop(b) + a[0]᛬ sort(a)᛬ print(a)᛬ print(len(b))᛬ g := fill(2᛫ fill(2᛫ ᚛x᚜))᛬ g[1][0] = ᚛y᚜᛬ print(g[1])᛬ write(g[0])᛬ write(7)᛬ print(᚛ᚠ᚜)᛬ VAR e [][]Bool᛬ push(e᛫ [TRUE])᛬ print(e[0])", "", "2 3 12\n3\ny x\nx x7ᚠ\ntrue\n"},
	{"print(readInt() + 1)᛬ print(readString())᛬ print(readLine())᛬ print(readFloat())", "41 ᚱ\nline  two\n2.5", "42\nᚱ\nline  two\n2.5\n"},
	{"print(toFloat(3))᛬ print(toInt(-2.9))᛬ print(sqrt(6.25))᛬ print(min(3᛫ max(1᛫ 2)))᛬ print(min(1.5᛫ 0.5))᛬ print(abs(-4))᛬ print(abs(-0.5))", "", "3\n-2\n2.5\n2\n0.5\n4\n0.5\n"},
	{"FUNC f(a Int᛫ b []Int) Int { IF a == 0 { RETURN len(b) } push(b᛫ a)᛬ RETURN f(a - 1᛫ b) + a }᛬ FUNC p(s String) { IF s == ᚛᚜ { RETURN } print(s) }᛬ VAR l []Int᛬ print(f(4᛫ l))᛬ p(᚛᚜)᛬ p(᚛z᚜)᛬ f(1᛫ l)᛬ pop(l)᛬ readInt()", "5", "14\nz\n"},
	{"i := 0᛬ FOR i < 9 { i = i + 1᛬ IF i == 2 { CONTINUE } ELSE IF i > 4 { { BREAK } } ELSE { j := i * 2᛬ print(j) } }᛬ FOR { { x := [i]᛬ IF x[0] > 0 { BREAK } } }᛬ { k := ᚛k᚜᛬ print(k) }᛬ { k := 1.5᛬ print(k) }", "", "2\n6\n8\nk\n1.5\n"},
	{"FUNC loop(n Int) Int { i := 0᛬ FOR { i = i + 1᛬ IF i > n { { RETURN i * 2 } } } }᛬ print(loop(3) + loop(loop(1)))", "", "18\n"},
	{"s := ᚛héllo᚜᛬ print(s[1])᛬ print(slice(s᛫ 1᛫ 3))᛬ c := chars(s)᛬ reverse(c)᛬ print(join(c᛫ ᚛-᚜))᛬ print(ord(s[0]))᛬ print(chr(5792))᛬ print(toString(12) + toString(1.5) + toString(TRUE))᛬ print(toFixed(2.0 / 3.0᛫ 3))᛬ print(toInt(᚛-42᚜) + 1)᛬ print(toFloat(᚛2.5᚜))", "", "é\nél\no-l-l-é-h\n104\nᚠ\n121.5true\n0.667\n-41\n2.5\n"},
	{"VAR h Heap[Int]᛬ push(h᛫ 3)᛬ push(h᛫ 1)᛬ push(h᛫ 2)᛬ print(top(h))᛬ pop(h)᛬ print(pop(h) + len(h))᛬ VAR f Heap[Float]᛬ push(f᛫ -0.5)᛬ push(f᛫ 1.5)᛬ g := copy(f)᛬ print(pop(g))᛬ VAR t Heap[String]᛬ push(t᛫ ᚛b᚜)᛬ push(t᛫ ᚛a᚜)᛬ print(pop(t) + top(t))᛬ hs := fill(2᛫ h)᛬ push(hs[1]᛫ 0)᛬ print(top(hs[1]) + top(hs[0]))", "", "1\n3\n-0.5\nab\n3\n"},
	{"VAR s Set[String]᛬ add(s᛫ ᚛b᚜)᛬ add(s᛫ ᚛a᚜)᛬ add(s᛫ ᚛c᚜)᛬ delete(s᛫ ᚛c᚜)᛬ print(has(s᛫ ᚛a᚜))᛬ print(len(s))᛬ print(keys(s))᛬ print(first(s) + last(s))᛬ print(atLeast(s᛫ ᚛aa᚜᛫ ᚛-᚜) + above(s᛫ ᚛b᚜᛫ ᚛-᚜))᛬ VAR f Set[Float]᛬ add(f᛫ 0.5)᛬ t := fill(2᛫ copy(f))᛬ print(below(t[1]᛫ 1.0᛫ 0.0))", "", "true\n2\na b\nab\nb-\n0.5\n"},
	{"VAR m Map[String]Int᛬ m[᚛b᚜] = 2᛬ m[᚛b᚜] = m[᚛b᚜] + 1᛬ print(get(m᛫ ᚛b᚜᛫ 0) + get(m᛫ ᚛a᚜᛫ 10))᛬ VAR g Map[Int][]Int᛬ VAR e []Int᛬ g[1] = e᛬ push(g[1]᛫ 5)᛬ g[1][0] = 6᛬ print(g[1])", "", "13\n6\n"},
	{"VAR s String᛬ s = s + ᚛a᚜᛬ s = s + ᚛bc᚜ + toString(1)᛬ s = s + ᚛d᚜᛬ t := s᛬ s = s + ᚛e᚜᛬ print(t)᛬ print(s)᛬ print(len(s))᛬ print(s[5] + slice(s᛫ 0᛫ 2))", "", "abc1d\nabc1de\n6\neab\n"},
	{"FUNC f(s String) String { s = s + ᚛!᚜ + s[0]᛬ RETURN s }᛬ s := ᚛ab᚜᛬ s = s + f(s)᛬ s = s + ᚛.᚜᛬ print(s)", "", "abab!a.\n"},
	{"STRUCT P { x Int᛬ s String }᛬ STRUCT E { p P᛬ w Float }᛬ VAR z E᛬ e := E(P(1᛫ ᚛a᚜)᛫ 2.5)᛬ e.p.x = 3᛬ ps := [e.p᛫ z.p]᛬ ps[1].s = ᚛b᚜᛬ VAR m Map[Int]P᛬ m[7] = ps[0]᛬ m[7].x = m[7].x + 1᛬ print(e.p.x + ps[0].x + m[7].x)᛬ print(ps[1].s + e.p.s)᛬ print(e.p == ps[0])᛬ print(z != E(P(0᛫ ᚛᚜)᛫ 0.0))᛬ print(e.p < ps[0])᛬ print(e.p > z.p)᛬ print(z.p <= e.p)᛬ print(e.p >= e.p)", "", "10\nba\ntrue\nfalse\nfalse\ntrue\ntrue\ntrue\n"},
	{"STRUCT P { x Int᛬ s String }᛬ CLASS N { v Int᛬ p P᛬ s String᛬ next N᛬ a []N }᛬ VAR z N᛬ VAR e []N᛬ n := N(1᛫ P(2᛫ ᚛a᚜)᛫ ᚛b᚜᛫ z᛫ e)᛬ m := N(3᛫ n.p᛫ n.s᛫ n᛫ [n])᛬ m.p.x = 5᛬ m.next.v = n.v + m.p.x᛬ m.a[0].s = ᚛c᚜᛬ print(n.v + n.p.x)᛬ print(n.s + m.p.s)᛬ print(m.next == n)᛬ print(m.next != NIL)᛬ print(z == NIL)", "", "8\nca\ntrue\ntrue\ntrue\n"},
	{"CLASS C { v Int᛬ next C᛬ FUNC sum() Int { IF SELF.next == NIL { RETURN SELF.v } RETURN SELF.v + SELF.next.sum() } FUNC add(d Int) { SELF.v = SELF.v + d᛬ IF SELF.next != NIL { SELF.next.add(d) } } }᛬ VAR z C᛬ c := C(1᛫ C(2᛫ z))᛬ c.add(10)᛬ print(c.sum())᛬ print(C(5᛫ c).next.sum() + c.sum())", "", "23\n46\n"},
	{"INTERFACE I { FUNC f(k Int) Int᛬ FUNC g() }᛬ CLASS A { v Int᛬ FUNC f(k Int) Int { RETURN SELF.v + k } FUNC g() { SELF.v = SELF.v + 1 } }᛬ CLASS B { FUNC f(k Int) Int { RETURN k * 2 } FUNC g() {} }᛬ VAR a []I = [A(1)᛫ B()]᛬ a[0].g()᛬ a[1].g()᛬ print(a[0].f(a[1].f(3)) + a[1].f(1))", "", "10\n"},
	{"s := ᚛héllo᚜᛬ print(s < ᚛i᚜)᛬ print(s > ᚛i᚜)᛬ print(s <= s)᛬ print(s >= ᚛z᚜)", "", "true\nfalse\ntrue\nfalse\n"},
}

// TestStackBalance runs programs that use every instruction and checks what
// the compiler promises about the stack: the top level ends with only its
// variables on it, and a call clears what it used. The
// programs without calls run with a stack of exactly the size the compiler
// computed, so an instruction that needs more than its effect says would
// write outside it.
//
// opStmt is only in code for the step debugger (ADR 0018). In the build with
// the tag ristadebug every program runs in that code as well, without
// pausing.
func TestStackBalance(t *testing.T) {
	used := map[opcode]bool{}
	for _, tt := range balancePrograms {
		prog, info := load(t, tt.src)
		codes := []*program{compile(prog, info)}
		if debugBuild {
			codes = append(codes, compileDebug(prog, info, &debugInfo{}))
		}
		for _, p := range codes {
			for _, in := range p.code {
				used[in.op] = true
			}
			checkBalance(t, p, tt.src, tt.input, tt.want)
		}
	}
	for op := opHalt; op <= lastOp; op++ {
		if !used[op] && (op != opStmt || debugBuild) {
			t.Errorf("no program uses instruction %d", op)
		}
	}
}

func checkBalance(t *testing.T, p *program, src, input, want string) {
	t.Helper()
	limits := DefaultLimits
	if len(p.funcs) == 0 {
		limits.Stack = int(p.main.frame)
	}
	m := &machine{prog: p, limits: limits, in: reader{src: input}, steps: math.MaxInt}
	if err := m.run(); err != nil || m.out.String() != want {
		t.Errorf("%s: got %q, %v; want %q", src, m.out.String(), err, want)
		return
	}
	if m.sp != int(p.main.locals) {
		t.Errorf("%s: the run ends with %d values on the stack, want %d", src, m.sp, p.main.locals)
	}
	if len(p.funcs) == 0 && len(m.stack) != int(p.main.frame) {
		t.Errorf("%s: stack of %d values, want %d", src, len(m.stack), p.main.frame)
	}
	for i := int(p.main.frame); i < len(m.stack); i++ {
		if m.stack[i] != (value{}) {
			t.Errorf("%s: value %d of the stack is left behind by a call", src, i)
			break
		}
	}
}

// TestStackCount pins down what the stack limit counts: for each call in
// progress the values between its variables and those of the next call,
// the value of the call itself among them, and the whole frame of the
// innermost call.
func TestStackCount(t *testing.T) {
	// A call of f in progress holds n, the 1 of the sum and the value of
	// the next call: 3 values. The frame of f is 5 values: n and at most
	// four intermediate ones. The top level holds the value of its call.
	prog, info := load(t, "FUNC f(n Int) Int { IF n == 0 { RETURN 0 } RETURN 1 + f(n - 1) }᛬ print(f(readInt()))")
	if f := compile(prog, info).funcs[0]; f.locals != 1 || f.frame != 5 {
		t.Fatalf("f has %d variables and a frame of %d, want 1 and 5", f.locals, f.frame)
	}
	for _, depth := range []int{0, 1, 2, 85, 1000, 30000} {
		need := 1 + 3*depth + 5
		limits := DefaultLimits
		limits.Stack = need
		out, err := RunLimited(prog, info, strconv.Itoa(depth), limits)
		if want := strconv.Itoa(depth) + "\n"; out != want || err != nil {
			t.Errorf("depth %d with room for %d: got %q, %v", depth, need, out, err)
		}
		limits.Stack = need - 1
		out, err = RunLimited(prog, info, strconv.Itoa(depth), limits)
		want := "1:55: stack limit exceeded (the calls in progress hold more than " + strconv.Itoa(need-1) + " values; recursion too deep)"
		if depth == 0 {
			want = "1:73" + want[4:] // the call at the top level
		}
		if out != "" || err == nil || err.Error() != want {
			t.Errorf("depth %d with room for %d: got %q, %v; want %s", depth, need-1, out, err, want)
		}
	}
}

// TestTopLevelFrame: the top level needs room too; without it the run
// stops where it would start.
func TestTopLevelFrame(t *testing.T) {
	prog, info := load(t, "  x := 1᛬ y := x + 2 * 3᛬ print(y)")
	limits := DefaultLimits
	limits.Stack = 5 // x, y and x + 2 * 3
	if out, err := RunLimited(prog, info, "", limits); out != "7\n" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
	limits.Stack = 4
	out, err := RunLimited(prog, info, "", limits)
	if want := "1:8: stack limit exceeded (the calls in progress hold more than 4 values; recursion too deep)"; out != "" || err == nil || err.Error() != want {
		t.Errorf("got %q, %v; want %s", out, err, want)
	}
	prog, info = load(t, "FUNC f() {}")
	limits.Stack = 0
	if out, err := RunLimited(prog, info, "", limits); out != "" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
}

// TestSlots: variables are numbered per function in the order they come
// into scope, blocks that follow each other share slots, and an array
// literal needs no room for its elements.
func TestSlots(t *testing.T) {
	prog, info := load(t, "a := 1᛬ { b := a᛬ { c := b᛬ print(c) } }᛬ { d := ᚛s᚜᛬ print(d) }᛬ e := [1᛫ 2᛫ 3᛫ 4᛫ 5᛫ 6᛫ 7᛫ 8]᛬ FUNC f(p Int᛫ q Int) { r := p + q᛬ print(r) }᛬ f(a᛫ len(e))")
	p := compile(prog, info)
	if p.main.locals != 3 || p.main.frame != 6 { // f(a᛫ len(e)) needs three more
		t.Errorf("top level: %d variables and a frame of %d, want 3 and 6", p.main.locals, p.main.frame)
	}
	if f := p.funcs[0]; f.params != 2 || f.locals != 3 || f.frame != 5 || f.entry == 0 {
		t.Errorf("f: %+v", f)
	}
	if out, err := Run(prog, info, ""); out != "1\ns\n9\n" || err != nil {
		t.Errorf("got %q, %v", out, err)
	}
}
