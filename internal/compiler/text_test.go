package compiler

import (
	"strings"
	"testing"
)

// TestTextErrors covers the type errors of String indexing, ordering and
// the String functions (ADR 0012).
func TestTextErrors(t *testing.T) {
	tests := []struct{ src, want string }{
		{"print(᚛abc᚜[TRUE])", "1:13: string index must be Int, got Bool"},
		{"print(᚛abc᚜[1.0])", "1:13: string index must be Int, got Float"},
		{"print(1.5[0])", "1:10: cannot index a Float value"},
		{"s := ᚛abc᚜᛬ s[0] = ᚛x᚜", "1:14: cannot assign to a character of a String: a String does not change (make a new one with + or join)"},
		{"a := [᚛abc᚜]᛬ a[0][1] = ᚛x᚜", "1:19: cannot assign to a character of a String"},
		{"s := ᚛abc᚜᛬ s[0] = 1", "1:14: cannot assign to a character of a String"},
		{"print(᚛a᚜ < 1)", "1:11: operator < needs two Int, two Float, two String or two values of one STRUCT, got String and Int"},
		{"print(TRUE >= FALSE)", "1:12: operator >= needs two Int, two Float, two String or two values of one STRUCT, got Bool and Bool"},
		{"print([1] < [2])", "1:11: operator < needs two Int, two Float, two String or two values of one STRUCT, got []Int and []Int"},
		{"print(᚛a᚜ - ᚛b᚜)", "1:11: operator - needs two Int or two Float operands, got String and String"},
		{"print(slice(᚛a᚜᛫ 0))", "1:7: slice takes 3 argument(s), got 2"},
		{"print(slice(᚛a᚜᛫ 0᛫ 1.0))", "1:21: argument 3 of slice must be Int, got Float"},
		{"print(slice([1]᛫ 0᛫ 1))", "1:13: argument 1 of slice must be String, got []Int"},
		{"slice(᚛a᚜᛫ 0᛫ 1)", "1:1: the value of slice(...) is not used"},
		{"print(chars(1))", "1:13: argument 1 of chars must be String, got Int"},
		{"print(join([1]᛫ ᚛᚜))", "1:12: argument 1 of join must be []String, got []Int"},
		{"print(join([᚛a᚜]᛫ 1))", "1:19: argument 2 of join must be String, got Int"},
		{"print(join([᚛a᚜]))", "1:7: join takes 2 argument(s), got 1"},
		{"print(ord(1))", "1:11: argument 1 of ord must be String, got Int"},
		{"print(chr(᚛a᚜))", "1:11: argument 1 of chr must be Int, got String"},
		{"print(toString(᚛a᚜))", "1:16: argument 1 of toString must be Int, Float or Bool, got String"},
		{"print(toString([1]))", "1:16: argument 1 of toString must be Int, Float or Bool, got []Int"},
		{"print(toString())", "1:7: toString takes 1 argument(s), got 0"},
		{"print(toInt(TRUE))", "1:13: argument 1 of toInt must be Float or String, got Bool"},
		{"print(toFloat(᚛1᚜᛫ 2))", "1:7: toFloat takes 1 argument(s), got 2"},
		{"print(toFixed(1᛫ 2))", "1:15: argument 1 of toFixed must be Float, got Int"},
		{"print(toFixed(1.0᛫ 2.0))", "1:20: argument 2 of toFixed must be Int, got Float"},
		{"toString(1)", "1:1: the value of toString(...) is not used"},
		{"reverse(1)", "1:9: argument 1 of reverse must be an array, got Int"},
		{"reverse(᚛abc᚜)", "1:9: argument 1 of reverse must be an array, got String; reverse chars(s) and join the result"},
		{"x := reverse([1])", "1:6: reverse(...) has no value"},
		{"reverse()", "1:1: reverse takes 1 argument(s), got 0"},
		{"VAR chr Int", "1:5: chr is predeclared and cannot be declared"},
		{"FUNC slice(s String) String { RETURN s }", "1:6: slice is predeclared and cannot be declared"},
		{"FUNC f(join Int) { }", "1:8: parameter join has the name of a function"},
	}
	for _, tt := range tests {
		_, err := Compile(tt.src)
		if err == nil || !strings.HasPrefix(err.Error(), tt.want) {
			t.Errorf("Compile(%q) error = %v, want %q", tt.src, err, tt.want)
		}
	}
}

// TestTextRun covers what the goldens do not: values that depend on the
// stored form, and the limits of the interpreter.
func TestTextRun(t *testing.T) {
	const calls = "call limit exceeded (more than 1000000 function calls; sorting or reversing a long array and comparing long strings count as calls)"
	const made = "string limit exceeded (more than 16777216 characters of strings made in one run)"
	const output = "output limit exceeded (more than 1048576 bytes)"
	// long is a String of 2^20 characters: 3 MiB as stored, 1536 calls to read.
	const long = "s := ᚛0᚜᛬ VAR i Int᛬ FOR i < 20 { s = s + s᛬ i = i + 1 }᛬ "
	for _, tt := range []struct{ src, in, out, want string }{
		// A character of a String read from input, at every UTF-8 length.
		{"s := readLine()᛬ print([len(s) ᛫ ord(s[0]) ᛫ ord(s[1]) ᛫ ord(s[2]) ᛫ ord(s[3])])᛬ print(s[3] + s[2] + s[1] + s[0])", "aéᚠ\U0001f600\n", "4 97 233 5792 128512\n\U0001f600ᚠéa\n", ""},
		// Strings order by code point, not by UTF-16 unit or by length.
		{"print([chr(65535) < chr(65536) ᛫ chr(57344) < chr(65536) ᛫ ᚛ab᚜ < ᚛b᚜ ᛫ ᚛᚜ < ᚛᚜ ᛫ ᚛᚜ <= ᚛᚜ ᛫ ᚛a᚜ > ᚛᚜])", "", "true true true false true true\n", ""},
		{"a := [chr(65536) ᛫ chr(65535) ᛫ ᚛b᚜ ᛫ ᚛ab᚜ ᛫ ᚛᚜]᛬ sort(a)᛬ print([len(a[0]) ᛫ ord(a[2]) ᛫ ord(a[3]) ᛫ ord(a[4])])", "", "0 98 65535 65536\n", ""},
		// A part of a String keeps its value when the String is replaced.
		{"s := ᚛hello᚜᛬ p := slice(s ᛫ 1 ᛫ 3)᛬ c := s[4]᛬ s = s + ᚛!᚜᛬ print(p + c + s)", "", "elohello!\n", ""},
		// toString prints like print.
		{"print(toString(0.1 + 0.2) + ᚛ ᚜ + toString(1e15) + ᚛ ᚜ + toString(-0.0) + ᚛ ᚜ + toString(1 == 1))", "", "0.30000000000000004 1e+15 0 true\n", ""},
		{"print(toInt(toString(-9223372036854775807 - 1)) + toInt(᚛+9223372036854775807᚜))", "", "-1\n", ""},
		{"print(toFloat(toString(0.1)) == 0.1)", "", "true\n", ""},

		// Making Strings counts their characters and 4 for each String.
		{"s := ᚛ab᚜᛬ FOR { s = s + s }", "", "", "1:24: " + made},
		// Appending to a variable that nothing else holds writes in place
		// and counts only what it writes (ADR 0022): a million characters
		// one at a time fit.
		{"VAR i Int᛬ VAR s String᛬ FOR i < 1000000 { s = s + ᚛x᚜᛬ i = i + 1 }᛬ print(len(s))", "", "1000000\n", ""},
		// When another variable holds s after every append, every append
		// copies s and counts it as + does: 1 + 2 + ... + k characters and
		// k Strings. 5788 times fit, 5789 do not.
		{"VAR i Int᛬ VAR s String᛬ VAR t String᛬ FOR i < 5788 { s = s + ᚛x᚜᛬ t = s᛬ i = i + 1 }᛬ print(len(t))", "", "5788\n", ""},
		{"VAR i Int᛬ VAR s String᛬ VAR t String᛬ FOR i < 5789 { s = s + ᚛x᚜᛬ t = s᛬ i = i + 1 }᛬ print(len(t))", "", "", "1:61: " + made},
		{"VAR i Int᛬ FOR i < 1000000 { s := toString(i) + toString(i) + toString(i)᛬ i = i + 1 }᛬ print(i)", "", "", "1:63: " + made},
		// A chr and a character make nothing: a million of each fit. A
		// character comes from a page of the run, whatever its code point.
		// A part is a copy and counts its characters and 4, like +.
		{"s := ᚛hello᚜᛬ VAR i Int᛬ VAR n Int᛬ FOR i < 1000000 { n = n + ord(chr(65 + i % 26)) + ord(s[i % 5]) + len(slice(s ᛫ 1 ᛫ 4))᛬ i = i + 1 }᛬ print(n)", "", "186899916\n", ""},
		{"VAR i Int᛬ VAR n Int᛬ FOR i < 1000000 { n = n + len(chr(5792)) + len(chr(5793)) + len(chr(5794)) + len(chr(5795))᛬ i = i + 1 }᛬ print(n)", "", "4000000\n", ""},
		// 13 for each part: 1,290,555 parts fit, the next one does not.
		{"s := ᚛abcdefghij᚜᛬ VAR i Int᛬ FOR i < 645277 { t := slice(s ᛫ 0 ᛫ 9)᛬ u := slice(s ᛫ 1 ᛫ 10)᛬ i = i + 1 }᛬ t := slice(s ᛫ 0 ᛫ 9)᛬ print(i)", "", "645277\n", ""},
		{"s := ᚛abcdefghij᚜᛬ VAR i Int᛬ FOR i < 645278 { t := slice(s ᛫ 0 ᛫ 9)᛬ u := slice(s ᛫ 1 ᛫ 10)᛬ i = i + 1 }᛬ print(i)", "", "", "1:76: " + made},
		// The whole String, an empty part and one character make nothing.
		{"s := ᚛abcdefghij᚜᛬ VAR i Int᛬ VAR n Int᛬ FOR i < 1000000 { n = n + len(slice(s ᛫ 0 ᛫ 10)) + len(slice(s ᛫ 4 ᛫ 4)) + ord(slice(s ᛫ 9 ᛫ 10))᛬ i = i + 1 }᛬ print(n)", "", "116000000\n", ""},
		// The last code point of every page (the surrogates are not characters).
		{"VAR i Int᛬ VAR n Int᛬ FOR i < 4352 { IF i < 216 || i > 223 { n = n + ord(chr(i * 256 + 255)) }᛬ i = i + 1 }᛬ print(n)", "", "2424408840\n", ""},
		// join counts an element as a character, so joining nothing is not free.
		{"a := fill(1000000 ᛫ ᚛᚜)᛬ VAR i Int᛬ FOR i < 16 { s := join(a ᛫ ᚛᚜)᛬ i = i + 1 }᛬ print(i)", "", "16\n", ""},
		{"a := fill(1000000 ᛫ ᚛᚜)᛬ VAR i Int᛬ FOR i < 17 { s := join(a ᛫ ᚛᚜)᛬ i = i + 1 }᛬ print(i)", "", "", "1:55: " + made},
		{"a := fill(1000000 ᛫ ᚛ab᚜)᛬ s := join(a ᛫ ᚛, ᚜)᛬ print(len(s))᛬ t := join(a ᛫ ᚛, ᚜)᛬ print(len(t))᛬ u := join(a ᛫ ᚛, ᚜)᛬ print(len(u))᛬ v := join(a ᛫ ᚛, ᚜)", "", "3999998\n3999998\n3999998\n", "1:141: " + made},

		// Reading a long String without making anything counts as calls.
		{long + "t := s + ᚛1᚜᛬ u := s + ᚛1᚜᛬ VAR n Int᛬ FOR t == u { n = n + 1 }", "", "", "1:104: " + calls},
		{long + "t := s + ᚛1᚜᛬ u := s + ᚛2᚜᛬ VAR n Int᛬ FOR t < u { n = n + 1 }", "", "", "1:104: " + calls},
		{long + "t := s + ᚛1᚜᛬ VAR n Int᛬ FOR s < t { n = n + 1 }", "", "", "1:90: " + calls},
		{long + "VAR n Int᛬ FOR toInt(s) == 0 { n = n + 1 }", "", "", "1:74: " + calls},
		{long + "VAR n Int᛬ FOR toFloat(s) == 0.0 { n = n + 1 }", "", "", "1:74: " + calls},
		// == and != of Strings of different lengths read nothing.
		{long + "t := s + ᚛1᚜᛬ VAR n Int᛬ FOR n < 900000 { IF s != t { n = n + 1 } }᛬ print(n)", "", "900000\n", ""},
		// Short Strings are not counted.
		{"s := ᚛abc᚜᛬ t := ᚛abd᚜᛬ VAR n Int᛬ FOR n < 1000000 { IF s < t && s != t && toInt(᚛12᚜) == 12 { n = n + 1 } }᛬ print(n)", "", "1000000\n", ""},
		// 16 reversals of a million elements are allowed, the next is not.
		{"a := fill(1000000᛫ 0)᛬ VAR i Int᛬ FOR i < 16 { reverse(a)᛬ i = i + 1 }᛬ print(i)", "", "16\n", ""},
		{"a := fill(1000000᛫ 0)᛬ FOR { reverse(a) }", "", "", "1:30: " + calls},

		// The output limit counts UTF-8 bytes: a line that fills the output
		// exactly is printed, and a String that cannot fit is not, whether
		// it has too many characters or too many bytes.
		{long + "print(len(s))᛬ print(slice(s ᛫ 0 ᛫ 1048567))᛬ write(᚛᚜)᛬ write(᚛x᚜)", "", "1048576\n" + strings.Repeat("0", 1048567) + "\n", "1:116: " + output},
		{long + "print(len(s))᛬ print(s)", "", "1048576\n", "1:74: " + output},
		{"s := ᚛ᚠ᚜᛬ VAR i Int᛬ FOR i < 19 { s = s + s᛬ i = i + 1 }᛬ print(len(s))᛬ print(s)", "", "524288\n", "1:74: " + output},
		{"a := fill(600000 ᛫ ᚛ab᚜)᛬ print(a)", "", "ab" + strings.Repeat(" ab", 349524), "1:27: " + output},
	} {
		c, err := Compile(tt.src)
		if err != nil {
			t.Fatalf("%s: %v", tt.src, err)
		}
		out, err := c.RunInput(tt.in)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if out != tt.out || got != tt.want {
			if len(out) > 200 {
				out = out[:200] + "..."
			}
			t.Errorf("%q: got %q, %q; want %q, %q", tt.src, out, got, tt.out, tt.want)
		}
	}
}
