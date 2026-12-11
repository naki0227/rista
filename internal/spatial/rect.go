package spatial

import (
	"math"
	"sort"
	"strings"
)

// Rect is a recognized rectangle: the declaration of a STRUCT (the owner's
// answer of 2026-12-11; the details are a proposal, see
// specification/spatial-grammar.md). Label is written inside it and names
// the record (STRUCT Name, in the pack of the diagram). Each field is a
// segment whose anchor is inside the rectangle; the fields are read from
// the top of the rectangle down, where the top is the side from Corners[0]
// to Corners[1]. Corners go clockwise on screen, so rotating, scaling or
// moving the whole drawing keeps the program.
//
// A rectangle stands in the reading order of the outermost circle like a
// child circle, by the direction of its centre, and declares its STRUCT
// there: a later statement can use it, an earlier one cannot.
type Rect struct {
	ID      string
	Label   string
	Corners [4]Point
	Fields  []Segment
}

// Provisional tolerances of rectangles. A corner may differ from a right
// angle by up to RectAngleTolerance (the cosine of its angle), two
// opposite sides in length by RadiusTolerance, and a field anchor may lie
// outside the rectangle by RadiusTolerance of its smaller side. Two fields
// closer together than MinFieldGap of the even spacing (the height divided
// by the number of fields) are ambiguous, so a STRUCT of any size can be
// drawn with evenly spaced lines.
const (
	RectAngleTolerance = 0.15
	MinFieldGap        = 0.25
)

// frame is the rectangle in its own axes: from Corners[0], across to
// Corners[1] and down to Corners[3].
type frame struct {
	origin        Point
	across, down  Point // unit vectors
	width, height float64
}

func (r Rect) frame() frame {
	c := r.Corners
	w := math.Hypot(c[1].X-c[0].X, c[1].Y-c[0].Y)
	h := math.Hypot(c[3].X-c[0].X, c[3].Y-c[0].Y)
	f := frame{origin: c[0], width: w, height: h}
	if w > 0 && h > 0 {
		f.across = Point{(c[1].X - c[0].X) / w, (c[1].Y - c[0].Y) / w}
		f.down = Point{(c[3].X - c[0].X) / h, (c[3].Y - c[0].Y) / h}
	}
	return f
}

// local returns p in the frame: how far across and how far down.
func (f frame) local(p Point) (a, b float64) {
	dx, dy := p.X-f.origin.X, p.Y-f.origin.Y
	return dx*f.across.X + dy*f.across.Y, dx*f.down.X + dy*f.down.Y
}

// check validates the rectangle's own geometry.
func (r Rect) check() error {
	if !validID(r.ID) {
		return &Error{Msg: "rectangle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
	}
	for _, p := range r.Corners {
		if !finite(p.X, p.Y) {
			return &Error{Circle: r.ID, Msg: "corners must be finite"}
		}
	}
	c := r.Corners
	for i := 0; i < 4; i++ {
		a, b, d := c[i], c[(i+1)%4], c[(i+3)%4]
		u := Point{b.X - a.X, b.Y - a.Y}
		v := Point{d.X - a.X, d.Y - a.Y}
		lu, lv := math.Hypot(u.X, u.Y), math.Hypot(v.X, v.Y)
		if lu == 0 || lv == 0 {
			return &Error{Circle: r.ID, Msg: "two corners are at the same place"}
		}
		if math.Abs(u.X*v.X+u.Y*v.Y)/(lu*lv) > RectAngleTolerance {
			return &Error{Circle: r.ID, Msg: "is not a rectangle: a corner is not close to a right angle"}
		}
	}
	for i := 0; i < 2; i++ {
		s := math.Hypot(c[i+1].X-c[i].X, c[i+1].Y-c[i].Y)
		t := math.Hypot(c[(i+3)%4].X-c[(i+2)%4].X, c[(i+3)%4].Y-c[(i+2)%4].Y)
		if math.Abs(s-t) > RadiusTolerance*math.Max(s, t) {
			return &Error{Circle: r.ID, Msg: "is not a rectangle: opposite sides differ in length"}
		}
	}
	// Clockwise on screen (y down): the turn from the top to the right side
	// is positive.
	if (c[1].X-c[0].X)*(c[2].Y-c[1].Y)-(c[1].Y-c[0].Y)*(c[2].X-c[1].X) <= 0 {
		return &Error{Circle: r.ID, Msg: "corners must go clockwise from the top-left corner of the rectangle"}
	}
	return nil
}

// circle is the circle around the rectangle, which places it among the
// circles: what contains it, what it must stay apart from, and its
// direction in the reading order.
func (r Rect) circle() Circle {
	var c Point
	for _, p := range r.Corners {
		c.X += p.X / 4
		c.Y += p.Y / 4
	}
	radius := 0.0
	for _, p := range r.Corners {
		radius = math.Max(radius, math.Hypot(p.X-c.X, p.Y-c.Y))
	}
	return Circle{ID: r.ID, Center: c, Radius: radius}
}

// source returns the linear text of the STRUCT (the label and the fields
// from the top down) and the fields in that order.
func (r Rect) source(seen map[string]bool) (string, []*Segment, error) {
	if strings.TrimSpace(r.Label) == "" {
		return "", nil, &Error{Circle: r.ID, Msg: "write STRUCT and the name of the record inside the rectangle"}
	}
	if strings.ContainsAny(r.Label, "{}᛬\n") {
		return "", nil, &Error{Circle: r.ID, Msg: "the text inside a rectangle is STRUCT and the name of the record; write each field on its own line"}
	}
	if len(r.Fields) == 0 {
		return "", nil, &Error{Circle: r.ID, Msg: "a STRUCT needs at least one field: write each field (name Type) inside the rectangle"}
	}
	f := r.frame()
	fields := make([]placedField, 0, len(r.Fields))
	for i := range r.Fields {
		s := &r.Fields[i]
		if !validID(s.ID) {
			return "", nil, &Error{Msg: "segment IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"}
		}
		if seen[s.ID] {
			return "", nil, &Error{ID: s.ID, Msg: "duplicate segment or circle ID"}
		}
		seen[s.ID] = true
		down, err := f.field(s, r.ID)
		if err != nil {
			return "", nil, err
		}
		if strings.Contains(s.Text, "\n") || strings.ContainsAny(s.Text, "{}᛬") {
			return "", nil, &Error{ID: s.ID, Msg: "a field is one name and its type, such as cost Int"}
		}
		fields = append(fields, placedField{s, down})
	}
	if err := f.inOrder(fields); err != nil {
		return "", nil, err
	}
	parts := make([]string, len(fields))
	order := make([]*Segment, len(fields))
	for i, p := range fields {
		parts[i] = p.s.Text
		order[i] = p.s
	}
	return r.Label + " { " + strings.Join(parts, "᛬ ") + " }", order, nil
}

// placedField is a field with how far down the rectangle its anchor is.
type placedField struct {
	s    *Segment
	down float64
}

// field returns how far down the rectangle id the anchor of s is, or an
// error when the anchor is not finite or not inside it.
func (f frame) field(s *Segment, id string) (float64, error) {
	if !finite(s.At.X, s.At.Y) {
		return 0, &Error{ID: s.ID, Msg: "anchor must be finite"}
	}
	margin := RadiusTolerance * math.Min(f.width, f.height)
	a, b := f.local(s.At)
	if a < -margin || a > f.width+margin || b < -margin || b > f.height+margin {
		return 0, &Error{ID: s.ID, Msg: "anchor is not inside rectangle " + id}
	}
	return b, nil
}

// inOrder sorts fields from the top down and refuses two whose lines are
// closer than MinFieldGap of the even spacing.
func (f frame) inOrder(fields []placedField) error {
	sort.SliceStable(fields, func(i, j int) bool { return fields[i].down < fields[j].down })
	for i := 1; i < len(fields); i++ {
		if fields[i].down-fields[i-1].down < MinFieldGap*f.height/float64(len(fields)) {
			return &Error{ID: fields[i].s.ID, Msg: "is too close to the line of " + fields[i-1].s.ID + ", so the order of the fields is ambiguous"}
		}
	}
	return nil
}

// fieldOrder returns the IDs of the fields from the top down, or an error
// when an anchor is not inside the rectangle or the order is ambiguous.
func (r Rect) fieldOrder() ([]string, error) {
	f := r.frame()
	fields := make([]placedField, 0, len(r.Fields))
	for i := range r.Fields {
		down, err := f.field(&r.Fields[i], r.ID)
		if err != nil {
			return nil, err
		}
		fields = append(fields, placedField{&r.Fields[i], down})
	}
	if err := f.inOrder(fields); err != nil {
		return nil, err
	}
	ids := make([]string, len(fields))
	for i, p := range fields {
		ids[i] = p.s.ID
	}
	return ids, nil
}
