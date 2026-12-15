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

// TestInterfaceType checks the interface types of one program (iface.go):
// they keep the bits of a keyed object like the classes, are told apart
// from them by bit 0 of their number, and are named by the program's
// table.
func TestInterfaceType(t *testing.T) {
	for _, n := range []int{0, -1, MaxInterfaces + 1} {
		if i := InterfaceType(n); i != Invalid {
			t.Errorf("InterfaceType(%d) = %d, want Invalid", n, i)
		}
	}
	tb := &Table{Classes: []string{"Sq"}, Interfaces: []string{"Shape", "Named"}}
	for _, n := range []int{1, 2, MaxInterfaces} {
		i := InterfaceType(n)
		if !i.IsInterface() || i.IsClass() || !i.IsObject() || i.InterfaceNumber() != n || i.IsArray() || i.IsRef() || i == ClassType(n) || i >= 1<<23 {
			t.Errorf("InterfaceType(%d) = %d: wrong bits", n, i)
		}
		if m := MapOf(Int, ArrayOf(i)); !m.IsMap() || m.MapVal(nil) != ArrayOf(i) {
			t.Errorf("Map[Int][] of interface %d: %d", n, m)
		}
	}
	if c := ClassType(1); c.IsInterface() || !c.IsObject() {
		t.Errorf("class 1 is an interface or no object")
	}
	for _, tt := range []struct {
		t    Type
		want string
	}{{InterfaceType(1), "Shape"}, {ArrayOf(InterfaceType(2)), "[]Named"}, {ClassType(1), "Sq"}, {InterfaceType(3), "interface#3"}} {
		if got := tt.t.Name(tb); got != tt.want {
			t.Errorf("Name = %q, want %q", got, tt.want)
		}
	}
	if !Assignable(Nil, InterfaceType(1)) || Assignable(ClassType(1), InterfaceType(1)) || Assignable(InterfaceType(1), InterfaceType(2)) {
		t.Errorf("Assignable: NIL goes to an interface; a class needs the checker")
	}
	sq := &ClassDecl{Methods: []*FuncDecl{{Name: "area", Result: Int}, {Name: "name", Result: String}}}
	shape := &InterfaceDecl{Methods: []*FuncDecl{{Name: "area", Result: Int}}}
	other := &InterfaceDecl{Methods: []*FuncDecl{{Name: "area", Result: Int, Params: []Param{{Name: "k", Type: Int}}}}}
	if !Satisfies(sq, shape) || Satisfies(sq, other) || !Satisfies(sq, &InterfaceDecl{}) {
		t.Errorf("Satisfies")
	}
}
