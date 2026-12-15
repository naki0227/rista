//go:build ristadebug

package compiler

import "testing"

// TestRecordDebugNames checks that the debugger names and shows a record
// with the program's own table, after another program has given the same
// number to a STRUCT of the same name with other fields.
func TestRecordDebugNames(t *testing.T) {
	if _, err := Compile("STRUCT P { s String᛬ n Int }᛬ p := P(᚛a᚜᛫ 1)᛬ print(p.n)"); err != nil {
		t.Fatal(err)
	}
	c, err := Compile("STRUCT P { x Int }᛬ VAR m Map[P]Int᛬ p := P(1)᛬ m[p] = 2᛬ print(p.x)")
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Debug("")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for steps := 0; !s.Done() && steps < 10; steps++ {
		s.Step(1)
		for _, f := range s.Frames(80, 8) {
			for _, v := range f.Vars {
				got[v.Name] = v.Type + " " + v.Value
			}
		}
	}
	if got["p"] != "P P{x: 1}" || got["m"] != "Map[P]Int (size 1) {P{x: 1}: 2}" {
		t.Errorf("variables = %q", got)
	}
}
