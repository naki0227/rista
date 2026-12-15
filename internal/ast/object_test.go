package ast

import "testing"

// TestClassType checks the class types of one program (object.go): the
// numbers 1..MaxClasses, the bits that every class type keeps, and the
// names, which only the program's table gives.
func TestClassType(t *testing.T) {
	for _, n := range []int{0, -1, MaxClasses + 1} {
		if c := ClassType(n); c != Invalid {
			t.Errorf("ClassType(%d) = %d, want Invalid", n, c)
		}
	}
	names := &Table{Classes: []string{"A", "Node"}}
	for _, n := range []int{1, 2, MaxClasses} {
		c := ClassType(n)
		if !c.IsClass() || c.ClassNumber() != n || c.IsArray() || c.IsMap() || c.IsRecord() || c.IsRef() || c >= 1<<23 {
			t.Errorf("ClassType(%d) = %d: wrong bits", n, c)
		}
		if m := MapOf(Int, c); !m.IsMap() || m.MapVal(nil) != c {
			t.Errorf("Map[Int] of class %d: %d", n, m)
		}
	}
	c := ClassType(2)
	for _, tt := range []struct {
		t    Type
		tb   *Table
		want string
	}{
		{c, names, "Node"},
		{ArrayOf(c), names, "[]Node"},
		{MapOf(String, ArrayOf(c)), names, "Map[String][]Node"},
		{c, nil, "class#2"},
		{c, &Table{Classes: []string{"A"}}, "class#2"},
		{ClassType(MaxClasses), names, "class#4095"},
		{Nil, names, "NIL"},
	} {
		if got := tt.t.Name(tt.tb); got != tt.want {
			t.Errorf("Name(%v) = %q, want %q", tt.tb, got, tt.want)
		}
	}
	if c.String() != "class#2" {
		t.Errorf("String = %q", c.String())
	}
}
