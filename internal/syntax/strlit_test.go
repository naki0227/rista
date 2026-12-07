package syntax

import "testing"

// TestQuoteStringRoundTrip: a value written by QuoteString reads back as
// the same value and the same single token.
func TestQuoteStringRoundTrip(t *testing.T) {
	for _, v := range []string{"", "Hello, world", "ᚠᚢᚦᚨᚱᚲ", "a\nb", `\`, `\n`, "᚜", "᚛", "\\᚜", "tab\tend", "\"?\"", "᛬᛫᛭"} {
		quoted := QuoteString(v)
		l := NewLexer("", quoted)
		tok := l.Next()
		if tok.Kind != String || tok.Text != v {
			t.Errorf("QuoteString(%q) = %q reads back as %v %q", v, quoted, tok.Kind, tok.Text)
		}
		if next := l.Next(); next.Kind != EOF {
			t.Errorf("QuoteString(%q) = %q leaves %q", v, quoted, next.Text)
		}
	}
}
