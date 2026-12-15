package spatial

import (
	"math"
	"strconv"
)

// Limits of a drawing that are not limits of lowering (docs/adr/0017-spatial-editor.md, 決定 2).
const (
	// MaxSegments bounds the segments of all circles together.
	MaxSegments = 1000
	// MaxCoord bounds the size of every coordinate and radius.
	MaxCoord = 1e7
)

// Shape is the structure the geometry of a drawing gives: the circle each circle or rectangle is
// directly inside ("" for an outermost circle), and the IDs of each circle's segments, child circles and
// rectangles in reading order, and of each rectangle's fields from the top down. Two drawings with the
// same shape and the same texts read as the same program.
type Shape struct {
	Parent map[string]string
	Order  map[string][]string
}

// Structure returns the shape of a drawing whose geometry is clear, or an *Error naming the first
// problem: an ID that is not valid or is used twice (circles, rectangles, segments and fields share the
// names), a coordinate that is not finite or not below MaxCoord in size, a radius that is not positive, a
// start marker or an anchor off its circumference, too many circles or segments, circles that touch or
// cross, a child at its parent's centre, or two items (or an item and the start marker) closer than
// MinAngleGap. A rectangle (rect.go) is placed by the circle around it, as tree does: it must be a
// rectangle with its corners clockwise, inside a circle, holding no circle, with its field anchors inside
// it and their lines clearly apart. A drawing that is not yet a whole program is clear all the same
// (決定 2): no circle, more than one outermost circle, an empty circle or rectangle, or texts that do not
// parse. It is the Go side of web/editor/structure.mjs; the circle file (internal/circlefile) uses it.
func Structure(d Diagram) (Shape, error) {
	if err := checkShapes(d.Circles, d.Rects); err != nil {
		return Shape{}, err
	}
	nodes := make([]*node, 0, len(d.Circles)+len(d.Rects))
	for _, c := range d.Circles {
		nodes = append(nodes, &node{circle: c})
	}
	for i := range d.Rects {
		nodes = append(nodes, &node{circle: d.Rects[i].circle(), rect: &d.Rects[i]})
	}
	parent := make([]int, len(nodes))
	for i, n := range nodes {
		parent[i] = -1
		for j, m := range nodes {
			if i == j {
				continue
			}
			contains, inside, apart := relation(m.circle, n.circle)
			if !contains && !inside && !apart {
				return Shape{}, &Error{Circle: n.circle.ID, Msg: "touches or crosses circle " + m.circle.ID + "; draw it clearly inside or clearly apart"}
			}
			if contains && (parent[i] < 0 || m.circle.Radius < nodes[parent[i]].circle.Radius) {
				parent[i] = j
			}
		}
	}
	shape := Shape{Parent: map[string]string{}, Order: map[string][]string{}}
	for i, p := range parent {
		n := nodes[i]
		shape.Parent[n.circle.ID] = ""
		if p < 0 {
			if n.rect != nil {
				return Shape{}, &Error{Circle: n.circle.ID, Msg: "the outermost shape must be a circle; draw the rectangle of a STRUCT inside it"}
			}
			continue
		}
		if nodes[p].rect != nil {
			return Shape{}, &Error{Circle: n.circle.ID, Msg: "is inside rectangle " + nodes[p].circle.ID + "; a rectangle holds only the fields of its STRUCT"}
		}
		shape.Parent[n.circle.ID] = nodes[p].circle.ID
		nodes[p].children = append(nodes[p].children, n)
	}
	for i, n := range nodes {
		depth := 1 // how many circles n is inside, counting n itself
		for p := parent[i]; p >= 0 && depth <= maxNesting; p = parent[p] {
			depth++
		}
		if depth > maxNesting {
			return Shape{}, &Error{Circle: n.circle.ID, Msg: "circles are nested more than " + strconv.Itoa(maxNesting) + " deep"}
		}
		if n.rect != nil {
			ids, err := n.rect.fieldOrder()
			if err != nil {
				return Shape{}, err
			}
			shape.Order[n.circle.ID] = ids
			continue
		}
		// The IDs were checked above, so order only measures the geometry.
		items, err := n.order(map[string]bool{})
		if err != nil {
			return Shape{}, err
		}
		ids := make([]string, len(items))
		for k, it := range items {
			if it.seg != nil {
				ids[k] = it.seg.ID
			} else {
				ids[k] = it.child.circle.ID
			}
		}
		shape.Order[n.circle.ID] = ids
	}
	return shape, nil
}

// checkShapes refuses what is wrong with a circle, a rectangle or an anchor by itself (see Structure).
func checkShapes(cs []Circle, rs []Rect) error {
	if len(cs) > maxCircles {
		return &Error{Msg: "more than " + strconv.Itoa(maxCircles) + " circles"}
	}
	if len(cs)+len(rs) > maxCircles {
		return &Error{Msg: "more than " + strconv.Itoa(maxCircles) + " circles and rectangles"}
	}
	names := map[string]bool{}
	segments := 0
	for _, c := range cs {
		if !validID(c.ID) {
			return &Error{Msg: "circle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if names[c.ID] {
			return &Error{Circle: c.ID, Msg: "duplicate segment or circle ID"}
		}
		names[c.ID] = true
		if !inRange(c.Center.X, c.Center.Y, c.Radius, c.Start.X, c.Start.Y) {
			return &Error{Circle: c.ID, Msg: "coordinates must be finite and smaller than 1e7 in size"}
		}
		if err := c.check(); err != nil {
			return err
		}
		if err := checkSegments(c.Segments, names); err != nil {
			return err
		}
		if segments += len(c.Segments); segments > MaxSegments {
			return &Error{Msg: "more than " + strconv.Itoa(MaxSegments) + " segments"}
		}
	}
	for _, r := range rs {
		if !validID(r.ID) {
			return &Error{Msg: "rectangle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if names[r.ID] {
			return &Error{Circle: r.ID, Msg: "duplicate segment, circle or rectangle ID"}
		}
		names[r.ID] = true
		for _, p := range r.Corners {
			if !inRange(p.X, p.Y) {
				return &Error{Circle: r.ID, Msg: "coordinates must be finite and smaller than 1e7 in size"}
			}
		}
		if err := r.check(); err != nil {
			return err
		}
		if err := checkSegments(r.Fields, names); err != nil {
			return err
		}
		if segments += len(r.Fields); segments > MaxSegments {
			return &Error{Msg: "more than " + strconv.Itoa(MaxSegments) + " segments"}
		}
	}
	return nil
}

// checkSegments refuses a segment or field whose ID is not valid or taken, or whose anchor is out of range.
func checkSegments(segs []Segment, names map[string]bool) error {
	for _, s := range segs {
		if !validID(s.ID) {
			return &Error{Msg: "segment IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if names[s.ID] {
			return &Error{ID: s.ID, Msg: "duplicate segment or circle ID"}
		}
		names[s.ID] = true
		if !inRange(s.At.X, s.At.Y) {
			return &Error{ID: s.ID, Msg: "coordinates must be finite and smaller than 1e7 in size"}
		}
	}
	return nil
}

func inRange(vs ...float64) bool {
	for _, v := range vs {
		if !finite(v) || math.Abs(v) >= MaxCoord {
			return false
		}
	}
	return true
}
