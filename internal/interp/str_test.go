package interp

import (
	"testing"
	"unsafe"
)

// TestStr covers what the garbage collector relies on (str.go): the empty
// String is nil, + with an empty String makes no second str for the same
// bytes, and boxCopy shares no bytes with its argument.
func TestStr(t *testing.T) {
	x, y := box("ab"), box("ᚱ")
	if box("") != nil || x.get() != "ab" || (*str)(nil).get() != "" {
		t.Error("box and get do not agree")
	}
	if concat(x, nil) != x || concat(nil, y) != y || concat(nil, nil) != nil {
		t.Error("+ with an empty String made a new str")
	}
	if z := concat(x, y); z == x || z == y || z.get() != "abᚱ" {
		t.Errorf("ab + ᚱ = %q", z.get())
	}

	input := "12 word\n"
	word := input[3:7]
	c := boxCopy(word)
	if c.get() != "word" || unsafe.StringData(c.get()) == unsafe.StringData(word) {
		t.Errorf("boxCopy(%q) = %q, sharing the bytes of its argument or not equal to it", word, c.get())
	}
	if boxCopy(input[2:2]) != nil {
		t.Error("boxCopy of an empty string is not the empty String")
	}
}

// ran runs a program and returns its machine. The stack then holds the
// top-level variables, in the order of their declarations.
func ran(t *testing.T, src, input string) *machine {
	t.Helper()
	prog, info := load(t, src)
	m := &machine{prog: compile(prog, info), limits: DefaultLimits, in: reader{src: input}}
	if err := m.run(); err != nil {
		t.Fatalf("%s: %v", src, err)
	}
	return m
}

// TestReadCopies checks that the Strings readString and readLine return do
// not point into the standard input (boxCopy). It looks at what a program
// holds after its run, so that it follows whatever instructions the
// compiler emits for the two functions.
func TestReadCopies(t *testing.T) {
	input := "first second\nthe rest of it\n"
	m := ran(t, "w := readString()᛬ l := readLine()᛬ a := [readString()]᛬ push(a᛫ readLine())", input)
	got := []*str{m.stack[0].s, m.stack[1].s, m.stack[2].a.strs[0], m.stack[2].a.strs[1]}
	lo, n := uintptr(unsafe.Pointer(unsafe.StringData(input))), uintptr(len(input))
	for i, want := range []string{"first", " second", "the", " rest of it"} {
		s := got[i].get()
		if s != want {
			t.Errorf("read %d = %q, want %q", i, s, want)
		}
		if p := uintptr(unsafe.Pointer(unsafe.StringData(s))); p >= lo && p < lo+n {
			t.Errorf("read %d points into the input", i)
		}
	}
}

// TestOneBox checks that handing on a String never makes a second str for
// the same bytes (str.go): a literal that is evaluated again, an
// assignment, fill, copy and + with an empty String all give the str that
// they were given.
func TestOneBox(t *testing.T) {
	m := ran(t, "VAR a []String᛬ VAR i Int᛬ FOR i < 2 { push(a᛫ ᚛ab᚜)᛬ i = i + 1 }᛬ s := a[0]᛬ b := fill(3᛫ s)᛬ c := copy(b)᛬ push(c᛫ s + ᚛᚜)", "")
	a, s, b, c := m.stack[0].a.strs, m.stack[2].s, m.stack[3].a.strs, m.stack[4].a.strs
	if s == nil || a[0] != s || a[1] != s {
		t.Error("a literal evaluated twice made two strs")
	}
	for i := range b {
		if b[i] != s || c[i] != s {
			t.Errorf("element %d of fill or copy is another str", i)
		}
	}
	if c[3] != s {
		t.Error("+ with an empty literal made another str")
	}
}

// TestPopForgets checks that pop leaves nothing behind in the storage of an
// array: a String or an array that stayed there, past the new length, would
// stay alive for the garbage collector as long as the array does.
func TestPopForgets(t *testing.T) {
	m := ran(t, "a := [᚛ab᚜᛫ ᚛cd᚜]᛬ g := [[1]᛫ [2]]᛬ pop(a)᛬ pop(g)", "")
	a, g := m.stack[0].a, m.stack[1].a
	if len(a.strs) != 1 || a.strs[:2][1] != nil {
		t.Error("pop left the String in the storage of the array")
	}
	if len(g.arrs) != 1 || g.arrs[:2][1] != nil {
		t.Error("pop left the array in the storage of the array")
	}
}

// TestConcatCountsEmptyOperand: + with an empty String makes nothing, and
// it counts the other operand against the string limit all the same, as it
// did before a String had a str.
func TestConcatCountsEmptyOperand(t *testing.T) {
	prog, info := load(t, "VAR e String᛬ s := ᚛abcd᚜᛬ t := s + e᛬ t = e + s᛬ print(1)᛬ t = s + e᛬ print(2)")
	limits := DefaultLimits
	limits.Strings = 11
	out, err := RunLimited(prog, info, "", limits)
	if want := "1:67: string limit exceeded (strings made by + total more than 11 bytes in one run)"; out != "1\n" || err == nil || err.Error() != want {
		t.Errorf("got %q, %v; want 1 and %s", out, err, want)
	}
}
