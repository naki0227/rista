package recogstroke

import (
	"math"

	"github.com/naki0227/rista/internal/spatial"
)

// Thresholds of the start marker (試案). ᛭ is read as two straight strokes
// that cross near their middles, on the drawn ring; a + in a text beside the
// ring crosses half a letter or more away from it.
const (
	straight    = 0.2  // the farthest point from the chord, of the chord
	crossRatio  = 2    // between the lengths of the two strokes
	crossMiddle = 0.2  // the crossing is this far from either end, of the length
	crossAngle  = 0.57 // the largest cosine: 55° to 125°
	crossReach  = 0.35 // from the crossing to the ring, of the mean length
	crossLarge  = 0.6  // the mean length, of the radius
	// A letter like X that touches the ring looks the same, but has the rest
	// of its text beside it. A cross with another stroke within markClear of
	// its size is doubted; with one within markInside on both sides it is
	// inside a word, and not taken as ᛭.
	markClear  = 1.5
	markInside = 0.5
	// maxCrosses bounds the memory for the crosses on rings.
	maxCrosses = 4096
)

// cross is two strokes that cross like ᛭.
type cross struct {
	a, b int
	at   spatial.Point
	size float64
}

// findCrosses looks at every pair of straight strokes outside the rings, and
// keeps those on a ring or between two lines that may be one circle. It
// returns false when there are too many.
func (r *reader) findCrosses() bool {
	var lines []int
	for i := range r.shapes {
		if !r.taken[i] && r.shapes[i].isStraight() {
			lines = append(lines, i)
		}
	}
	for k, i := range lines {
		for _, j := range lines[k+1:] {
			r.work++
			c, ok := r.crossing(i, j)
			if !ok || !r.onAny(&c) {
				continue
			}
			if r.crosses = append(r.crosses, c); len(r.crosses) > maxCrosses {
				return false
			}
		}
		if r.work > maxWork {
			return false
		}
	}
	return true
}

func (r *reader) onAny(x *cross) bool {
	for _, g := range r.rings {
		if _, ok := r.near(g, x); ok || g.mates != nil && g.mates.between(x) {
			return true
		}
		if r.work > maxWork {
			break
		}
	}
	return false
}

func (s *shape) isStraight() bool {
	if len(s.pts) < 2 {
		return false
	}
	a, b := s.pts[0], s.pts[len(s.pts)-1]
	n := dist(a, b)
	if n == 0 || s.length > (1+2*straight)*n {
		return false
	}
	for _, p := range s.pts {
		if math.Abs((b.X-a.X)*(p.Y-a.Y)-(b.Y-a.Y)*(p.X-a.X)) > straight*n*n {
			return false
		}
	}
	return true
}

func (r *reader) crossing(i, j int) (cross, bool) {
	s, t := &r.shapes[i], &r.shapes[j]
	if s.lo.X > t.hi.X || t.lo.X > s.hi.X || s.lo.Y > t.hi.Y || t.lo.Y > s.hi.Y {
		return cross{}, false
	}
	a, b := s.pts[0], s.pts[len(s.pts)-1]
	c, d := t.pts[0], t.pts[len(t.pts)-1]
	ux, uy, vx, vy := b.X-a.X, b.Y-a.Y, d.X-c.X, d.Y-c.Y
	m, n := math.Hypot(ux, uy), math.Hypot(vx, vy)
	if m > crossRatio*n || n > crossRatio*m || math.Abs(ux*vx+uy*vy) > crossAngle*m*n {
		return cross{}, false
	}
	det := ux*vy - uy*vx // not 0: the angle is wide
	p := ((c.X-a.X)*vy - (c.Y-a.Y)*vx) / det
	q := ((c.X-a.X)*uy - (c.Y-a.Y)*ux) / det
	mid := func(f float64) bool { return f >= crossMiddle && f <= 1-crossMiddle }
	if !mid(p) || !mid(q) {
		return cross{}, false
	}
	return cross{i, j, spatial.Point{X: a.X + p*ux, Y: a.Y + p*uy}, (m + n) / 2}, true
}

// away is the distance of p from the drawn ring: from its strokes, or from
// the fitted circle where the strokes leave a gap.
func (r *reader) away(g *ring, p spatial.Point) float64 {
	m := math.Inf(1)
	if !g.covers(angleOf(g.c, p)) {
		m = math.Abs(dist(p, g.c) - g.r)
	}
	for _, i := range g.strokes {
		q := r.shapes[i].pts
		for k := 1; k < len(q); k++ {
			m = math.Min(m, toLine(p, q[k-1], q[k]))
		}
	}
	return m
}

// toLine is the distance from p to the line between a and b.
func toLine(p, a, b spatial.Point) float64 {
	dx, dy := b.X-a.X, b.Y-a.Y
	n := dx*dx + dy*dy
	if n == 0 {
		return dist(p, a)
	}
	f := math.Max(0, math.Min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/n))
	return dist(p, spatial.Point{X: a.X + f*dx, Y: a.Y + f*dy})
}

// near says whether x can be the start marker of g, and how far off it is.
func (r *reader) near(g *ring, x *cross) (float64, bool) {
	if g.pair != nil {
		a, okA := r.near(g.pair.outer, x)
		b, okB := r.near(g.pair.inner, x)
		if okA && (!okB || a <= b) {
			return a, true
		}
		return b, okB
	}
	// The cheap bound first: a crossing this far off the circle is not on it.
	r.work++
	if x.size > crossLarge*g.r || math.Abs(dist(x.at, g.c)-g.r) > crossReach*x.size+0.5*g.r {
		return 0, false
	}
	r.work += samples * len(g.strokes)
	d := r.away(g, x.at) / x.size
	return d, d <= crossReach
}

// hasCross says whether there is a cross on g, or on the second line that it may
// have, or between them.
func (r *reader) hasCross(g *ring) bool {
	at := g
	if g.mates != nil {
		at = &ring{pair: g.mates}
	}
	for i := range r.crosses {
		if r.work > maxWork {
			return false
		}
		if _, ok := r.near(at, &r.crosses[i]); ok || at.pair != nil && at.pair.between(&r.crosses[i]) {
			return true
		}
	}
	return false
}

// findStarts gives each cross to the ring it is nearest to. A ring with one
// has its start marker; with more, none is chosen: that is for a person. Nor
// is one inside a word.
// It returns false when that takes more than maxWork.
func (r *reader) findStarts() bool {
	for i := range r.crosses {
		x := &r.crosses[i]
		if r.taken[x.a] || r.taken[x.b] {
			continue
		}
		best := r.nearest(x)
		if best != nil && best.pair != nil {
			best.pair.marks = append(best.pair.marks, mark{x, true})
		} else if best != nil {
			best.starts++
			best.start = x
		} else if g := r.around(x); g != nil {
			g.pair.marks = append(g.pair.marks, mark{x, g.pair.over(x)})
		}
		if r.work > maxWork {
			return false
		}
	}
	for _, g := range r.rings {
		if g.pair != nil {
			r.choose(g)
		}
	}
	for _, g := range r.rings {
		if g.starts != 1 {
			g.start = nil
			continue
		}
		r.taken[g.start.a], r.taken[g.start.b] = true, true
	}
	// After all of them are taken, so that the marker of one ring is not a
	// letter beside that of another, whichever comes first.
	var letters []*ring
	for _, g := range r.rings {
		if g.start == nil || g.pair != nil {
			continue
		}
		before, after := r.beside(g, g.start)
		if g.startNear = math.Min(before, after) <= markClear; math.Max(before, after) <= markInside {
			letters = append(letters, g)
		}
	}
	for _, g := range letters {
		r.taken[g.start.a], r.taken[g.start.b] = false, false
		g.start = nil
	}
	return r.work <= maxWork
}

// nearest is the ring that x is on, or nil.
func (r *reader) nearest(x *cross) *ring {
	var best *ring
	least := math.Inf(1)
	for _, g := range r.rings {
		if r.work > maxWork {
			break
		}
		if d, ok := r.near(g, x); ok && d < least {
			best, least = g, d
		}
	}
	return best
}

// beside is the distance from x to the nearest stroke that could be of a text
// on g, on either side of it along the ring, of the size of x. Above
// markClear it is only known to be more than that.
func (r *reader) beside(g *ring, x *cross) (before, after float64) {
	at, reach := angleOf(g.c, x.at), markClear*x.size
	before, after = math.Inf(1), math.Inf(1)
	for i := range r.shapes {
		if r.work > maxWork {
			break
		}
		if q := g.level(r.shapes[i].mid); r.taken[i] || i == x.a || i == x.b || q < bandIn || q > bandOut {
			continue
		}
		d := math.Min(r.apart(i, x.a, reach), r.apart(i, x.b, reach)) / x.size
		if turn(at, angleOf(g.c, r.shapes[i].mid)) < 0 {
			before = math.Min(before, d)
		} else {
			after = math.Min(after, d)
		}
	}
	return before, after
}
