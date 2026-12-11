package spatial

import (
	"reflect"
	"strings"
	"testing"
)

// Structure gives the parent and the reading order of every circle, and accepts drafts whose geometry is
// clear (決定 2), which LowerDiagram refuses.
func TestStructure(t *testing.T) {
	root := Circle{ID: "a", Radius: 100, Start: Point{Y: -100}, Segments: []Segment{{ID: "s1", At: Point{X: 100}, Text: "IF x"}}}
	child := Circle{ID: "b", Center: Point{Y: 50}, Radius: 20, Start: Point{Y: 30}}
	got, err := Structure(Diagram{Circles: []Circle{root, child}})
	if err != nil {
		t.Fatal(err)
	}
	want := Shape{Parent: map[string]string{"a": "", "b": "a"}, Order: map[string][]string{"a": {"s1", "b"}, "b": {}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Structure = %+v, want %+v", got, want)
	}
	apart := Circle{ID: "c", Center: Point{X: 1000}, Radius: 10, Start: Point{X: 1000, Y: -10}}
	if _, err := Structure(Diagram{Circles: []Circle{root, apart}}); err != nil {
		t.Errorf("two outermost circles are a draft: %v", err)
	}
	if _, err := Structure(Diagram{}); err != nil {
		t.Errorf("no circle is a draft: %v", err)
	}
	touching := Circle{ID: "d", Center: Point{X: 190}, Radius: 100, Start: Point{X: 190, Y: -100}}
	if _, err := Structure(Diagram{Circles: []Circle{root, touching}}); err == nil || err.Error() != "circle a: touches or crosses circle d; draw it clearly inside or clearly apart" {
		t.Errorf("touching: %v", err)
	}
}

// A rectangle is a node of the structure through the circle around it, as tree places it: it stands in
// its parent's reading order, its fields are read from the top down, and it holds no circle.
func TestStructureRects(t *testing.T) {
	d := records()
	got, err := Structure(d)
	if err != nil {
		t.Fatal(err)
	}
	if got.Parent["rec"] != "main" || got.Parent["then"] != "main" {
		t.Errorf("parents: %v", got.Parent)
	}
	if want := []string{"rec", "mains1", "mains2", "then", "mains3"}; !reflect.DeepEqual(got.Order["main"], want) {
		t.Errorf("order of main: %v, want %v", got.Order["main"], want)
	}
	if want := []string{"recf1", "recf2"}; !reflect.DeepEqual(got.Order["rec"], want) {
		t.Errorf("fields: %v, want %v", got.Order["rec"], want)
	}
	// A draft: an empty rectangle with no label is clear geometry.
	empty := records()
	empty.Rects[0].Label, empty.Rects[0].Fields = "", nil
	if _, err := Structure(empty); err != nil {
		t.Errorf("an empty rectangle is a draft: %v", err)
	}
	// What lowering refuses about the geometry, Structure refuses too.
	root := d.Circles[0]
	for _, tc := range []struct {
		name string
		edit func(*Diagram)
		want string
	}{
		{"outermost", func(d *Diagram) { d.Circles = nil }, "circle rec: the outermost shape must be a circle; draw the rectangle of a STRUCT inside it"},
		{"holds a circle", func(d *Diagram) {
			d.Rects[0] = box("rec", "STRUCT P", inside(root, 70, 0.5), 30, 30)
			at := d.Rects[0].circle().Center
			d.Circles = append(d.Circles, ring("in", at.X, at.Y, 2, nil, nil))
		}, "circle in: is inside rectangle rec; a rectangle holds only the fields of its STRUCT"},
		{"duplicate", func(d *Diagram) { d.Rects[0].ID = "then" }, "circle then: duplicate segment, circle or rectangle ID"},
		{"field named as a circle", func(d *Diagram) { d.Rects[0].Fields[0].ID = "main" }, "segment main: duplicate segment or circle ID"},
		{"bad ID", func(d *Diagram) { d.Rects[0].ID = "r 1" }, "rectangle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"},
		{"too far", func(d *Diagram) { d.Rects[0].Corners[2].X = 2e7 }, "circle rec: coordinates must be finite and smaller than 1e7 in size"},
		{"not a rectangle", func(d *Diagram) { d.Rects[0].Corners[2].X += 10 }, "circle rec: is not a rectangle: a corner is not close to a right angle"},
		{"anticlockwise", func(d *Diagram) {
			c := d.Rects[0].Corners
			d.Rects[0].Corners = [4]Point{c[0], c[3], c[2], c[1]}
		}, "circle rec: corners must go clockwise from the top-left corner of the rectangle"},
		{"field outside", func(d *Diagram) { d.Rects[0].Fields[1].At.Y += 100 }, "segment recf2: anchor is not inside rectangle rec"},
		{"fields too close", func(d *Diagram) { d.Rects[0].Fields[1].At.Y = d.Rects[0].Fields[0].At.Y + 0.5 }, "segment recf2: is too close to the line of recf1, so the order of the fields is ambiguous"},
		{"crosses", func(d *Diagram) { d.Rects[0] = box("rec", "STRUCT P", Point{X: 90}, 40, 24, "a Int") }, "touches or crosses"},
		{"at the start marker", func(d *Diagram) { d.Rects[0] = box("rec", "STRUCT P", inside(root, 1, 0.5), 20, 12, "a Int") }, "circle rec: centre is within"},
	} {
		d := records()
		tc.edit(&d)
		_, err := Structure(d)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.want)
		}
	}
}
