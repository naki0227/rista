package interp

import (
	"unsafe"

	"github.com/naki0227/rista/internal/text"
)

// Appending to a String variable in place (ADR 0022).
//
// `s = s + c` made a new String of all of s every time: building a String
// of n characters one at a time took time in proportion to n², and the
// string limit stopped it at 5,788 characters. A variable that the compiler
// knows appends to itself (compile_append.go) now owns its String when
// nothing else holds it, and an append writes after its end instead.
//
// A String value stays an 8-byte str with one Go string in it (str.go), so
// that nothing that reads Strings changes and the collector finds one
// reference to every byte array (ADR 0013). What an owner has besides is
// in the i of its variable, which is 0 for every other String value:
//
//	i > 0: the variable owns its str; nothing else refers to it. The bytes
//	       of its data are the first len(data) of a buffer of i bytes that
//	       only this str points into, and the bytes after len(data) may be
//	       written.
//
// Whatever reads the variable and may keep the value takes the ownership
// away first (share), so the str freezes as it is: its data never changes
// again, and the next append copies it into a new buffer with a new str.
// Only the str of an owner changes, and only its data grows: bytes that a
// Go string already obtained from it covers are never written. A constant
// of the program, a character from the pages and every other String are
// never owned, and so never written.
//
// While a statement appends, the stack holds a builder, the str and
// cap<<32 | len in i: cap is the size of the buffer that may be written
// (0 if none) and len the bytes appended so far, which may be more than
// len(data). The variable changes only when the statement ends
// (appendStore), so a failure in a piece or a pause of the step debugger in
// a function that a piece calls finds the variable as it was. Lengths are
// bytes; the string limit (16 Mi characters, 48 MiB as stored) keeps them
// far below 2³¹. A budget above ownedBudget, which only RunLimited can be
// given, would let cap<<32 overflow: then every append copies as + does.

// lenMask takes len out of a builder.
const lenMask = 1<<32 - 1

// ownedBudget is the largest string budget in characters for which a
// builder holds cap and len: a buffer is at most twice the bytes counted,
// 2 * ownedBudget * text.Width < 2³¹.
const ownedBudget = (1<<30 - 1) / text.Width

// share returns the value of the variable v and takes away its ownership:
// the value may be kept, and an append must not change it afterwards.
func share(v *value) value {
	v.i = 0
	return *v
}

// appendLoad returns the builder of a variable with value v.
func appendLoad(v value) value {
	return value{s: v.s, i: v.i<<32 | int64(len(v.s.get()))}
}

// appendStore returns the value of a variable after the append of builder
// b. The str of a builder with a buffer gets the bytes appended.
func appendStore(b value) value {
	size, n := b.i>>32, int(b.i&lenMask)
	if size == 0 {
		return value{s: b.s}
	}
	b.s.data = unsafe.String(unsafe.StringData(b.s.data), n)
	return value{s: b.s, i: size}
}

// appendPiece appends y to the builder b. It counts what it writes against
// the string budget, as + does (made): the characters of y when they fit
// after the end of the buffer, the whole String when it copies.
func (m *machine) appendPiece(b *value, y *str) string {
	add := y.get()
	if m.limits.Strings > ownedBudget { // no buffers: what + does
		x := b.s.get()
		if msg := m.made(text.Len(x) + text.Len(add)); msg != "" {
			return msg
		}
		*b = value{s: concat(b.s, y)}
		return ""
	}
	size, n := int(b.i>>32), int(b.i&lenMask)
	k := len(add)
	switch {
	case size > 0 && n+k <= size: // in place
		if msg := m.made(k / text.Width); msg != "" {
			return msg
		}
		copy(unsafe.Slice(unsafe.StringData(b.s.data), size)[n:], add)
		b.i += int64(k)
		return ""
	case n == 0: // the empty String and no buffer: y itself, as + gives it
		if msg := m.made(k / text.Width); msg != "" {
			return msg
		}
		*b = value{s: y, i: int64(k)}
		return ""
	}
	if msg := m.made((n + k) / text.Width); msg != "" {
		return msg
	}
	// A String that the variable did not own gets a buffer of its size,
	// so that a single append keeps as much memory as + does. A buffer
	// that is full doubles, but not beyond what the budget lets the run
	// still append: the bytes kept stay within twice the bytes counted.
	grow := 0
	if size > 0 {
		grow = n + k
		if room := m.limits.Strings - m.strings; room < grow/text.Width {
			grow = room * text.Width
		}
	}
	buf := make([]byte, n+k+grow)
	old := b.s.get()
	if size > 0 { // bytes appended in place by this statement are past len(old)
		old = unsafe.String(unsafe.StringData(old), n)
	}
	copy(buf[copy(buf, old):], add)
	*b = value{s: &str{unsafe.String(&buf[0], n+k)}, i: int64(len(buf))<<32 | int64(n+k)}
	return ""
}
