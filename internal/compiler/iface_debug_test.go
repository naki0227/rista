//go:build ristadebug

package compiler

import "testing"

// TestInterfaceDebugFrames: a call on an interface value runs the method
// of the object's class, and the step debugger names the frame after
// that class (Sq.area, Rect.area), with SELF of the class as its first
// variable; a variable of an interface type shows the object's class.
func TestInterfaceDebugFrames(t *testing.T) {
	c, err := Compile("INTERFACE Shape { FUNC area(k Int) Int }\nCLASS Sq {\n s Int᛬\n FUNC area(k Int) Int {\n  RETURN SELF.s * SELF.s * k᛬\n }\n}\nCLASS Rect {\n w Int᛬ h Int᛬\n FUNC area(k Int) Int {\n  RETURN SELF.w * SELF.h * k᛬\n }\n}\nVAR a []Shape = [Sq(2)᛫ Rect(2᛫ 3)]᛬\nVAR s Shape = a[1]᛬\nprint(a[0].area(1) + s.area(1))")
	if err != nil {
		t.Fatal(err)
	}
	d, err := c.Debug("")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	sawVar := false
	for steps := 0; !d.Done() && steps < 40; steps++ {
		d.Step(1)
		for _, f := range d.Frames(80, 8) {
			if f.Func == "" {
				for _, v := range f.Vars {
					if v.Name == "s" && v.Type == "Shape" && v.Value == "Rect{…}" {
						sawVar = true
					}
				}
				continue
			}
			class := map[string]string{"Sq.area": "Sq", "Rect.area": "Rect"}[f.Func]
			if class == "" || len(f.Vars) < 2 || f.Vars[0].Name != "SELF" || f.Vars[0].Type != class || f.Vars[0].Value != class+"{…}" || f.Vars[1].Name != "k" {
				t.Fatalf("frame %+v", f)
			}
			seen[f.Func] = true
		}
	}
	if !seen["Sq.area"] || !seen["Rect.area"] || !sawVar {
		t.Errorf("frames seen %v, interface variable seen %v", seen, sawVar)
	}
	if out := d.Output(); out != "10\n" {
		t.Errorf("output = %q", out)
	}
}
