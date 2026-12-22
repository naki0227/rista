package recogeval

import (
	"math"
	"strconv"
	"unicode/utf16"

	"github.com/naki0227/rista/internal/spatial"
)

// The constants of web/layout.mjs. The page lays a circle tree out with
// them, so the evaluation measures the same margins that a person sees.
const (
	layoutSafety = 1.08
	minRadius    = 46
	letterSize   = 4.6 // the least size of a letter on a ring
	labelRoom    = 0.2 // of the radius, around the centre of a circle with a signature
	boxLine      = 18  // a line of a STRUCT rectangle
	boxPad       = 8   // above the label and below the last field, together
	boxChar      = 9   // the width of a character
	boxMinWidth  = 60
)

// What measure tries: the letters a child counts as on the ring, and the
// distance of its centre as a fraction of the radius.
var (
	childWeights      = []float64{4, 8, 16, 32}
	childDistances    = []float64{0.3, 0.4, 0.5, 0.6}
	childDistancesOfL = []float64{0.5, 0.55, 0.6} // with a signature
)

// sized is a tree with the radius it needs (measure in web/layout.mjs).
type sized struct {
	tree     *spatial.Tree
	box      *spatial.TreeStruct // a STRUCT rectangle instead of a circle
	w, h     float64             // of box
	radius   float64
	children []*sized  // one per item; nil for a text item
	at       []float64 // the angle of each item
	distance float64   // of the children, of the radius
	scale    float64   // how much larger than radius it is drawn, in its parent
}

// measureBox sizes a STRUCT rectangle (box in web/layout.mjs): the label on
// the top line and one field per line below it. Its radius, half the
// diagonal, places it among the circles like a child circle.
func measureBox(r *spatial.TreeStruct) *sized {
	units := len(utf16.Encode([]rune(r.Label)))
	for _, f := range r.Fields {
		units = max(units, len(utf16.Encode([]rune(f))))
	}
	w := math.Max(boxMinWidth, float64(boxChar*units+16))
	h := float64(boxLine*(len(r.Fields)+1) + boxPad)
	return &sized{box: r, w: w, h: h, radius: math.Hypot(w, h) / 2, scale: 1}
}

// round rounds to 0.01 as Math.round(v * 100) / 100 does: halves go up,
// also for negative values, unlike math.Round.
func round(v float64) float64 { return math.Floor(v*100+0.5) / 100 }

// kid is a child of a circle: its place among the items and its radius with
// the safety.
type kid struct {
	i int
	r float64
}

// measure finds the radius a circle needs and where its items go: of the ways
// to place the children the one that is best for a small circle with large
// letters.
func measure(t *spatial.Tree) *sized {
	s := &sized{tree: t, children: make([]*sized, len(t.Items)), scale: 1}
	items := make([]textItem, len(t.Items))
	var kids []kid
	for i, it := range t.Items {
		switch {
		case it.Child != nil:
			s.children[i] = measure(it.Child)
		case it.Struct != nil:
			s.children[i] = measureBox(it.Struct)
		default:
			items[i].text = it.Text
			continue
		}
		items[i].kid = true
		kids = append(kids, kid{i, s.children[i].radius * layoutSafety})
	}
	// The label length is that of a JS string: UTF-16 code units.
	least := math.Max(minRadius, float64(9*len(utf16.Encode([]rune(t.Label)))))
	label := t.Label != ""
	weights, distances := childWeights, childDistances
	if label {
		distances = childDistancesOfL
	}
	if len(kids) == 0 {
		weights, distances = []float64{0}, []float64{0}
	}
	best := math.Inf(1)
	for _, w := range weights {
		at := share(items, w)
		letter := letterFits(items, at)
		ring := math.Max(least, letterSize/letter)
		for _, d := range distances {
			radius := around(kids, at, d, ring, label)
			if cost := radius / (letter * math.Sqrt(letter)); cost < best*0.999 {
				best = cost
				s.radius, s.at, s.distance = radius, at, d
			}
		}
	}
	for k, r := range grown(kids, s.at, s.distance, s.radius, label) {
		c := s.children[kids[k].i]
		c.scale = r / c.radius
	}
	return s
}

// around is the radius, at least radius, of a circle whose children lie at
// distance from its centre.
func around(kids []kid, at []float64, distance, radius float64, label bool) float64 {
	tol := spatial.RadiusTolerance
	for k, a := range kids {
		radius = math.Max(radius, a.r*(1+tol)/(1-tol-distance))
		if label {
			radius = math.Max(radius, a.r*(1+tol)/(distance-labelRoom))
		}
		for _, b := range kids[k+1:] {
			radius = math.Max(radius, (a.r+b.r)*(1+tol)/chord(at, a.i, b.i, distance))
		}
	}
	return radius
}

// grown returns the radii of the children in a circle of radius: the smaller
// ones grow to one size as far as the margins allow, and then each one that
// still has room, up to the largest.
func grown(kids []kid, at []float64, distance, radius float64, label bool) []float64 {
	if len(kids) == 0 {
		return nil
	}
	tol := spatial.RadiusTolerance
	room := 1 - tol - distance
	if label {
		room = math.Min(room, distance-labelRoom)
	}
	alone := room * radius / (1 + tol)
	both := func(a, b kid) float64 { return chord(at, a.i, b.i, distance) * radius / (1 + tol) }
	size := alone
	for k, a := range kids {
		for _, b := range kids[k+1:] {
			sum, large := both(a, b), math.Max(a.r, b.r)
			if sum/2 >= large {
				size = math.Min(size, sum/2)
			} else {
				size = math.Min(size, sum-large)
			}
		}
	}
	radii := make([]float64, len(kids))
	largest := 0.0
	for k, a := range kids {
		radii[k] = math.Max(a.r, size)
		largest = math.Max(largest, radii[k])
	}
	for k, a := range kids {
		most := math.Min(largest, alone)
		for j, b := range kids {
			if j != k {
				most = math.Min(most, both(a, b)-radii[j])
			}
		}
		radii[k] = math.Max(radii[k], most)
	}
	for k := range radii {
		radii[k] /= layoutSafety
	}
	return radii
}

// chord is the distance of the centres of items i and j in a circle of
// radius 1.
func chord(at []float64, i, j int, distance float64) float64 {
	gap := math.Abs(at[j]-at[i]) * math.Pi / 180
	return 2 * distance * math.Sin(math.Min(gap, 2*math.Pi-gap)/2)
}

func polar(c spatial.Point, r, degrees float64) spatial.Point {
	a := (degrees - 90) * math.Pi / 180
	return spatial.Point{X: round(c.X + r*math.Cos(a)), Y: round(c.Y + r*math.Sin(a))}
}

// Layout places a circle tree as web/layout.mjs does: the same radii,
// angles, rounding to 0.01 and IDs (c<n> for circles in pre-order, c<n>-<k>
// for the k-th item of circle c<n>). Lowering the result gives back the
// program the tree was made from. It is a copy of the JS and may drift from
// it; testdata/layout-golden.json pins both (scripts/check-recog-layout.mjs).
func Layout(t *spatial.Tree) spatial.Diagram { return layout(t, 0) }

// LayoutDense is Layout with every run of statements between two child
// circles packed gap degrees apart around the middle of the run, when gap is
// less than the page's spacing. Child circles and radii stay where Layout
// puts them, and a packed run stays inside the span the run had, so the
// reading order and the program are the same. It is not what the page
// draws: it is the evaluation's stand-in for a crowded hand drawing, where
// honest position noise can swap two anchors (ADR 0020, 段階 1).
func LayoutDense(t *spatial.Tree, gap float64) spatial.Diagram { return layout(t, gap) }

// packed returns the angles of the items with each run of statements
// packed gap degrees apart (LayoutDense).
func packed(items []spatial.TreeItem, at []float64, gap float64) []float64 {
	out := append([]float64(nil), at...)
	for i := 0; i < len(items); {
		if items[i].Child != nil || items[i].Struct != nil {
			i++
			continue
		}
		j := i
		for j < len(items) && items[j].Child == nil && items[j].Struct == nil {
			j++
		}
		if k := j - i; gap > 0 && k > 1 && gap < at[i+1]-at[i] {
			mid := (at[i] + at[j-1]) / 2
			for m := i; m < j; m++ {
				out[m] = mid + (float64(m-i)-float64(k-1)/2)*gap
			}
		}
		i = j
	}
	return out
}

func layout(t *spatial.Tree, gap float64) spatial.Diagram {
	var d spatial.Diagram
	count := 0
	var place func(s *sized, center spatial.Point, scale float64)
	place = func(s *sized, center spatial.Point, scale float64) {
		radius := s.radius * scale
		count++
		id := "c" + strconv.Itoa(count)
		if s.box != nil {
			d.Rects = append(d.Rects, placeBox(s, center, id, scale))
			return
		}
		idx := len(d.Circles)
		d.Circles = append(d.Circles, spatial.Circle{
			ID: id, Label: s.tree.Label, Center: center, Radius: round(radius),
			Start: spatial.Point{X: center.X, Y: round(center.Y - radius)},
		})
		at := packed(s.tree.Items, s.at, gap)
		for i, it := range s.tree.Items {
			if s.children[i] != nil {
				place(s.children[i], polar(center, s.distance*radius, at[i]), scale*s.children[i].scale)
				continue
			}
			seg := spatial.Segment{ID: id + "-" + strconv.Itoa(i+1), At: polar(center, radius, at[i]), Text: it.Text}
			d.Circles[idx].Segments = append(d.Circles[idx].Segments, seg)
		}
	}
	place(measure(t), spatial.Point{}, 1)
	return d
}

// placeBox draws a STRUCT rectangle upright around center: corners
// clockwise from the top left, scale times as large as box says, the fields anchored at the left of their
// lines (box in web/layout.mjs).
func placeBox(s *sized, center spatial.Point, id string, scale float64) spatial.Rect {
	w, h := s.w*scale, s.h*scale
	left, top := round(center.X-w/2), round(center.Y-h/2)
	right, bottom := round(center.X+w/2), round(center.Y+h/2)
	r := spatial.Rect{ID: id, Label: s.box.Label, Corners: [4]spatial.Point{
		{X: left, Y: top}, {X: right, Y: top}, {X: right, Y: bottom}, {X: left, Y: bottom},
	}}
	for k, f := range s.box.Fields {
		at := spatial.Point{X: round(left + 6*scale), Y: round(top + (boxPad/2+boxLine*(float64(k)+1.5))*scale)}
		r.Fields = append(r.Fields, spatial.Segment{ID: id + "-" + strconv.Itoa(k+1), At: at, Text: f})
	}
	return r
}
