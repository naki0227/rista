package recogstroke

import (
	"math"
	"sort"

	"github.com/naki0227/rista/internal/spatial"
)

// Thresholds of the rings (試案). An ellipse with axes 1±e has an rms of
// about 0.71e, so maxRMS passes an axis ratio up to about 1.25 and refuses a
// square, whose rms is 0.11.
const (
	maxRMS     = 0.08
	maxGap     = math.Pi / 2       // the largest gap of a ring
	closedGap  = 2 * math.Pi / 180 // no more strokes are looked for below it
	openGap    = 30 * math.Pi / 180
	minArc     = 15 * math.Pi / 180 // the shortest piece of a ring
	joinReach  = 0.8                // between the ends of two pieces, of the radius
	pieceOff   = 0.2                // the farthest point of a piece from the ring, of the radius
	letterSize = 0.1                // a loop without ᛭ this small in another circle is a letter,
	bandLetter = 0.15               // and so is one this small on its ring
)

// ring is a circle of the drawing.
type ring struct {
	fit
	strokes []int
	start   *cross
	starts  int
}

// findRings groups the strokes that go around a circle, the longest first.
// It returns false when that takes more than maxWork.
func (r *reader) findRings() bool {
	var pieces []int // strokes curved enough to be a part of a ring
	for i := range r.shapes {
		f, ok := fitCircle(r.shapes, []int{i})
		if !ok || f.rms > maxRMS {
			continue
		}
		f.measure(r.shapes, []int{i})
		if f.cover >= minArc {
			pieces = append(pieces, i)
		}
	}
	sort.SliceStable(pieces, func(a, b int) bool { return r.shapes[pieces[a]].length > r.shapes[pieces[b]].length })
	for _, seed := range pieces {
		if r.taken[seed] {
			continue
		}
		g := r.grow(seed, pieces)
		if r.work > maxWork {
			return false
		}
		if g == nil || g.gap > maxGap {
			continue
		}
		for _, i := range g.strokes {
			r.taken[i] = true
		}
		r.retraced(g, pieces)
		sort.Ints(g.strokes)
		r.rings = append(r.rings, g)
	}
	sort.SliceStable(r.rings, func(i, j int) bool { return r.rings[i].r > r.rings[j].r })
	r.crosses = r.findCrosses()
	r.dropLetters()
	return r.work <= maxWork
}

// grow adds to seed the pieces that continue it, each time the one that
// makes the best circle, while the whole stays one.
func (r *reader) grow(seed int, pieces []int) *ring {
	g := &ring{strokes: []int{seed}}
	var ok bool
	if g.fit, ok = fitCircle(r.shapes, g.strokes); !ok {
		return nil
	}
	g.measure(r.shapes, g.strokes)
	for g.gap > closedGap {
		var best fit
		var idx []int
		for _, i := range pieces {
			r.work++
			if r.taken[i] || contains(g.strokes, i) || r.endGap(g.strokes, i) > joinReach*g.r {
				continue
			}
			with := append(append([]int(nil), g.strokes...), i)
			if r.work += 3 * samples * len(with); r.work > maxWork {
				return nil
			}
			f, ok := fitCircle(r.shapes, with)
			if !ok || f.rms > maxRMS || idx != nil && f.rms >= best.rms || r.off(&f, i) > pieceOff {
				continue
			}
			f.measure(r.shapes, with)
			// A piece beside the ring or over it is not a continuation.
			if f.cover >= g.cover+minArc/2 {
				best, idx = f, with
			}
		}
		if idx == nil {
			break
		}
		g.fit, g.strokes = best, idx
	}
	return g
}

// off is the farthest that stroke i gets from the circle, of its radius. A
// letter is too short to spoil the fit of a long arc, but is off by itself.
func (r *reader) off(f *fit, i int) float64 {
	m := 0.0
	for _, p := range r.shapes[i].pts {
		m = math.Max(m, math.Abs(dist(p, f.c)-f.r)/f.r)
	}
	return m
}

func contains(xs []int, x int) bool {
	for _, y := range xs {
		if x == y {
			return true
		}
	}
	return false
}

// endGap is the smallest distance between an end of stroke i and one of g.
func (r *reader) endGap(g []int, i int) float64 {
	m := math.Inf(1)
	p := r.shapes[i].pts
	for _, j := range g {
		r.work++
		q := r.shapes[j].pts
		for _, a := range [2]spatial.Point{p[0], p[len(p)-1]} {
			m = math.Min(m, math.Min(dist(a, q[0]), dist(a, q[len(q)-1])))
		}
	}
	return m
}

// retraced adds the pieces drawn over the ring a second time.
func (r *reader) retraced(g *ring, pieces []int) {
	reach := math.Max(0.03, 3*g.rms)
	for _, i := range pieces {
		if r.taken[i] || r.shapes[i].length < minArc*g.r {
			continue
		}
		r.work += samples
		if r.off(&g.fit, i) <= reach {
			r.taken[i] = true
			g.strokes = append(g.strokes, i)
		}
	}
}

// dropLetters gives back the strokes of loops that are letters (o, 0): small
// ones beside the ring of a larger circle and very small ones inside it. A
// loop with a start marker of its own is a circle wherever it is; if the
// grammar allows none there, the gate refuses it.
func (r *reader) dropLetters() {
	var kept []*ring
	for _, g := range r.rings {
		letter := false
		for _, big := range kept {
			d := dist(g.c, big.c) / big.r
			onBand := d >= bandIn && d <= bandOut && g.r < bandLetter*big.r
			inside := d < bandOut && g.r < letterSize*big.r
			letter = letter || onBand || inside
		}
		if !letter || r.hasCross(g) {
			kept = append(kept, g)
			continue
		}
		for _, i := range g.strokes {
			r.taken[i] = false
		}
	}
	r.rings = kept
}
