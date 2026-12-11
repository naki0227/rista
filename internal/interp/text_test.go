package interp

import (
	"testing"
	"unsafe"

	"github.com/naki0227/rista/internal/text"
)

// within reports whether the bytes of s lie inside the bytes of whole.
func within(s *str, whole string) bool {
	p, lo := uintptr(unsafe.Pointer(unsafe.StringData(s.get()))), uintptr(unsafe.Pointer(unsafe.StringData(whole)))
	return s != nil && p >= lo && p < lo+uintptr(len(whole))
}

// TestPartsAreCopies runs a program that takes Strings apart and puts them
// together, and checks that nothing it holds afterwards points into the
// String it came from: a part and a joined String are copies, a character
// comes from the pages of the run. It follows whatever instructions the
// compiler emits for these operations.
func TestPartsAreCopies(t *testing.T) {
	m := ran(t, "s := ᚛hello ᚠᚢᚦ᚜᛬ p := slice(s᛫ 1᛫ 5)᛬ c := s[6]᛬ a := chars(s)᛬ j := join([s᛫ s]᛫ ᚛᚜)᛬ w := slice(s᛫ 0᛫ len(s))᛬ one := slice(s᛫ 2᛫ 3)", "")
	s, p, c, a, j, w, one := m.stack[0].s, m.stack[1].s, m.stack[2].s, m.stack[3].a.strs, m.stack[4].s, m.stack[5].s, m.stack[6].s
	whole := s.get()
	if text.Decode(p.get()) != "ello" || within(p, whole) {
		t.Errorf("the part %q points into the String, or is not ello", text.Decode(p.get()))
	}
	if text.Decode(c.get()) != "ᚠ" || within(c, whole) {
		t.Errorf("the character %q points into the String, or is not ᚠ", text.Decode(c.get()))
	}
	if len(a) != 9 || a[6] != c || a[2] != one || a[2] != a[3] {
		t.Error("a character has more than one str in a run")
	}
	for i := range a {
		if within(a[i], whole) {
			t.Errorf("character %d of chars points into the String", i)
		}
	}
	if text.Decode(j.get()) != "hello ᚠᚢᚦhello ᚠᚢᚦ" || within(j, whole) {
		t.Errorf("the joined String %q shares bytes with an element, or is wrong", text.Decode(j.get()))
	}
	if w != s {
		t.Error("the whole String as a part is another str")
	}
}

// TestPages: every code point has one str, with the stored form of the
// character, and asking again makes nothing.
func TestPages(t *testing.T) {
	var p pages
	runes := []rune{0, 'a', 0x7f, 0x80, 0xff, 0x100, 'ᚠ', 0xd7ff, 0xe000, 0xffff, 0x10000, 0x10ff00, 0x10ffff}
	for _, r := range runes {
		c := p.char(r)
		if c.get() != text.Encode(string(r)) {
			t.Errorf("char(%U) = %q, which decodes to %q", r, c.get(), text.Decode(c.get()))
		}
		if p.char(r) != c {
			t.Errorf("char(%U) made a second str", r)
		}
	}
	if n := testing.AllocsPerRun(100, func() {
		for _, r := range runes {
			_ = p.char(r)
		}
	}); n != 0 {
		t.Errorf("char allocates %v times for characters that exist", n)
	}
	made := 0
	for _, pg := range p.pages {
		if pg != nil {
			made++
		}
	}
	if made != 8 { // the pages 0x00, 0x01, 0x16 (ᚠ), 0xd7, 0xe0, 0xff, 0x100 and 0x10ff
		t.Errorf("%d pages were made, want 8", made)
	}
}

// TestSlice: a part of a String never points into the String. The whole,
// the empty part and one character make nothing and count nothing; any
// other part is a copy that counts against the string budget.
func TestSlice(t *testing.T) {
	m := &machine{limits: DefaultLimits}
	x := box(text.Encode("hello ᚠᚢᚦ"))
	for _, tt := range []struct {
		from, to int
		want     *str
	}{
		{0, 9, x}, {0, 0, nil}, {9, 9, nil}, {6, 7, m.pages.char('ᚠ')}, {0, 1, m.pages.char('h')},
	} {
		part, msg := m.slice(x, tt.from, tt.to)
		if msg != "" || part != tt.want || m.strings != 0 {
			t.Errorf("slice(%d, %d) = %p, %q, counted %d; want %p and nothing counted", tt.from, tt.to, part, msg, m.strings, tt.want)
		}
		if tt.want != x && within(part, x.get()) {
			t.Errorf("slice(%d, %d) points into the String", tt.from, tt.to)
		}
	}

	part, msg := m.slice(x, 5, 8)
	if msg != "" || text.Decode(part.get()) != " ᚠᚢ" || within(part, x.get()) {
		t.Errorf("slice(5, 8) = %q, %q, or it points into the String", text.Decode(part.get()), msg)
	}
	if m.strings != 3+stringCost {
		t.Errorf("slice(5, 8) counted %d, want %d", m.strings, 3+stringCost)
	}
	m.limits.Strings = 2*(3+stringCost) - 1
	if part, msg := m.slice(x, 1, 4); msg == "" || part != nil {
		t.Errorf("slice over the string budget = %p, %q", part, msg)
	}
}

// TestJoin: one element joins to itself, an empty result is the empty
// String, and anything else is a new String.
func TestJoin(t *testing.T) {
	m := &machine{limits: DefaultLimits}
	a, b := box(text.Encode("ab")), box(text.Encode("c"))
	sep := text.Encode(", ")
	if j, msg := m.join([]*str{a}, sep); j != a || msg != "" {
		t.Errorf("join of one element = %p, %q; want the element itself", j, msg)
	}
	for _, elems := range [][]*str{nil, {nil}, {nil, nil}} {
		if j, msg := m.join(elems, ""); j != nil || msg != "" {
			t.Errorf("join of %d empty Strings = %q, %q", len(elems), j.get(), msg)
		}
	}
	j, msg := m.join([]*str{a, nil, b}, sep)
	if msg != "" || text.Decode(j.get()) != "ab, , c" || j == a || j == b || within(j, a.get()) {
		t.Errorf("join = %q, %q", text.Decode(j.get()), msg)
	}
	if j, _ := m.join([]*str{a, nil}, ""); j == a || text.Decode(j.get()) != "ab" || within(j, a.get()) {
		t.Errorf("join of a String and an empty one = %q, or it shares the bytes", text.Decode(j.get()))
	}
}
