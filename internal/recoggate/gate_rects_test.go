package recoggate

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
)

// TestGateRectFieldGap: two field lines MinFieldGap of the even spacing apart
// plus a little. Moving one field by δ down the rectangle swaps nothing but
// makes the order ambiguous, so the gate asks; with three δ to spare it does
// not.
func TestGateRectFieldGap(t *testing.T) {
	const sigma = 0.01
	minGap := spatial.MinFieldGap * 40 / 2
	delta := sigma * RectRadius(rectRing(0, 0).Rects[0])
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

// TestGateRectAlternatives: another reading of a field that is still a valid
// program (a different type that the program does not use) makes the gate ask
// about that field.
func TestGateRectAlternatives(t *testing.T) {
	d := rectRing(10, 30)
	r := Reading{Diagram: d, Alternatives: map[string][]string{"f2": {"b Bool"}}}
	expect(t, r, nil, Confirm, "f2")
	r.Alternatives = map[string][]string{"nope": {"x"}}
	expect(t, r, nil, Reject)
}
