package interp

import (
	"strings"
	"testing"
)

// appendPrograms append to String variables in every way that the
// in-place append must not show (ADR 0022): a value kept before an append,
// in an array, a set, a map or a heap, passed to or returned from a
// function, appended from two holders of the same String, the forms that
// are not appends, empty pieces, slots that blocks share, failures in a
// piece, and characters of every UTF-8 length across a growth. Their
// output is what + gives (TestAppendSameAsConcat); the debugger runs them
// too (debugPrograms).
var appendPrograms = []struct{ name, src, input, want string }{
	{"kept before an append", "VAR s String᛬ VAR i Int᛬ FOR i < 50 { s = s + ᚛x᚜᛬ i = i + 1 }᛬ t := s᛬ s = s + ᚛y᚜᛬ print(len(t))᛬ print(len(s))᛬ print(t[49] + s[50])", "", "50\n51\nxy\n"},
	{"every prefix", "VAR s String᛬ VAR a []String᛬ VAR i Int᛬ FOR i < 12 { s = s + chr(97 + i)᛬ push(a᛫ s)᛬ i = i + 1 }᛬ print(join(a᛫ ᚛,᚜))", "",
		"a,ab,abc,abcd,abcde,abcdef,abcdefg,abcdefgh,abcdefghi,abcdefghij,abcdefghijk,abcdefghijkl\n"},
	{"every third prefix", "VAR s String᛬ VAR t String᛬ VAR i Int᛬ FOR i < 20 { s = s + chr(97 + i)᛬ IF i % 3 == 0 { t = s }᛬ i = i + 1 }᛬ print(t)᛬ print(s)", "", "abcdefghijklmnopqrs\nabcdefghijklmnopqrst\n"},
	{"containers",
		"VAR s String᛬ VAR a []String᛬ VAR st Set[String]᛬ VAR m Map[String]Int᛬ VAR mv Map[Int]String᛬ VAR h Heap[String]᛬ VAR i Int᛬ " +
			"FOR i < 12 { s = s + chr(97 + i)᛬ IF i % 4 == 1 { push(a᛫ s)᛬ add(st᛫ s)᛬ m[s] = i᛬ mv[i] = s᛬ push(h᛫ s)᛬ b := [s᛫ s]᛬ push(a᛫ b[1])᛬ f := fill(1᛫ s)᛬ push(a᛫ f[0]) }᛬ i = i + 1 }᛬ " +
			"print(a)᛬ print(keys(st))᛬ print(keys(m))᛬ print(m[᚛ab᚜] + m[᚛abcdef᚜] + m[᚛abcdefghij᚜])᛬ print(has(st᛫ ᚛abcdefghij᚜) && !has(st᛫ ᚛abcdefghijk᚜))᛬ print(mv[5])᛬ print(pop(h) + top(h))᛬ print(s)", "",
		"ab ab ab abcdef abcdef abcdef abcdefghij abcdefghij abcdefghij\nab abcdef abcdefghij\nab abcdef abcdefghij\n15\ntrue\nabcdef\nababcdef\nabcdefghijkl\n"},
	{"function parameters",
		"FUNC f(p String) String { p = p + ᚛!᚜᛬ p = p + ᚛?᚜᛬ RETURN p }᛬ VAR s String᛬ s = s + ᚛ab᚜᛬ s = s + ᚛c᚜᛬ t := f(s)᛬ s = s + ᚛d᚜᛬ u := f(s)᛬ s = s + ᚛e᚜᛬ v := f(t)᛬ t = t + ᚛.᚜᛬ print(s)᛬ print(t)᛬ print(u)᛬ print(v)", "",
		"abcde\nabc!?.\nabcd!?\nabc!?!?\n"},
	{"recursion", "FUNC r(n Int) String { VAR s String᛬ s = s + toString(n)᛬ IF n > 0 { s = s + ᚛(᚜ + r(n - 1) + ᚛)᚜ }᛬ s = s + ᚛.᚜᛬ RETURN s }᛬ print(r(3))", "", "3(2(1(0.).).).\n"},
	{"a function's own s in a piece", "FUNC g(n Int) String { VAR s String᛬ s = s + toString(n)᛬ s = s + ᚛;᚜᛬ RETURN s }᛬ VAR s String᛬ VAR i Int᛬ FOR i < 5 { s = s + g(i) + g(i * 2)᛬ i = i + 1 }᛬ print(s)", "", "0;0;1;2;2;4;3;6;4;8;\n"},
	{"returned, then appended to", "FUNC build(n Int) String { VAR s String᛬ VAR i Int᛬ FOR i < n { s = s + toString(i % 10)᛬ i = i + 1 }᛬ RETURN s }᛬ t := build(5)᛬ u := t᛬ t = t + ᚛!᚜᛬ print(t)᛬ print(u)", "", "01234!\n01234\n"},
	{"literals", "VAR k Int᛬ FOR k < 3 { VAR s String᛬ s = s + ᚛ab᚜᛬ s = s + ᚛cd᚜᛬ t := ᚛ef᚜᛬ t = t + ᚛g᚜᛬ print(s + t)᛬ k = k + 1 }", "", "abcdefg\nabcdefg\nabcdefg\n"},
	{"reads between appends",
		"VAR i Int᛬ VAR s String᛬ FOR i < 30 { c := chr(97 + (i / 3) % 26)᛬ IF len(s) == 0 || s[len(s) - 1] != c { s = s + c }᛬ IF s == ᚛abc᚜ || s < ᚛ab᚜ { write(s)᛬ write(᚛ ᚜) }᛬ i = i + 1 }᛬ print(s)᛬ print(ord(s[2]) + toInt(᚛1᚜) + len(chars(s)))᛬ print(join([᚛x᚜᛫ ᚛y᚜]᛫ s))", "",
		"a a a abc abc abc abcdefghij\n110\nxabcdefghijy\n"},
	{"escapes",
		"VAR s String᛬ VAR i Int᛬ FOR i < 5 { s = s + chr(97 + i)᛬ i = i + 1 }᛬ t := s + ᚛᚜᛬ u := slice(s᛫ 0᛫ len(s))᛬ v := join([s]᛫ ᚛᚜)᛬ VAR w String᛬ w = w + s᛬ s = s + ᚛f᚜᛬ w = w + ᚛g᚜᛬ print(t)᛬ print(u)᛬ print(v)᛬ print(w)᛬ print(s)", "",
		"abcde\nabcde\nabcde\nabcdeg\nabcdef\n"},
	{"two holders of one prefix", "VAR s String᛬ VAR i Int᛬ FOR i < 5 { s = s + ᚛x᚜᛬ i = i + 1 }᛬ t := s᛬ s = s + ᚛1᚜᛬ t = t + ᚛2᚜᛬ s = s + ᚛3᚜᛬ t = t + ᚛4᚜᛬ print(s)᛬ print(t)", "", "xxxxx13\nxxxxx24\n"},
	{"not appends", "VAR s String᛬ s = s + ᚛a᚜᛬ s = s + s᛬ s = s + ᚛b᚜ + s᛬ s = ᚛c᚜ + s᛬ s = s᛬ print(s)", "", "caabaa\n"},
	{"empty pieces", "VAR s String᛬ s = s + ᚛᚜᛬ print(len(s))᛬ y := ᚛xy᚜᛬ s = s + y᛬ s = s + ᚛z᚜᛬ print(y)᛬ print(s)᛬ s = s + ᚛᚜ + ᚛᚜᛬ print(s)", "", "0\nxy\nxyz\nxyz\n"},
	{"blocks share slots",
		"VAR k Int᛬ FOR k < 4 { IF k % 2 == 0 { VAR s String᛬ s = s + ᚛ab᚜᛬ s = s + ᚛c᚜᛬ s = s + ᚛d᚜᛬ print(s) } ELSE { VAR u String᛬ u = u + ᚛x᚜᛬ u = u + toString(k)᛬ print(u) }᛬ k = k + 1 }᛬ { x := 123456789᛬ print(x) }᛬ { VAR v String᛬ v = v + ᚛q᚜᛬ v = v + ᚛r᚜᛬ print(v) }", "",
		"abcd\nx1\nabcd\nx3\n123456789\nqr\n"},
	{"failure in a piece", "VAR s String᛬ s = s + ᚛a᚜᛬ z := 0᛬ print(s)᛬ s = s + ᚛b᚜ + toString(1 / z)᛬ print(s)", "", "a\n"},
	{"input fails in a piece", "VAR s String᛬ s = s + readString()᛬ s = s + ᚛-᚜ + toString(readInt())᛬ print(s)", "w", ""},
	{"characters of every length",
		"VAR s String᛬ VAR i Int᛬ FOR i < 40 { s = s + chr(128512 + i % 3) + ᚛é᚜ + chr(5792) + ᚛a᚜᛬ i = i + 1 }᛬ print(len(s))᛬ print(ord(s[0]) + ord(s[157]) + ord(s[158]) + ord(s[159]))᛬ print(slice(s᛫ 154᛫ 160))", "",
		"160\n134634\nᚠa😀éᚠa\n"},
	{"the name of an owner in another block",
		"x := 1᛬ IF x == 1 { VAR s String᛬ s = s + ᚛a᚜᛬ s = s + ᚛b᚜᛬ print(s) }᛬ IF x == 1 { s := 5᛬ t := s᛬ print(t + s) }᛬ IF x == 1 { s := 2.5᛬ print(s * 2.0) }᛬ IF x == 1 { s := 1 == 1᛬ t := s᛬ print(t) }᛬ " +
			"FUNC f() Int { IF 1 == 1 { VAR s String᛬ s = s + ᚛a᚜ }᛬ s := 7᛬ RETURN s }᛬ print(f())᛬ s := [7]᛬ t := s᛬ print(t)", "",
		"ab\n10\n5\ntrue\n7\n7\n"},
}

// runAppend runs src, appending in place or with + only.
func runAppend(t *testing.T, src, input string, limits Limits, inPlace bool) (string, string) {
	t.Helper()
	prog, info := load(t, src)
	appendInPlace = inPlace
	defer func() { appendInPlace = true }()
	out, err := RunLimited(prog, info, input, limits)
	if err != nil {
		return out, err.Error()
	}
	return out, ""
}

// TestAppendSameAsConcat: appending in place prints what + prints and
// fails where it fails.
func TestAppendSameAsConcat(t *testing.T) {
	for _, tt := range appendPrograms {
		out, err := runAppend(t, tt.src, tt.input, DefaultLimits, true)
		plus, plusErr := runAppend(t, tt.src, tt.input, DefaultLimits, false)
		if out != tt.want || out != plus || err != plusErr {
			t.Errorf("%s: in place %q, %q; with + %q, %q; want %q", tt.name, out, err, plus, plusErr, tt.want)
		}
	}
}

// TestAppendErrors: a failure in a piece is reported where + reports it.
func TestAppendErrors(t *testing.T) {
	for name, want := range map[string]string{
		"failure in a piece":     "1:71: integer division by zero",
		"input fails in a piece": "1:60: readInt: no more input",
	} {
		for _, tt := range appendPrograms {
			if tt.name == name {
				if _, err := runAppend(t, tt.src, tt.input, DefaultLimits, true); !strings.HasPrefix(err, want) {
					t.Errorf("%s: %q, want %q", name, err, want)
				}
			}
		}
	}
}
