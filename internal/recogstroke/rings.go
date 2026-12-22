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
	mostlyNew  = 0.5                // of the turn of a piece that continues a ring
	joinReach  = 0.8                // between the ends of two pieces, of the radius
	pieceOff   = 0.2                // the farthest point of a piece from the ring, of the radius
	letterSize = 0.1                // a loop without ᛭ this small in another circle is a letter,
	bandLetter = 0.15               // and so is one this small on its ring
	swingArc   = 5 * math.Pi / 180  // a stroke of the ring that changes its distance
	ringSwing  = 0.055              // by more than this within swingArc has more than the ring
	overRing   = 0.03               // a line this near to the ring is drawn over it, of the radius
	sameRadius = 1e-6               // radii closer than this are equal
)

// ring is a circle of the drawing.
type ring struct {
	fit
	strokes []int
	start   *cross
	starts  int
	// startNear says that a letter is beside the start marker, which may be a
	// letter itself.
	startNear bool
	// extra are the angles where a stroke of the ring has more than the ring:
	// it leaves it, or goes over it a second time.
	extra []float64
	// pair has the two lines of a circle that is drawn with two (double.go).
	// mates says of such a line, before that is decided, which two they are.
	pair, mates *pair
	rivals      int      // rings that it could be paired with
	on          []*cross // the crosses on it, once it has mates
	dropped     bool     // it is a letter
}

// findRings groups the strokes that go around a circle, the longest first.
// It returns false when that takes more than maxWork.
func (r *reader) findRings() bool {
	var pieces []int // strokes curved enough to be a part of a ring
	r.own = make([]fit, len(r.shapes))
	for i := range r.shapes {
		f, ok := fitCircle(r.shapes, []int{i})
		if !ok || f.rms > maxRMS {
			continue
		}
		f.measure(r.shapes, []int{i})
		if f.cover >= minArc {
			pieces = append(pieces, i)
			r.own[i] = f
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
		for _, i := range g.strokes {
			if a, d := r.swing(g, i); d > ringSwing {
				g.extra = append(g.extra, a)
			}
		}
		r.retraced(g, pieces)
		sort.Ints(g.strokes)
		r.rings = append(r.rings, g)
	}
	r.sortRings()
	r.pairUp()
	if !r.findCrosses() {
		return false
	}
	r.dropLetters()
	r.mergePairs()
	return r.work <= maxWork
}

// sortRings puts the largest first. Radii that only rounding tells apart go
// by the strokes, so that turning the drawing does not swap the IDs.
func (r *reader) sortRings() {
	sort.SliceStable(r.rings, func(i, j int) bool { return r.rings[i].r > r.rings[j].r })
	for from := 0; from < len(r.rings); {
		to := from + 1
		for to < len(r.rings) && r.rings[to-1].r-r.rings[to].r <= sameRadius*r.rings[to].r {
			to++
		}
		same := r.rings[from:to]
		sort.Slice(same, func(i, j int) bool { return same[i].strokes[0] < same[j].strokes[0] })
		from = to
	}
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
			if f.cover >= g.cover+minArc/2 && !r.beyond(g, &f, i) {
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

// beyond says that stroke i is of another line than g, though it would close a
// gap of it as a part of the circle f: most of it goes beside g, and not over it.
func (r *reader) beyond(g *ring, f *fit, i int) bool {
	alone := fit{c: f.c}
	alone.measure(r.shapes, []int{i})
	if f.cover-g.cover >= mostlyNew*alone.cover {
		return false
	}
	sum := 0.0
	for _, p := range r.shapes[i].pts {
		sum += math.Abs(dist(p, g.c) - g.r)
	}
	return sum > overRing*g.r*float64(len(r.shapes[i].pts))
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

// swing is the largest change of the distance from the centre, of the radius,
// while stroke i goes through at most swingArc, and the angle where it is.
// An oval or a shaky ring changes slowly; letters written on without lifting
// the pen do not. All the points of the drawing are looked at, not samples.
func (r *reader) swing(g *ring, i int) (at, most float64) {
	s := r.in[i]
	r.work += len(s)
	th, rr := make([]float64, len(s)), make([]float64, len(s))
	for k, p := range s {
		q := spatial.Point{X: (p.X - r.origin.X) / r.scale, Y: (p.Y - r.origin.Y) / r.scale}
		th[k], rr[k] = angleOf(g.c, q), dist(q, g.c)/g.r
		if k > 0 {
			th[k] = th[k-1] + turn(th[k-1], th[k])
		}
	}
	// lo and hi hold the smallest and the largest of the points from `from`
	// on in front, so that every point is added and dropped once.
	var tlo, thi, rlo, rhi []int
	push := func(q []int, v []float64, k int, sign float64) []int {
		for len(q) > 0 && sign*v[q[len(q)-1]] >= sign*v[k] {
			q = q[:len(q)-1]
		}
		return append(q, k)
	}
	drop := func(q []int, from int) []int {
		for len(q) > 0 && q[0] < from {
			q = q[1:]
		}
		return q
	}
	from := 0
	for k := range s {
		tlo, thi = push(tlo, th, k, 1), push(thi, th, k, -1)
		rlo, rhi = push(rlo, rr, k, 1), push(rhi, rr, k, -1)
		for th[thi[0]]-th[tlo[0]] > swingArc {
			from++
			tlo, thi, rlo, rhi = drop(tlo, from), drop(thi, from), drop(rlo, from), drop(rhi, from)
		}
		if d := rr[rhi[0]] - rr[rlo[0]]; d > most {
			at, most = th[k], d
		}
	}
	return at, most
}

// retraced adds the pieces drawn over the ring a second time. They may be
// flat letters on it, so each is extra.
func (r *reader) retraced(g *ring, pieces []int) {
	reach := math.Max(overRing, 3*g.rms)
	for _, i := range pieces {
		if r.taken[i] || r.shapes[i].length < minArc*g.r {
			continue
		}
		r.work += samples
		// A whole ring that is not on this one is a second line (double.go).
		if own := &r.own[i]; own.gap <= maxGap && math.Abs(own.r-g.r) > overRing*g.r {
			continue
		}
		if r.off(&g.fit, i) <= reach {
			r.taken[i] = true
			g.strokes = append(g.strokes, i)
			g.extra = append(g.extra, angleOf(g.c, r.shapes[i].mid))
		}
	}
}

// dropLetters gives back the strokes of loops that are letters (o, 0): small
// ones beside the ring of a larger circle and very small ones inside it. A
// loop with a start marker of its own is a circle wherever it is; if the
// grammar allows none there, the gate refuses it. The inner line of two goes
// with the outer one, which comes first.
func (r *reader) dropLetters() {
	var kept []*ring
	for _, g := range r.rings {
		letter := false
		if g.mates != nil && g == g.mates.inner {
			if g.mates.outer.dropped {
				r.free(g)
			} else {
				kept = append(kept, g)
			}
			continue
		}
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
		g.dropped = true
		r.free(g)
	}
	r.rings = kept
}

func (r *reader) free(g *ring) {
	for _, i := range g.strokes {
		r.taken[i] = false
	}
}
