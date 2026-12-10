package spatial

import (
	"reflect"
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
