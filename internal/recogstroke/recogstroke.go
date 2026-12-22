// Package recogstroke reads the structure of a magic circle from pen strokes
// (docs/adr/0020-recognition.md, 段階 3): the circles, their start markers ᛭,
// the places of the segments and of the texts at the centres. It reads no
// glyphs: every text is left empty for a person to type (Result.Fill), and a
// person confirms every element whatever the gate says (D0020-1, D0020-3).
//
// No stroke is dropped silently: each one of the input is a source of an
// element, or in a Leftover. That is said of strokes and not of what they
// mean: a letter drawn in the same stroke as a ring belongs to the ring, and
// is only pointed out (ExtraInk) when it leaves the ring steeply enough.
// Rectangles (STRUCT) are not read yet; their strokes are leftovers.
//
// Recognize is deterministic, bounded and uses only package math and sort,
// so that it can live in the lazily loaded WASM of the page. Every threshold
// here is 試案: it was chosen on synthetic strokes, not on handwriting.
package recogstroke

import (
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// Point is a position of the pen, y down. T is the time in any unit, 0 when
// unknown; it must be finite and is not used yet.
type Point struct{ X, Y, T float64 }

// Stroke is what the pen draws between down and up. One point is a dot.
type Stroke []Point

// Limits of the input. maxWork bounds the points that the search for rings and markers visits,
// so that hostile strokes end in an error and not in a long wait. It counts
// work and not time, so that the result does not depend on the machine.
const (
	MaxStrokes = 4000
	MaxPoints  = 100000
	MaxCoord   = 1e7
	maxWork    = 60_000_000
)

// ErrorKind says why strokes could not be read.
type ErrorKind int

const (
	Empty      ErrorKind = iota + 1 // no strokes, or a stroke without points
	TooLarge                        // more than MaxStrokes or MaxPoints
	BadNumber                       // NaN, infinite, or beyond MaxCoord
	TooComplex                      // more than maxWork, or maxCrosses
	NoCircle                        // no circle found; the Result still has the leftovers
)

// Error is the only error type of Recognize. Stroke is the index of the
// stroke at fault, or -1.
type Error struct {
	Kind   ErrorKind
	Stroke int
	Msg    string
}

func (e *Error) Error() string {
	if e.Stroke >= 0 {
		return "stroke " + strconv.Itoa(e.Stroke) + ": " + e.Msg
	}
	return e.Msg
}

// Source says which strokes an element of the reading came from, and their
// bounding box.
type Source struct {
	// ID is a circle or a segment of the reading.
	ID       string
	Strokes  []int // indices into the input, ascending
	Min, Max spatial.Point
}

// Leftover is a group of strokes that belongs to no element: a stain, a
// rectangle, a letter far from its ring. Circle is the circle it is in, or
// the nearest one; "" when there is none. Each leftover of a circle with a
// start marker is also a Missing doubt there.
type Leftover struct {
	Circle   string
	Strokes  []int
	Min, Max spatial.Point
}

// IssueKind is a problem of a circle that is not a doubted boundary.
type IssueKind int

const (
	NoStart       IssueKind = iota + 1 // no start marker found
	ManyStarts                         // more than one; none is chosen
	OpenRing                           // the ring has a gap of more than openGap
	DoubtfulStart                      // a letter is beside it, so it may be one, or another cross may be it; inside a word it is not taken
	ExtraInk                           // a stroke of the ring has more than the ring in it
	SameCentre                         // it has the centre of a larger circle, and they are not two lines of one
	DoubtfulRings                      // it is read as two lines of one circle, and may be a circle in another
)

// Issue is an IssueKind at a circle.
type Issue struct {
	Kind IssueKind
	ID   string
}

// Result is what Recognize read.
//
// Circles are r1, r2, … from the largest, and the segments of r1 are r1-s1,
// r1-s2, … in reading order. A circle without a clear start marker has NaN
// as its Start, so that the gate refuses it whatever texts are filled in.
//
// The gate sees the Reading alone. OpenRing does not stop it and is in no
// doubt, so whoever shows a Result must show the Issues too.
type Result struct {
	// Reading has empty texts, so it does not lower as it is: see Fill.
	Reading recoggate.Reading
	// Rings and Starts have one source per circle (Starts none for a circle
	// without a marker), Segments one per segment, and Centres one for each
	// circle with strokes at its centre, whose text a person must type.
	Rings, Starts, Segments, Centres []Source
	// Doubles are the circles that are drawn with two lines. Both are in the
	// source of the ring.
	Doubles   []Double
	Leftovers []Leftover
	Issues    []Issue
}

// Recognize reads strokes. The error, if any, is an *Error.
func Recognize(strokes []Stroke) (Result, error) {
	if len(strokes) == 0 {
		return Result{}, &Error{Empty, -1, "no strokes"}
	}
	if len(strokes) > MaxStrokes {
		return Result{}, &Error{TooLarge, -1, "more than " + strconv.Itoa(MaxStrokes) + " strokes"}
	}
	total := 0
	for i, s := range strokes {
		if len(s) == 0 {
			return Result{}, &Error{Empty, i, "a stroke has no points"}
		}
		if total += len(s); total > MaxPoints {
			return Result{}, &Error{TooLarge, i, "more than " + strconv.Itoa(MaxPoints) + " points"}
		}
	}
	for i, s := range strokes {
		for _, p := range s {
			// Written so that NaN fails too.
			if !(math.Abs(p.X) <= MaxCoord && math.Abs(p.Y) <= MaxCoord && math.Abs(p.T) <= math.MaxFloat64) {
				return Result{}, &Error{BadNumber, i, "a point is not finite or beyond the largest coordinate"}
			}
		}
	}
	r := newReader(strokes)
	if !r.findRings() || !r.findStarts() {
		return Result{}, tooComplex()
	}
	res := r.read()
	if r.work > maxWork {
		return Result{}, tooComplex()
	}
	if len(r.rings) == 0 {
		return res, &Error{NoCircle, -1, "no circle found"}
	}
	return res, nil
}

func tooComplex() *Error {
	return &Error{TooComplex, -1, "too many strokes that could be circles, start markers or letters"}
}

// reader works on strokes scaled into the unit square, so that no threshold
// depends on where or how large the drawing is.
type reader struct {
	in      []Stroke
	origin  spatial.Point
	scale   float64
	shapes  []shape
	own     []fit // of a stroke that can be a piece of a ring, by itself
	rings   []*ring
	crosses []cross
	taken   []bool // strokes that belong to an element
	work    int
}

func newReader(in []Stroke) *reader {
	lo, hi := boundsOf(in, nil)
	r := &reader{in: in, origin: spatial.Point{X: (lo.X + hi.X) / 2, Y: (lo.Y + hi.Y) / 2}, scale: math.Max(hi.X-lo.X, hi.Y-lo.Y), taken: make([]bool, len(in))}
	if r.scale == 0 {
		r.scale = 1
	}
	r.shapes = make([]shape, len(in))
	for i, s := range in {
		pts := make([]spatial.Point, len(s))
		for k, p := range s {
			pts[k] = spatial.Point{X: (p.X - r.origin.X) / r.scale, Y: (p.Y - r.origin.Y) / r.scale}
		}
		r.shapes[i] = newShape(pts)
	}
	return r
}

// out maps a point of the unit square back to the drawing.
func (r *reader) out(p spatial.Point) spatial.Point {
	return spatial.Point{X: r.origin.X + p.X*r.scale, Y: r.origin.Y + p.Y*r.scale}
}

// boundsOf returns the bounding box of the strokes idx, or of all for nil.
func boundsOf(in []Stroke, idx []int) (lo, hi spatial.Point) {
	lo, hi = spatial.Point{X: math.Inf(1), Y: math.Inf(1)}, spatial.Point{X: math.Inf(-1), Y: math.Inf(-1)}
	add := func(s Stroke) {
		for _, p := range s {
			lo.X, lo.Y = math.Min(lo.X, p.X), math.Min(lo.Y, p.Y)
			hi.X, hi.Y = math.Max(hi.X, p.X), math.Max(hi.Y, p.Y)
		}
	}
	if idx == nil {
		for _, s := range in {
			add(s)
		}
	}
	for _, i := range idx {
		add(in[i])
	}
	return lo, hi
}
