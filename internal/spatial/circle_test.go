package spatial

import (
	"math"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// sample places statements at the given clockwise angles (degrees) from a
// start marker at the top of a circle.
func sample(texts []string, degrees []float64) Circle {
	c := Circle{Center: Point{100, 100}, Radius: 80, Start: Point{100, 20}}
	for i, text := range texts {
		a := (degrees[i] - 90) * math.Pi / 180
		c.Segments = append(c.Segments, Segment{
			ID:   "s" + string(rune('1'+i)),
			At:   Point{100 + 80*math.Cos(a), 100 + 80*math.Sin(a)},
			Text: text,
		})
	}
	return c
}

func transform(c Circle, f func(Point) Point) Circle {
	out := Circle{Center: f(c.Center), Start: f(c.Start)}
	edge := f(Point{c.Center.X + c.Radius, c.Center.Y})
	out.Radius = math.Hypot(edge.X-out.Center.X, edge.Y-out.Center.Y)
	for _, s := range c.Segments {
		s.At = f(s.At)
		out.Segments = append(out.Segments, s)
	}
	return out
}

const linear = "x := 7 - 3᛬VAR big Bool = x > 3᛬print(x)᛬print(big)"

func lowered(t *testing.T, c Circle) string {
	t.Helper()
	prog, err := Lower(c)
	if err != nil {
		t.Fatal(err)
	}
	return syntax.Format(prog)
}

func TestLowerMatchesLinear(t *testing.T) {
	want, err := syntax.Parse(linear)
	if err != nil {
		t.Fatal(err)
	}
	// Segments listed out of order: geometry, not list order, decides.
	c := sample([]string{"print(big)", "x := 7 - 3", "print(x)", "VAR big Bool = x > 3"}, []float64{300, 20, 200, 110})
	if got := lowered(t, c); got != syntax.Format(want) {
		t.Errorf("lowered:\n%s\nlinear:\n%s", got, syntax.Format(want))
	}
}

func TestGeometricInvariance(t *testing.T) {
	base := sample([]string{"x := 7 - 3", "VAR big Bool = x > 3", "print(x)", "print(big)"}, []float64{20, 110, 200, 300})
	want := lowered(t, base)
	transforms := map[string]func(Point) Point{
		"translate": func(p Point) Point { return Point{p.X - 500.25, p.Y + 37} },
		"scale":     func(p Point) Point { return Point{p.X * 0.013, p.Y * 0.013} },
		"rotate": func(p Point) Point {
			s, c := math.Sincos(2.4)
			return Point{3 + p.X*c - p.Y*s, -7 + p.X*s + p.Y*c}
		},
	}
	for name, f := range transforms {
		if got := lowered(t, transform(base, f)); got != want {
			t.Errorf("%s changed the program:\n%s", name, got)
		}
	}
	// A mirror image reads counter-clockwise, so the order must change.
	mirror := transform(base, func(p Point) Point { return Point{200 - p.X, p.Y} })
	if got, err := Lower(mirror); err == nil && syntax.Format(got) == want {
		t.Error("mirrored circle produced the same program")
	}
}

func TestOrderErrors(t *testing.T) {
	ok := func() Circle { return sample([]string{"print(1)", "print(2)"}, []float64{90, 180}) }
	tests := []struct {
		name   string
		mutate func(*Circle)
		want   string
	}{
		{"zero radius", func(c *Circle) { c.Radius = 0 }, "radius positive"},
		{"NaN centre", func(c *Circle) { c.Center.X = math.NaN() }, "finite"},
		{"infinite anchor", func(c *Circle) { c.Segments[0].At.Y = math.Inf(1) }, "segment s1: anchor must be finite"},
		{"start off circle", func(c *Circle) { c.Start = c.Center }, "start marker"},
		{"no segments", func(c *Circle) { c.Segments = nil }, "no statements"},
		{"anchor off circle", func(c *Circle) { c.Segments[1].At = Point{100, 110} }, "segment s2: anchor is not on the circumference"},
		{"duplicate ID", func(c *Circle) { c.Segments[1].ID = "s1" }, "segment s1: duplicate segment or circle ID"},
		{"bad ID", func(c *Circle) { c.Segments[0].ID = "a\"b" }, "segment IDs"},
		{"near start", func(c *Circle) { c.Segments[0].At = sample([]string{""}, []float64{359}).Segments[0].At }, "of the start marker"},
		{"ambiguous pair", func(c *Circle) { c.Segments[1].At = sample([]string{""}, []float64{91.5}).Segments[0].At }, "of segment s1"},
		{"bad statement", func(c *Circle) { c.Segments[1].Text = "print(2" }, "s2:1:8: unexpected end of input"},
		{"two statements", func(c *Circle) { c.Segments[1].Text = "print(2)᛬print(3)" }, "s2:1:10: unexpected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := ok()
			tt.mutate(&c)
			_, err := Lower(c)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Lower error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestBoundaryTolerance(t *testing.T) {
	c := sample([]string{"print(1)", "print(2)"}, []float64{90, 180})
	c.Segments[0].At = Point{100 + 80*(1+RadiusTolerance*0.99), 100}
	if _, err := Lower(c); err != nil {
		t.Errorf("anchor just inside the tolerance rejected: %v", err)
	}
	c.Segments[0].At = Point{100 + 80*(1+RadiusTolerance*1.01), 100}
	if _, err := Lower(c); err == nil {
		t.Error("anchor just outside the tolerance accepted")
	}
}

// TestAngleGapBoundary pins which side of MinAngleGap (3°) is accepted:
// a gap of at least 3° is fine, anything smaller is ambiguous. Exactly 3°
// cannot be represented reliably in floating point, so 3.01° and 2.99° are
// used on either side, for the start marker and for neighbouring anchors.
func TestAngleGapBoundary(t *testing.T) {
	tests := []struct {
		name    string
		degrees []float64
		ok      bool
	}{
		{"after start 3.01°", []float64{3.01, 180}, true},
		{"after start 2.99°", []float64{2.99, 180}, false},
		{"before start 356.99°", []float64{90, 356.99}, true},
		{"before start 357.01°", []float64{90, 357.01}, false},
		{"neighbours 3.01° apart", []float64{90, 93.01}, true},
		{"neighbours 2.99° apart", []float64{90, 92.99}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Lower(sample([]string{"print(1)", "print(2)"}, tt.degrees))
			if (err == nil) != tt.ok {
				t.Errorf("Lower error = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}

// TestHeapSegments: a heap type and its functions reach a circle through
// the linear grammar of each segment (ADR 0015).
func TestHeapSegments(t *testing.T) {
	c := sample([]string{"VAR q Heap[Int]", "push(q᛫ 3)", "print(top(q))"}, []float64{60, 180, 300})
	if got, want := lowered(t, c), "VAR q Heap[Int]᛬\npush(q᛫ 3)᛬\nprint(top(q))᛬\n"; got != want {
		t.Errorf("lowered:\n%q\nwant:\n%q", got, want)
	}
}

// TestSetSegments: a set type and its functions reach a circle through the
// linear grammar of each segment (ADR 0015).
func TestSetSegments(t *testing.T) {
	c := sample([]string{"VAR s Set[String]", "add(s᛫ ᚛a᚜)", "print(atLeast(s᛫ ᚛᚜᛫ ᚛-᚜))"}, []float64{60, 180, 300})
	if got, want := lowered(t, c), "VAR s Set[String]᛬\nadd(s᛫ ᚛a᚜)᛬\nprint(atLeast(s᛫ ᚛᚜᛫ ᚛-᚜))᛬\n"; got != want {
		t.Errorf("lowered:\n%q\nwant:\n%q", got, want)
	}
}
