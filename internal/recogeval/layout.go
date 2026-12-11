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
	childDistance = 0.5 // child centre, as a fraction of the parent radius
	layoutSafety  = 1.08
)

// sized is a tree with the radius it needs (measure in web/layout.mjs).
type sized struct {
	tree     *spatial.Tree
	radius   float64
	children []*sized // one per item; nil for a text item
}

// round rounds to 0.01 as Math.round(v * 100) / 100 does: halves go up,
// also for negative values, unlike math.Round.
func round(v float64) float64 { return math.Floor(v*100+0.5) / 100 }

func angles(n int) []float64 {
	at := make([]float64, n)
	for i := range at {
		at[i] = float64((i+1)*360) / float64(n+1)
	}
	return at
}

func measure(t *spatial.Tree) *sized {
	s := &sized{tree: t, children: make([]*sized, len(t.Items))}
	n := len(t.Items)
	// The label length is that of a JS string: UTF-16 code units.
	s.radius = math.Max(46, float64(14*n))
	s.radius = math.Max(s.radius, float64(9*len(utf16.Encode([]rune(t.Label)))))
	at := angles(n)
	var kids []int
	for i, it := range t.Items {
		if it.Child != nil {
			s.children[i] = measure(it.Child)
			kids = append(kids, i)
		}
	}
	tol := spatial.RadiusTolerance
	for _, i := range kids {
		s.radius = math.Max(s.radius, layoutSafety*s.children[i].radius*(1+tol)/(1-tol-childDistance))
	}
	for a := 0; a < len(kids); a++ {
		for b := a + 1; b < len(kids); b++ {
			i, j := kids[a], kids[b]
			gap := (at[j] - at[i]) * math.Pi / 180
			chord := 2 * childDistance * math.Sin(math.Min(gap, 2*math.Pi-gap)/2)
			need := layoutSafety * (s.children[i].radius + s.children[j].radius) * (1 + tol) / chord
			s.radius = math.Max(s.radius, need)
		}
	}
	return s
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
		if items[i].Child != nil {
			i++
			continue
		}
		j := i
		for j < len(items) && items[j].Child == nil {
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
	var place func(s *sized, center spatial.Point)
	place = func(s *sized, center spatial.Point) {
		count++
		id := "c" + strconv.Itoa(count)
		idx := len(d.Circles)
		d.Circles = append(d.Circles, spatial.Circle{
			ID: id, Label: s.tree.Label, Center: center, Radius: round(s.radius),
			Start: spatial.Point{X: center.X, Y: round(center.Y - s.radius)},
		})
		at := packed(s.tree.Items, angles(len(s.tree.Items)), gap)
		for i, it := range s.tree.Items {
			if s.children[i] != nil {
				place(s.children[i], polar(center, childDistance*s.radius, at[i]))
				continue
			}
			seg := spatial.Segment{ID: id + "-" + strconv.Itoa(i+1), At: polar(center, s.radius, at[i]), Text: it.Text}
			d.Circles[idx].Segments = append(d.Circles[idx].Segments, seg)
		}
	}
	place(measure(t), spatial.Point{})
	return d
}
