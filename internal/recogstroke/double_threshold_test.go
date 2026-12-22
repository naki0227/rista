package recogstroke

import "testing"

// TestPairThresholds has a drawing on either side of each threshold of the two
// lines, as TestThresholds has for the others.
func TestPairThresholds(t *testing.T) {
	outer, mark := ringStroke(0, 0, 100), plus(0, 100, 14)
	line := func(r float64) []Stroke { return []Stroke{outer, ringStroke(0, 0, r)} }
	rings := func(r Result) int { return len(r.Rings) }
	starts := func(r Result) int { return len(r.Starts) }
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
	text := letters(90, 90, 10, 5, 3)
	small := func(deg, at float64) []Stroke { // a circle inside with a letter outside it
		c := pointAt(deg, 60)
		return join([]Stroke{ringStroke(c.X, c.Y, 20)}, []Stroke{lineStroke(c.X-2, c.Y-20, c.X+2, c.Y-20), lineStroke(c.X, c.Y-22, c.X, c.Y-18)}, letters(deg, at, 4, 1, 1))
	}
	sources := func(r Result) int { // strokes of the rings
		n := 0
		for _, s := range r.Rings {
			n += len(s.Strokes)
		}
		return n
	}
	leftovers := func(r Result) int { return len(r.Leftovers) }
	onOuter := func(r Result) int { return len(r.Reading.Diagram.Circles[0].Segments) }
	for _, c := range []struct {
		name     string
		a, b     []Stroke
		of       func(Result) int
		inA, inB int
	}{
		{"pairInner", join(line(74.5), mark, text), join(line(73.3), mark, text), rings, 1, 2},
		{"pairOff", join([]Stroke{outer, ringStroke(14.8, 0, 80)}, mark), join([]Stroke{outer, ringStroke(15.2, 0, 80)}, mark), rings, 1, 2},
		{"pairAskew", join([]Stroke{outer, ringStroke(9.8, 0, 80)}, mark), join([]Stroke{outer, ringStroke(10.2, 0, 80)}, mark), issue(DoubtfulRings), 0, 1},
		{"overRing", join(line(96.8), mark), join(line(97.2), mark), issue(ExtraInk), 0, 1},
		// A shaky ring takes a line drawn over it from farther away, but not a
		// whole second line.
		{"a second line of an oval", []Stroke{arcStroke(0, 0, 104, 96, 0, 360), arcStroke(0, 0, 99.3, 91.7, 0, 360), mark[0], mark[1]}, []Stroke{arcStroke(0, 0, 104, 96, 0, 360), arcStroke(0, 0, 99.3, 91.7, 0, 200), mark[0], mark[1]}, issue(ExtraInk), 0, 1},
		// A second stroke beside an open ring that closes it, on its line or not.
		{"mostlyNew", []Stroke{arcStroke(0, 0, 100, 100, 0, 220), arcStroke(0, 0, 94, 94, 110, 320)}, []Stroke{arcStroke(0, 0, 100, 100, 0, 220), arcStroke(0, 0, 94, 94, 114, 320)}, sources, 0, 2},
		{"overRing of such a stroke", []Stroke{arcStroke(0, 0, 100, 100, 0, 260), arcStroke(0, 0, 98, 98, 80, 320)}, []Stroke{arcStroke(0, 0, 100, 100, 0, 260), arcStroke(0, 0, 96, 96, 80, 320)}, sources, 2, 0},
		{"doubtTo beside ᛭ between", join(line(76), plus(0, 88, 14), letters(33, 88, 12, 5, 2)), join(line(76), plus(0, 88, 14), letters(30, 88, 12, 5, 2)), issue(DoubtfulStart), 0, 1},
		{"over both lines", join(line(76), plus(0, 88, 25), letters(35, 88, 12, 5, 2)), join(line(76), plus(0, 88, 23), letters(35, 88, 12, 5, 2)), issue(DoubtfulStart), 0, 1},
		{"between", join(line(76), plus(0, 98, 5)), join(line(76), plus(0, 103, 5)), starts, 1, 0},
		{"crossLarge between", join(line(76), plus(0, 88, 59)), join(line(76), plus(0, 88, 61)), starts, 1, 0},
		// The gaps are measured in the middle of the band, at 93, where 13.2° is 2.15 letters.
		{"splitGap at the middle", join(line(86), mark, letters(90, 93, 10, 5, 3), letters(113.2, 93, 10, 5, 3)), join(line(86), mark, letters(90, 93, 10, 5, 3), letters(114, 93, 10, 5, 3)), onOuter, 1, 2},
		// Outside, 1.15 is counted from the outer line and not from the radius, 89.4.
		{"ownBand outside two lines", join(line(76), mark, letters(180, 114, 6, 0, 1)), join(line(76), mark, letters(180, 116, 6, 0, 1)), leftovers, 0, 1},
		// The band of the circle ends at 85, and that of the inner line, 95, at 80.75.
		{"bandIn inside two lines", join(line(95), mark, letters(180, 86, 6, 0, 1)), join(line(95), mark, letters(180, 84, 6, 0, 1)), leftovers, 0, 1},
		{"a letter of a circle inside", join(line(95), mark, small(180, 82.5)), join(line(95), mark, small(180, 87)), onOuter, 0, 1},
	} {
		for i, in := range [][]Stroke{c.a, c.b} {
			res, _ := Recognize(in) // some have no circle
			everyStrokeOnce(t, in, res)
			if got, want := c.of(res), []int{c.inA, c.inB}[i]; got != want {
				t.Errorf("%s, side %d: %d, want %d: %+v", c.name, i, got, want, res)
			}
		}
	}
}

// TestOpenDoubleRing: a gap of the outer line is not closed by the inner one,
// whole or in two halves.
func TestOpenDoubleRing(t *testing.T) {
	for name, inner := range map[string][]Stroke{
		"whole":  {ringStroke(0, 0, 92)},
		"halves": {arcStroke(0, 0, 92, 92, -80, 95), arcStroke(0, 0, 92, 92, 100, 275)},
	} {
		in := join([]Stroke{arcStroke(0, 0, 100, 100, 12, 352)}, inner, plus(90, 100, 14), word(0, 0, 100, 200, 4, 3))
		res := mustRead(t, in)
		if len(res.Rings) != 1 || len(res.Doubles) != 1 || len(res.Starts) != 1 || len(res.Issues)+len(res.Reading.Doubts) != 0 {
			t.Errorf("%s: %+v", name, res)
			continue
		}
		if d := res.Doubles[0]; d.Outer.Radius < 99 || d.Inner.Radius > 93 {
			t.Errorf("%s: lines %+v", name, d)
		}
	}
}
