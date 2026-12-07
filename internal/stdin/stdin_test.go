package stdin

import "testing"

func TestParseInt(t *testing.T) {
	for _, tt := range []struct {
		in   string
		want int64
		msg  string
	}{
		{"0", 0, ""},
		{"42", 42, ""},
		{"+7", 7, ""},
		{"-7", -7, ""},
		{"007", 7, ""},
		{"-0", 0, ""},
		{"9223372036854775807", 9223372036854775807, ""},
		{"-9223372036854775808", -9223372036854775808, ""},
		{"9223372036854775808", 0, RangeMessage},
		{"-9223372036854775809", 0, RangeMessage},
		{"99999999999999999999999", 0, RangeMessage},
		{"", 0, NotIntMessage},
		{"-", 0, NotIntMessage},
		{"+", 0, NotIntMessage},
		{"1-", 0, NotIntMessage},
		{"--1", 0, NotIntMessage},
		{"1.5", 0, NotIntMessage},
		{"0x10", 0, NotIntMessage},
		{"１", 0, NotIntMessage},
	} {
		n, msg := ParseInt(tt.in)
		if n != tt.want || msg != tt.msg {
			t.Errorf("ParseInt(%q) = %d, %q; want %d, %q", tt.in, n, msg, tt.want, tt.msg)
		}
	}
}
