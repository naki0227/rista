package floats

import (
	"math"
	"strconv"
	"testing"
)

var tenth = 0.1 // a variable, so that 0.1 + 0.2 is not exact constant arithmetic

func TestFormat(t *testing.T) {
	for _, tt := range []struct {
		x    float64
		want string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{1, "1"},
		{-2.5, "-2.5"},
		{tenth + 2*tenth, "0.30000000000000004"},
		{1e-4, "0.0001"},
		{9.99e-5, "9.99e-05"},
		{1e15, "1e+15"},
		{999999999999999, "999999999999999"},
		{1.0 / 3, "0.3333333333333333"},
		{math.MaxFloat64, "1.7976931348623157e+308"},
		{5e-324, "5e-324"},
	} {
		if got := Format(tt.x); got != tt.want {
			t.Errorf("Format(%v) = %q, want %q", tt.x, got, tt.want)
		}
	}
}

func TestArith(t *testing.T) {
	if v, msg := Arith("/", 1, 4); v != 0.25 || msg != "" {
		t.Errorf("1/4 = %v %q", v, msg)
	}
	if _, msg := Arith("/", 1, 0); msg != DivByZeroMessage {
		t.Errorf("1/0: %q", msg)
	}
	if _, msg := Arith("/", 0, 0); msg != DivByZeroMessage {
		t.Errorf("0/0: %q", msg)
	}
	if _, msg := Arith("*", 1e300, 1e10); msg != OverflowMessage {
		t.Errorf("overflow: %q", msg)
	}
	if _, msg := Arith("-", -math.MaxFloat64, math.MaxFloat64); msg != OverflowMessage {
		t.Errorf("negative overflow: %q", msg)
	}
}

func TestToInt(t *testing.T) {
	for _, tt := range []struct {
		x  float64
		n  int64
		ok bool
	}{
		{2.9, 2, true}, {-2.9, -2, true}, {-9223372036854775808, math.MinInt64, true},
		{9223372036854775807, 0, false}, // rounds to 2^63
		{9223372036854774784, 9223372036854774784, true},
		{1e19, 0, false}, {-1e19, 0, false},
	} {
		if n, ok := ToInt(tt.x); n != tt.n || ok != tt.ok {
			t.Errorf("ToInt(%v) = %d, %v; want %d, %v", tt.x, n, ok, tt.n, tt.ok)
		}
	}
}

func TestParse(t *testing.T) {
	for _, tt := range []struct {
		in  string
		v   float64
		msg string
	}{
		{"3", 3, ""}, {"-0.5", -0.5, ""}, {"+1.25e2", 125, ""}, {"1E-3", 0.001, ""}, {"0", 0, ""}, {"0.000e5", 0, ""},
		{"1e-320", 1e-320, ""}, {"1e309", 0, RangeMessage}, {"1e-400", 0, RangeMessage}, {"2e-324", 0, RangeMessage},
		{"", 0, NotFloatMessage}, {"-", 0, NotFloatMessage}, {".5", 0, NotFloatMessage}, {"1.", 0, NotFloatMessage},
		{"1e", 0, NotFloatMessage}, {"inf", 0, NotFloatMessage}, {"NaN", 0, NotFloatMessage}, {"0x1p3", 0, NotFloatMessage},
		{"1_000", 0, NotFloatMessage}, {"1.5x", 0, NotFloatMessage},
	} {
		v, msg := Parse(tt.in)
		if v != tt.v || msg != tt.msg {
			t.Errorf("Parse(%q) = %v, %q; want %v, %q", tt.in, v, msg, tt.v, tt.msg)
		}
	}
}

// TestFixedDigitsText: the generated C++ and the diagnostic spell the
// largest number of digits of toFixed out; it must be the number that the
// interpreter checks.
func TestFixedDigitsText(t *testing.T) {
	if n := strconv.Itoa(MaxFixedDigits); MaxFixedDigitsText != n {
		t.Errorf("MaxFixedDigitsText = %q, want %q", MaxFixedDigitsText, n)
	}
	if want := "toFixed: the number of digits 101 is outside 0 to 100"; FixedMessage(101) != want {
		t.Errorf("FixedMessage(101) = %q, want %q", FixedMessage(101), want)
	}
}
