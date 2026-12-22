package recogeval

import (
	"math"
	"sort"
	"strconv"

	"github.com/naki0227/rista/internal/spatial"
)

// DoubtKind says what is wrong with a boundary that a recognizer doubts. A
// boundary is a segment of a circle or a field of a rectangle. The zero
// value is not a kind, so that a forgotten one is refused.
type DoubtKind int

const (
	// Missing: a boundary may have been drawn that the reading lacks.
	Missing DoubtKind = iota + 1
	// Extra: a boundary of the reading may not have been drawn as one (a
	// stain, a decoration, or one statement read as two).
	Extra
)

// Doubt is one place where the recognizer suspects its own boundaries
// (ADR 0020, D0020-12). It holds no guess of the text: the gate cannot try
// what the program would be, so every doubt needs a person's look.
type Doubt struct {
	Kind DoubtKind
	// ID names the circle or the rectangle that may lack a boundary
	// (Missing; "" is the circle of a one-circle diagram without an ID),
	// or the segment or the field that may be too many (Extra).
	ID string
	// At is the place of a missing boundary, as a fraction in [0, 1) of
	// the reading order: the clockwise turn from the start marker of a
	// circle, or the way down from the top side of a rectangle. So it
	// stays the same when the drawing is moved, turned or scaled. An
	// extra boundary has its place already, its anchor, and At must be 0.
	At float64
}

// maxDoubts bounds the doubts of a reading, as maxAlternatives does.
const maxDoubts = 1000

// checkDoubts refuses malformed doubts: a recognizer that names a place
// that is not there cannot be shown to a person, and dropping the doubt
// would pass it silently.
func (g *gate) checkDoubts() (Verdict, bool) {
	reject := func(id, reason string) (Verdict, bool) {
		v := Verdict{Kind: Reject, Reason: reason}
		if id != "" {
			v.IDs = []string{clean(id)}
		}
		return v, true
	}
	if len(g.r.Doubts) > maxDoubts {
		return reject("", "more than "+strconv.Itoa(maxDoubts)+" doubted boundaries")
	}
	t := g.targets()
	// A circle without an ID is valid only alone; targets leaves it out.
	if cs := g.r.Diagram.Circles; len(cs) == 1 && cs[0].ID == "" {
		t[""] = target{0, -1, false}
	}
	seen := make(map[Doubt]bool, len(g.r.Doubts))
	for _, d := range g.r.Doubts {
		if d.Kind != Missing && d.Kind != Extra {
			return reject(d.ID, "a doubted boundary must be missing or extra")
		}
		tg, ok := t[d.ID]
		if !ok {
			return reject(d.ID, "a doubted boundary at an element that the reading does not have")
		}
		if shape := tg.seg < 0; shape != (d.Kind == Missing) {
			return reject(d.ID, "a missing boundary must name a circle or a rectangle, an extra one a segment or a field")
		}
		if !(d.At >= 0 && d.At < 1) { // NaN too
			return reject(d.ID, "the place of a missing boundary must be at least 0 and less than 1")
		}
		if d.Kind == Extra && d.At != 0 {
			return reject(d.ID, "an extra boundary is at its anchor and has no other place")
		}
		if seen[d] {
			return reject(d.ID, "the same doubted boundary twice")
		}
		seen[d] = true
	}
	return Verdict{}, false
}

// doubts sends every doubted place to a person.
func (g *gate) doubts() {
	for _, d := range g.r.Doubts {
		if d.Kind == Missing {
			g.flag("a boundary may be missing", d.ID)
		} else {
			g.flag("a boundary may be one too many", d.ID)
		}
	}
}

// turnOf is the place of p on c for a Missing doubt: the clockwise turn
// from the start marker, in [0, 1).
func turnOf(c spatial.Circle, p spatial.Point) float64 {
	a := math.Atan2(p.Y-c.Center.Y, p.X-c.Center.X) - math.Atan2(c.Start.Y-c.Center.Y, c.Start.X-c.Center.X)
	return within(a/(2*math.Pi) - math.Floor(a/(2*math.Pi)))
}

// downOf is the place of p in r for a Missing doubt: how far down from the
// top side, in [0, 1). An anchor may lie a little outside.
func downOf(r spatial.Rect, p spatial.Point) float64 {
	o, dx, dy := r.Corners[0], r.Corners[3].X-r.Corners[0].X, r.Corners[3].Y-r.Corners[0].Y
	return within(((p.X-o.X)*dx + (p.Y-o.Y)*dy) / (dx*dx + dy*dy))
}

func within(f float64) float64 {
	return math.Max(0, math.Min(f, math.Nextafter(1, 0)))
}

// doubter raises the doubts of the simulated recognizer. It draws from its
// own random numbers, one per boundary whatever the rates are: the reading
// without its doubts does not depend on the rates, and a higher rate raises
// every doubt of a lower one and more.
type doubter struct {
	missed, spurious float64
	draw             func() float64
	out              []Doubt
}

func newDoubter(n Noise) *doubter {
	return &doubter{missed: n.DoubtRate, spurious: n.FalseDoubtRate, draw: newRand(n.Seed ^ doubtSeed).Float64}
}

// doubtSeed separates the random numbers of the doubts from the others.
const doubtSeed = 0x646f756274

func (d *doubter) dropped(id string, at float64) {
	if d.draw() < d.missed {
		d.out = append(d.out, Doubt{Kind: Missing, ID: id, At: at})
	}
}

func (d *doubter) kept(id string) {
	if d.draw() < d.spurious {
		d.out = append(d.out, Doubt{Kind: Extra, ID: id})
	}
}

// doubts returns the doubts without repeats: two boundaries missed at one
// place are one doubt.
func (d *doubter) doubts() []Doubt {
	sort.Slice(d.out, func(i, j int) bool {
		a, b := d.out[i], d.out[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.At < b.At
	})
	var out []Doubt
	for i, x := range d.out {
		if i == 0 || x != d.out[i-1] {
			out = append(out, x)
		}
	}
	return out
}
