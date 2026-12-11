package spatial

import (
	"math"
	"strconv"
)

// Diagram is a recognized magic circle with any number of circles. The
// nesting comes from the geometry, not from the order of Circles: a circle
// drawn inside another is a block of the outer one.
type Diagram struct {
	Circles []Circle
	Rects   []Rect // STRUCT declarations (rect.go)
}

// Provisional limits for diagrams (specification/spatial-grammar.md).
const (
	maxCircles = 1000
	// maxNesting bounds the depth of circles inside circles, which becomes
	// the depth of blocks in the program.
	maxNesting = 50
)

// node is a circle with the circles directly inside it, or a rectangle,
// which is placed by the circle around it and holds no circle.
type node struct {
	circle   Circle
	rect     *Rect
	children []*node
	depth    int
}

// relation classifies two circles. The anchor band of a circle (its radius
// ± RadiusTolerance) must stay clear of other circles, so containment and
// separation both keep that margin; anything in between is ambiguous.
func relation(a, b Circle) (aContainsB, bContainsA, apart bool) {
	d := math.Hypot(a.Center.X-b.Center.X, a.Center.Y-b.Center.Y)
	aContainsB = d+b.Radius*(1+RadiusTolerance) < a.Radius*(1-RadiusTolerance)
	bContainsA = d+a.Radius*(1+RadiusTolerance) < b.Radius*(1-RadiusTolerance)
	apart = d > (a.Radius+b.Radius)*(1+RadiusTolerance)
	return
}

// tree finds the outermost circle and gives every other circle the smallest
// circle that contains it as its parent.
func tree(d Diagram) (*node, error) {
	if len(d.Circles) == 0 {
		return nil, &Error{Msg: "no circles"}
	}
	if len(d.Circles)+len(d.Rects) > maxCircles {
		return nil, &Error{Msg: "more than " + strconv.Itoa(maxCircles) + " circles and rectangles"}
	}
	nodes := make([]*node, len(d.Circles), len(d.Circles)+len(d.Rects))
	ids := map[string]bool{}
	for i, c := range d.Circles {
		if len(d.Circles) > 1 || c.ID != "" {
			if !validID(c.ID) {
				return nil, &Error{Msg: "circle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
			}
			if ids[c.ID] {
				return nil, &Error{Circle: c.ID, Msg: "duplicate circle ID"}
			}
			ids[c.ID] = true
		}
		if err := c.check(); err != nil {
			return nil, err
		}
		nodes[i] = &node{circle: c}
	}
	for i := range d.Rects {
		r := &d.Rects[i]
		if err := r.check(); err != nil {
			return nil, err
		}
		if ids[r.ID] {
			return nil, &Error{Circle: r.ID, Msg: "duplicate circle or rectangle ID"}
		}
		ids[r.ID] = true
		nodes = append(nodes, &node{circle: r.circle(), rect: r})
	}
	parent := make([]int, len(nodes))
	var roots []int
	for i, n := range nodes {
		parent[i] = -1
		for j, m := range nodes {
			if i == j {
				continue
			}
			contains, inside, apart := relation(m.circle, n.circle)
			if !contains && !inside && !apart {
				return nil, &Error{Circle: n.circle.ID, Msg: "touches or crosses circle " + m.circle.ID + "; draw it clearly inside or clearly apart"}
			}
			if contains && (parent[i] < 0 || m.circle.Radius < nodes[parent[i]].circle.Radius) {
				parent[i] = j
			}
		}
		if parent[i] < 0 {
			roots = append(roots, i)
		}
	}
	if len(roots) != 1 {
		return nil, &Error{Msg: "there must be exactly one outermost circle, found " + strconv.Itoa(len(roots))}
	}
	for i, p := range parent {
		if p >= 0 {
			if nodes[p].rect != nil {
				return nil, &Error{Circle: nodes[i].circle.ID, Msg: "is inside rectangle " + nodes[p].circle.ID + "; a rectangle holds only the fields of its STRUCT"}
			}
			nodes[p].children = append(nodes[p].children, nodes[i])
		}
	}
	root := nodes[roots[0]]
	if root.rect != nil {
		return nil, &Error{Circle: root.circle.ID, Msg: "the outermost shape must be a circle; draw the rectangle of a STRUCT inside it"}
	}
	stack := []*node{root}
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n.depth >= maxNesting {
			return nil, &Error{Circle: n.circle.ID, Msg: "circles are nested more than " + strconv.Itoa(maxNesting) + " deep"}
		}
		for _, ch := range n.children {
			ch.depth = n.depth + 1
			stack = append(stack, ch)
		}
	}
	return root, nil
}
