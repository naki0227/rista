package spatial

import (
	"math"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// ring places texts on a circle with the start marker at the top, at the
// given clockwise angles in degrees. Children are placed by the caller.
func ring(id string, cx, cy, r float64, texts []string, degrees []float64) Circle {
	c := Circle{ID: id, Center: Point{cx, cy}, Radius: r, Start: Point{cx, cy - r}}
	for i, text := range texts {
		c.Segments = append(c.Segments, Segment{ID: id + "s" + string(rune('1'+i)), At: at(c, degrees[i]), Text: text})
	}
	return c
}

func at(c Circle, degrees float64) Point {
	a := (degrees - 90) * math.Pi / 180
	return Point{c.Center.X + c.Radius*math.Cos(a), c.Center.Y + c.Radius*math.Sin(a)}
}

// inside returns the centre of a child circle at the given clockwise angle,
// at fraction f of the parent's radius from its centre.
func inside(c Circle, degrees, f float64) Point {
	a := (degrees - 90) * math.Pi / 180
	return Point{c.Center.X + f*c.Radius*math.Cos(a), c.Center.Y + f*c.Radius*math.Sin(a)}
}

// nested is a diagram for
//
//	VAR i Int᛬ FOR i < 3 { i = i + 1᛬ IF i == 2 { print(0) } ELSE { print(i) } }᛬ print(i)
func nested() Diagram {
	root := ring("main", 0, 0, 100, []string{"VAR i Int", "FOR i < 3", "print(i)"}, []float64{20, 60, 300})
	loopAt := inside(root, 130, 0.4)
	loop := ring("loop", loopAt.X, loopAt.Y, 30, []string{"i = i + 1", "IF i == 2", "ELSE"}, []float64{30, 120, 240})
	thenAt := inside(loop, 180, 0.45)
	elseAt := inside(loop, 290, 0.45)
	then := ring("then", thenAt.X, thenAt.Y, 7, []string{"print(0)"}, []float64{90})
	els := ring("else", elseAt.X, elseAt.Y, 7, []string{"print(i)"}, []float64{90})
	return Diagram{Circles: []Circle{els, loop, root, then}} // order does not matter
}

const nestedLinear = "VAR i Int᛬FOR i < 3 { i = i + 1᛬ IF i == 2 { print(0) } ELSE { print(i) } }᛬print(i)"

func lowerDiagram(t *testing.T, d Diagram) string {
	t.Helper()
	prog, err := LowerDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	return syntax.Format(prog)
}

func TestNestedMatchesLinear(t *testing.T) {
	want, err := syntax.Parse(nestedLinear)
	if err != nil {
		t.Fatal(err)
	}
	if got := lowerDiagram(t, nested()); got != syntax.Format(want) {
		t.Errorf("lowered:\n%s\nlinear:\n%s", got, syntax.Format(want))
	}
}

func TestNestedInvariance(t *testing.T) {
	want := lowerDiagram(t, nested())
	for name, f := range map[string]func(Point) Point{
		"translate": func(p Point) Point { return Point{p.X + 1e4, p.Y - 3} },
		"scale":     func(p Point) Point { return Point{p.X * 7.5, p.Y * 7.5} },
		"rotate": func(p Point) Point {
			s, c := math.Sincos(-1.1)
			return Point{p.X*c - p.Y*s, p.X*s + p.Y*c}
		},
	} {
		if got := lowerDiagram(t, transformDiagram(nested(), f)); got != want {
			t.Errorf("%s changed the program:\n%s", name, got)
		}
	}
}

func TestPlainChildBlockAndFunc(t *testing.T) {
	root := ring("main", 0, 0, 100, []string{"x := 1", "print(twice(x))"}, []float64{150, 270})
	fAt := inside(root, 80, 0.5)
	body := ring("body", fAt.X, fAt.Y, 25, []string{"RETURN x * 2"}, []float64{90})
	body.Label = "FUNC twice(x Int) Int"
	bAt := inside(root, 210, 0.5)
	blk := ring("blk", bAt.X, bAt.Y, 25, nil, nil) // an empty child circle is an empty block
	got := lowerDiagram(t, Diagram{Circles: []Circle{root, body, blk}})
	want := "FUNC twice(x Int) Int {\n    RETURN x * 2᛬\n}\nx := 1᛬\n{}\nprint(twice(x))᛬\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDiagramErrors(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(d *Diagram)
		want   string
	}{
		{"header without child", func(d *Diagram) { d.Circles = d.Circles[1:] }, "segment loops3: this header needs a child circle"},
		{"two outermost", func(d *Diagram) {
			d.Circles = append(d.Circles, ring("far", 1000, 0, 10, []string{"print(1)"}, []float64{90}))
		}, "exactly one outermost circle, found 2"},
		{"crossing", func(d *Diagram) {
			l := d.Circles[1].Center
			d.Circles[3] = ring("then", l.X+25, l.Y, 10, []string{"print(0)"}, []float64{90})
		}, "touches or crosses"},
		{"touching parent band", func(d *Diagram) {
			l := d.Circles[1]
			d.Circles[1] = ring("loop", l.Center.X, l.Center.Y, 40, []string{"i = i + 1", "IF i == 2", "ELSE"}, []float64{30, 120, 240})
		}, "touches or crosses"},
		{"duplicate circle ID", func(d *Diagram) { d.Circles[3].ID = "loop" }, "duplicate circle ID"},
		{"missing circle ID", func(d *Diagram) { d.Circles[3].ID = "" }, "circle IDs must be"},
		{"segment uses circle ID", func(d *Diagram) { d.Circles[2].Segments[0].ID = "loop" }, "segment loop: duplicate segment or circle ID"},
		{"ELSE without IF", func(d *Diagram) { d.Circles[1].Segments[1].Text = "print(5)" }, "segment loops3: ELSE must come right after an IF"},
		{"bad header", func(d *Diagram) { d.Circles[2].Segments[1].Text = "FOR i <" }, "mains2:1:8: unexpected end of input"},
		{"FUNC header on circumference", func(d *Diagram) { d.Circles[2].Segments[1].Text = "FUNC f()" }, "segment mains2: write a FUNC signature at the centre of a circle"},
		{"label on outermost", func(d *Diagram) { d.Circles[2].Label = "FUNC main()" }, "circle main: the outermost circle has no centre text yet"},
		{"header followed by function circle", func(d *Diagram) { d.Circles[0].Label = "FUNC g()" }, "segment loops3: this header needs a child circle"},
		{"FUNC statement in child", func(d *Diagram) { d.Circles[1].Segments[0].Text = "FUNC f() {}" }, "FUNC is only allowed in the outermost circle"},
		{"child at centre", func(d *Diagram) {
			d.Circles = []Circle{d.Circles[2], ring("loop", 0, 0, 30, []string{"print(1)"}, []float64{90})}
		}, "circle loop: centre is too close to the centre of circle main"},
		{"child too close to a segment", func(d *Diagram) { d.Circles[2].Segments[1].At = at(d.Circles[2], 128.5) }, "circle loop: centre is within 3.0° of segment mains2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := nested()
			tt.mutate(&d)
			_, err := LowerDiagram(d)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestHeaderNeedsChild(t *testing.T) {
	root := ring("main", 0, 0, 100, []string{"x := 1", "IF x > 0"}, []float64{90, 180})
	if _, err := LowerDiagram(Diagram{Circles: []Circle{root}}); err == nil || !strings.Contains(err.Error(), "segment mains2: this header needs a child circle") {
		t.Errorf("error = %v", err)
	}
}

func TestNestingLimit(t *testing.T) {
	var d Diagram
	r := 1e6
	for i := 0; i <= maxNesting; i++ {
		id := "c" + string(rune('A'+i%26)) + string(rune('a'+i/26))
		c := ring(id, float64(i)*r*0.001, 0, r, []string{"print(1)"}, []float64{90})
		d.Circles = append(d.Circles, c)
		r *= 0.7
	}
	if _, err := LowerDiagram(d); err == nil || !strings.Contains(err.Error(), "nested more than 50 deep") {
		t.Errorf("error = %v", err)
	}
}

// plainNest is main{print(1), blk{fn{}}}; tests set labels on it.
func plainNest() Diagram {
	root := ring("main", 0, 0, 100, []string{"print(1)"}, []float64{90})
	bAt := inside(root, 200, 0.45)
	blk := ring("blk", bAt.X, bAt.Y, 30, nil, nil)
	fAt := inside(blk, 90, 0.4)
	fn := ring("fn", fAt.X, fAt.Y, 8, nil, nil)
	return Diagram{Circles: []Circle{root, blk, fn}}
}

func TestLabelErrors(t *testing.T) {
	tests := []struct{ blk, fn, want string }{
		{"", "FUNC f()", "circle fn: a function circle must be directly inside the outermost circle"},
		{"IF TRUE", "", "circle blk: the centre text must be a function signature"},
		{"FUNC f(x)", "", "blk:1:9: unexpected \")\", expected type Int, Float, Bool, String, Heap[T], Set[K], Map[K]V, []T or a STRUCT or CLASS name"},
		{"FUNC f() {}", "", "circle blk: the centre text must be a function signature"},
	}
	for _, tt := range tests {
		d := plainNest()
		d.Circles[1].Label, d.Circles[2].Label = tt.blk, tt.fn
		if _, err := LowerDiagram(d); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("labels %q/%q: error = %v, want %q", tt.blk, tt.fn, err, tt.want)
		}
	}
	d := plainNest()
	d.Circles[1].Label = "FUNC f()"
	if got := lowerDiagram(t, d); got != "print(1)᛬\nFUNC f() {\n    {}\n}\n" {
		t.Errorf("got %q", got)
	}
}

// TestFromProgramRoundTrip lays a tree out with a simple test layout and
// checks that lowering gives back the same program.
func TestFromProgramRoundTrip(t *testing.T) {
	src := `FUNC f(a Int᛫ b Bool) Int { IF b { RETURN a } ELSE IF a > 0 { RETURN 1 } ELSE { {} } RETURN 0 }᛬
VAR i Int᛬ FOR i < 3 { i = i + 1᛬ FOR { BREAK } }᛬ print(f(i᛫ TRUE))`
	prog, err := syntax.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	d := layoutForTest(FromProgram(prog))
	if got, want := lowerDiagram(t, d), syntax.Format(prog); got != want {
		t.Errorf("round trip:\n%s\nwant:\n%s", got, want)
	}
}

// layoutForTest places items evenly; a child circle's radius is a tenth
// of its parent's, and a STRUCT is a rectangle of about that size, which is small enough for the containment margins.
func layoutForTest(tree *Tree) Diagram {
	var d Diagram
	n := 0
	var place func(t *Tree, center Point, r float64)
	place = func(t *Tree, center Point, r float64) {
		n++
		c := Circle{ID: "c" + string(rune('a'+n/26)) + string(rune('a'+n%26)), Label: t.Label, Center: center, Radius: r, Start: Point{center.X, center.Y - r}}
		k := len(t.Items)
		var children []func()
		for i, it := range t.Items {
			deg := float64(i+1) * 360 / float64(k+1)
			if it.Struct != nil { // a rectangle, as web/layout.mjs draws a STRUCT
				d.Rects = append(d.Rects, box(c.ID+"-r"+string(rune('a'+i)), it.Struct.Label, inside(c, deg, 0.55), r*0.15, r*0.1, it.Struct.Fields...))
				continue
			}
			if it.Child != nil {
				child, cc := it.Child, inside(c, deg, 0.55)
				children = append(children, func() { place(child, cc, r*0.1) })
				continue
			}
			c.Segments = append(c.Segments, Segment{ID: c.ID + "-" + string(rune('a'+i)), At: at(c, deg), Text: it.Text})
		}
		d.Circles = append(d.Circles, c)
		for _, f := range children {
			f()
		}
	}
	place(tree, Point{0, 0}, 1e4)
	return d
}
