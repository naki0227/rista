package interp

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/text"
)

// Strings (ADR 0006, ADR 0012) are kept in the stored form of package
// text, three bytes for every code point, behind a str (str.go). len and
// s[i] then take constant time and make nothing: a character comes from
// the pages of the run (pages.go). A part of a String is a copy, because a
// str must not point into the bytes of another String (ADR 0013).

// stringCost is what making one String counts against the string budget
// besides its characters: an allocation takes at least 16 bytes in the
// WASM build, even for one character.
const stringCost = 4

// workUnit is the number of bytes of a String that a comparison reads for
// one call of the call limit; a comparison makes nothing that another
// limit counts. parseUnit is the same for toInt and toFloat of a String:
// reading a digit takes about 16 times as long as comparing a byte
// (measured in the TinyGo build, docs/work-logs/2026-12-07-strings-index.md).
const (
	workUnit  = 2048
	parseUnit = workUnit / 16
)

// made counts a new String of n characters against the run's budget and
// returns the diagnostic when the budget is spent, or "".
func (m *machine) made(n int) string {
	m.pacer.Step()
	m.strings += n + stringCost
	if m.strings > m.limits.Strings {
		return "string limit exceeded (more than " + strconv.Itoa(m.limits.Strings) + " characters of strings made in one run)"
	}
	return ""
}

// work counts n calls against the call limit for work whose time no other
// limit bounds.
func (m *machine) work(n int) string {
	if m.calls += n; m.calls > m.limits.Calls {
		return m.callLimit()
	}
	return ""
}

// textOp runs the instructions of Strings. Like builtin it finds the
// arguments on top of the stack, the first one lowest, and returns the
// diagnostic of a failure, or "".
func (m *machine) textOp(in instr) string {
	s, sp := m.stack, m.sp
	switch in.op {
	case opConcat:
		m.sp = sp - 1
		x, y := s[sp-2].s, s[sp-1].s
		if msg := m.made(text.Len(x.get()) + text.Len(y.get())); msg != "" {
			return msg
		}
		// x has nothing in i: an operand of + is never an owner read
		// with opLoad (compile_append.go). Writing the whole value made
		// the TinyGo build 15% slower.
		s[sp-2].s = concat(x, y)
	case opAppendPiece:
		m.sp = sp - 1
		return m.appendPiece(&s[sp-2], s[sp-1].s)
	case opEqString, opNeString, opLtString, opGtString, opLeString, opGeString:
		m.sp = sp - 1
		x, y := s[sp-2].s.get(), s[sp-1].s.get()
		if msg := m.work(compareWork(in.op, x, y)); msg != "" {
			return msg
		}
		s[sp-2] = boolean(compareText(in.op, x, y))
	case opIndexString:
		m.sp = sp - 1
		x, i := s[sp-2].s.get(), s[sp-1].i
		if n := text.Len(x); i < 0 || i >= int64(n) {
			return text.IndexMessage(i, n)
		}
		s[sp-2] = value{s: m.pages.char(text.Rune(x, int(i)))}
	case opLenString:
		s[sp-1] = value{i: int64(text.Len(s[sp-1].s.get()))}
	case opSlice:
		m.sp = sp - 2
		x, from, to := s[sp-3].s, s[sp-2].i, s[sp-1].i
		if n := text.Len(x.get()); from < 0 || from > to || to > int64(n) {
			return text.SliceMessage(from, to, n)
		}
		part, msg := m.slice(x, int(from), int(to))
		s[sp-3] = value{s: part}
		return msg
	case opChars:
		x := s[sp-1].s.get()
		n := text.Len(x)
		if msg := m.alloc(n); msg != "" {
			return msg
		}
		a := &array{elem: ast.String, strs: make([]*str, n)}
		for i := range a.strs {
			a.strs[i] = m.pages.char(text.Rune(x, i))
		}
		s[sp-1] = value{a: a}
	case opJoin:
		m.sp = sp - 1
		joined, msg := m.join(s[sp-2].a.strs, s[sp-1].s.get())
		s[sp-2] = value{s: joined}
		return msg
	case opOrd:
		x := s[sp-1].s.get()
		if n := text.Len(x); n != 1 {
			return text.OrdMessage(n)
		}
		s[sp-1] = value{i: int64(text.Rune(x, 0))}
	case opChr:
		n := s[sp-1].i
		if !text.IsScalar(n) {
			return text.ChrMessage(n)
		}
		s[sp-1] = value{s: m.pages.char(rune(n))}
	case opToString:
		t := text.Encode(scalar(ast.Type(in.a), s[sp-1]))
		s[sp-1] = value{s: box(t)}
		return m.made(text.Len(t))
	case opToFixed:
		m.sp = sp - 1
		digits := s[sp-1].i
		if digits < 0 || digits > floats.MaxFixedDigits {
			return floats.FixedMessage(digits)
		}
		t := text.Encode(floats.Fixed(s[sp-2].float(), int(digits)))
		s[sp-2] = value{s: box(t)}
		return m.made(text.Len(t))
	case opParseInt, opParseFloat:
		// Reading a long String takes time and makes nothing.
		x := s[sp-1].s.get()
		if msg := m.work(len(x) / parseUnit); msg != "" {
			return msg
		}
		if in.op == opParseInt {
			n, msg := text.ToInt(x)
			s[sp-1] = value{i: n}
			return msg
		}
		f, msg := text.ToFloat(x)
		s[sp-1] = fval(f)
		return msg
	default:
		panic("interp: unknown instruction")
	}
	return ""
}

// compareText compares two Strings; stored Strings compare by code point
// (package text).
func compareText(op opcode, x, y string) bool {
	switch op {
	case opEqString:
		return x == y
	case opNeString:
		return x != y
	case opLtString:
		return x < y
	case opGtString:
		return x > y
	case opLeString:
		return x <= y
	}
	return x >= y
}

// compareWork is what a comparison counts against the call limit: one call
// for every workUnit bytes that it may read. == and != of Strings of
// different lengths read nothing.
func compareWork(op opcode, x, y string) int {
	if (op == opEqString || op == opNeString) && len(x) != len(y) {
		return 0
	}
	return min(len(x), len(y)) / workUnit
}

// slice returns the characters from..to-1 of x; the caller checks the
// range. The part is a copy: a str that pointed into the bytes of x would
// be one more reference into them (str.go). Copying takes time, so it
// counts against the string budget as + does. Three parts make nothing:
// all of x is x itself, an empty part is the empty String, and one
// character comes from the pages.
func (m *machine) slice(x *str, from, to int) (*str, string) {
	data := x.get()
	switch n := to - from; n {
	case text.Len(data):
		return x, ""
	case 0:
		return nil, ""
	case 1:
		return m.pages.char(text.Rune(data, from)), ""
	default:
		if msg := m.made(n); msg != "" {
			return nil, msg
		}
		return boxCopy(text.Slice(data, from, to)), ""
	}
}

// join joins the elements with sep between them. Besides the characters of
// the result it counts one for every element, so that joining many empty
// Strings is not free. One element joins to itself, the same str.
func (m *machine) join(elems []*str, sep string) (*str, string) {
	var bytes int64
	for i, s := range elems {
		if i > 0 {
			bytes += int64(len(sep))
		}
		bytes += int64(len(s.get()))
		if bytes/text.Width > int64(m.limits.Strings) {
			break // over the budget; made reports it
		}
	}
	if msg := m.made(len(elems) + int(min(bytes/text.Width, int64(m.limits.Strings)))); msg != "" {
		return nil, msg
	}
	if len(elems) == 1 {
		return elems[0], ""
	}
	var b strings.Builder
	b.Grow(int(bytes))
	for i, s := range elems {
		if i > 0 {
			b.WriteString(sep)
		}
		b.WriteString(s.get())
	}
	return box(b.String()), ""
}
