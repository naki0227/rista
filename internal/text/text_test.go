package text

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

var samples = []string{
	"", "a", "abc", "ᚠᚢᚦ", "a\nb\t", "日本語", "\x00", "\u007f\u0080߿ࠀ￿", "\U00010000\U0010ffff", "a᚛b᚜c", "😀a😀",
}

func TestEncodeDecode(t *testing.T) {
	for _, u := range samples {
		s := Encode(u)
		if len(s) != Width*utf8.RuneCountInString(u) {
			t.Errorf("Encode(%q) has %d bytes, want %d", u, len(s), Width*utf8.RuneCountInString(u))
		}
		if Len(s) != utf8.RuneCountInString(u) {
			t.Errorf("Len(Encode(%q)) = %d", u, Len(s))
		}
		if got := Decode(s); got != u {
			t.Errorf("Decode(Encode(%q)) = %q", u, got)
		}
		for i, r := range []rune(u) {
			if got := Rune(s, i); got != r {
				t.Errorf("Rune(Encode(%q), %d) = %U, want %U", u, i, got, r)
			}
			if got := Slice(s, i, i+1); got != Encode(string(r)) {
				t.Errorf("Slice(Encode(%q), %d, %d) != Encode(%q)", u, i, i+1, string(r))
			}
		}
	}
}

// The bytes of two stored Strings compare as their code points do, which
// is also the order of the UTF-8 bytes.
func TestOrder(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	runes := []rune{0, 'A', 'a', 0x7f, 0x80, 0x7ff, 0x800, 'ᚠ', 0xd7ff, 0xe000, 0xffff, 0x10000, 0x10ffff}
	word := func() string {
		var b strings.Builder
		for n := rng.Intn(4); n > 0; n-- {
			b.WriteRune(runes[rng.Intn(len(runes))])
		}
		return b.String()
	}
	for i := 0; i < 5000; i++ {
		x, y := word(), word()
		if got, want := strings.Compare(Encode(x), Encode(y)), strings.Compare(x, y); got != want {
			t.Fatalf("Encode(%q) and Encode(%q) compare as %d, the UTF-8 as %d", x, y, got, want)
		}
	}
}

// A page holds the stored forms of 256 consecutive code points in order.
func TestPage(t *testing.T) {
	for _, first := range []rune{0, 0x100, 0x1600, 0xd700, 0xd800, 0xff00, 0x10000, 0x10ff00} {
		p := Page(first)
		if Len(p) != PageRunes || len(p) != PageRunes*Width {
			t.Fatalf("Page(%U) has %d bytes, want %d", first, len(p), PageRunes*Width)
		}
		for i := 0; i < PageRunes; i++ {
			r := first + rune(i)
			if got := Rune(p, i); got != r {
				t.Errorf("Page(%U) has %U at %d, want %U", first, got, i, r)
			}
			if utf8.ValidRune(r) && Slice(p, i, i+1) != Encode(string(r)) {
				t.Errorf("Page(%U) at %d is not Encode(%q)", first, i, string(r))
			}
		}
	}
}

func TestIsScalar(t *testing.T) {
	for n, want := range map[int64]bool{
		-1: false, 0: true, 0xd7ff: true, 0xd800: false, 0xdfff: false, 0xe000: true, 0x10ffff: true, 0x110000: false, 1 << 40: false,
	} {
		if got := IsScalar(n); got != want {
			t.Errorf("IsScalar(%d) = %v, want %v", n, got, want)
		}
	}
}

func TestToInt(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want int64
		msg  string
	}{
		{"0", 0, ""},
		{"-12", -12, ""},
		{"+7", 7, ""},
		{"007", 7, ""},
		{"9223372036854775807", 9223372036854775807, ""},
		{"-9223372036854775808", -9223372036854775808, ""},
		{"9223372036854775808", 0, IntRangeMessage},
		{"", 0, NotIntMessage},
		{"-", 0, NotIntMessage},
		{" 1", 0, NotIntMessage},
		{"1 ", 0, NotIntMessage},
		{"1.5", 0, NotIntMessage},
		{"１２", 0, NotIntMessage}, // full-width digits are not ASCII digits
		{"1ı", 0, NotIntMessage},
		{"\U00010031", 0, NotIntMessage}, // the low byte alone is '1'
	} {
		if got, msg := ToInt(Encode(tt.in)); got != tt.want || msg != tt.msg {
			t.Errorf("ToInt(%q) = %d, %q; want %d, %q", tt.in, got, msg, tt.want, tt.msg)
		}
	}
}

func TestToFloat(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want float64
		msg  string
	}{
		{"1.5", 1.5, ""},
		{"-2e3", -2000, ""},
		{"10", 10, ""},
		{"", 0, NotFloatMessage},
		{"1.", 0, NotFloatMessage},
		{"inf", 0, NotFloatMessage},
		{"1e999", 0, FloatRangeMessage},
		{"1e-999", 0, FloatRangeMessage},
		{"１.５", 0, NotFloatMessage},
	} {
		if got, msg := ToFloat(Encode(tt.in)); got != tt.want || msg != tt.msg {
			t.Errorf("ToFloat(%q) = %v, %q; want %v, %q", tt.in, got, msg, tt.want, tt.msg)
		}
	}
}

func TestMessages(t *testing.T) {
	for got, want := range map[string]string{
		IndexMessage(5, 3):    "index 5 is out of range for a string of length 3",
		IndexMessage(-1, 0):   "index -1 is out of range for a string of length 0",
		SliceMessage(2, 7, 5): "slice: the range 2 to 7 is out of range for a string of length 5",
		SliceMessage(3, 1, 5): "slice: the range 3 to 1 is out of range for a string of length 5",
		OrdMessage(0):         "ord: the string has 0 characters, not one",
		OrdMessage(2):         "ord: the string has 2 characters, not one",
		ChrMessage(55296):     "chr: 55296 is not a Unicode code point (0 to 1114111, except 55296 to 57343)",
		ChrMessage(-1):        "chr: -1 is not a Unicode code point (0 to 1114111, except 55296 to 57343)",
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
