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

// Shape is the structure the geometry of a drawing gives: the circle each circle is directly inside
// ("" for an outermost circle), and the IDs of each circle's segments and child circles in reading
// order. Two drawings with the same shape and the same texts read as the same program.
type Shape struct {
	Parent map[string]string
	Order  map[string][]string
}

// Structure returns the shape of a drawing whose geometry is clear, or an *Error naming the first
// problem: an ID that is not valid or is used twice (circles and segments share the names), a
// coordinate that is not finite or not below MaxCoord in size, a radius that is not positive, a start
// marker or an anchor off its circumference, too many circles or segments, circles that touch or
// cross, a child at its parent's centre, or two items (or an item and the start marker) closer than
// MinAngleGap. A drawing that is not yet a whole program is clear all the same (決定 2): no circle,
// more than one outermost circle, an empty circle, or texts that do not parse. It is the Go side of
// web/editor/structure.mjs; the circle file (internal/circlefile) uses it.
func Structure(d Diagram) (Shape, error) {
	if err := checkShapes(d.Circles); err != nil {
		return Shape{}, err
	}
	cs := d.Circles
	parent := make([]int, len(cs))
	for i := range cs {
		parent[i] = -1
		for j := range cs {
			if i == j {
				continue
			}
			contains, inside, apart := relation(cs[j], cs[i])
			if !contains && !inside && !apart {
				return Shape{}, &Error{Circle: cs[i].ID, Msg: "touches or crosses circle " + cs[j].ID + "; draw it clearly inside or clearly apart"}
			}
			if contains && (parent[i] < 0 || cs[j].Radius < cs[parent[i]].Radius) {
				parent[i] = j
			}
		}
	}
	shape := Shape{Parent: map[string]string{}, Order: map[string][]string{}}
	nodes := make([]*node, len(cs))
	for i, c := range cs {
		nodes[i] = &node{circle: c}
	}
	for i, p := range parent {
		shape.Parent[cs[i].ID] = ""
		if p >= 0 {
			shape.Parent[cs[i].ID] = cs[p].ID
			nodes[p].children = append(nodes[p].children, nodes[i])
		}
	}
	for i, n := range nodes {
		depth := 1 // how many circles n is inside, counting n itself
		for p := parent[i]; p >= 0 && depth <= maxNesting; p = parent[p] {
			depth++
		}
		if depth > maxNesting {
			return Shape{}, &Error{Circle: n.circle.ID, Msg: "circles are nested more than " + strconv.Itoa(maxNesting) + " deep"}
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

// checkShapes refuses what is wrong with a circle or an anchor by itself (see Structure).
func checkShapes(cs []Circle) error {
	if len(cs) > maxCircles {
		return &Error{Msg: "more than " + strconv.Itoa(maxCircles) + " circles"}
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
		for _, s := range c.Segments {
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
		if segments += len(c.Segments); segments > MaxSegments {
			return &Error{Msg: "more than " + strconv.Itoa(MaxSegments) + " segments"}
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
