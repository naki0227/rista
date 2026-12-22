package recogstroke

import (
	"math"
	"sort"

	"github.com/naki0227/rista/internal/spatial"
)

// samples is the number of points that a stroke is resampled to, evenly
// along its length, so that a slow pen does not weigh more than a fast one.
const samples = 64

// shape is a stroke in the unit square with what the finders ask of it.
type shape struct {
	pts    []spatial.Point // samples points; one for a dot
	length float64
	lo, hi spatial.Point
	mid    spatial.Point // mean of pts
	// rough is every coarse-th of pts. Distances between strokes, and size,
	// the largest one inside a stroke, are taken between these points and not
	// between bounding boxes: a box changes when the drawing is turned.
	rough []spatial.Point
	size  float64
}

// coarse is the step between the samples that distances are taken from; it
// divides samples-1, so that both ends are among them.
const coarse = 3

func newShape(p []spatial.Point) shape {
	s := shape{lo: p[0], hi: p[0]}
	for i := range p {
		s.lo = spatial.Point{X: math.Min(s.lo.X, p[i].X), Y: math.Min(s.lo.Y, p[i].Y)}
		s.hi = spatial.Point{X: math.Max(s.hi.X, p[i].X), Y: math.Max(s.hi.Y, p[i].Y)}
		if i > 0 {
			s.length += dist(p[i-1], p[i])
		}
	}
	if s.length == 0 {
		s.pts, s.mid = []spatial.Point{p[0]}, p[0]
		s.rough = s.pts
		return s
	}
	s.pts = make([]spatial.Point, 0, samples)
	s.rough = make([]spatial.Point, 0, samples/coarse+1)
	done, k := 0.0, 1 // done is the length up to p[k-1]
	for i := 0; i < samples; i++ {
		want := s.length * float64(i) / (samples - 1)
		for k < len(p)-1 && done+dist(p[k-1], p[k]) < want {
			done += dist(p[k-1], p[k])
			k++
		}
		f := 0.0
		if d := dist(p[k-1], p[k]); d > 0 {
			f = math.Min(1, (want-done)/d)
		}
		q := spatial.Point{X: p[k-1].X + f*(p[k].X-p[k-1].X), Y: p[k-1].Y + f*(p[k].Y-p[k-1].Y)}
		s.pts = append(s.pts, q)
		s.mid.X += q.X / samples
		s.mid.Y += q.Y / samples
	}
	for i := 0; i < samples; i += coarse {
		for _, q := range s.rough {
			s.size = math.Max(s.size, dist(s.pts[i], q))
		}
		s.rough = append(s.rough, s.pts[i])
	}
	return s
}

func dist(a, b spatial.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// fit is a circle fitted to strokes.
type fit struct {
	c   spatial.Point
	r   float64
	rms float64 // of the distances from the circle, relative to r
	// cover is the part of the turn that the strokes go through and gap the
	// largest part that they do not, in radians; arcs holds what is covered.
	cover, gap float64
	arcs       []arc
}

// arc is an interval of angles, from in [-π, π], to ≥ from.
type arc struct{ from, to float64 }

// fitCircle is the least squares of Kåsa, weighted by length. Its known
// fault, too small a radius from a short arc, matters little here: a ring is
// accepted only when its strokes go most of the way around, where it is
// close to the geometric fit, and unlike that it needs no iteration.
func fitCircle(shapes []shape, idx []int) (fit, bool) {
	var w, mx, my float64
	for _, i := range idx {
		s := &shapes[i]
		w += s.length
		mx += s.length * s.mid.X
		my += s.length * s.mid.Y
	}
	if w == 0 {
		return fit{}, false
	}
	mx, my = mx/w, my/w
	var uu, uv, vv, uz, vz, zz float64
	for _, i := range idx {
		s := &shapes[i]
		k := s.length / (w * float64(len(s.pts)))
		for _, p := range s.pts {
			u, v := p.X-mx, p.Y-my
			z := u*u + v*v
			uu += k * u * u
			uv += k * u * v
			vv += k * v * v
			uz += k * u * z
			vz += k * v * z
			zz += k * z
		}
	}
	det := uu*vv - uv*uv
	if !(det > 1e-6*zz*zz) {
		return fit{}, false // a line, or numbers too small to divide by
	}
	a, b := (uz*vv-vz*uv)/(2*det), (vz*uu-uz*uv)/(2*det)
	f := fit{c: spatial.Point{X: mx + a, Y: my + b}, r: math.Sqrt(zz + a*a + b*b)}
	sum := 0.0
	for _, i := range idx {
		s := &shapes[i]
		k := s.length / (w * float64(len(s.pts)))
		for _, p := range s.pts {
			d := dist(p, f.c) - f.r
			sum += k * d * d
		}
	}
	f.rms = math.Sqrt(sum) / f.r
	return f, f.r > 0 && !math.IsNaN(f.rms) && !math.IsInf(f.r, 0)
}

// measure fills cover, gap and arcs.
func (f *fit) measure(shapes []shape, idx []int) {
	var as []arc
	for _, i := range idx {
		p := shapes[i].pts
		// The angle runs on along a stroke, so one stroke is one arc.
		a := math.Atan2(p[0].Y-f.c.Y, p[0].X-f.c.X)
		lo, hi, at := a, a, a
		for _, q := range p[1:] {
			at += turn(at, math.Atan2(q.Y-f.c.Y, q.X-f.c.X))
			lo, hi = math.Min(lo, at), math.Max(hi, at)
		}
		if hi-lo >= 2*math.Pi {
			f.cover, f.gap, f.arcs = 2*math.Pi, 0, []arc{{-math.Pi, math.Pi}}
			return
		}
		from := turn(0, lo)
		as = append(as, arc{from, from + hi - lo})
	}
	sort.Slice(as, func(i, j int) bool { return as[i].from < as[j].from })
	f.arcs = as
	end := as[0].to
	for _, a := range as {
		end = math.Max(end, a.to)
	}
	end -= 2 * math.Pi // the arcs of the turn before may cover the start
	f.cover, f.gap = 2*math.Pi, 0
	for _, a := range as {
		if g := a.from - end; g > 0 {
			f.gap = math.Max(f.gap, g)
			f.cover -= g
		}
		end = math.Max(end, a.to)
	}
}

// covers says whether the strokes go through the angle a.
func (f *fit) covers(a float64) bool {
	for _, x := range f.arcs {
		if d := turn(x.from, a); d >= 0 && d <= x.to-x.from || d+2*math.Pi <= x.to-x.from {
			return true
		}
	}
	return false
}

// turn is the shortest way from the angle a to b, in [-π, π].
func turn(a, b float64) float64 { return math.Remainder(b-a, 2*math.Pi) }

func angleOf(c, p spatial.Point) float64 { return math.Atan2(p.Y-c.Y, p.X-c.X) }
