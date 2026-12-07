package cppgen

import (
	"strings"
	"testing"
)

func TestName(t *testing.T) {
	seen := map[string]string{}
	for _, name := range []string{"x", "_", "__", "_x", "x_", "a_b", "a__b", "u_", "uu_", "u", "int", "main", "t1", "rista_add"} {
		got := Name(name)
		if strings.Contains(got, "__") || !strings.HasPrefix(got, "v_") {
			t.Errorf("Name(%q) = %q is reserved or unprefixed", name, got)
		}
		if other, ok := seen[got]; ok {
			t.Errorf("Name(%q) and Name(%q) both = %q", name, other, got)
		}
		seen[got] = name
	}
}

func TestCString(t *testing.T) {
	tests := []struct{ in, want string }{
		{"1:2", `"1:2"`},
		{`a"b\c?`, `"a\042b\134c\077"`},
		{"seg\n1", `"seg\0121"`},
		{"ᛟ", `"\341\233\237"`},
	}
	for _, tt := range tests {
		if got := cString(tt.in); got != tt.want {
			t.Errorf("cString(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestBare(t *testing.T) {
	for in, want := range map[string]string{
		"v_x":                 "v_x",
		"(v_x == 1LL)":        "v_x == 1LL",
		"(!v_b)":              "!v_b",
		"(v_a) && (v_b)":      "(v_a) && (v_b)",
		"((v_a < 1LL) || t1)": "(v_a < 1LL) || t1",
		// C++ reads == before &, so the inner parentheses must stay.
		"((v_x & 1LL) == 1LL)": "(v_x & 1LL) == 1LL",
		"(v_x & 1LL) == 1LL":   "(v_x & 1LL) == 1LL",
		"(v_x & (1LL == 1LL))": "v_x & (1LL == 1LL)",
		"(v_a | v_b) < (v_c)":  "(v_a | v_b) < (v_c)",
		"(":                    "(",
	} {
		if got := bare(in); got != want {
			t.Errorf("bare(%q) = %q, want %q", in, got, want)
		}
	}
}
