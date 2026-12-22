package recogstroke

import (
	"math"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// leftovers groups the strokes that are on no ring but in, or nearest to,
// ring k. A group at the centre of the circle is its centre text; every
// other one is a Leftover, and a doubt that a boundary is missing there.
func (r *reader) leftovers(res *Result, k int, strokes []int) {
	var g *ring
	id := ""
	if k < len(r.rings) {
		g, id = r.rings[k], res.Rings[k].ID
	}
	var centre []int
	for _, group := range r.groups(strokes) {
		if g != nil && r.atCentre(g, group) {
			centre = append(centre, group...)
			continue
		}
		s := r.source(id, group)
		res.Leftovers = append(res.Leftovers, Leftover{Circle: id, Strokes: s.Strokes, Min: s.Min, Max: s.Max})
		if g != nil && g.start != nil {
			var m spatial.Point
			for _, i := range group {
				m.X += r.shapes[i].mid.X / float64(len(group))
				m.Y += r.shapes[i].mid.Y / float64(len(group))
			}
			at := part(angleOf(g.c, m) - angleOf(g.c, g.start.at))
			res.Reading.Doubts = append(res.Reading.Doubts, recoggate.Doubt{Kind: recoggate.Missing, ID: id, At: at})
		}
	}
	if centre != nil {
		res.Centres = append(res.Centres, r.source(id, centre))
	}
}

// groups joins strokes whose boxes are closer than groupGap of the larger.
func (r *reader) groups(strokes []int) [][]int {
	var out [][]int
	free := append([]int(nil), strokes...)
	for len(free) > 0 {
		group := []int{free[0]}
		free = free[1:]
		for k := 0; k < len(group); k++ {
			a := &r.shapes[group[k]]
			rest := free[:0]
			for _, i := range free {
				b := &r.shapes[i]
				if apart(a, b) <= groupGap*math.Max(a.size(), b.size()) {
					group = append(group, i)
				} else {
					rest = append(rest, i)
				}
			}
			free = rest
		}
		out = append(out, group)
	}
	return out
}

// atCentre says whether a group of strokes is written over the centre of g
// and stays clear of its ring.
func (r *reader) atCentre(g *ring, group []int) bool {

	lo, hi := r.shapes[group[0]].lo, r.shapes[group[0]].hi
	for _, i := range group {
		s := &r.shapes[i]
		if s.size() > letterLarge*g.r {
			return false
		}
		lo = spatial.Point{X: math.Min(lo.X, s.lo.X), Y: math.Min(lo.Y, s.lo.Y)}
		hi = spatial.Point{X: math.Max(hi.X, s.hi.X), Y: math.Max(hi.Y, s.hi.Y)}
		for _, p := range s.pts {
			if dist(p, g.c) > centreReach*g.r {
				return false
			}
		}
	}
	dx := math.Max(0, math.Max(lo.X-g.c.X, g.c.X-hi.X))
	dy := math.Max(0, math.Max(lo.Y-g.c.Y, g.c.Y-hi.Y))

	return math.Hypot(dx, dy) <= centreNear*g.r
}
