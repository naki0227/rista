// Package spatial lowers recognized magic-circle data to the common AST.
//
// Statements are written along a circle's circumference and read clockwise
// from its start marker ᛭; a circle drawn inside another is a block of the
// outer one (see specification/spatial-grammar.md). Geometry decides only
// the reading order and the nesting; each segment's text is parsed with the
// linear grammar, so the result is the same AST the linear front end
// produces.
package spatial

import (
	"math"
	"sort"
	"strconv"
)

// Point is a position in a y-down plane (as in SVG), so increasing angle
// from the centre is clockwise on screen.
type Point struct{ X, Y float64 }

// Segment is one statement written on the circumference. At is the anchor
// where the text starts; ID is a stable identifier used in diagnostics.
type Segment struct {
	ID   string
	At   Point
	Text string
}

// Circle is a recognized circle with its start marker and segments. ID
// names it in diagnostics; it may be empty for a diagram of one circle.
// Label is the text written at the centre: a function's signature
// (FUNC name(params) [Type]) makes the circle that function's body.
type Circle struct {
	ID       string
	Label    string
	Center   Point
	Radius   float64
	Start    Point
	Segments []Segment
}

// Provisional tolerances (specification/spatial-grammar.md). An anchor is on
// the circle when its distance from the centre is within RadiusTolerance of
// the radius, relative to the radius. Two anchors, or an anchor and the
// start marker, closer than MinAngleGap (radians) are ambiguous.
const (
	RadiusTolerance = 0.15
	MinAngleGap     = 3 * math.Pi / 180
	maxIDLength     = 64
)

// Error is a geometric or structural problem in circle data.
type Error struct {
	ID     string // segment ID, or "" for a circle
	Circle string // circle ID when ID is ""; may be empty
	Msg    string
}

func (e *Error) Error() string {
	switch {
	case e.ID != "":
		return "segment " + e.ID + ": " + e.Msg
	case e.Circle != "":
		return "circle " + e.Circle + ": " + e.Msg
	}
	return "circle: " + e.Msg
}

func finite(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func validID(id string) bool {
	if id == "" || len(id) > maxIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// clockwise returns the clockwise angle of p around c, measured from the
// direction of from, in [0, 2π).
func clockwise(c, from, p Point) float64 {
	d := math.Atan2(p.Y-c.Y, p.X-c.X) - math.Atan2(from.Y-c.Y, from.X-c.X)
	d = math.Mod(d, 2*math.Pi)
	if d < 0 {
		d += 2 * math.Pi
	}
	return d
}

func (c Circle) onCircle(p Point) bool {
	return math.Abs(math.Hypot(p.X-c.Center.X, p.Y-c.Center.Y)-c.Radius) <= RadiusTolerance*c.Radius
}

// deg formats a non-negative angle in degrees with one decimal. It avoids
// strconv.FormatFloat, which adds float formatting to the TinyGo build.
func deg(rad float64) string {
	tenths := int(math.Round(rad * 1800 / math.Pi))
	return strconv.Itoa(tenths/10) + "." + strconv.Itoa(tenths%10) + "°"
}

// item is a segment or a child circle placed on a circle's reading order.
type item struct {
	seg   *Segment
	child *node
	angle float64
	name  string // for diagnostics: "segment s1" or "circle c2"
}

// check validates the circle's own geometry.
func (c Circle) check() error {
	if !finite(c.Center.X, c.Center.Y, c.Radius, c.Start.X, c.Start.Y) || c.Radius <= 0 {
		return &Error{Circle: c.ID, Msg: "centre, radius and start marker must be finite and the radius positive"}
	}
	if !c.onCircle(c.Start) {
		return &Error{Circle: c.ID, Msg: "start marker ᛭ is not on the circumference"}
	}
	return nil
}

// order validates the segments of n and returns them with n's child
// circles in reading order.
func (n *node) order(seen map[string]bool) ([]item, error) {
	c := n.circle
	items := make([]item, 0, len(c.Segments)+len(n.children))
	for i := range c.Segments {
		s := &c.Segments[i]
		if !validID(s.ID) {
			return nil, &Error{Msg: "segment IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if seen[s.ID] {
			return nil, &Error{ID: s.ID, Msg: "duplicate segment or circle ID"}
		}
		seen[s.ID] = true
		if !finite(s.At.X, s.At.Y) {
			return nil, &Error{ID: s.ID, Msg: "anchor must be finite"}
		}
		if !c.onCircle(s.At) {
			return nil, &Error{ID: s.ID, Msg: "anchor is not on the circumference"}
		}
		items = append(items, item{seg: s, angle: clockwise(c.Center, c.Start, s.At), name: "segment " + s.ID})
	}
	for _, ch := range n.children {
		// A child at the centre has no direction, so no place in the order.
		if math.Hypot(ch.circle.Center.X-c.Center.X, ch.circle.Center.Y-c.Center.Y) < RadiusTolerance*c.Radius {
			return nil, &Error{Circle: ch.circle.ID, Msg: "centre is too close to the centre of circle " + c.ID + ", so its place in the order is ambiguous"}
		}
		name := "circle " + ch.circle.ID
		if ch.rect != nil {
			name = "rectangle " + ch.circle.ID
		}
		items = append(items, item{child: ch, angle: clockwise(c.Center, c.Start, ch.circle.Center), name: name})
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].angle < items[j].angle })
	for i, it := range items {
		if it.angle < MinAngleGap || it.angle > 2*math.Pi-MinAngleGap {
			return nil, itemError(it, "is within "+deg(MinAngleGap)+" of the start marker, so its order is ambiguous")
		}
		if i > 0 && it.angle-items[i-1].angle < MinAngleGap {
			return nil, itemError(it, "is within "+deg(MinAngleGap)+" of "+items[i-1].name+", so their order is ambiguous")
		}
	}
	return items, nil
}

func itemError(it item, msg string) error {
	if it.seg != nil {
		return &Error{ID: it.seg.ID, Msg: "anchor " + msg}
	}
	return &Error{Circle: it.child.circle.ID, Msg: "centre " + msg}
}
