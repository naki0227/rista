package recogeval

import (
	"reflect"
	"testing"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
)

// TestTwoPeople: where a segment holds two statements or half of one, the
// hasty person types one whole statement and the exact one what is there.
func TestTwoPeople(t *testing.T) {
	c := spatial.Circle{ID: "c1", Radius: 100, Start: spatial.Point{Y: -100}, Label: "FUNC f()"}
	for i, a := range []float64{90, 200} {
		c.Segments = append(c.Segments, spatial.Segment{ID: "c1-" + string(rune('1'+i)), At: polar(c.Center, 100, a), Text: []string{"a = 1", "bcd"}[i]})
	}
	d := spatial.Diagram{Circles: []spatial.Circle{c}}
	ink := Ink(d, Pen{Pieces: 1, Fill: 0.6, Large: 0.1}, 1)
	good, err := recogstroke.Recognize(ink.Strokes)
	if err != nil || len(good.Segments) != 2 {
		t.Fatalf("%+v %v", good, err)
	}
	first, second := good.Segments[0].Strokes, good.Segments[1].Strokes
	for name, x := range map[string]struct {
		strokes      [][]int
		hasty, exact map[string]string
	}{
		"right":  {[][]int{first, second}, map[string]string{"r1": "FUNC f()", "r1-s1": "a = 1", "r1-s2": "bcd"}, map[string]string{"r1": "FUNC f()", "r1-s1": "a = 1", "r1-s2": "bcd"}},
		"merged": {[][]int{append(append([]int(nil), second...), first...)}, map[string]string{"r1": "FUNC f()", "r1-s1": "a = 1"}, map[string]string{"r1": "FUNC f()", "r1-s1": "a = 1 bcd"}},
		"split":  {[][]int{first[:1], first[1:]}, map[string]string{"r1": "FUNC f()", "r1-s1": "a = 1", "r1-s2": "a = 1"}, map[string]string{"r1": "FUNC f()", "r1-s1": "a", "r1-s2": "= 1"}},
	} {
		res := good
		q := good.Reading.Diagram.Circles[0]
		q.Segments = q.Segments[:len(x.strokes)]
		res.Reading.Diagram.Circles = []spatial.Circle{q}
		res.Segments = nil
		for i, s := range x.strokes {
			res.Segments = append(res.Segments, recogstroke.Source{ID: good.Segments[i].ID, Strokes: s})
		}
		var row StrokeRow
		hasty := row.compare(d, ink, res)
		if !reflect.DeepEqual(hasty, x.hasty) {
			t.Errorf("%s: hasty %v", name, hasty)
		}
		if exact := ink.exact(res, hasty); !reflect.DeepEqual(exact, x.exact) {
			t.Errorf("%s: exact %v", name, exact)
		}
	}
}
