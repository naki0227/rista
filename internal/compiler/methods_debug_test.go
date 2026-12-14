//go:build ristadebug

package compiler

import "testing"

// TestMethodDebugFrames: the step debugger shows a method's frame as
// Class.method, with SELF as its first variable (ADR 0024, 8).
func TestMethodDebugFrames(t *testing.T) {
	c, err := Compile("CLASS Node {\n v Int᛬ next Node᛬\n FUNC sum(k Int) Int {\n  IF SELF.next == NIL { RETURN SELF.v + k }᛬\n  RETURN SELF.v + SELF.next.sum(k)᛬\n }\n}\nn := Node(1᛫ Node(2᛫ NIL))᛬\nprint(n.sum(10))")
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Debug("")
	if err != nil {
		t.Fatal(err)
	}
	deepest := 0
	var seen []string
	for steps := 0; !s.Done() && steps < 40; steps++ {
		s.Step(1)
		frames := s.Frames(80, 8)
		methods := 0
		for _, f := range frames {
			if f.Func == "" {
				continue
			}
			methods++
			if f.Func != "Node.sum" || len(f.Vars) < 2 || f.Vars[0].Name != "SELF" || f.Vars[0].Type != "Node" || f.Vars[0].Value != "Node{…}" || f.Vars[1].Name != "k" {
				t.Fatalf("frame %+v", f)
			}
			seen = append(seen, f.Func)
		}
		deepest = max(deepest, methods)
	}
	if deepest != 2 || len(seen) == 0 {
		t.Errorf("deepest = %d method frames, saw %v", deepest, seen)
	}
	if out := s.Output(); out != "13\n" {
		t.Errorf("output = %q", out)
	}
}
