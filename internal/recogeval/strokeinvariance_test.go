package recogeval

import (
	"math"
	"reflect"
	"sort"
	"testing"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// TestStrokesInvariant: the order of the strokes and the angle of the page
// say nothing about the structure. The drawings of the evaluation have more
// variety than the ones of package recogstroke.
func TestStrokesInvariant(t *testing.T) {
	all, _ := strokePrograms(t)
	var plain []Program
	for i, p := range all {
		if fullRun() || i%8 == 0 {
			plain = append(plain, p)
		}
	}
	// shape is what is compared: which strokes make each element, whatever
	// the IDs are, and the number of doubts and issues. name[i] is what
	// stroke i is called.
	shape := func(res recogstroke.Result, name []int) (out [][][]int) {
		list := func(n int, strokes func(int) []int) {
			var g [][]int
			for i := 0; i < n; i++ {
				var q []int
				for _, k := range strokes(i) {
					q = append(q, name[k])
				}
				sort.Ints(q)
				g = append(g, q)
			}
			sort.Slice(g, func(a, b int) bool { return g[a][0] < g[b][0] })
			out = append(out, g)
		}
		for _, ss := range [][]recogstroke.Source{res.Rings, res.Starts, res.Segments, res.Centres} {
			list(len(ss), func(i int) []int { return ss[i].Strokes })
		}
		list(len(res.Leftovers), func(i int) []int { return res.Leftovers[i].Strokes })
		return append(out, [][]int{{len(res.Reading.Doubts), len(res.Issues)}})
	}
	for _, c := range StrokeConditions() {
		order, turned, ids := 0, 0, 0
		for _, p := range plain {
			prog, err := syntax.ParseIn(p.Source, p.Pack)
			if err != nil {
				t.Fatal(err)
			}
			in := Ink(Layout(spatial.FromProgramIn(prog, p.Pack)), c.Pen, seedFor(p, 0)).Strokes
			n := len(in)
			same, back := make([]int, n), make([]int, n)
			mixed, turn := make([]recogstroke.Stroke, n), make([]recogstroke.Stroke, n)
			s, co := math.Sincos(math.Pi / 4)
			for i := range in {
				same[i], back[i] = i, n-1-i
				mixed[i] = in[n-1-i]
				for _, q := range in[i] {
					turn[i] = append(turn[i], recogstroke.Point{X: co*q.X - s*q.Y, Y: s*q.X + co*q.Y})
				}
			}
			a, _ := recogstroke.Recognize(in)
			b, _ := recogstroke.Recognize(mixed)
			d, _ := recogstroke.Recognize(turn)
			want := shape(a, same)
			if !reflect.DeepEqual(shape(b, back), want) {
				order++
			}
			if !reflect.DeepEqual(shape(d, same), want) {
				turned++
			} else if len(a.Rings) > 0 && !reflect.DeepEqual(strokesOf(a.Rings), strokesOf(d.Rings)) {
				ids++
			}
		}
		if order+turned+ids > 0 {
			t.Errorf("%s: of %d drawings, %d read otherwise in another order, %d turned by 45°, and %d with other IDs", c.Name, len(plain), order, turned, ids)
		}
	}
}

func strokesOf(ss []recogstroke.Source) (out [][]int) {
	for _, s := range ss {
		out = append(out, s.Strokes)
	}
	return out
}
