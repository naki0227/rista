//go:build ristadebug

package interp

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/text"
)

// show is the value v of static type t as the step debugger shows it (ADR
// 0018, 決定 6), in at most width characters: a value that needs more is
// cut and ends with "…". A value does not know its type (interp.go), so
// the type comes from the declaration.
//
//   - Int, Bool and Float as print writes them; -0 is stored as 0 (float.go).
//   - A String between ᚛ and ᚜. A line break, \ and ᚜ are escaped as a
//     literal escapes them (\n, \\, \᚜). The literal cannot hold the other
//     control characters (C0, DEL, C1), the line and paragraph separators
//     and the bidirectional controls, but chr makes them at run time; they
//     would break or reorder the panel's text, so they are shown as
//     \u{202E}, which is no Rista escape. Only the characters that can be
//     shown are decoded, however long the String.
//   - An array as [a b c], nested arrays alike; the elements that do not
//     fit are not visited.
//   - A Heap, a Set and a Map with their size first (debug_collections.go).
//   - A record as P{x: 1 name: ᚛a᚜}, its fields in the order of the STRUCT.
func show(v value, t ast.Type, width int) string { return showIn(v, t, width, nil) }

// showIn is show with the program's table of classes and records
// (check.Info.Table).
func showIn(v value, t ast.Type, width int, tb *ast.Table) string {
	w := shower{left: max(width, 1), tb: tb}
	w.value(v, t)
	if !w.cut {
		return string(w.b)
	}
	// More did not fit. When nothing is left for the ellipsis, the last
	// character, or the whole of the last escape, gives way to it.
	if w.left == 0 {
		w.b = w.b[:w.last]
	}
	return string(w.b) + "…"
}

// shower collects the characters of show.
type shower struct {
	b    []byte
	last int        // where the last character or escape in b starts
	left int        // characters that still fit
	cut  bool       // some did not fit
	tb   *ast.Table // the table of the program (showIn)
}

// put writes s one character at a time.
func (w *shower) put(s string) {
	for i, r := range s {
		w.atom(s[i:i+utf8.RuneLen(r)], 1)
	}
}

// atom writes s, n characters, whole or not at all.
func (w *shower) atom(s string, n int) {
	if w.cut {
		return
	}
	if n > w.left {
		w.cut = true
		return
	}
	w.last = len(w.b)
	w.b = append(w.b, s...)
	w.left -= n
}

// text writes the characters of a String, escaped as show says.
func (w *shower) text(s string) {
	for i, r := range s {
		switch {
		case w.cut:
			return
		case r == '\n':
			w.atom(`\n`, 2)
		case r == '\\':
			w.atom(`\\`, 2)
		case r == '᚜':
			w.atom(`\᚜`, 2)
		case r < 0x20 || 0x7f <= r && r < 0xa0 || r == 0x2028 || r == 0x2029 || bidiControl(r):
			e := `\u{` + strings.ToUpper(strconv.FormatInt(int64(r), 16)) + "}"
			w.atom(e, len(e))
		default:
			w.atom(s[i:i+utf8.RuneLen(r)], 1)
		}
	}
}

func (w *shower) value(v value, t ast.Type) {
	switch {
	case t.IsArray():
		w.put("[")
		for k := 0; v.a != nil && k < v.a.len() && !w.cut; k++ {
			if k > 0 {
				w.put(" ")
			}
			w.value(v.a.get(k), t.Elem())
		}
		w.put("]")
	case t.IsHeap():
		w.heap(v.a, t.HeapElem())
	case t.IsSet() || t.IsMap():
		w.collection(v.a, t)
	case t.IsRecord():
		r := t.Record(w.tb)
		w.put(r.Name + "{")
		for i, f := range r.Fields {
			if i > 0 {
				w.put(" ")
			}
			ints, strs := r.Offset(i)
			w.put(f.Name + ": ")
			w.value(field{ints: int32(ints), strs: int32(strs), t: f.Type}.get(v.a, w.tb), f.Type)
		}
		w.put("}")
	case t.IsObject(): // one level, without the fields: an object may hold itself (ADR 0024, 段階 2 numbers them)
		if v.a == nil {
			w.put("NIL")
		} else { // the class of the object, also where an interface is (段階 4)
			w.put(v.a.elem.Name(w.tb) + "{…}")
		}
	case t == ast.String:
		s := v.s.get()
		if limit := w.left * text.Width; len(s) > limit {
			s = s[:limit] // the closing ᚜ shows that it does not fit
		}
		w.put("᚛")
		w.text(text.Decode(s))
		w.put("᚜")
	default:
		w.put(scalar(t, v))
	}
}

// bidiControl reports the Unicode Bidi_Control characters, which the lexer
// rejects in a literal too (syntax.isBidiControl).
func bidiControl(r rune) bool {
	return r == 0x061c || r == 0x200e || r == 0x200f ||
		0x202a <= r && r <= 0x202e || 0x2066 <= r && r <= 0x2069
}
