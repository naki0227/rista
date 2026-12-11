package ast

import "testing"

// TestAppendPieces covers the forms that append to their variable and the
// ones that look alike but do not (ADR 0022).
func TestAppendPieces(t *testing.T) {
	id := func(n string) Expr { return &Ident{Name: n} }
	lit := func() Expr { return &StringLit{Value: "x"} }
	add := func(x, y Expr) *Binary { return &Binary{Op: "+", X: x, Y: y} }
	call := func(args ...Expr) Expr { return &Call{Name: "f", Args: args} }

	one := add(id("s"), lit())
	two := add(one, call(id("t")))
	for _, tt := range []struct {
		name  string
		value Expr
		want  []*Binary
	}{
		{"s + x", one, []*Binary{one}},
		{"s + x + f(t)", two, []*Binary{one, two}},
		{"s", id("s"), nil},
		{"t + x", add(id("t"), lit()), nil},
		{"x + s", add(lit(), id("s")), nil},
		{"s + s", add(id("s"), id("s")), nil},
		{"s + x + s", add(one, id("s")), nil},
		{"s + f(s)", add(id("s"), call(id("s"))), nil},
		{"s + [s][0]", add(id("s"), &Index{X: &ArrayLit{Elems: []Expr{id("s")}}, Index: &IntLit{}}), nil},
		{"s + -s", add(id("s"), &Unary{Op: "-", X: id("s")}), nil},
		{"s - x", &Binary{Op: "-", X: id("s"), Y: lit()}, nil},
		{"s + (x - s)", add(id("s"), &Binary{Op: "-", X: lit(), Y: id("s")}), nil},
	} {
		got := AppendPieces(&Assign{Name: "s", Value: tt.value})
		if len(got) != len(tt.want) {
			t.Errorf("%s: %d pieces, want %d", tt.name, len(got), len(tt.want))
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("%s: piece %d is not the + in source order", tt.name, i)
			}
		}
	}
}
