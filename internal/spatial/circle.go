// Package spatial lowers recognized magic-circle data to the common AST.
//
// Phase 1 supports one circle: its statements are written along the
// circumference and read clockwise from the start marker ᛭ (see
// specification/spatial-grammar.md). Geometry decides only the reading order;
// each segment's text is parsed with the linear statement grammar, so the
// result is the same AST the linear front end produces.
package spatial

import (
	"math"
	"sort"
	"strconv"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/syntax"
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

// Circle is a recognized circle with its start marker and segments.
type Circle struct {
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
	ID  string // segment ID, or "" for the circle itself
	Msg string
}

func (e *Error) Error() string {
	if e.ID == "" {
		return "circle: " + e.Msg
	}
	return "segment " + e.ID + ": " + e.Msg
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

// Order validates the geometry and returns the segments in reading order.
func Order(c Circle) ([]Segment, error) {
	if !finite(c.Center.X, c.Center.Y, c.Radius, c.Start.X, c.Start.Y) || c.Radius <= 0 {
		return nil, &Error{Msg: "centre, radius and start marker must be finite and the radius positive"}
	}
	if !c.onCircle(c.Start) {
		return nil, &Error{Msg: "start marker ᛭ is not on the circumference"}
	}
	if len(c.Segments) == 0 {
		return nil, &Error{Msg: "no statements on the circumference"}
	}

	type placed struct {
		seg   Segment
		angle float64
	}
	seen := map[string]bool{}
	order := make([]placed, 0, len(c.Segments))
	for _, s := range c.Segments {
		if !validID(s.ID) {
			return nil, &Error{Msg: "segment IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if seen[s.ID] {
			return nil, &Error{ID: s.ID, Msg: "duplicate segment ID"}
		}
		seen[s.ID] = true
		if !finite(s.At.X, s.At.Y) {
			return nil, &Error{ID: s.ID, Msg: "anchor must be finite"}
		}
		if !c.onCircle(s.At) {
			return nil, &Error{ID: s.ID, Msg: "anchor is not on the circumference"}
		}
		a := clockwise(c.Center, c.Start, s.At)
		if a < MinAngleGap || a > 2*math.Pi-MinAngleGap {
			return nil, &Error{ID: s.ID, Msg: "anchor is within " + deg(MinAngleGap) + " of the start marker, so its order is ambiguous"}
		}
		order = append(order, placed{s, a})
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].angle < order[j].angle })
	segs := make([]Segment, len(order))
	for i, p := range order {
		if i > 0 && p.angle-order[i-1].angle < MinAngleGap {
			return nil, &Error{ID: p.seg.ID, Msg: "anchor is within " + deg(MinAngleGap) + " of segment " + order[i-1].seg.ID + ", so their order is ambiguous"}
		}
		segs[i] = p.seg
	}
	return segs, nil
}

// Lower validates the circle and returns its program.
func Lower(c Circle) (*ast.Program, error) {
	segs, err := Order(c)
	if err != nil {
		return nil, err
	}
	prog := &ast.Program{}
	for _, s := range segs {
		stmt, err := syntax.ParseStmt(s.ID, s.Text)
		if err != nil {
			return nil, err
		}
		prog.Stmts = append(prog.Stmts, stmt)
	}
	return prog, nil
}
