package recogstroke

import (
	"errors"
	"math"
	"testing"
)

func pointAt(deg, r float64) Point {
	a := (deg - 90) * math.Pi / 180
	return Point{X: r * math.Cos(a), Y: r * math.Sin(a)}
}

// tilted is a straight stroke of the given length through the point at deg
// and r, turned by turn degrees from the radius there.
func tilted(deg, r, length, turn float64) Stroke {
	p, a := pointAt(deg, r), (deg-90+turn)*math.Pi/180
	dx, dy := length/2*math.Cos(a), length/2*math.Sin(a)
	return lineStroke(p.X-dx, p.Y-dy, p.X+dx, p.Y+dy)
}

// TestThresholds has a drawing on either side of each threshold, close to
// it, so that a threshold does not move unnoticed. The ring has the radius
// 100 unless a case draws its own.
func TestThresholds(t *testing.T) {
	ring := []Stroke{ringStroke(0, 0, 100)}
	mark := start(0, 0, 100)
	text := word(0, 0, 100, 90, 4, 3)
	starts := func(r Result) int { return len(r.Starts) }
	rings := func(r Result) int { return len(r.Rings) }
	onRing := func(r Result) int { // strokes of the texts on rings
		n := 0
		for _, s := range r.Segments {
			n += len(s.Strokes)
		}
		return n
	}
	issue := func(k IssueKind) func(Result) int {
		return func(r Result) int {
			n := 0
			for _, i := range r.Issues {
				if i.Kind == k {
					n++
				}
			}
			return n
		}
	}
	cross := func(at, a, b, turn float64) []Stroke { return []Stroke{tilted(0, at, a, 0), tilted(0, at, b, turn)} }
	draw := func(parts ...[]Stroke) []Stroke { return join(parts...) }
	oval := func(e float64) Stroke { return arcStroke(0, 0, 100*(1+e), 100*(1-e), 0, 360) }
	loops := func(gap float64) (out []Stroke) { // in widths, along the ring
		for i := 0.0; i < 2; i++ {
			// The angle that a loop takes up is a little more than its width.
			c := pointAt(90+i*(2*math.Asin(5.0/109)*180/math.Pi+gap*10/100*180/math.Pi), 109)
			out = append(out, ringStroke(c.X, c.Y, 5))
		}
		return out
	}
	bulge := func(at float64) []Stroke { // an open ring with half a loop in the gap
		return []Stroke{arcStroke(0, 0, 100, 100, 10, 350), arcStroke(0, -at, 14, 14, -90, 90)}
	}
	for _, c := range []struct {
		name      string
		a, b      []Stroke
		of        func(Result) int
		inA, inB  int
		noCircleB bool
	}{
		{"maxRMS", draw([]Stroke{oval(0.105)}, mark), draw([]Stroke{oval(0.12)}, mark), rings, 1, 0, true},
		{"maxGap", draw([]Stroke{arcStroke(0, 0, 100, 100, 44, 316)}), draw([]Stroke{arcStroke(0, 0, 100, 100, 46, 314)}), rings, 1, 0, true},
		{"openGap", draw([]Stroke{arcStroke(0, 0, 100, 100, 14, 346)}), draw([]Stroke{arcStroke(0, 0, 100, 100, 16, 344)}), issue(OpenRing), 0, 1, false},
		{"joinReach", draw([]Stroke{arcStroke(0, 0, 100, 100, 0, 134), arcStroke(0, 0, 100, 100, 180, 314)}), draw([]Stroke{arcStroke(0, 0, 100, 100, 0, 130), arcStroke(0, 0, 100, 100, 180, 310)}), rings, 1, 0, true},
		{"pieceOff", bulge(103), bulge(113), func(r Result) int { return len(r.Rings[0].Strokes) }, 2, 1, false},
		{"bandLetter", draw(ring, []Stroke{ringStroke(0, 110, 14)}), draw(ring, []Stroke{ringStroke(0, 110, 16)}), rings, 1, 2, false},
		{"letterSize", draw(ring, []Stroke{ringStroke(0, 50, 9)}), draw(ring, []Stroke{ringStroke(0, 50, 11)}), rings, 1, 2, false},
		{"minArc of a second pass", draw(ring, []Stroke{arcStroke(0, 0, 101, 101, 90, 106)}), draw(ring, []Stroke{arcStroke(0, 0, 101, 101, 90, 104)}), onRing, 0, 1, false},
		{"reach of a second pass", draw(ring, []Stroke{arcStroke(0, 0, 102.8, 102.8, 90, 130)}), draw(ring, []Stroke{arcStroke(0, 0, 103.2, 103.2, 90, 130)}), issue(ExtraInk), 1, 0, false},
		// The fit of an oval is off by 5 at its ends, more than on a round ring.
		{"reach on an oval", draw([]Stroke{oval(0.05), arcStroke(0, 0, 105, 95, 70, 110)}), draw([]Stroke{oval(0.05), arcStroke(0, 0, 112, 101, 70, 110)}), issue(ExtraInk), 1, 0, false},
		{"straight", draw(ring, []Stroke{tilted(0, 100, 14, 90), {{X: 0, Y: -107}, {X: 2.6, Y: -100}, {X: 0, Y: -93}}}), draw(ring, []Stroke{tilted(0, 100, 14, 90), {{X: 0, Y: -107}, {X: 3, Y: -100}, {X: 0, Y: -93}}}), starts, 1, 0, false},
		{"crossRatio", draw(ring, cross(100, 10, 19, 90)), draw(ring, cross(100, 10, 21, 90)), starts, 1, 0, false},
		{"crossMiddle", draw(ring, []Stroke{tilted(0, 100, 14, 90), tilted(0, 104, 14, 0)}), draw(ring, []Stroke{tilted(0, 100, 14, 90), tilted(0, 104.5, 14, 0)}), starts, 1, 0, false},
		{"crossAngle", draw(ring, cross(100, 14, 14, 57)), draw(ring, cross(100, 14, 14, 53)), starts, 1, 0, false},
		{"crossReach", draw(ring, cross(104.7, 14, 14, 90)), draw(ring, cross(105.2, 14, 14, 90)), starts, 1, 0, false},
		{"crossLarge", draw(ring, cross(100, 58, 58, 90)), draw(ring, cross(100, 62, 62, 90)), starts, 1, 0, false},
		{"markClear", draw(ring, mark, []Stroke{tilted(15.8, 100, 10, 0)}), draw(ring, mark, []Stroke{tilted(16.8, 100, 10, 0)}), issue(DoubtfulStart), 1, 0, false},
		{"markInside", draw(ring, mark, []Stroke{tilted(-7.7, 100, 10, 0), tilted(7.7, 100, 10, 0)}), draw(ring, mark, []Stroke{tilted(-7.7, 100, 10, 0), tilted(8.4, 100, 10, 0)}), starts, 0, 1, false},
		{"bandIn", draw(ring, text, []Stroke{tilted(180, 86, 10, 0)}), draw(ring, text, []Stroke{tilted(180, 84, 10, 0)}), onRing, 4, 3, false},
		{"ownBand", draw(ring, text, []Stroke{tilted(180, 114, 10, 0)}), draw(ring, text, []Stroke{tilted(180, 116, 10, 0)}), onRing, 4, 3, false},
		{"bandOut", draw(ring, text, []Stroke{tilted(90, 129, 30, 0)}), draw(ring, text, []Stroke{tilted(90, 131, 30, 0)}), onRing, 4, 3, false},
		{"highGap", draw(ring, text, []Stroke{tilted(90, 122.5, 10, 0)}), draw(ring, text, []Stroke{tilted(90, 123.5, 10, 0)}), onRing, 4, 3, false},
		{"letterLarge", draw(ring, text, []Stroke{tilted(180, 105, 58, 90)}), draw(ring, text, []Stroke{tilted(180, 105, 62, 90)}), onRing, 4, 3, false},
		{"ringSwing", draw([]Stroke{append(ringStroke(0, 0, 100), pointAt(2, 105.2))}), draw([]Stroke{append(ringStroke(0, 0, 100), pointAt(2, 106))}), issue(ExtraInk), 0, 1, false},
		{"swingArc", draw([]Stroke{append(ringStroke(0, 0, 100), pointAt(5.5, 107))}), draw([]Stroke{append(ringStroke(0, 0, 100), pointAt(4.5, 107))}), issue(ExtraInk), 0, 1, false},
		{"groupGap", draw(ring, []Stroke{lineStroke(50, 0, 50, 5), lineStroke(57.8, 0, 57.8, 5)}), draw(ring, []Stroke{lineStroke(50, 0, 50, 5), lineStroke(58.3, 0, 58.3, 5)}), func(r Result) int { return len(r.Leftovers) }, 1, 2, false},
		{"centreNear", draw(ring, []Stroke{lineStroke(9.8, 0, 14, 0)}), draw(ring, []Stroke{lineStroke(10.6, 0, 14, 0)}), func(r Result) int { return len(r.Centres) }, 1, 0, false},
		{"a text around the centre", draw(ring, []Stroke{lineStroke(-15, -12, -15, 12), lineStroke(15, -12, 15, 12)}), draw(ring, []Stroke{lineStroke(39, -12, 39, 12), lineStroke(15, -12, 15, 12)}), func(r Result) int { return len(r.Centres) }, 1, 0, false},
		// The size of a loop is its width, not the diagonal of its box.
		{"splitGap between loops", draw(ring, loops(2.1)), draw(ring, loops(2.3)), func(r Result) int { return len(r.Segments) }, 1, 2, false},
		// A dash is small, but the letter after it is not.
		{"lookAhead", draw(ring, word(0, 0, 100, 90, 4, 2), []Stroke{tilted(102, 108, 3, 90), tilted(110, 108, 10, 0)}), draw(ring, word(0, 0, 100, 90, 4, 2), []Stroke{tilted(102, 108, 3, 90)}), func(r Result) int { return len(r.Segments) }, 1, 2, false},
		{"centreReach", draw(ring, []Stroke{lineStroke(35, 0, 69, 0), lineStroke(-10, 0, 0, 0)}), draw(ring, []Stroke{lineStroke(35, 0, 71, 0), lineStroke(-10, 0, 0, 0)}), func(r Result) int { return len(r.Centres) }, 1, 0, false},
	} {
		for i, in := range [][]Stroke{c.a, c.b} {
			res, err := Recognize(in)
			everyStrokeOnce(t, in, res)
			var e *Error
			if c.noCircleB && i == 1 {
				if !errors.As(err, &e) || e.Kind != NoCircle {
					t.Errorf("%s: %v", c.name, err)
				}
			} else if err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
			if got, want := c.of(res), []int{c.inA, c.inB}[i]; got != want {
				t.Errorf("%s, side %d: %d, want %d: %+v", c.name, i, got, want, res)
			}
		}
	}
}
