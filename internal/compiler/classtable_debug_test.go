//go:build ristadebug

package compiler

import "testing"

// TestClassDebugNames checks that the debugger names the class of a
// variable and of an object with the program's own table, after another
// program has given the same number to a class of another name.
func TestClassDebugNames(t *testing.T) {
	if _, err := Compile("CLASS Other { v Int }᛬ o := Other(1)᛬ print(o.v)"); err != nil {
		t.Fatal(err)
	}
	c, err := Compile("CLASS Node { v Int᛬ next Node }᛬ VAR a []Node᛬ n := Node(1᛫ NIL)᛬ push(a᛫ n)᛬ print(n.v)")
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Debug("")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for steps := 0; !s.Done() && steps < 10; steps++ {
		s.Step(1) // stops before print(n.v), after push(a᛫ n)
		for _, f := range s.Frames(80, 8) {
			for _, v := range f.Vars {
				got[v.Name] = v.Type + " " + v.Value
			}
		}
	}
	if got["n"] != "Node Node{…}" || got["a"] != "[]Node [Node{…}]" {
		t.Errorf("variables = %q", got)
	}
}
