package recogeval

import (
	"math"
	"sort"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
)

// FuzzGate: the gate never panics, its IDs are sorted and unique, its
// program is what the reading lowers to, and an accepted reading keeps its
// program when any one point is moved anywhere within δ (not only along the
// directions that the gate samples).
func FuzzGate(f *testing.F) {
	f.Add(100.0, 0.01, 30.0, 34.0, 200.0, "print(1)", "print(2)", "print(7)", uint8(0), 1.0, 1.0)
	f.Add(1e-3, 0.05, 3.2, 90.0, 357.0, "x := 1", "print(x)", "print(y)", uint8(3), 2.0, 0.5)
	f.Add(1e6, 0.0, 179.0, 181.0, 270.0, "IF TRUE", "print(1)", "", uint8(5), 0.3, 0.9)
	f.Add(50.0, 0.2, 10.0, 20.0, 30.0, "a := 1", "b := a", "b := 7", uint8(7), 4.0, 0.99)
	f.Fuzz(func(t *testing.T, radius, sigma, a1, a2, a3 float64, t1, t2, alt string, which uint8, dir, frac float64) {
		o := spatial.Point{X: 3, Y: -7}
		d := spatial.Diagram{Circles: []spatial.Circle{{ID: "c", Center: o, Radius: radius, Start: at(o, radius, 0)}}}
		for i, p := range []struct {
			deg  float64
			text string
		}{{a1, t1}, {a2, t2}} {
			d.Circles[0].Segments = append(d.Circles[0].Segments, spatial.Segment{ID: []string{"s1", "s2"}[i], At: at(o, radius, p.deg), Text: p.text})
		}
		// A child circle, a plain block, on the third angle.
		child := at(o, radius/2, a3)
		d.Circles = append(d.Circles, spatial.Circle{ID: "k", Center: child, Radius: radius / 10, Start: at(child, radius/10, 0),
			Segments: []spatial.Segment{{ID: "k1", At: at(child, radius/10, 180), Text: "print(0)"}}})
		r := Reading{Diagram: d, Sigma: sigma, Alternatives: map[string][]string{"s2": {alt}}}
		pk := lexicon.Latin()
		v := Gate(r, pk)
		if !sort.StringsAreSorted(v.IDs) {
			t.Fatalf("IDs not sorted: %v", v.IDs)
		}
		for i := 1; i < len(v.IDs); i++ {
			if v.IDs[i] == v.IDs[i-1] {
				t.Fatalf("duplicate ID: %v", v.IDs)
			}
		}
		text, err := lowerProgram(d, pk)
		if v.Kind == Reject {
			if v.Program != "" {
				t.Fatalf("rejected with a program: %+v", v)
			}
			return
		}
		if err != nil || text != v.Program {
			t.Fatalf("verdict %+v, lowering %q %v", v, text, err)
		}
		if v.Kind != Accept || math.IsNaN(dir) || math.IsInf(dir, 0) || !(frac >= 0 && frac <= 1) {
			return
		}
		m := clone(d)
		c := &m.Circles[int(which)%2]
		delta := frac * sigma * c.Radius
		u := spatial.Point{X: delta * math.Cos(dir), Y: delta * math.Sin(dir)}
		move := func(p *spatial.Point) { p.X += u.X; p.Y += u.Y }
		switch which % 8 / 2 {
		case 0:
			move(&c.Center)
		case 1:
			move(&c.Start)
		case 2:
			c.Radius += delta * math.Copysign(1, math.Cos(dir))
		default:
			move(&c.Segments[0].At)
		}
		if got, err := lowerProgram(m, pk); err != nil || got != v.Program {
			t.Fatalf("accepted, but a move within δ gives %q %v (was %q)", got, err, v.Program)
		}
	})
}
