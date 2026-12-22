package recogstroke

import (
	"math"
	"sort"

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

// groups joins strokes that are closer than groupGap of the larger.
func (r *reader) groups(strokes []int) [][]int {
	var out [][]int
	free := append([]int(nil), strokes...)
	for len(free) > 0 {
		group := []int{free[0]}
		free = free[1:]
		for k := 0; k < len(group); k++ {
			rest := free[:0]
			for _, i := range free {
				if r.work > maxWork {
					return nil // Recognize returns an error
				}
				if reach := groupGap * math.Max(r.shapes[group[k]].size, r.shapes[i].size); r.apart(group[k], i, reach) <= reach {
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
// and stays clear of its ring. It is over the centre when it goes around it on
// more than one side, or comes close to it.
func (r *reader) atCentre(g *ring, group []int) bool {
	var angles []float64
	over := false
	for _, i := range group {
		if r.shapes[i].size > letterLarge*g.r {
			return false
		}
		for _, p := range r.shapes[i].pts {
			d := dist(p, g.c)
			if d > centreReach*g.r {
				return false
			}
			over = over || d <= centreNear*g.r
			angles = append(angles, angleOf(g.c, p))
		}
	}
	sort.Float64s(angles)
	last, gap := angles[len(angles)-1]-2*math.Pi, 0.0
	for _, a := range angles {
		gap = math.Max(gap, a-last)
		last = a
	}
	return over || gap < math.Pi
}
