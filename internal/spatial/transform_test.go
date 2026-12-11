package spatial

import (
	"math"
	"strconv"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// The meaning of a magic circle does not depend on where it is drawn, how
// large, or how it is turned (specification/spatial-grammar.md); a mirror
// image reads the other way round (docs/adr/0017-spatial-editor.md, 段階 1).

// transform maps every point of c through f. The radius is the distance from
// the new centre to the image of a point on the circle, so f must be a
// similarity. IDs, the centre label and the texts are kept.
func transform(c Circle, f func(Point) Point) Circle {
	out := Circle{ID: c.ID, Label: c.Label, Center: f(c.Center), Start: f(c.Start)}
	edge := f(Point{c.Center.X + c.Radius, c.Center.Y})
	out.Radius = math.Hypot(edge.X-out.Center.X, edge.Y-out.Center.Y)
	for _, s := range c.Segments {
		s.At = f(s.At)
		out.Segments = append(out.Segments, s)
	}
	return out
}

func transformDiagram(d Diagram, f func(Point) Point) Diagram {
	var out Diagram
	for _, c := range d.Circles {
		out.Circles = append(out.Circles, transform(c, f))
	}
	for _, r := range d.Rects {
		t := r
		t.Fields = nil
		for i := range t.Corners {
			t.Corners[i] = f(r.Corners[i])
		}
		for _, s := range r.Fields {
			s.At = f(s.At)
			t.Fields = append(t.Fields, s)
		}
		out.Rects = append(out.Rects, t)
	}
	return out
}

// similarity scales by s, turns clockwise on screen by deg degrees about the
// origin and then moves by (dx, dy).
func similarity(s, deg, dx, dy float64) func(Point) Point {
	sin, cos := math.Sincos(deg * math.Pi / 180)
	return func(p Point) Point {
		return Point{dx + s*(p.X*cos-p.Y*sin), dy + s*(p.X*sin+p.Y*cos)}
	}
}

// invarianceSource has two function circles, one of them with an IF/ELSE
// IF/ELSE chain, and a loop in the outermost circle.
const invarianceSource = `FUNC sign(a Int) Int { IF a > 0 { RETURN 1 } ELSE IF a == 0 { RETURN 0 } ELSE { RETURN -1 } }᛬
FUNC twice(x Int) Int { RETURN x * 2 }᛬
VAR i Int᛬ FOR i < 3 { i = i + 1᛬ IF sign(i - 2) > 0 { print(twice(i)) } ELSE { print(i) } }`

// functionDiagram lays invarianceSource out in pack pk and returns it with
// the program text it must lower to.
func functionDiagram(t *testing.T, pk *lexicon.Pack) (Diagram, string) {
	t.Helper()
	prog, err := syntax.Parse(invarianceSource)
	if err != nil {
		t.Fatal(err)
	}
	d := layoutForTest(FromProgramIn(prog, pk))
	labels := 0
	for _, c := range d.Circles {
		if c.Label != "" {
			labels++
		}
	}
	if labels != 2 {
		t.Fatalf("fixture has %d function circles, want 2", labels)
	}
	return d, syntax.FormatIn(prog, pk)
}

func lowerIn(d Diagram, pk *lexicon.Pack) (string, error) {
	prog, err := LowerDiagramIn(d, pk)
	if err != nil {
		return "", err
	}
	return syntax.FormatIn(prog, pk), nil
}

// TestFunctionCircleInvariance: a diagram with function circles lowers to
// the same text in every scale, turn and position of the table, in each pack.
func TestFunctionCircleInvariance(t *testing.T) {
	scales := []float64{1e-3, 0.013, 7.5, 1e3}
	moves := [][2]float64{{1e5, -1e5}, {-1e5, 1e5}}
	for _, pk := range lexicon.All() {
		d, want := functionDiagram(t, pk)
		if got, err := lowerIn(d, pk); err != nil || got != want {
			t.Fatalf("%s: untransformed diagram: %v\n%s", pk.ID, err, got)
		}
		cases := 0
		for _, s := range scales {
			for deg := 0.0; deg < 360; deg += 37 {
				for _, m := range moves {
					cases++
					got, err := lowerIn(transformDiagram(d, similarity(s, deg, m[0], m[1])), pk)
					if err != nil || got != want {
						t.Errorf("%s: scale %v, turn %v°, move %v: %v\n%s", pk.ID, s, deg, m, err, got)
					}
				}
			}
		}
		if cases != 80 {
			t.Fatalf("table has %d cases, want 80", cases)
		}
	}
}

// TestNestedInvarianceTable runs the nested diagram through the same table.
func TestNestedInvarianceTable(t *testing.T) {
	want := lowerDiagram(t, nested())
	for _, s := range []float64{1e-3, 0.013, 7.5, 1e3} {
		for deg := 0.0; deg < 360; deg += 37 {
			for _, m := range []float64{1e5, -1e5} {
				got, err := lowerIn(transformDiagram(nested(), similarity(s, deg, m, -m)), lexicon.Latin())
				if err != nil || got != want {
					t.Errorf("scale %v, turn %v°, move %v: %v\n%s", s, deg, m, err, got)
				}
			}
		}
	}
}

// TestMirrorChangesMeaning: a mirror image reads counter-clockwise, so it
// either lowers to another program or is refused; it never silently keeps
// the meaning.
func TestMirrorChangesMeaning(t *testing.T) {
	fd, fwant := functionDiagram(t, lexicon.Latin())
	for name, tc := range map[string]struct {
		d    Diagram
		want string
	}{
		"function": {fd, fwant},
		"nested":   {nested(), lowerDiagram(t, nested())},
	} {
		for i, axis := range []float64{0, 30, 90} {
			// Reflect across the line through the origin at angle axis.
			sin, cos := math.Sincos(2 * axis * math.Pi / 180)
			mirror := func(p Point) Point { return Point{p.X*cos + p.Y*sin, p.X*sin - p.Y*cos} }
			got, err := lowerIn(transformDiagram(tc.d, mirror), lexicon.Latin())
			if err == nil && got == tc.want {
				t.Errorf("%s mirror %s: same program", name, strconv.Itoa(i))
			}
		}
	}
}

// TestTransformKeepsLabels guards the helper itself: a transformed function
// circle keeps its ID and its centre text.
func TestTransformKeepsLabels(t *testing.T) {
	c := Circle{ID: "f", Label: "FUNC f()", Center: Point{1, 2}, Radius: 3, Start: Point{1, -1}}
	got := transform(c, similarity(2, 90, 5, 5))
	if got.ID != "f" || got.Label != "FUNC f()" || math.Abs(got.Radius-6) > 1e-12 {
		t.Errorf("transform = %+v", got)
	}
}
