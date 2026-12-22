// Package drawtest draws the small diagrams that the tests of recoggate and
// of recogeval share. Only tests import it.
package drawtest

import (
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/spatial"
)

// At is the point at deg degrees clockwise from the top of a circle.
func At(c spatial.Point, r, deg float64) spatial.Point {
	a := deg * math.Pi / 180
	return spatial.Point{X: c.X + r*math.Sin(a), Y: c.Y - r*math.Cos(a)}
}

// Ring is a circle of radius 100 at the origin with texts at the angles.
func Ring(texts []string, degs ...float64) spatial.Diagram {
	o := spatial.Point{}
	c := spatial.Circle{ID: "c", Center: o, Radius: 100, Start: At(o, 100, 0)}
	for i, t := range texts {
		c.Segments = append(c.Segments, spatial.Segment{ID: "s" + strconv.Itoa(i+1), At: At(o, 100, degs[i]), Text: t})
	}
	return spatial.Diagram{Circles: []spatial.Circle{c}}
}

// RectRing is one circle of radius 100 holding a STRUCT P rectangle (80
// wide, 40 high, its centre at (0, 30)) with two fields whose anchors are at
// these heights below its top side.
func RectRing(down1, down2 float64) spatial.Diagram {
	o := spatial.Point{}
	r := spatial.Rect{ID: "r", Label: "STRUCT P",
		Corners: [4]spatial.Point{{X: -40, Y: 10}, {X: 40, Y: 10}, {X: 40, Y: 50}, {X: -40, Y: 50}},
		Fields: []spatial.Segment{
			{ID: "f1", At: spatial.Point{X: -34, Y: 10 + down1}, Text: "a Int"},
			{ID: "f2", At: spatial.Point{X: -34, Y: 10 + down2}, Text: "b Int"},
		}}
	return spatial.Diagram{
		Circles: []spatial.Circle{{ID: "c", Center: o, Radius: 100, Start: At(o, 100, 0)}},
		Rects:   []spatial.Rect{r},
	}
}
