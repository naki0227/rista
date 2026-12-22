package recogstroke

import (
	"math"

	"github.com/naki0227/rista/internal/spatial"
)

// A circle may be drawn with two lines, with the texts between them (試案).
// The language has no circle whose centre is within spatial.RadiusTolerance
// of that of the circle around it: it would have no direction, so no place in
// the order (spatial, order). So no lawful drawing is lost when such a line is
// read as the second one of its circle; only what was unlawful gets a reading.
// It may still be a block drawn by mistake, and that is not hidden: with a ᛭
// of its own it stays a circle, and with a row of texts of its own the
// reading is doubted.

// Thresholds of the two lines (試案). The first two are those of the language.
const (
	pairOff   = spatial.RadiusTolerance                                       // between the centres, of the radius
	pairInner = (1 - spatial.RadiusTolerance) / (1 + spatial.RadiusTolerance) // the smallest inner radius, of the outer
	pairAskew = 0.5                                                           // between the centres, of the width of the band: more is doubted
)

// pair is a circle drawn with two lines.
type pair struct {
	outer, inner *ring
	c            spatial.Point // the middle of the two centres
	marks        []mark
}

// Line is one line of a circle as it is drawn.
type Line struct {
	Center spatial.Point
	Radius float64
}

// Double is the two lines of the circle ID.
type Double struct {
	ID           string
	Outer, Inner Line
}

func newPair(outer, inner *ring) *pair {
	return &pair{outer: outer, inner: inner, c: spatial.Point{X: (outer.c.X + inner.c.X) / 2, Y: (outer.c.Y + inner.c.Y) / 2}}
}

func (r *reader) double(id string, p *pair) Double {
	line := func(g *ring) Line { return Line{r.out(g.c), g.r * r.scale} }
	return Double{id, line(p.outer), line(p.inner)}
}

// radius is that of the circle of the reading: the largest one that has both
// lines in its band of ±RadiusTolerance, but not larger than the outer line.
// So all the places between the lines are on the circle for the language, and
// a circle inside is clear of the band as soon as its own band is clear of the
// inner line: with a smaller radius it would have to be farther away.
func (p *pair) radius() float64 {
	return math.Min(p.outer.r, p.inner.r/(1-spatial.RadiusTolerance))
}

// level is the distance of p from the centre, of the radius. Between two lines
// it is 1, and outside it is counted from the outer one, as from any ring.
// Inside, the band of the language ends at 0.85 of the radius as always, which
// is at the inner line when the lines are as far apart as they may be.
func (g *ring) level(p spatial.Point) float64 {
	d := dist(p, g.c)
	switch {
	case g.pair == nil || d < g.pair.inner.r:
		return d / g.r
	case d > g.pair.outer.r:
		return d / g.pair.outer.r
	}
	return 1
}

// off is the distance of p from the line, or from the band of two.
func (g *ring) off(p spatial.Point) float64 {
	d := dist(p, g.c)
	if g.pair == nil {
		return math.Abs(d - g.r)
	}
	return math.Max(0, math.Max(d-g.pair.outer.r, g.pair.inner.r-d))
}

// row is the radius that the gaps between the letters are measured at.
func (g *ring) row() float64 {
	if g.pair == nil {
		return g.r
	}
	return (g.pair.outer.r + g.pair.inner.r) / 2
}

// pairUp finds the rings that could be two lines of one circle. A ring that
// could go with two others goes with none: nothing tells which one it is of.
func (r *reader) pairUp() {
	type two struct{ outer, inner *ring }
	var found []two
	n := map[*ring]int{}
	for i, a := range r.rings {
		for _, b := range r.rings[i+1:] {
			if r.work++; b.r < pairInner*a.r {
				break // the rings go from large to small
			}
			if dist(a.c, b.c) < pairOff*a.r {
				n[a]++
				n[b]++
				found = append(found, two{a, b})
			}
		}
	}
	for _, t := range found {
		if n[t.outer] == 1 && n[t.inner] == 1 {
			p := newPair(t.outer, t.inner)
			t.outer.mates, t.inner.mates = p, p
		}
	}
}

// mergePairs makes one circle of two lines, unless each has a ᛭ of its own.
func (r *reader) mergePairs() {
	on := map[*ring][]*cross{}
	for i := range r.crosses {
		x := &r.crosses[i]
		if g := r.nearest(x); g != nil && g.mates != nil {
			on[g] = append(on[g], x)
		}
	}
	// own says that a cross on g is not in a word; the other crosses do not
	// make it one, since two ᛭ may be side by side.
	own := func(p *pair, g *ring) bool {
		all := append(append([]*cross(nil), on[p.outer]...), on[p.inner]...)
		was := make([]bool, 2*len(all))
		for k, x := range all {
			was[2*k], was[2*k+1] = r.taken[x.a], r.taken[x.b]
		}
		for _, x := range all {
			r.taken[x.a], r.taken[x.b] = true, true
		}
		alone := false
		for _, x := range on[g] {
			before, after := r.beside(g, x)
			alone = alone || math.Max(before, after) > markInside
		}
		for k, x := range all {
			r.taken[x.a], r.taken[x.b] = was[2*k], was[2*k+1]
		}
		return alone
	}
	var out []*ring
	for _, g := range r.rings {
		p := g.mates
		switch {
		case p == nil || own(p, p.outer) && own(p, p.inner):
			out = append(out, g)
		case g == p.outer:
			one := &ring{pair: p}
			one.c, one.r = p.c, p.radius()
			one.rms, one.gap = math.Max(p.outer.rms, p.inner.rms), math.Max(p.outer.gap, p.inner.gap)
			for _, l := range [2]*ring{p.outer, p.inner} {
				one.strokes = append(one.strokes, l.strokes...)
				one.extra = append(one.extra, l.extra...)
			}
			out = append(out, one)
		}
	}
	r.rings = out
	r.sortRings()
}

// sameCentre says whether ring k has the centre of a larger one. No lawful
// drawing has that, whatever is written.
func (r *reader) sameCentre(k int) bool {
	for _, a := range r.rings[:k] {
		if dist(a.c, r.rings[k].c) < pairOff*a.r {
			return true
		}
	}
	return false
}

// ownCircle returns the angles from the start marker where the inner line of
// g may be a circle of its own: where the band is narrowest, when the lines are
// askew, and where a text begins that is in another row than the others.
func (r *reader) ownCircle(g *ring, texts []span, zero float64) []float64 {
	var at []float64
	p := g.pair
	if dist(p.outer.c, p.inner.c) > pairAskew*(p.outer.r-p.inner.r) {
		at = append(at, angleOf(p.outer.c, p.inner.c)-zero)
	}
	rows := make([]int, len(texts))
	all := 0
	marks := map[int]bool{}
	for _, m := range p.marks {
		marks[m.a], marks[m.b] = true, true
	}
	for i, t := range texts {
		rows[i] = r.rowsOf(g, t.strokes, marks)
		all |= rows[i]
	}
	main := rowBetween
	if all&main == 0 {
		main = rowOutside
	}
	for i, t := range texts {
		if all&(all-1) != 0 && rows[i] != 0 && rows[i] != main {
			at = append(at, t.from)
		}
	}
	return at
}

// The rows that a text can be written in.
const (
	rowInside = 1 << iota
	rowBetween
	rowOutside
)

// rowsOf returns the rows that whole strokes of a text are in, or, when all of
// them cross a line, the one that their middle is in. Those of marks do not count.
func (r *reader) rowsOf(g *ring, strokes []int, marks map[int]bool) int {
	row := func(d float64) int {
		switch p := g.pair; {
		case d < p.inner.r:
			return rowInside
		case d > p.outer.r:
			return rowOutside
		}
		return rowBetween
	}
	rows, n, mean := 0, 0, 0.0
	for _, i := range strokes {
		if marks[i] {
			continue
		}
		lo, hi := math.Inf(1), 0.0
		for _, p := range r.shapes[i].pts {
			d := dist(p, g.c)
			lo, hi = math.Min(lo, d), math.Max(hi, d)
		}
		if a := row(lo); a == row(hi) {
			rows |= a
		}
		n++
		mean += dist(r.shapes[i].mid, g.c)
	}
	if rows == 0 && n > 0 {
		rows = row(mean / float64(n))
	}
	return rows
}
