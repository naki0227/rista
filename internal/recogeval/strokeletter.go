package recogeval

import (
	"math"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
)

// letter draws a made-up letter for ch in the unit square that place maps to
// the page, y up. The same character has the same shape; it is not the shape
// of the real one, except that a few have the loops, the crossings, the
// curves and the dots that a finder of circles and markers could mistake.
func (w *pen) letter(ch rune, size float64, place func(x, y float64) spatial.Point) {
	draw := func(xy ...float64) {
		var pts []spatial.Point
		for i := 0; i < len(xy); i += 2 {
			pts = append(pts, place(xy[i], xy[i+1]))
		}
		if len(pts) == 2 {
			w.line(size, pts[0], pts[1])
			return
		}
		w.stroke(size, pts)
	}
	bow := func(from, to, cx, wide float64) {
		var xy []float64
		for i := 0; i <= 16; i++ {
			a := (from + (to-from)*float64(i)/16) * math.Pi / 180
			xy = append(xy, cx+wide*math.Cos(a), 0.5+0.5*math.Sin(a))
		}
		draw(xy...)
	}
	if w.Cross {
		switch ch {
		case 'x', 'X', 'g', 'G', 'ᚷ':
			draw(0, 0, 1, 1)
			draw(0, 1, 1, 0)
			return
		case 't', 'T', 'f', 'F', 'n', 'N', 'ᚾ':
			draw(0.5, 0, 0.5, 1)
			draw(0.1, 0.4, 0.9, 0.6)
			return
		}
	}
	switch ch {
	case '0', 'o', 'O', 'a', 'd', 'p', 'q', 'b', 'e':
		bow(0, 355, 0.5, 0.45)
	case '(', '[', '{', 'c', 'C':
		bow(110, 250, 0.8, 0.5)
	case ')', ']', '}':
		bow(70, -70, 0.2, 0.5)
	case '+':
		draw(0, 0.5, 1, 0.5)
		draw(0.5, 0, 0.5, 1)
	case '=':
		draw(0, 0.35, 1, 0.35)
		draw(0, 0.65, 1, 0.65)
	case '-':
		draw(0, 0.5, 1, 0.5)
	case '.', ',', '᛫':
		draw(0.5, 0.5)
	case ':':
		draw(0.5, 0.2)
		draw(0.5, 0.8)
	default:
		// A stave and one to three twigs, as most runes have.
		draw(0.2, 0, 0.2, 1)
		for k := 0; k < 1+int(ch)%3; k++ {
			y := 0.4 + 0.25*float64(k)
			draw(0.2, y, 0.9, y+0.2-0.4*float64(int(ch)/3%2))
		}
	}
}

func (w *pen) line(size float64, a, b spatial.Point) {
	var pts []spatial.Point
	for i := 0; i <= 8; i++ {
		f := float64(i) / 8
		pts = append(pts, spatial.Point{X: a.X + f*(b.X-a.X), Y: a.Y + f*(b.Y-a.Y)})
	}
	w.stroke(size, pts)
}

// stroke adds the errors of the pen, relative to size, and the stroke.
func (w *pen) stroke(size float64, pts []spatial.Point) {
	s := make(recogstroke.Stroke, len(pts))
	shift := spatial.Point{}
	jitter(w.rng, &shift, w.Wobble*size/2)
	for i, p := range pts {
		jitter(w.rng, &p, w.Jitter*size)
		if w.Tremor > 0 {
			jitter(w.rng, &p, w.Tremor*w.largest)
		}
		s[i] = recogstroke.Point{X: p.X + shift.X, Y: p.Y + shift.Y, T: float64(i)}
	}
	w.out = append(w.out, s)
}
