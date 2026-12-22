package recoggate

import (
	"math"
	"math/rand"
	"sort"
	"strconv"

	"github.com/naki0227/rista/internal/spatial"
)

// axes are the eight directions of a single move, before the directions
// that depend on the circle (radial and tangential).
var axes = func() []spatial.Point {
	var u []spatial.Point
	for k := 0; k < 8; k++ {
		a := float64(k) * math.Pi / 4
		u = append(u, spatial.Point{X: math.Cos(a), Y: math.Sin(a)})
	}
	return u
}()

// frame returns the radial and tangential unit vectors of p around c, both
// ways, which are where the distance and the angle of p change most; nil
// when p is at c.
func frame(c, p spatial.Point) []spatial.Point {
	dx, dy := p.X-c.X, p.Y-c.Y
	n := math.Hypot(dx, dy)
	if n == 0 || math.IsInf(n, 0) || math.IsNaN(n) {
		return nil
	}
	dx, dy = dx/n, dy/n
	return []spatial.Point{{X: dx, Y: dy}, {X: -dx, Y: -dy}, {X: -dy, Y: dx}, {X: dy, Y: -dx}}
}

// CountPoints counts what the single moves touch: centre, start marker and
// radius of each circle, each anchor, and the corners and field anchors of
// each rectangle.
func CountPoints(d spatial.Diagram) int {
	n := 0
	for _, c := range d.Circles {
		n += 3 + len(c.Segments)
	}
	for _, r := range d.Rects {
		n += len(r.Corners) + len(r.Fields)
	}
	return n
}

// RectRadius is the radius of the circle around a rectangle (centroid to the
// farthest corner), the circle the reader nests it by; Sigma is relative to it.
func RectRadius(r spatial.Rect) float64 {
	c := middle(r)
	m := 0.0
	for _, p := range r.Corners {
		m = math.Max(m, math.Hypot(p.X-c.X, p.Y-c.Y))
	}
	return m
}

// middle is the centroid of the corners of a rectangle.
func middle(r spatial.Rect) spatial.Point {
	var c spatial.Point
	for _, p := range r.Corners {
		c.X += p.X / 4
		c.Y += p.Y / 4
	}
	return c
}

// rectAxes returns the unit vectors along the top side and down the left side
// of a rectangle, both ways: a field's line moves most along them.
func rectAxes(r spatial.Rect) []spatial.Point {
	var u []spatial.Point
	for _, e := range [][2]spatial.Point{{r.Corners[0], r.Corners[1]}, {r.Corners[0], r.Corners[3]}} {
		dx, dy := e[1].X-e[0].X, e[1].Y-e[0].Y
		n := math.Hypot(dx, dy)
		if n == 0 || math.IsInf(n, 0) || math.IsNaN(n) {
			continue
		}
		u = append(u, spatial.Point{X: dx / n, Y: dy / n}, spatial.Point{X: -dx / n, Y: -dy / n})
	}
	return u
}

// moveEach moves *p by delta along each direction, restoring it after; it
// stops at the first move that changes the program.
func (g *gate) moveEach(d spatial.Diagram, p *spatial.Point, delta float64, dirs []spatial.Point, what string, id string) {
	orig := *p
	defer func() { *p = orig }()
	for _, u := range dirs {
		*p = spatial.Point{X: orig.X + delta*u.X, Y: orig.Y + delta*u.Y}
		if changed, _ := g.differs(d); changed {
			g.flag("moving "+what+" by the uncertainty changes the program or makes it invalid", id)
			return
		}
	}
}

// perturb runs the single and joint moves of Gate.
func (g *gate) perturb() {
	if CountPoints(g.r.Diagram) > maxPoints {
		g.flagAll(g.r.Diagram, "the reading has more than "+strconv.Itoa(maxPoints)+" points to check one by one")
		return
	}
	g.single()
	g.joint()
}

// single moves one point or radius at a time.
func (g *gate) single() {
	d := Clone(g.r.Diagram)
	for ci := range d.Circles {
		c := &d.Circles[ci]
		delta := g.r.Sigma * c.Radius
		id := c.ID
		if !g.flags[id] {
			g.moveEach(d, &c.Center, delta, axes, "the centre of a circle", id)
		}
		if !g.flags[id] {
			g.moveEach(d, &c.Start, delta, append(frame(c.Center, c.Start), axes...), "a start marker", id)
		}
		if !g.flags[id] {
			r0 := c.Radius
			for _, s := range []float64{-1, 1} {
				c.Radius = r0 + s*delta
				if changed, _ := g.differs(d); changed {
					g.flag("changing a radius by the uncertainty changes the program or makes it invalid", id)
					break
				}
			}
			c.Radius = r0
		}
		for si := range c.Segments {
			s := &c.Segments[si]
			if !g.flags[s.ID] {
				g.moveEach(d, &s.At, delta, append(frame(c.Center, s.At), axes...), "an anchor", s.ID)
			}
		}
	}
	for ri := range d.Rects {
		r := &d.Rects[ri]
		delta := g.r.Sigma * RectRadius(g.r.Diagram.Rects[ri])
		for k := range r.Corners {
			if !g.flags[r.ID] {
				g.moveEach(d, &r.Corners[k], delta, axes, "a corner of a rectangle", r.ID)
			}
		}
		dirs := append(rectAxes(*r), axes...)
		for fi := range r.Fields {
			f := &r.Fields[fi]
			if !g.flags[f.ID] {
				g.moveEach(d, &f.At, delta, dirs, "the anchor of a field", f.ID)
			}
		}
	}
}

// joint moves every point by exactly δ in a seeded random direction and
// every radius by ±δ, all at once. A change is laid on the element the error
// names, or on every element when the program changed without an error.
func (g *gate) joint() {
	rng := rand.New(rand.NewSource(jointSeed))
	for k := 0; k < jointTries; k++ {
		d := Clone(g.r.Diagram)
		for ci := range d.Circles {
			c := &d.Circles[ci]
			delta := g.r.Sigma * g.r.Diagram.Circles[ci].Radius
			move := func(p *spatial.Point) {
				a := rng.Float64() * 2 * math.Pi
				p.X += delta * math.Cos(a)
				p.Y += delta * math.Sin(a)
			}
			move(&c.Center)
			move(&c.Start)
			if rng.Intn(2) == 0 {
				c.Radius -= delta
			} else {
				c.Radius += delta
			}
			for si := range c.Segments {
				move(&c.Segments[si].At)
			}
		}
		for ri := range d.Rects {
			r := &d.Rects[ri]
			delta := g.r.Sigma * RectRadius(g.r.Diagram.Rects[ri])
			for k := range r.Corners {
				a := rng.Float64() * 2 * math.Pi
				r.Corners[k].X += delta * math.Cos(a)
				r.Corners[k].Y += delta * math.Sin(a)
			}
			for fi := range r.Fields {
				a := rng.Float64() * 2 * math.Pi
				r.Fields[fi].At.X += delta * math.Cos(a)
				r.Fields[fi].At.Y += delta * math.Sin(a)
			}
		}
		changed, err := g.differs(d)
		if !changed {
			continue
		}
		if ids := errIDs(err); ids != nil {
			g.flag("moving all points by the uncertainty at once makes the reading invalid", ids...)
		} else {
			g.flagAll(d, "moving all points by the uncertainty at once changes the program")
		}
	}
}

func (g *gate) flagAll(d spatial.Diagram, reason string) {
	var ids []string
	for _, c := range d.Circles {
		ids = append(ids, c.ID)
		for _, s := range c.Segments {
			ids = append(ids, s.ID)
		}
	}
	for _, r := range d.Rects {
		ids = append(ids, r.ID)
		for _, f := range r.Fields {
			ids = append(ids, f.ID)
		}
	}
	sort.Strings(ids)
	g.flag(reason, ids...)
}
