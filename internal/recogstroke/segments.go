package recogstroke

import (
	"math"
	"sort"
	"strconv"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// Thresholds of the texts (試案). The strokes of a text have their middles
// between bandIn and bandOut of the radius. Valid circles keep the band of
// 0.85 to 1.15 clear of each other (spatial-grammar.md); letters are given a
// little more. The gap between two strokes is compared with the size of the
// letters beside it: below splitGap it is inside a text, from there on it is
// between two; from doubtFrom to doubtTo the choice is doubted.
const (
	bandIn, bandOut    = 0.85, 1.3
	ownBand            = 1.15 // beyond it only strokes that are close to one within
	highGap            = 0.5  // that close, of the larger of the two
	letterLarge        = 0.6  // the largest letter, of the radius
	doubtFrom, doubtTo = 1.5, 3.0
	splitGap           = 2.2
	lookAhead          = 5
	dotsAlone          = 0.03 // stands for the size of a letter, of the radius, on a ring with only dots
	groupGap           = 1.6  // between the strokes of one leftover or centre text
	centreReach        = 0.7  // how far a text at the centre goes, of the radius
	centreNear         = 0.1
	minSigma           = 0.005
)

// span is a stroke, or a text, seen from the centre of its ring: angles from
// the start marker.
type span struct {
	from, to float64
	size     float64
	strokes  []int
}

// read builds the result from the rings and their start markers.
func (r *reader) read() Result {
	var res Result
	onRing, rest := r.assign()
	for k, g := range r.rings {
		id := "r" + strconv.Itoa(k+1)
		c := spatial.Circle{ID: id, Center: r.out(g.c), Radius: g.r * r.scale, Start: spatial.Point{X: math.NaN(), Y: math.NaN()}}
		res.Rings = append(res.Rings, r.source(id, g.strokes))
		res.Reading.Sigma = math.Max(res.Reading.Sigma, math.Min(recoggate.MaxSigma, math.Max(minSigma, 2*g.rms)))
		switch {
		case g.start != nil:
			// On the fitted circle: the reading asks for that, and the
			// direction is what counts.
			c.Start = r.onto(g, angleOf(g.c, g.start.at))
			res.Starts = append(res.Starts, r.source(id, []int{g.start.a, g.start.b}))
		case g.starts > 1:
			res.Issues = append(res.Issues, Issue{ManyStarts, id})
		default:
			res.Issues = append(res.Issues, Issue{NoStart, id})
		}
		if g.gap > openGap {
			res.Issues = append(res.Issues, Issue{OpenRing, id})
		}
		texts, zero, doubts := r.split(g, onRing[k])
		for i, t := range texts {
			sid := id + "-s" + strconv.Itoa(i+1)
			c.Segments = append(c.Segments, spatial.Segment{ID: sid, At: r.onto(g, zero+t.from)})
			res.Segments = append(res.Segments, r.source(sid, t.strokes))
		}
		for _, d := range doubts {
			if d.Kind == recoggate.Extra {
				d.ID = id + d.ID
			} else {
				d.ID = id
			}
			res.Reading.Doubts = append(res.Reading.Doubts, d)
		}
		res.Reading.Diagram.Circles = append(res.Reading.Diagram.Circles, c)
	}
	for k := range rest {
		r.leftovers(&res, k, rest[k])
	}
	res.Reading.Doubts = unique(res.Reading.Doubts)
	return res
}

func (r *reader) onto(g *ring, a float64) spatial.Point {
	return r.out(spatial.Point{X: g.c.X + g.r*math.Cos(a), Y: g.c.Y + g.r*math.Sin(a)})
}

func (r *reader) source(id string, strokes []int) Source {
	s := append([]int(nil), strokes...)
	sort.Ints(s)
	lo, hi := boundsOf(r.in, s)
	return Source{ID: id, Strokes: s, Min: lo, Max: hi}
}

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
		offBand, offNear := math.Inf(1), math.Inf(1)
		for k, g := range r.rings {
			q := dist(s.mid, g.c) / g.r
			if q >= bandIn && q <= bandOut && s.size() <= letterLarge*g.r && math.Abs(q-1) < offBand {
				band, offBand = k, math.Abs(q-1)
			}
			if q < bandIn {
				in = k // the rings go from large to small
			}
			if d := math.Abs(dist(s.mid, g.c) - g.r); d < offNear {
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
	for _, h := range outer {
		at := &rest[h.near]
		for _, i := range onRing[h.band] {
			if a, b := &r.shapes[h.i], &r.shapes[i]; apart(a, b) <= highGap*math.Max(a.size(), b.size()) {
				at = &onRing[h.band]
				break
			}
		}
		*at = append(*at, h.i)
	}
	return onRing, rest
}

// apart is the distance between two bounding boxes.
func apart(a, b *shape) float64 {
	dx := math.Max(0, math.Max(a.lo.X-b.hi.X, b.lo.X-a.hi.X))
	dy := math.Max(0, math.Max(a.lo.Y-b.hi.Y, b.lo.Y-a.hi.Y))
	return math.Hypot(dx, dy)
}

// split cuts the strokes on g into texts at the wide gaps, clockwise from
// the angle zero: the start marker, or without one the widest gap. The
// doubts have "-s<n>" as the ID of an Extra and nothing for a Missing.
func (r *reader) split(g *ring, strokes []int) (texts []span, zero float64, doubts []recoggate.Doubt) {
	if len(strokes) == 0 {
		return nil, 0, nil
	}
	seen := func(from float64) []span {
		out := make([]span, 0, len(strokes))
		for _, i := range strokes {
			s := &r.shapes[i]
			at := math.Mod(angleOf(g.c, s.mid)-from+4*math.Pi, 2*math.Pi)
			lo, hi := at, at
			for _, p := range s.pts {
				a := at + turn(from+at, angleOf(g.c, p))
				lo, hi = math.Min(lo, a), math.Max(hi, a)
			}
			out = append(out, span{lo, hi, s.size(), []int{i}})
		}
		sort.SliceStable(out, func(a, b int) bool { return out[a].from < out[b].from })
		return out
	}
	var all []span
	if g.start != nil {
		zero = angleOf(g.c, g.start.at)
		all = seen(zero)
	} else {
		all = seen(0)
		wide, end := -1.0, math.Inf(-1)
		for _, s := range all {
			end = math.Max(end, s.to)
		}
		end -= 2 * math.Pi
		for _, s := range all {
			if s.from-end > wide {
				wide, zero = s.from-end, (s.from+end)/2
			}
			end = math.Max(end, s.to)
		}
		all = seen(zero)
	}
	sizes := make([]float64, len(all))
	for k, s := range all {
		sizes[k] = s.size
	}
	sort.Float64s(sizes)
	usual := sizes[len(sizes)/2]
	if usual == 0 {
		usual = dotsAlone * g.r
	}
	for k, s := range all {
		if len(texts) == 0 {
			texts = append(texts, s)
			continue
		}
		t := &texts[len(texts)-1]
		// Against the smaller of the letters on both sides: neighbours that
		// were written in different sizes are two texts more often than one.
		// What is on the right is looked at for a few letters, since the next
		// stroke alone may be a dot or a dash. The larger side only counts
		// for the doubt.
		right := 0.0
		for _, n := range all[k:] {
			if n.from > s.from && (n.from-s.from)*g.r > lookAhead*math.Max(t.size, s.size) {
				break
			}
			right = math.Max(right, n.size)
		}
		small, large := math.Min(t.size, right), math.Max(t.size, right)
		if small == 0 {
			small, large = usual, math.Max(usual, large) // dots alone on a side say nothing
		}
		gap := (s.from - t.to) * g.r
		cut := !(gap < splitGap*small)
		if gap >= doubtFrom*small && gap < doubtTo*large {
			if cut {
				doubts = append(doubts, recoggate.Doubt{Kind: recoggate.Extra, ID: "-s" + strconv.Itoa(len(texts)+1)})
			} else if g.start != nil {
				doubts = append(doubts, recoggate.Doubt{Kind: recoggate.Missing, At: part((s.from + t.to) / 2)})
			}
		}
		if cut {
			texts = append(texts, s)
			continue
		}
		t.to, t.size = math.Max(t.to, s.to), math.Max(t.size, s.size)
		t.strokes = append(t.strokes, s.strokes...)
	}
	return texts, zero, doubts
}

// part is an angle from the start marker as a fraction of the turn, [0, 1).
func part(a float64) float64 {
	f := a / (2 * math.Pi)
	return math.Min(f-math.Floor(f), math.Nextafter(1, 0))
}

// unique sorts the doubts and drops repeats, which the gate refuses.
func unique(ds []recoggate.Doubt) []recoggate.Doubt {
	sort.Slice(ds, func(i, j int) bool {
		a, b := ds[i], ds[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.At < b.At
	})
	var out []recoggate.Doubt
	for i, d := range ds {
		if i == 0 || d != ds[i-1] {
			out = append(out, d)
		}
	}
	return out
}
