package spatial

import (
	"strings"
	"testing"
)

// classes draws
//
//	VAR h N᛬ CLASS N { v Int᛬ next N᛬ FUNC get() Int { RETURN SELF.v } }᛬ INTERFACE G { FUNC get() Int }᛬ print(1)
//
// with the class circle cls (its fields at 40° and 100°, the method circle
// m at 220°) and the interface circle ifc in the outermost circle main.
func classes() Diagram {
	root := ring("main", 0, 0, 100, []string{"VAR h N", "print(1)"}, []float64{30, 300})
	cAt := inside(root, 110, 0.45)
	cls := ring("cls", cAt.X, cAt.Y, 30, []string{"v Int", "next N"}, []float64{40, 100})
	cls.Label = "CLASS N"
	mAt := inside(cls, 220, 0.45)
	m := ring("m", mAt.X, mAt.Y, 8, []string{"RETURN SELF.v"}, []float64{90})
	m.Label = "FUNC get() Int"
	iAt := inside(root, 210, 0.45)
	ifc := ring("ifc", iAt.X, iAt.Y, 20, []string{"FUNC get() Int"}, []float64{90})
	ifc.Label = "INTERFACE G"
	return Diagram{Circles: []Circle{root, cls, m, ifc}}
}

const classesLinear = "VAR h N᛬\nCLASS N {\n    v Int᛬\n    next N᛬\n    FUNC get() Int {\n        RETURN SELF.v᛬\n    }\n}\nINTERFACE G {\n    FUNC get() Int᛬\n}\nprint(1)᛬\n"

// TestClassCircleMatchesLinear: the drawing lowers to its linear program; the
// variable before the class circle may have the class as its type.
func TestClassCircleMatchesLinear(t *testing.T) {
	if got := lowerDiagram(t, classes()); got != classesLinear {
		t.Errorf("got:\n%s\nwant:\n%s", got, classesLinear)
	}
}

// child adds a circle of radius r at deg inside the circle with ID parent.
func child(d *Diagram, parent, id, label string, deg, r float64, texts ...string) {
	for _, c := range d.Circles {
		if c.ID == parent {
			p := inside(c, deg, 0.45)
			degrees := make([]float64, len(texts))
			for i := range texts {
				degrees[i] = float64(90 + 60*i)
			}
			n := ring(id, p.X, p.Y, r, texts, degrees)
			n.Label = label
			d.Circles = append(d.Circles, n)
			return
		}
	}
}

func TestClassCircleErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(d *Diagram)
		want string
	}{
		{"field after method", func(d *Diagram) { d.Circles[1].Segments[1].At = at(d.Circles[1], 300) }, "segment clss2: the fields of a CLASS come before its methods"},
		{"plain circle in class", func(d *Diagram) { d.Circles[2].Label = "" }, "circle m: only methods go inside a class circle"},
		{"method label not FUNC", func(d *Diagram) { d.Circles[2].Label = "IF TRUE" }, "circle m: the centre text must be a function signature"},
		{"rect in class", func(d *Diagram) {
			d.Rects = append(d.Rects, box("rec", "STRUCT P", inside(d.Circles[1], 330, 0.5), 4, 3, "a Int"))
		}, "circle rec: only methods go inside a class circle"},
		{"field text with brace", func(d *Diagram) { d.Circles[1].Segments[0].Text = "v Int }᛬ print(2)" }, `segment clss1: a field is one name and its type, such as next Node; got "v Int }᛬ print(2)"`},
		{"field without type", func(d *Diagram) { d.Circles[1].Segments[0].Text = "v" }, `segment clss1: a field is one name and its type, such as next Node; got "v"`},
		{"field is a statement", func(d *Diagram) { d.Circles[1].Segments[1].Text = "print(2)" }, "segment clss2: a field is one name"},
		{"FUNC on class circumference", func(d *Diagram) { d.Circles[1].Segments[1].Text = "FUNC f() Int" }, "segment clss2: a field is one name"},
		{"method with body on class circumference", func(d *Diagram) { d.Circles[1].Segments[1].Text = "FUNC f() Int { RETURN 1 }" }, `segment clss2: a field is one name and its type, such as next Node; got "FUNC f() Int { RETURN 1 }"`},
		{"field and method in one segment", func(d *Diagram) { d.Circles[1].Segments[1].Text = "next N᛬ FUNC f() Int { RETURN 1 }" }, "segment clss2: a field is one name"},
		{"two fields in one segment", func(d *Diagram) { d.Circles[1].Segments[0].Text = "v Int᛬ w Int" }, `segment clss1: a field is one name and its type, such as next Node; got "v Int᛬ w Int"`},
		{"field on two lines", func(d *Diagram) { d.Circles[1].Segments[0].Text = "v Int\nw Int" }, "segment clss1: a field is one name"},
		{"field ending in separator", func(d *Diagram) { d.Circles[1].Segments[0].Text = "v Int᛬" }, `segment clss1: a field is one name and its type, such as next Node; got "v Int᛬"`},
		{"blank field", func(d *Diagram) { d.Circles[1].Segments[0].Text = "   " }, `segment clss1: a field is one name and its type, such as next Node; got "   "`},
		{"empty field", func(d *Diagram) { d.Circles[1].Segments[0].Text = "" }, `segment clss1: a field is one name and its type, such as next Node; got ""`},
		{"class circle in class circle", func(d *Diagram) { d.Circles[2].Label = "CLASS K" }, "circle m: a CLASS circle must be directly inside the outermost circle"},
		{"interface circle in class circle", func(d *Diagram) { d.Circles[2].Label = "INTERFACE K" }, "circle m: an INTERFACE circle must be directly inside the outermost circle"},
		{"duplicate field", func(d *Diagram) { d.Circles[1].Segments[1].Text = "v Bool" }, "duplicate field v"},
		{"method named as field", func(d *Diagram) { d.Circles[2].Label = "FUNC v() Int" }, "circle m: N has a field v; a method cannot have the name of a field"},
		{"duplicate method", func(d *Diagram) { child(d, "cls", "m2", "FUNC get() Int", 300, 6, "RETURN 2") }, "circle m2: duplicate method get in N"},
		{"function circle in method", func(d *Diagram) { child(d, "m", "f", "FUNC f()", 270, 2) }, "circle f: a function circle must be directly inside the outermost circle"},
		{"label with body", func(d *Diagram) { d.Circles[1].Label = "CLASS N { v Int }" }, `cls:1:19: unexpected "{", expected end of segment`},
		{"label without name", func(d *Diagram) {
			d.Circles[1].Label = "CLASS"
			d.Circles[0].Segments[0].Text = "VAR h Int"
		}, `cls:1:7: unexpected "{", expected class name`},
		{"label with more", func(d *Diagram) { d.Circles[1].Label = "CLASS N print" }, "cls:"},
		{"class in a block", func(d *Diagram) {
			child(d, "main", "blk", "", 330, 4)
			d.Circles[3].Label = ""
			d.Circles[3].Segments = []Segment{{ID: "is1", At: at(d.Circles[3], 90), Text: "print(3)"}}
			child(d, "blk", "deep", "CLASS D", 200, 1)
		}, "circle deep: a CLASS circle must be directly inside the outermost circle"},
		{"interface in a method", func(d *Diagram) { child(d, "m", "deep", "INTERFACE D", 270, 2) }, "circle deep: an INTERFACE circle must be directly inside the outermost circle"},
		{"two classes of one name", func(d *Diagram) {
			d.Circles[3].Label = "CLASS N"
			d.Circles[3].Segments[0].Text = "w Int"
		}, "ifc:1:7: CLASS N is already declared"},
		{"interface named as class", func(d *Diagram) { d.Circles[3].Label = "INTERFACE N" }, "ifc:1:11: CLASS N is already declared"},
		{"STRUCT named as class", func(d *Diagram) {
			d.Rects = append(d.Rects, box("rec", "STRUCT N", inside(d.Circles[0], 160, 0.6), 6, 4, "a Int"))
		}, "N is already declared as a CLASS"},
		{"undeclared class", func(d *Diagram) { d.Circles[0].Segments[0].Text = "VAR h M" }, "undefined type M"},
		{"circle in interface", func(d *Diagram) { child(d, "ifc", "body", "", 250, 3, "RETURN 1") }, "circle body: an INTERFACE has no body"},
		{"interface method with body", func(d *Diagram) { d.Circles[3].Segments[0].Text = "FUNC get() Int { RETURN 1 }" }, `segment ifcs1: a segment of an interface circle is one method signature, such as FUNC area() Int; got "FUNC get() Int { RETURN 1 }"`},
		{"two signatures in one segment", func(d *Diagram) { d.Circles[3].Segments[0].Text = "FUNC get() Int᛬ FUNC put(x Int)" }, `segment ifcs1: a segment of an interface circle is one method signature, such as FUNC area() Int; got "FUNC get() Int᛬ FUNC put(x Int)"`},
		{"blank signature", func(d *Diagram) { d.Circles[3].Segments[0].Text = " " }, `segment ifcs1: a segment of an interface circle is one method signature`},
		{"interface segment not a signature", func(d *Diagram) { d.Circles[3].Segments[0].Text = "x Int" }, `segment ifcs1: a segment of an interface circle is one method signature, such as FUNC area() Int; got "x Int"`},
		{"interface label with body", func(d *Diagram) { d.Circles[3].Label = "INTERFACE G {}" }, `ifc:1:16: unexpected "{", expected end of segment`},
		{"segment CLASS", func(d *Diagram) { d.Circles[0].Segments[1].Text = "CLASS Q { a Int }" }, "segment mains2: draw a CLASS as a circle"},
		{"segment INTERFACE", func(d *Diagram) { d.Circles[0].Segments[1].Text = "INTERFACE Q { FUNC f() }" }, "segment mains2: draw an INTERFACE as a circle"},
		{"header before class circle", func(d *Diagram) { d.Circles[0].Segments[0].Text = "IF TRUE" }, "needs a child circle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := classes()
			tc.edit(&d)
			_, err := LowerDiagram(d)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}

// TestClassCircleEmpty: a class circle with nothing on it and an interface
// circle with no method lower as their linear forms with empty bodies do.
func TestClassCircleEmpty(t *testing.T) {
	d := classes()
	d.Circles[1].Segments = nil
	d.Circles = d.Circles[:2]
	d.Circles = append(d.Circles, classes().Circles[3])
	d.Circles[2].Segments = nil
	d.Circles[0].Segments[0].Text = "VAR h N = N()"
	want := "VAR h N = N()᛬\nCLASS N {}\nINTERFACE G {}\nprint(1)᛬\n"
	if got := lowerDiagram(t, d); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
