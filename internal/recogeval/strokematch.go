package recogeval

import (
	"math"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
)

// matchCircles pairs read circles with drawn ones whose centre and radius
// are within 15% of the drawn radius, when that is unique both ways. It
// returns the index of the other one, or -1.
func matchCircles(truth, read []spatial.Circle) (ofTruth, ofRead []int) {
	ofTruth, ofRead = make([]int, len(truth)), make([]int, len(read))
	near := func(t, r spatial.Circle) bool {
		return math.Hypot(t.Center.X-r.Center.X, t.Center.Y-r.Center.Y) <= 0.15*t.Radius && math.Abs(t.Radius-r.Radius) <= 0.15*t.Radius
	}
	only := func(n int, ok func(int) bool) int {
		at := -1
		for i := 0; i < n; i++ {
			if ok(i) {
				if at >= 0 {
					return -1
				}
				at = i
			}
		}
		return at
	}
	for i, t := range truth {
		ofTruth[i] = only(len(read), func(k int) bool { return near(t, read[k]) })
	}
	for k, r := range read {
		ofRead[k] = only(len(truth), func(i int) bool { return near(truth[i], r) })
	}
	for i, k := range ofTruth {
		if k >= 0 && ofRead[k] != i {
			ofTruth[i] = -1
		}
	}
	for k, i := range ofRead {
		if i >= 0 && ofTruth[i] != k {
			ofRead[k] = -1
		}
	}
	return ofTruth, ofRead
}

// parentOf is the smallest circle around circle i, or -1.
func parentOf(cs []spatial.Circle, i int) int {
	p := -1
	for k := range cs {
		if k != i && within(cs[k], cs[i]) && (p < 0 || cs[k].Radius < cs[p].Radius) {
			p = k
		}
	}
	return p
}

// compare adds the layers of one drawing to the row and returns the texts to
// fill in: under each read segment the drawn text that it overlaps most, and
// the label of a circle. An element with nothing true under it gets none.
func (row *StrokeRow) compare(d spatial.Diagram, ink Inked, res recogstroke.Result) map[string]string {
	fill := map[string]string{}
	read := res.Reading.Diagram.Circles
	ofTruth, ofRead := matchCircles(d.Circles, read)
	row.Circles += len(d.Circles)
	row.CirclesRead += len(read)
	row.Leftovers += len(res.Leftovers)
	sources := map[string]recogstroke.Source{}
	for _, s := range res.Segments {
		sources[s.ID] = s
	}
	for i, c := range d.Circles {
		var texts []InkedText
		for _, t := range ink.Texts {
			if t.Circle == i {
				texts = append(texts, t)
			}
		}
		row.Texts += len(texts)
		k := ofTruth[i]
		if k < 0 {
			row.Missed += len(texts)
			if shown(res, ink.Rings[i]) {
				row.CirclesShown++
			}
			continue
		}
		q := read[k]
		row.CirclesMatched++
		if c.Label != "" {
			fill[q.ID] = c.Label
		}
		started := !math.IsNaN(q.Start.X)
		if started {
			row.Starts++
		}
		pt, pr := parentOf(d.Circles, i), parentOf(read, k)
		if pt < 0 && pr < 0 || pt >= 0 && pr >= 0 && ofTruth[pt] == pr {
			row.Parents++
		}
		one := row.compareTexts(c, q, texts, sources, res.Reading, ink, d, fill)
		if started && one && sameOrder(d.Circles, read, i, k, ofRead) {
			row.Orders++
		}
		within := func(a, b spatial.Point) {
			row.Points++
			if math.Hypot(a.X-b.X, a.Y-b.Y) <= res.Reading.Sigma*q.Radius {
				row.SigmaHolds++
			}
		}
		within(c.Center, q.Center)
		within(spatial.Point{X: c.Radius}, spatial.Point{X: q.Radius})
		if started {
			within(c.Start, q.Start)
		}
	}
	return fill
}

// shown says whether one of the strokes is in a leftover.
func shown(res recogstroke.Result, strokes []int) bool {
	for _, l := range res.Leftovers {
		for _, i := range l.Strokes {
			for _, j := range strokes {
				if i == j {
					return true
				}
			}
		}
	}
	return false
}

// compareTexts matches the drawn texts of circle c with the segments of the
// read circle q by the strokes that they share. It says whether each drawn
// text is exactly one segment and the other way.
func (row *StrokeRow) compareTexts(c, q spatial.Circle, texts []InkedText, sources map[string]recogstroke.Source, reading recoggate.Reading, ink Inked, d spatial.Diagram, fill map[string]string) bool {
	doubts, sigma := reading.Doubts, reading.Sigma
	const slack = 0.01 // radians, for the jitter of the first and last stroke
	over := make([][]int, len(texts))
	under := make([][]int, len(q.Segments))
	for k, s := range q.Segments {
		n := make([]int, len(ink.Texts)) // strokes of each text in the segment
		for _, i := range sources[s.ID].Strokes {
			if l, ok := ink.Letters[i]; ok {
				n[l.Text]++
			}
		}
		best := 0
		for i, t := range texts {
			if w := n[t.index]; w > 0 {
				over[i] = append(over[i], k)
				under[k] = append(under[k], i)
				if w > best {
					best = w
					fill[s.ID] = d.Circles[t.Circle].Segments[t.Seg].Text
				}
			}
		}
		if len(under[k]) == 0 {
			row.Spurious++
		}
	}
	missing := func(from, to float64) bool {
		for _, x := range doubts {
			if a := x.At * 2 * math.Pi; x.Kind == Missing && x.ID == q.ID && a >= from && a <= to {
				return true
			}
		}
		return false
	}
	extra := func(id string) bool {
		for _, x := range doubts {
			if x.Kind == Extra && x.ID == id {
				return true
			}
		}
		return false
	}
	one := len(texts) == len(q.Segments)
	for i, t := range texts {
		switch {
		case len(over[i]) == 0:
			row.Missed++
			if missing(t.From-slack, t.To+slack) {
				row.MissedDoubted++
			}
		case len(over[i]) > 1:
			row.Split++
			all := true // every cut inside the text must be doubted
			for _, k := range over[i][1:] {
				all = all && extra(q.Segments[k].ID)
			}
			if all {
				row.SplitDoubted++
			}
		case len(under[over[i][0]]) > 1:
			row.Merged++
			// The boundary before or after this text must be doubted.
			if i > 0 && missing(texts[i-1].To-slack, t.From+slack) || i+1 < len(texts) && missing(t.To-slack, texts[i+1].From+slack) {
				row.MergedDoubted++
			}
		default:
			row.TextsMatched++
			row.anchor(c, q, t, q.Segments[over[i][0]].At, sigma)
			continue
		}
		one = false
	}
	return one
}

// anchor counts whether the anchor of a text that was read as one segment is
// within Sigma of where the text was begun.
func (row *StrokeRow) anchor(c, q spatial.Circle, t InkedText, at spatial.Point, sigma float64) {
	a := math.Atan2(c.Start.Y-c.Center.Y, c.Start.X-c.Center.X) + t.From
	x, y := c.Center.X+c.Radius*math.Cos(a), c.Center.Y+c.Radius*math.Sin(a)
	row.Anchors++
	if math.Hypot(x-at.X, y-at.Y) <= sigma*q.Radius {
		row.AnchorHolds++
	}
}

// sameOrder says whether the child circles come between the same segments,
// when the segments themselves are matched in order.
func sameOrder(truth, read []spatial.Circle, i, k int, ofRead []int) bool {
	order := func(cs []spatial.Circle, at int, name func(int) int) []int {
		var out []int
		var angle []float64
		add := func(what int, a float64) {
			j := len(angle)
			out, angle = append(out, 0), append(angle, 0)
			for ; j > 0 && angle[j-1] > a; j-- {
				out[j], angle[j] = out[j-1], angle[j-1]
			}
			out[j], angle[j] = what, a
		}
		for _, s := range cs[at].Segments {
			add(-1, turnFrom(cs[at], s.At))
		}
		for j := range cs {
			if j != at && parentOf(cs, j) == at {
				add(name(j), turnFrom(cs[at], cs[j].Center))
			}
		}
		return out
	}
	a := order(truth, i, func(j int) int { return j })
	b := order(read, k, func(j int) int {
		if ofRead[j] < 0 {
			return -2
		}
		return ofRead[j]
	})
	if len(a) != len(b) {
		return false
	}
	for j := range a {
		if a[j] != b[j] {
			return false
		}
	}
	return true
}
