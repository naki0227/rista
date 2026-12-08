package interp

import (
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

// machineAfter runs src with the given limits and returns the machine; its
// stack then holds the top-level variables in the order of their
// declarations.
func machineAfter(t *testing.T, src string, limits Limits) (*machine, error) {
	t.Helper()
	prog, info := load(t, src)
	m := &machine{prog: compile(prog, info), limits: limits, in: reader{}}
	return m, m.run()
}

// appendX is a program that appends ᚛x᚜ to s n times.
func appendX(n int) string {
	return "VAR s String᛬ VAR i Int᛬ FOR i < " + strconv.Itoa(n) + " { s = s + ᚛x᚜᛬ i = i + 1 }"
}

// TestAppendCounts follows the rule of ADR 0022 append by append: + counts
// the characters it writes and 4. The first append takes the literal
// itself (1), the second copies it into a buffer of its size (2), the
// third doubles the buffer to 6 characters (3), the next three write in
// place (1 each) and the seventh doubles again (7).
func TestAppendCounts(t *testing.T) {
	total := 0
	for n, c := range []int{1, 2, 3, 1, 1, 1, 7, 1} {
		total += c + stringCost
		m, err := machineAfter(t, appendX(n+1), DefaultLimits)
		if err != nil || m.strings != total {
			t.Fatalf("%d appends count %d (%v), want %d", n+1, m.strings, err, total)
		}
	}
	// A shared String is copied, which counts all of it, as + does.
	m, _ := machineAfter(t, "VAR s String᛬ VAR t String᛬ VAR i Int᛬ FOR i < 8 { s = s + ᚛x᚜᛬ t = s᛬ i = i + 1 }", DefaultLimits)
	if want := 8*stringCost + 36; m.strings != want {
		t.Errorf("8 appends that are kept count %d, want %d", m.strings, want)
	}
}

// TestAppendLimit: a run whose appends count exactly the limit ends, one
// character less fails at the + that crosses it, the second + of a
// statement included.
func TestAppendLimit(t *testing.T) {
	const made = "string limit exceeded (more than %d characters of strings made in one run)"
	for _, tt := range []struct {
		src string
		pos string // where the run fails one character below its count
	}{
		{appendX(7), "1:44"},
		{appendX(1000), "1:47"},
		{"VAR s String᛬ VAR i Int᛬ FOR i < 30 { s = s + ᚛ab᚜ + chr(5792 + i)᛬ i = i + 1 }", "1:52"},
		{"VAR s String᛬ s = s + ᚛ab᚜᛬ s = s + ᚛cd᚜᛬ s = s + ᚛e᚜ + ᚛fghijk᚜", "1:55"},
	} {
		m, err := machineAfter(t, tt.src, DefaultLimits)
		if err != nil {
			t.Fatal(err)
		}
		limits := DefaultLimits
		limits.Strings = m.strings
		if _, err := machineAfter(t, tt.src, limits); err != nil {
			t.Errorf("%s with %d: %v", tt.src, limits.Strings, err)
		}
		limits.Strings--
		_, err = machineAfter(t, tt.src, limits)
		want := tt.pos + ": " + strings.Replace(made, "%d", strconv.Itoa(limits.Strings), 1)
		if err == nil || err.Error() != want {
			t.Errorf("%s with %d: %v, want %s", tt.src, limits.Strings, err, want)
		}
	}
}

// TestAppendBuffer: an owner's buffer is at most twice its String, and
// a growth takes no more than the budget lets the run still append, so the
// bytes kept stay within three times the limit. A String that is kept is
// no longer owned; one that is only read stays owned.
func TestAppendBuffer(t *testing.T) {
	for _, strs := range []int{50, 100, 1000, 16 << 20} {
		limits := DefaultLimits
		limits.Strings = strs
		for _, n := range []int{1, 2, 3, 7, 8, 20, 100, 129, 1000} {
			m, err := machineAfter(t, appendX(n), limits)
			if err != nil {
				continue // over a small limit
			}
			s := m.stack[0]
			size, length := int(s.i), len(s.s.get())
			if n >= 2 && size < length || size > 2*length || size > 3*strs {
				t.Errorf("%d appends under %d: buffer %d for %d bytes", n, strs, size, length)
			}
		}
	}
	// The seventh append doubles 7 characters to 14, but after it 6 of
	// the 50 are left (TestAppendCounts): the buffer gets 7 + 6.
	limits := DefaultLimits
	limits.Strings = 50
	if m, err := machineAfter(t, appendX(7), limits); err != nil || m.stack[0].i != 13*3 {
		t.Errorf("buffer of %d bytes (%v), want %d", m.stack[0].i, err, 13*3)
	}
	m, _ := machineAfter(t, appendX(10)+"᛬ t := s᛬ VAR a []String᛬ push(a᛫ s)᛬ n := len(s)", DefaultLimits)
	if m.stack[0].i != 0 || m.stack[2].i != 0 {
		t.Errorf("an owner kept its buffer after a copy was kept: %d, %d", m.stack[0].i, m.stack[2].i)
	}
	m, _ = machineAfter(t, appendX(10)+"᛬ n := len(s) + ord(s[1])᛬ print(s)᛬ IF s == ᚛᚜ { print(1) }", DefaultLimits)
	if m.stack[0].i == 0 {
		t.Error("reading s took its buffer away")
	}
}

// TestAppendOneReference checks the rule of ADR 0013 after a run that
// appends and keeps Strings: no two strs point into the same bytes, and no
// str points into the buffer of an owner. The characters of the pages
// share their page and are left out.
func TestAppendOneReference(t *testing.T) {
	m, err := machineAfter(t, "VAR s String᛬ VAR a []String᛬ VAR i Int᛬ FOR i < 5000 { s = s + chr(97 + i % 26)᛬ IF i % 500 == 0 { push(a᛫ s)᛬ push(a᛫ s[i]) }᛬ IF i % 1700 == 0 { t := s᛬ push(a᛫ t + ᚛!᚜) }᛬ i = i + 1 }", DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	type span struct {
		s        *str
		from, to uintptr
	}
	var spans []span
	page := func(s *str) bool {
		for _, p := range m.pages.pages {
			if p != nil {
				from := uintptr(unsafe.Pointer(unsafe.StringData(p.text)))
				if at := uintptr(unsafe.Pointer(unsafe.StringData(s.data))); at >= from && at < from+uintptr(len(p.text)) {
					return true
				}
			}
		}
		return false
	}
	add := func(s *str, size int) {
		if s == nil || page(s) {
			return
		}
		from := uintptr(unsafe.Pointer(unsafe.StringData(s.data)))
		spans = append(spans, span{s, from, from + uintptr(max(size, len(s.data)))})
	}
	add(m.stack[0].s, int(m.stack[0].i))
	for _, s := range m.stack[1].a.strs {
		add(s, 0)
	}
	if len(spans) < 10 {
		t.Fatalf("only %d Strings to compare", len(spans))
	}
	for i, x := range spans {
		for _, y := range spans[i+1:] {
			if x.s != y.s && x.from < y.to && y.from < x.to {
				t.Errorf("%q and %q share bytes", x.s.data, y.s.data)
			}
		}
	}
}

// TestAppendConstants: a compiled program runs again, at the same time in
// other goroutines too, with the same output; the literals it appends to
// never change.
func TestAppendConstants(t *testing.T) {
	src := "s := ᚛ab᚜᛬ s = s + ᚛c᚜᛬ s = s + ᚛d᚜᛬ VAR t String᛬ t = t + ᚛xy᚜᛬ t = t + ᚛z᚜᛬ print(s + t)"
	prog, info := load(t, src)
	code := compile(prog, info)
	for i := range 8 {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()
			for range 3 {
				m := &machine{prog: code, limits: DefaultLimits}
				if err := m.run(); err != nil || m.out.String() != "abcdxyz\n" {
					t.Errorf("run gives %q, %v", m.out.String(), err)
				}
			}
		})
	}
}

// TestAppendLargeBudget: with a string budget above ownedBudget a builder
// could not hold cap<<32, so every append copies as + does: no variable
// owns a buffer, the count is that of + and the output is the same.
func TestAppendLargeBudget(t *testing.T) {
	limits := DefaultLimits
	limits.Strings = ownedBudget + 1
	src := appendX(50)
	m, err := machineAfter(t, src, limits)
	if err != nil {
		t.Fatal(err)
	}
	if s := m.stack[0]; s.i != 0 || len(s.s.get()) != 50*3 {
		t.Errorf("s has i %d and %d bytes, want 0 and 150", s.i, len(s.s.get()))
	}
	appendInPlace = false
	plus, _ := machineAfter(t, src, limits)
	appendInPlace = true
	if m.strings != plus.strings {
		t.Errorf("count %d, + counts %d", m.strings, plus.strings)
	}
	for _, p := range appendPrograms {
		out, err := runAppend(t, p.src, p.input, limits, true)
		if want, werr := runAppend(t, p.src, p.input, DefaultLimits, true); out != want || err != werr {
			t.Errorf("%s: %q, %q; with the default budget %q, %q", p.name, out, err, want, werr)
		}
	}
}
