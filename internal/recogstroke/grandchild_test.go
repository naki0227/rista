package recogstroke

import (
	"reflect"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
)

// TestGrandchildAtTheCentre: a circle may stand at the centre of a circle that
// is not the one right around it. The language places it only in its parent.
func TestGrandchildAtTheCentre(t *testing.T) {
	at := func(x, y float64, in []Stroke) []Stroke {
		moved := make([]Stroke, len(in))
		for i, s := range in {
			for _, p := range s {
				moved[i] = append(moved[i], Point{X: p.X + x, Y: p.Y + y})
			}
		}
		return moved
	}
	in := join([]Stroke{ringStroke(0, 0, 100)}, plus(0, 100, 14), word(0, 0, 100, 40, 4, 3),
		at(25, 0, join([]Stroke{ringStroke(0, 0, 50)}, plus(150, 50, 7), letters(200, 54, 5, 5, 3))),
		at(0, 0, join([]Stroke{ringStroke(0, 0, 10)}, plus(0, 10, 2), letters(180, 11, 1.5, 10, 3))))
	res := mustRead(t, in)
	if len(res.Rings) != 3 || len(res.Starts) != 3 || len(res.Segments) != 3 || len(res.Leftovers)+len(res.Issues)+len(res.Reading.Doubts) != 0 {
		t.Fatalf("%+v", res)
	}
	// The text of a block stands before its circle: that of r2 is at 90° of r1, and
	// that of r3 at 270° of r2, whose ᛭ is at 150°.
	texts := map[string]string{"r1-s1": "IF 2 > 1", "r2-s1": "IF 3 > 1", "r3-s1": "print(7)"}
	r, err := res.Fill(texts)
	if err != nil {
		t.Fatal(err)
	}
	want := "IF 2 > 1 {\n    IF 3 > 1 {\n        print(7)᛬\n    }\n}\n"
	if v := recoggate.Gate(r, lexicon.Latin()); v.Kind != recoggate.Accept || v.Program != want {
		t.Errorf("%+v", v)
	}
}

// TestSiblingOfOneAtTheCentre: a larger circle beside it does not hide that a
// circle has the centre of the one around both.
func TestSiblingOfOneAtTheCentre(t *testing.T) {
	in := join([]Stroke{ringStroke(0, 0, 100), ringStroke(50, 0, 25), ringStroke(0, 0, 12)}, plus(0, 100, 14))
	res := mustRead(t, in)
	if len(res.Rings) != 3 || !reflect.DeepEqual(issuesOf(res, "r3"), []IssueKind{NoStart, SameCentre}) || !reflect.DeepEqual(issuesOf(res, "r2"), []IssueKind{NoStart}) {
		t.Errorf("%+v", res)
	}
}
