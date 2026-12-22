package recoggate

import (
	"math"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
)

func newGate(t *testing.T, r Reading) *gate {
	t.Helper()
	base, err := LowerProgram(r.Diagram, lexicon.Latin())
	if err != nil {
		t.Fatal(err)
	}
	return &gate{r: r, pk: lexicon.Latin(), base: base, flags: map[string]bool{}, why: map[string][]string{}}
}

// TestGateTangentialMove: an anchor whose tangent lies between two of the
// eight axes. A move by δ along an axis turns it too little to come within
// 3° of its neighbour; a move along its tangent does. The single moves try
// the tangent too.
func TestGateTangentialMove(t *testing.T) {
	const sigma = 0.01
	step := sigma * 180 / math.Pi // δ / r in degrees
	gap := 3 + 0.96*step          // cos 22.5° ≈ 0.924 < 0.96 < 1
	d := ring([]string{"print(1)", "print(2)"}, 22.5, 22.5+gap)
	g := newGate(t, Reading{Diagram: d, Sigma: sigma})
	g.single()
	if !g.flags["s1"] || !g.flags["s2"] {
		t.Errorf("single moves flagged %v, want s1 and s2", g.flags)
	}
	// Along the eight axes alone, the anchors seem safe.
	g = newGate(t, Reading{Diagram: d, Sigma: sigma})
	m := Clone(d)
	for i, s := range m.Circles[0].Segments {
		g.moveEach(m, &m.Circles[0].Segments[i].At, sigma*100, axes, "an anchor", s.ID)
	}
	if len(g.flags) != 0 {
		t.Errorf("the axes flagged %v; the case does not need the tangent", g.flags)
	}
}

// TestGateJointMove: two anchors 3° + 1.5 δ/r apart. Moving one of them by
// δ keeps the gap, moving both towards each other does not; the joint moves
// find that.
func TestGateJointMove(t *testing.T) {
	const sigma = 0.01
	d := ring([]string{"print(1)", "print(2)"}, 90, 90+3+1.5*sigma*180/math.Pi)
	g := newGate(t, Reading{Diagram: d, Sigma: sigma})
	g.single()
	if len(g.flags) != 0 {
		t.Fatalf("single moves flagged %v", g.flags)
	}
	g.joint()
	if !g.flags["s1"] && !g.flags["s2"] {
		t.Errorf("joint moves flagged %v", g.flags)
	}
	expect(t, Reading{Diagram: d, Sigma: sigma}, nil, Confirm)
}

// TestGateRadiusMove: an anchor 1.07 δ inside the outer edge of the ±15%
// band. Moving the centre or the anchor by δ keeps it in the band, but a
// radius smaller by δ moves the edge by 1.15 δ: only the radius move finds
// that.
func TestGateRadiusMove(t *testing.T) {
	const sigma = 0.01
	d := ring([]string{"print(1)"}, 90)
	d.Circles[0].Segments[0].At = at(spatial.Point{}, 100*(1+spatial.RadiusTolerance)-1.07*sigma*100, 90)
	g := newGate(t, Reading{Diagram: d, Sigma: sigma})
	g.single()
	if !g.flags["c"] || g.flags["s1"] {
		t.Errorf("single moves flagged %v, want the circle c alone", g.flags)
	}
	expect(t, Reading{Diagram: d, Sigma: sigma}, nil, Confirm)
}

// TestCloneKeepsRects checks that the gate's copies keep the rectangles of
// STRUCTs, and that changing a copy leaves the reading as it was.
func TestCloneKeepsRects(t *testing.T) {
	d := spatial.Diagram{
		Circles: []spatial.Circle{{ID: "c", Radius: 100}},
		Rects: []spatial.Rect{{ID: "r", Label: "STRUCT P",
			Corners: [4]spatial.Point{{X: -30, Y: -20}, {X: 30, Y: -20}, {X: 30, Y: 20}, {X: -30, Y: 20}},
			Fields:  []spatial.Segment{{ID: "f", Text: "a Int"}}}},
	}
	c := Clone(d)
	if len(c.Rects) != 1 || c.Rects[0].Label != "STRUCT P" || len(c.Rects[0].Fields) != 1 {
		t.Fatalf("clone dropped the rectangle: %+v", c.Rects)
	}
	c.Rects[0].Fields[0].Text = "b Int"
	c.Rects[0].Corners[0].X = 0
	if d.Rects[0].Fields[0].Text != "a Int" || d.Rects[0].Corners[0].X != -30 {
		t.Fatal("changing the copy changed the reading")
	}
	if Clone(spatial.Diagram{}).Rects != nil {
		t.Fatal("a drawing without rectangles gained an empty list")
	}
}
