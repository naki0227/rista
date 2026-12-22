package recogstroke

import "math"

// assign gives the free strokes to the ring whose band they are in, or else
// to the smallest circle around them or the nearest one (rest). Without a
// ring everything is in rest[0].
func (r *reader) assign() (onRing, rest [][]int) {
	onRing, rest = make([][]int, len(r.rings)), make([][]int, max(1, len(r.rings)))
	type high struct{ i, band, near int }
	var outer []high // beyond ownBand: the top of a tall letter, or not of this ring
	for i := range r.shapes {
		if r.taken[i] {
			continue
		}
		s := &r.shapes[i]
		band, in, near := -1, -1, 0
		offBand, offNear, least := math.Inf(1), math.Inf(1), math.Inf(1)
		for k, g := range r.rings {
			q := g.level(s.mid)
			if q >= bandIn && q <= bandOut && s.size <= letterLarge*g.r {
				off := math.Abs(q - 1)
				how := off
				if g.pair != nil && q < 1 {
					// Circles inside may come close to the inner line, so
					// what is in the band of one is its own.
					how = math.Max(off, ownBand-1)
				}
				if how < least {
					band, offBand, least = k, off, how
				}
			}
			if q < bandIn {
				in = k // the rings go from large to small
			}
			if d := g.off(s.mid); d < offNear {
				near, offNear = k, d
			}
		}
		if in >= 0 {
			near = in
		}
		if band >= 0 && 1+offBand > ownBand {
			outer = append(outer, high{i, band, near})
		} else if band >= 0 {
			onRing[band] = append(onRing[band], i)
		} else {
			rest[near] = append(rest[near], i)
		}
	}
	// Only the strokes within ownBand are looked at, and not the high ones
	// that were added: the order of the strokes must not matter.
	within := make([]int, len(onRing))
	for k := range onRing {
		within[k] = len(onRing[k])
	}
	for _, h := range outer {
		at := &rest[h.near]
		for _, i := range onRing[h.band][:within[h.band]] {
			if r.work > maxWork {
				return onRing, rest
			}
			if reach := highGap * math.Max(r.shapes[h.i].size, r.shapes[i].size); r.apart(h.i, i, reach) <= reach {
				at = &onRing[h.band]
				break
			}
		}
		*at = append(*at, h.i)
	}
	return onRing, rest
}

// apart is the distance between two strokes. Above reach it is only known to
// be more than that: the distance of the boxes is never more than the real one.
func (r *reader) apart(i, j int, reach float64) float64 {
	a, b := &r.shapes[i], &r.shapes[j]
	r.work++
	dx := math.Max(0, math.Max(a.lo.X-b.hi.X, b.lo.X-a.hi.X))
	dy := math.Max(0, math.Max(a.lo.Y-b.hi.Y, b.lo.Y-a.hi.Y))
	least := math.Hypot(dx, dy)
	if least > reach {
		return least
	}
	least = math.Inf(1)
	r.work += len(a.rough) * len(b.rough)
	for _, p := range a.rough {
		for _, q := range b.rough {
			least = math.Min(least, dist(p, q))
		}
	}
	return least
}
