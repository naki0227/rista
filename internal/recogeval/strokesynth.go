package recogeval

import (
	"math"
	"math/rand"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
)

// Pen describes how the synthetic strokes of a diagram are drawn (ADR 0020,
// 段階 3). It is a stand-in for a hand and not a model of one: no value was
// measured on handwriting, and the letters are made-up shapes.
type Pen struct {
	// Wobble bounds the slow error of a ring and of a letter, and Jitter
	// that of every point; both relative to the radius of the ring, or to
	// the size of the letter.
	Wobble, Jitter float64
	// Ellipse is e of a ring with axes 1±e, in a random direction, up to it.
	Ellipse float64
	// Pieces is the number of strokes of a ring, and Break the gap between
	// two of them, in degrees. A ring of one piece has the gap at its end.
	Pieces int
	Break  float64
	// Fill is the part of the room up to the next element that a text uses.
	Fill float64
	// Large is the largest step from letter to letter, of the radius; the
	// letters are smaller where Fill leaves less room.
	Large float64
	// Loose is how much wider a space may be than the narrowest one, as a
	// factor: 0 for even spaces.
	Loose float64
	// Stains is the number of short strokes at random places.
	Stains int
	// Cross writes x, g and ᚷ as an X, and t, f, n and ᚾ as a t, which a
	// finder of ᛭ could take for one.
	Cross bool
	// Base is the line that the letters stand on, of the drawn ring; 0 is
	// letterBase, just outside it.
	Base float64
	// Tremor is an error of every point relative to the largest circle: a
	// hand does not shake less in a small circle.
	Tremor float64
	// Shift moves a text by up to this part of the room before or after its
	// place.
	Shift float64
	// NoStart leaves ᛭ out.
	NoStart bool
	// Outer and Inner draw every circle with two lines at these parts of its
	// radius; 0 for one line.
	Outer, Inner float64
	// Mark is where ᛭ stands, of the radius; 0 is 1.
	Mark float64
	// Lone draws one more cross in every circle that has room for it, as an
	// ornament: at this part of the radius, alone in the middle of the widest
	// gap between the texts. The first text then begins within a letter and a
	// half behind ᛭, whatever the size of the letters.
	Lone float64
}

// Inked is a synthetic drawing with what was drawn where.
type Inked struct {
	Strokes []recogstroke.Stroke
	// Texts are the drawn texts on the rings of the true diagram.
	Texts []InkedText
	// Rings are the strokes of each circle of the true diagram.
	Rings [][]int
	// Letters says what the strokes of the texts on rings are.
	Letters map[int]InkedLetter
}

// InkedLetter is the letter Ch, the At-th rune of Texts[Text].
type InkedLetter struct {
	Text, At int
	Ch       rune
}

// InkedText is where the segment Seg of circle Circle was written: angles
// from the start marker, clockwise.
type InkedText struct {
	Circle, Seg int
	From, To    float64
	index       int // in Texts
}

// Letter sizes, relative to the advance from one letter to the next.
const (
	letterWide   = 0.7
	letterHigh   = 1.15
	letterBase   = 1.03
	labelStep    = 0.09
	labelWithKid = 0.3 // the width of a centre text when there are children
	labelAlone   = 1.0
)

type pen struct {
	Pen
	rng     *rand.Rand
	out     []recogstroke.Stroke
	letters map[int]InkedLetter
	largest float64 // the radius of the largest circle
}

// Ink draws d with the pen p. The same arguments give the same strokes. A
// STRUCT is drawn as four sides with a line of letters per field.
func Ink(d spatial.Diagram, p Pen, seed int64) Inked {
	w := &pen{Pen: p, rng: newRand(seed), letters: map[int]InkedLetter{}}
	for _, c := range d.Circles {
		w.largest = math.Max(w.largest, c.Radius)
	}
	var out Inked
	lo, hi := math.Inf(1), math.Inf(-1)
	for ci, c := range d.Circles {
		lo, hi = math.Min(lo, c.Center.X-c.Radius), math.Max(hi, c.Center.X+c.Radius)
		first := len(w.out)
		edge := w.lines(c)
		out.Rings = append(out.Rings, nil)
		for i := first; i < len(w.out); i++ {
			out.Rings[ci] = append(out.Rings[ci], i)
		}
		if !p.NoStart {
			w.marker(c, edge)
		}
		var stops []float64 // where a text must have ended
		for _, s := range c.Segments {
			stops = append(stops, turnFrom(c, s.At))
		}
		kids := false
		for ki, k := range d.Circles {
			if ki != ci && within(c, k) {
				kids = true
				stops = append(stops, turnFrom(c, k.Center))
			}
		}
		var gaps gap
		for si, s := range c.Segments {
			from := turnFrom(c, s.At)
			begin, end := 0.0, 2*math.Pi
			for _, x := range stops {
				if x > from {
					end = math.Min(end, x)
				} else if x < from {
					begin = math.Max(begin, x)
				}
			}
			if p.Lone != 0 && si == 0 {
				from = math.Min(from, crossSize+w.step(from, end, s.Text)*(0.3+1.2*w.rng.Float64()))
			}
			if p.Shift > 0 {
				from += p.Shift * (2*w.rng.Float64() - 1) * math.Min(from-begin, end-from)
			}
			to := w.along(c, edge, from, end, s.Text, len(out.Texts))
			out.Texts = append(out.Texts, InkedText{ci, si, from, to, len(out.Texts)})
			gaps.next(from, to)
		}
		if gaps.next(2*math.Pi, 0); p.Lone != 0 && gaps.width > loneRoom {
			w.cross(c, edge, gaps.mid, p.Lone)
		}
		if c.Label != "" {
			w.label(c, kids || len(d.Rects) > 0)
		}
	}
	for _, r := range d.Rects {
		w.rect(r)
	}
	for i := 0; i < p.Stains; i++ {
		// Anywhere in the square around the drawing (the outermost circle is
		// at the origin in every layout).
		at := func() spatial.Point {
			return spatial.Point{X: lo + (hi-lo)*w.rng.Float64(), Y: lo + (hi-lo)*w.rng.Float64()}
		}
		a := at()
		b := spatial.Point{X: a.X + (hi-lo)*0.02*(w.rng.Float64()-0.5), Y: a.Y + (hi-lo)*0.02}
		w.line((hi-lo)*0.02, a, b)
	}
	out.Strokes, out.Letters = w.out, w.letters
	return out
}

func turnFrom(c spatial.Circle, p spatial.Point) float64 {
	a := math.Atan2(p.Y-c.Center.Y, p.X-c.Center.X) - math.Atan2(c.Start.Y-c.Center.Y, c.Start.X-c.Center.X)
	return math.Mod(a+4*math.Pi, 2*math.Pi)
}

// within says whether k is inside c, for circles that are clearly nested or
// clearly apart.
func within(c, k spatial.Circle) bool {
	return math.Hypot(c.Center.X-k.Center.X, c.Center.Y-k.Center.Y)+k.Radius < c.Radius
}

// lines draws the circle with one line or two. Two have errors of their own;
// the texts and ᛭ keep to the middle between them.
func (w *pen) lines(c spatial.Circle) func(a float64) spatial.Point {
	if w.Inner == 0 {
		return w.ring(c)
	}
	line := func(f float64) func(float64) spatial.Point {
		k := c
		k.Radius *= f
		return w.ring(k)
	}
	outer, inner := line(w.Outer), line(w.Inner)
	return func(a float64) spatial.Point {
		p, q, sum := outer(a), inner(a), w.Outer+w.Inner
		return spatial.Point{X: c.Center.X + (p.X+q.X-2*c.Center.X)/sum, Y: c.Center.Y + (p.Y+q.Y-2*c.Center.Y)/sum}
	}
}

// ring draws the circle clockwise from a random angle. It returns where the
// ring is at an angle: a person puts ᛭ and the texts on what was drawn.
func (w *pen) ring(c spatial.Circle) func(a float64) spatial.Point {
	e, dir := w.Ellipse*w.rng.Float64(), w.rng.Float64()*math.Pi
	var amp, phase [4]float64 // slow waves of 2 to 5 per turn
	for k := range amp {
		amp[k], phase[k] = w.Wobble/4*(2*w.rng.Float64()-1), 2*math.Pi*w.rng.Float64()
	}
	at := func(a float64) spatial.Point {
		r := 1 + e*math.Cos(2*(a-dir))
		for k := range amp {
			r += amp[k] * math.Cos(float64(k+2)*a+phase[k])
		}
		return spatial.Point{X: c.Center.X + c.Radius*r*math.Cos(a), Y: c.Center.Y + c.Radius*r*math.Sin(a)}
	}
	n := max(1, w.Pieces)
	turn := 2 * math.Pi / float64(n)
	first := w.rng.Float64() * 2 * math.Pi
	for k := 0; k < n; k++ {
		from := first + float64(k)*turn
		to := from + turn - w.Break*math.Pi/180
		var pts []spatial.Point
		m := max(8, 120/n)
		for i := 0; i <= m; i++ {
			pts = append(pts, at(from+(to-from)*float64(i)/float64(m)))
		}
		w.stroke(c.Radius, pts)
	}
	return at
}

// crossSize is half of ᛭, of the radius, and so about half of its angle too.
// loneRoom is the least gap for an ornament.
const (
	crossSize = 0.07
	loneRoom  = 60 * math.Pi / 180
)

// gap finds the widest gap between texts that are given in order.
type gap struct{ end, width, mid float64 }

func (g *gap) next(from, to float64) {
	if from-g.end > g.width {
		g.width, g.mid = from-g.end, (from+g.end)/2
	}
	g.end = to
}

// marker draws ᛭ on the ring.
func (w *pen) marker(c spatial.Circle, edge func(float64) spatial.Point) {
	w.cross(c, edge, 0, w.Mark)
}

// cross draws ᛭, or what looks like it, at the angle turn from the start marker
// and the part at of the radius; 0 is 1.
func (w *pen) cross(c spatial.Circle, edge func(float64) spatial.Point, turn, at float64) {
	h := crossSize * c.Radius
	a := 0.2 * (w.rng.Float64() - 0.5)
	o := edge(math.Atan2(c.Start.Y-c.Center.Y, c.Start.X-c.Center.X) + turn)
	if at != 0 {
		o = spatial.Point{X: c.Center.X + at*(o.X-c.Center.X), Y: c.Center.Y + at*(o.Y-c.Center.Y)}
	}
	x, y := h*math.Cos(a), h*math.Sin(a)
	w.line(h, spatial.Point{X: o.X - x, Y: o.Y - y}, spatial.Point{X: o.X + x, Y: o.Y + y})
	w.line(h, spatial.Point{X: o.X + y, Y: o.Y - x}, spatial.Point{X: o.X - y, Y: o.Y + x})
}

// along writes text outside the ring from the angle from, and returns where
// it ends. It uses at most Fill of the way to end. The text is the n-th.
func (w *pen) along(c spatial.Circle, edge func(float64) spatial.Point, from, end float64, text string, n int) float64 {
	line := w.Base
	if line == 0 {
		line = letterBase
	}
	rs := []rune(text)
	step := w.step(from, end, text)
	base := math.Atan2(c.Start.Y-c.Center.Y, c.Start.X-c.Center.X)
	at, last := from, from
	for i, ch := range rs {
		if ch == ' ' {
			at += step * w.space()
			continue
		}
		left, first := at, len(w.out)
		w.letter(ch, step*c.Radius, func(x, y float64) spatial.Point {
			a := base + left + step*letterWide*x
			f, o := line+step*letterHigh*y, edge(a)
			return spatial.Point{X: c.Center.X + f*(o.X-c.Center.X), Y: c.Center.Y + f*(o.Y-c.Center.Y)}
		})
		for k := first; k < len(w.out); k++ {
			w.letters[k] = InkedLetter{n, i, ch}
		}
		last = at + step*letterWide
		at += step
	}
	return last
}

// step is the way from letter to letter of a text between two angles.
func (w *pen) step(from, end float64, text string) float64 {
	return math.Min(w.Large, w.Fill*(end-from)/w.width([]rune(text)))
}

// width is the room of a text in steps when every space is at its widest.
func (w *pen) width(rs []rune) float64 {
	n := 0.0
	for _, ch := range rs {
		n++
		if ch == ' ' {
			n += w.Loose
		}
	}
	return math.Max(1, n)
}

func (w *pen) space() float64 { return 1 + w.Loose*w.rng.Float64() }

// row writes text from left, on a line of the page of the given width.
func (w *pen) row(left, mid, width, step float64, text string) {
	rs := []rune(text)
	step = math.Min(step, width/w.width(rs))
	x0 := left
	for _, ch := range rs {
		if ch != ' ' {
			w.letter(ch, step, func(x, y float64) spatial.Point {
				return spatial.Point{X: x0 + step*letterWide*x, Y: mid + step*letterHigh*(0.5-y)}
			})
		}
		x0 += step
	}
}

func (w *pen) label(c spatial.Circle, kids bool) {
	width := labelAlone * c.Radius
	if kids {
		width = labelWithKid * c.Radius
	}
	step := math.Min(labelStep*c.Radius, width/w.width([]rune(c.Label)))
	n := float64(len([]rune(c.Label)))
	w.row(c.Center.X-n*step/2, c.Center.Y, width, step, c.Label)
}

func (w *pen) rect(r spatial.Rect) {
	size := math.Hypot(r.Corners[2].X-r.Corners[0].X, r.Corners[2].Y-r.Corners[0].Y)
	for k := range r.Corners {
		w.line(size, r.Corners[k], r.Corners[(k+1)%4])
	}
	left, width := r.Corners[0].X+6, r.Corners[1].X-r.Corners[0].X-12
	w.row(left, r.Corners[0].Y+boxPad/2+boxLine/2, width, boxChar, r.Label)
	for _, f := range r.Fields {
		w.row(left, f.At.Y, width, boxChar, f.Text)
	}
}
