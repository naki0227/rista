package spatial

import (
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// box is an upright rectangle centred at c with its fields from the top
// down, each anchored at the left of its line.
func box(id, label string, c Point, w, h float64, fields ...string) Rect {
	r := Rect{ID: id, Label: label, Corners: [4]Point{
		{c.X - w/2, c.Y - h/2}, {c.X + w/2, c.Y - h/2}, {c.X + w/2, c.Y + h/2}, {c.X - w/2, c.Y + h/2},
	}}
	for i, f := range fields {
		y := c.Y - h/2 + h*float64(i+1)/float64(len(fields)+1)
		r.Fields = append(r.Fields, Segment{ID: id + "f" + strconv.Itoa(i+1), At: Point{c.X - w/2 + 2, y}, Text: f})
	}
	return r
}

// records is a diagram for recordsLinear: a rectangle declares P, which
// the statements after it in reading order use.
func records() Diagram {
	root := ring("main", 0, 0, 100, []string{"p := P(3᛫ TRUE)", "IF p.b", "print(p.a)"}, []float64{150, 210, 300})
	thenAt := inside(root, 250, 0.5)
	then := ring("then", thenAt.X, thenAt.Y, 10, []string{"print(p < P(4᛫ FALSE))"}, []float64{90})
	return Diagram{
		Circles: []Circle{root, then},
		Rects:   []Rect{box("rec", "STRUCT P", inside(root, 70, 0.5), 40, 24, "a Int", "b Bool")},
	}
}

const recordsLinear = "STRUCT P { a Int᛬ b Bool }᛬ p := P(3᛫ TRUE)᛬ IF p.b { print(p < P(4᛫ FALSE)) }᛬ print(p.a)"

func TestRecordRectMatchesLinear(t *testing.T) {
	want, err := syntax.Parse(recordsLinear)
	if err != nil {
		t.Fatal(err)
	}
	if got := lowerDiagram(t, records()); got != syntax.Format(want) {
		t.Errorf("lowered:\n%s\nlinear:\n%s", got, syntax.Format(want))
	}
}

func TestRecordRectInvariance(t *testing.T) {
	want := lowerDiagram(t, records())
	for _, tc := range []struct {
		name string
		f    func(Point) Point
	}{
		{"translate", similarity(1, 0, 1e4, -3)},
		{"scale", similarity(0.01, 0, 0, 0)},
		{"rotate", similarity(1, 137, 0, 0)},
		{"all", similarity(42, -75, -500, 9)},
	} {
		if got := lowerDiagram(t, transformDiagram(records(), tc.f)); got != want {
			t.Errorf("%s changed the program:\n%s", tc.name, got)
		}
	}
}

func TestRecordRectFieldOrder(t *testing.T) {
	d := records()
	r := &d.Rects[0]
	r.Fields[0].At, r.Fields[1].At = r.Fields[1].At, r.Fields[0].At
	// b Bool is now the first field, so P(3᛫ TRUE) no longer fits.
	if _, err := LowerDiagram(d); err != nil {
		t.Fatalf("swapping the lines must still lower: %v", err)
	}
	prog, _ := LowerDiagram(d)
	if got := syntax.Format(prog); strings.Index(got, "b Bool") > strings.Index(got, "a Int") {
		t.Errorf("fields are not read from the top down:\n%s", got)
	}
}

func TestRecordRectErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(d *Diagram)
		want string
	}{
		{"skewed", func(d *Diagram) { d.Rects[0].Corners[2].X += 15 }, "not close to a right angle"},
		{"counter-clockwise", func(d *Diagram) {
			c := &d.Rects[0].Corners
			c[1], c[3] = c[3], c[1]
		}, "clockwise"},
		{"degenerate", func(d *Diagram) { d.Rects[0].Corners[1] = d.Rects[0].Corners[0] }, "same place"},
		{"field outside", func(d *Diagram) { d.Rects[0].Fields[1].At.X += 60 }, "not inside rectangle rec"},
		{"fields too close", func(d *Diagram) { d.Rects[0].Fields[1].At.Y = d.Rects[0].Fields[0].At.Y + 0.5 }, "ambiguous"},
		{"no label", func(d *Diagram) { d.Rects[0].Label = "" }, "write STRUCT"},
		{"label with field", func(d *Diagram) { d.Rects[0].Label = "STRUCT P { a Int }" }, "its own line"},
		{"no fields", func(d *Diagram) { d.Rects[0].Fields = nil }, "at least one field"},
		{"field with brace", func(d *Diagram) { d.Rects[0].Fields[0].Text = "a Int }᛬ print(1)" }, "one name and its type"},
		{"not a STRUCT", func(d *Diagram) { d.Rects[0].Label = "print" }, "rec:"},
		{"field with extra statement", func(d *Diagram) { d.Rects[0].Fields[0].Text = "a Int print(1)" }, "segment recf1: a field is one name"},
		{"field with second field", func(d *Diagram) { d.Rects[0].Fields[0].Text = "a Int᛫ c Int" }, "segment recf1: a field is one name"},
		{"field without type", func(d *Diagram) { d.Rects[0].Fields[0].Text = "a" }, "segment recf1: a field is one name"},
		{"field with value", func(d *Diagram) { d.Rects[0].Fields[0].Text = "a Int = 3" }, "segment recf1: a field is one name"},
		{"label with statement", func(d *Diagram) { d.Rects[0].Label = "STRUCT P print(1)" }, "rec:"},
		{"duplicate ID", func(d *Diagram) { d.Rects[0].ID = "then" }, "duplicate"},
		{"duplicate field ID", func(d *Diagram) { d.Rects[0].Fields[0].ID = "mains1" }, "duplicate"},
		{"use before", func(d *Diagram) {
			d.Circles[0].Segments[0].At = at(d.Circles[0], 20)
			d.Circles[0].Segments[0].Text = "VAR q P"
		}, "undefined type P"},
		{"rect only", func(d *Diagram) {
			d.Circles = nil
		}, "no circles"},
		{"circle in rect", func(d *Diagram) {
			c := d.Rects[0].circle().Center
			d.Circles = append(d.Circles, ring("in", c.X, c.Y, 3, []string{"print(1)"}, []float64{90}))
		}, "inside rectangle rec"},
		{"rect in block", func(d *Diagram) {
			d.Rects[0] = box("rec", "STRUCT P", inside(d.Circles[1], 200, 0.5), 4, 3, "a Int", "b Bool")
			d.Circles[1].Segments[0].At = at(d.Circles[1], 20)
		}, "directly inside the outermost circle"},
		{"header then rect", func(d *Diagram) {
			d.Circles[0].Segments[0].Text = "IF TRUE"
			d.Circles[0].Segments[0].At = at(d.Circles[0], 40)
		}, "needs a child circle"},
		{"segment STRUCT", func(d *Diagram) {
			d.Circles[0].Segments[0].Text = "STRUCT Q { a Int }"
		}, "draw a STRUCT as a rectangle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := records()
			tc.edit(&d)
			_, err := LowerDiagram(d)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %v, want an error with %q", err, tc.want)
			}
		})
	}
}

func TestRecordRectManyFields(t *testing.T) {
	var fields []string
	for i := 0; i < 60; i++ {
		fields = append(fields, "f"+strconv.Itoa(i)+" Int")
	}
	d := records()
	d.Rects[0] = box("rec", "STRUCT P", inside(d.Circles[0], 70, 0.5), 40, 24, fields...)
	d.Circles[0].Segments[0].Text = "VAR p P"
	d.Circles[1].Segments[0].Text = "print(p.f59)"
	d.Circles[0].Segments[1].Text = "IF p.f0 == 0"
	prog, err := LowerDiagram(d)
	if err != nil {
		t.Fatal(err)
	}
	if got := syntax.Format(prog); strings.Index(got, "f0 Int") > strings.Index(got, "f59 Int") {
		t.Errorf("fields out of order:\n%s", got)
	}
}

// TestRecordRectFieldErrorInPack: a wrong field is named in a rune pack too,
// and a right STRUCT lowers there.
func TestRecordRectFieldErrorInPack(t *testing.T) {
	for _, pk := range lexicon.All() {
		intWord := pk.Form(lexicon.MTypeInt)
		d := Diagram{
			Circles: []Circle{ring("main", 0, 0, 100, []string{pk.Form(lexicon.MVar) + " p P"}, []float64{200})},
			Rects:   []Rect{box("rec", pk.Form(lexicon.MStruct)+" P", inside(ring("main", 0, 0, 100, nil, nil), 70, 0.5), 40, 24, "a "+intWord, "b "+intWord)},
		}
		if _, err := LowerDiagramIn(d, pk); err != nil {
			t.Fatalf("%s: %v", pk.ID, err)
		}
		d.Rects[0].Fields[1].Text = "b " + intWord + " c"
		if _, err := LowerDiagramIn(d, pk); err == nil || !strings.Contains(err.Error(), "segment recf2: a field is one name") {
			t.Errorf("%s: got %v", pk.ID, err)
		}
	}
}
