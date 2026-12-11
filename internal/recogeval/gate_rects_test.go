package recogeval

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// rectRing is one circle of radius 100 holding a STRUCT P rectangle (80
// wide, 40 high, its centre at (0, 30)) with two fields whose anchors are at
// these heights below its top side.
func rectRing(down1, down2 float64) spatial.Diagram {
	o := spatial.Point{}
	r := spatial.Rect{ID: "r", Label: "STRUCT P",
		Corners: [4]spatial.Point{{X: -40, Y: 10}, {X: 40, Y: 10}, {X: 40, Y: 50}, {X: -40, Y: 50}},
		Fields: []spatial.Segment{
			{ID: "f1", At: spatial.Point{X: -34, Y: 10 + down1}, Text: "a Int"},
			{ID: "f2", At: spatial.Point{X: -34, Y: 10 + down2}, Text: "b Int"},
		}}
	return spatial.Diagram{
		Circles: []spatial.Circle{{ID: "c", Center: o, Radius: 100, Start: at(o, 100, 0)}},
		Rects:   []spatial.Rect{r},
	}
}

// TestGateRectFieldGap: two field lines MinFieldGap of the even spacing apart
// plus a little. Moving one field by δ down the rectangle swaps nothing but
// makes the order ambiguous, so the gate asks; with three δ to spare it does
// not.
func TestGateRectFieldGap(t *testing.T) {
	const sigma = 0.01
	minGap := spatial.MinFieldGap * 40 / 2
	delta := sigma * rectRadius(rectRing(0, 0).Rects[0])
	d := rectRing(15, 15+minGap+0.5*delta)
	g := newGate(t, Reading{Diagram: d, Sigma: sigma})
	g.single()
	if !g.flags["f1"] && !g.flags["f2"] {
		t.Errorf("single moves flagged %v, want f1 or f2", g.flags)
	}
	expect(t, Reading{Diagram: d, Sigma: sigma}, nil, Confirm)
	expect(t, Reading{Diagram: rectRing(15, 15+minGap+3*delta), Sigma: sigma}, nil, Accept)
}

// TestGateRectCorner: a corner moved by δ bends the rectangle past
// RectAngleTolerance only when the rectangle is already nearly bent.
func TestGateRectCorner(t *testing.T) {
	expect(t, Reading{Diagram: rectRing(10, 30), Sigma: 0.01}, nil, Accept)
	bent := func(dx float64) spatial.Diagram {
		d := rectRing(10, 30)
		// A large circle, so that only the angle limits the bend.
		d.Circles[0].Radius, d.Circles[0].Start = 300, at(spatial.Point{}, 300, 0)
		r := &d.Rects[0]
		for k := range r.Corners {
			r.Corners[k].Y += 100
		}
		for k := range r.Fields {
			r.Fields[k].At.Y += 100
		}
		r.Corners[2].X += dx
		return d
	}
	// The largest push of one corner outwards that still reads, to 0.01.
	lo, hi := 0.0, 40.0
	for hi-lo > 0.01 {
		if _, err := spatial.LowerDiagramIn(bent((lo+hi)/2), lexicon.Latin()); err == nil {
			lo = (lo + hi) / 2
		} else {
			hi = (lo + hi) / 2
		}
	}
	if _, err := spatial.LowerDiagramIn(bent(hi), lexicon.Latin()); err == nil || !strings.Contains(err.Error(), "rectangle") {
		t.Fatalf("the boundary is not the rectangle's angle: %v", err)
	}
	if lo == 0 || lo > 39 {
		t.Fatalf("no bend boundary found: %v", lo)
	}
	expect(t, Reading{Diagram: bent(lo - 0.05), Sigma: 0.01}, nil, Confirm, "r")
	expect(t, Reading{Diagram: bent(lo / 2), Sigma: 0.01}, nil, Accept)
}

// TestGateRecordsLaidOut: the page's layout of a program with STRUCTs passes
// the gate at a small honest uncertainty, in every pack, and every element of
// a rectangle is counted.
func TestGateRecordsLaidOut(t *testing.T) {
	src := `STRUCT Edge { to Int᛬ cost Int }᛬ STRUCT P { e Edge᛬ ok Bool }᛬
VAR h Heap[Edge]᛬ push(h᛫ Edge(1᛫ 2))᛬ p := P(top(h)᛫ TRUE)᛬ IF p.ok { print(p.e.cost) }`
	for _, pk := range lexicon.All() {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(spatial.FromProgramIn(prog, pk))
		n := countPoints(spatial.Diagram{Circles: d.Circles})
		if got := countPoints(d); got != n+2*4+2+2 {
			t.Errorf("%s: %d points, want %d", pk.ID, got, n+12)
		}
		for _, sigma := range []float64{0, 0.005} {
			expect(t, Reading{Diagram: d, Sigma: sigma}, pk, Accept)
		}
	}
}

// TestGateWideRect measures a review question: δ is relative to the circle
// around a rectangle, so a rectangle much wider than high shakes its fields
// by more than its line gap sooner. In the page's layout (lines 18 apart,
// radius about 300 here) the gate accepts at Sigma 0.01 (δ ≈ 3) and asks at
// 0.05 (δ ≈ 15): it errs on the side of asking, never of a silent error.
func TestGateWideRect(t *testing.T) {
	src := `STRUCT P { e Int᛬ ok Bool᛬ aVeryLongFieldNameThatMakesTheRectangleMuchWiderThanItsLabel Int }᛬ p := P(1᛫ TRUE᛫ 7)᛬ IF p.ok { print(p.e) }`
	for _, pk := range lexicon.All() {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(spatial.FromProgramIn(prog, pk))
		if r := rectRadius(d.Rects[0]); r < 10*boxLine {
			t.Fatalf("%s: radius %v; the rectangle is not wide", pk.ID, r)
		}
		expect(t, Reading{Diagram: d, Sigma: 0.01}, pk, Accept)
		if v := Gate(Reading{Diagram: d, Sigma: 0.05}, pk); v.Kind != Confirm {
			t.Errorf("%s: Sigma 0.05 gives %v, want confirm", pk.ID, v.Kind)
		}
	}
}
