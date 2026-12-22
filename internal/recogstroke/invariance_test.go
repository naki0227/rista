package recogstroke

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
)

// moved turns, scales and moves every point.
func moved(in []Stroke, deg, scale, dx, dy float64) ([]Stroke, func(spatial.Point) spatial.Point) {
	s, c := math.Sincos(deg * math.Pi / 180)
	f := func(p spatial.Point) spatial.Point {
		return spatial.Point{X: scale*(c*p.X-s*p.Y) + dx, Y: scale*(s*p.X+c*p.Y) + dy}
	}
	out := make([]Stroke, len(in))
	for i, st := range in {
		for _, p := range st {
			q := f(spatial.Point{X: p.X, Y: p.Y})
			out[i] = append(out[i], Point{X: q.X, Y: q.Y, T: p.T})
		}
	}
	return out, f
}

// rich has every kind of element: circles, texts, a doubted gap, a text at
// a centre, a stain and a ring without a start marker.
func rich() []Stroke {
	return join(nested(), []Stroke{lineStroke(-50, 3, -56, 0)}, word(0, 0, 100, 150, 4, 3), word(0, 0, 100, 158+1.8*0.1*180/math.Pi, 4, 3),
		[]Stroke{ringStroke(0, -45, 25), lineStroke(-2, -48, -2, -42), lineStroke(2, -48, 2, -42)})
}

// sameReading compares two readings whose drawings differ by f and scale.
// The mirror is not tried: it changes the program (spatial-grammar.md).
func sameReading(t *testing.T, what string, a, b Result, f func(spatial.Point) spatial.Point, scale float64) {
	t.Helper()
	ids := func(r Result) (out []string, strokes [][]int) {
		for _, ss := range [][]Source{r.Rings, r.Starts, r.Segments, r.Centres} {
			for _, s := range ss {
				out, strokes = append(out, s.ID), append(strokes, s.Strokes)
			}
		}
		for _, l := range r.Leftovers {
			out, strokes = append(out, l.Circle), append(strokes, l.Strokes)
		}
		return out, strokes
	}
	ia, sa := ids(a)
	ib, sb := ids(b)
	if !reflect.DeepEqual(ia, ib) || !reflect.DeepEqual(sa, sb) || !reflect.DeepEqual(a.Issues, b.Issues) {
		t.Fatalf("%s: %v %v %v, want %v %v %v", what, ib, sb, b.Issues, ia, sa, a.Issues)
	}
	eps := 1e-6 * scale * 100
	ca, cb := a.Reading.Diagram.Circles, b.Reading.Diagram.Circles
	for i := range ca {
		if !near(f(ca[i].Center), cb[i].Center, eps) || math.Abs(ca[i].Radius*scale-cb[i].Radius) > eps {
			t.Errorf("%s: circle %+v, want %+v", what, cb[i], ca[i])
		}
		if math.IsNaN(ca[i].Start.X) != math.IsNaN(cb[i].Start.X) || !math.IsNaN(ca[i].Start.X) && !near(f(ca[i].Start), cb[i].Start, eps) {
			t.Errorf("%s: start %v, want %v", what, cb[i].Start, f(ca[i].Start))
		}
		for k := range ca[i].Segments {
			if !near(f(ca[i].Segments[k].At), cb[i].Segments[k].At, eps) {
				t.Errorf("%s: anchor of %s", what, ca[i].Segments[k].ID)
			}
		}
	}
	da, db := a.Reading.Doubts, b.Reading.Doubts
	if len(da) != len(db) || math.Abs(a.Reading.Sigma-b.Reading.Sigma) > 1e-6 {
		t.Fatalf("%s: doubts %v, want %v", what, db, da)
	}
	for i := range da {
		if da[i].Kind != db[i].Kind || da[i].ID != db[i].ID || math.Abs(da[i].At-db[i].At) > 1e-6 {
			t.Errorf("%s: doubt %v, want %v", what, db[i], da[i])
		}
	}
}

func TestInvariance(t *testing.T) {
	in := rich()
	base := mustRead(t, in)
	if len(base.Rings) != 3 || len(base.Starts) != 2 || len(base.Centres) != 1 || len(base.Leftovers) != 1 || len(base.Reading.Doubts) != 2 || len(base.Issues) != 1 {
		t.Fatalf("the drawing lost its variety: %+v", base)
	}
	for _, c := range []struct{ deg, scale, dx, dy float64 }{
		{37, 1, 0, 0}, {90, 1, 0, 0}, {179.5, 1, 0, 0}, {301, 1, 0, 0},
		{0, 1e-3, 0, 0}, {0, 4e4, 0, 0}, {0, 1, 5000, -7000}, {123, 0.37, -800, 90},
	} {
		moved, f := moved(in, c.deg, c.scale, c.dx, c.dy)
		sameReading(t, "", base, mustRead(t, moved), f, c.scale)
	}
	if again := mustRead(t, in); !reflect.DeepEqual(again.Segments, base.Segments) || !reflect.DeepEqual(again.Reading.Doubts, base.Reading.Doubts) {
		t.Error("two readings of the same strokes differ")
	}
	// The direction of a stroke says nothing.
	back := make([]Stroke, len(in))
	for i, s := range in {
		for k := range s {
			back[i] = append(back[i], s[len(s)-1-k])
		}
	}
	sameReading(t, "backwards", base, mustRead(t, back), func(p spatial.Point) spatial.Point { return p }, 1)
}

// renamed replaces the strokes by their names, in ascending order.
func renamed(strokes, name []int) {
	for i, k := range strokes {
		strokes[i] = name[k]
	}
	sort.Ints(strokes)
}
