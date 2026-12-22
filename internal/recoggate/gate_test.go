package recoggate

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate/drawtest"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// The drawings of these tests, shared with package recoggate.
var (
	at       = drawtest.At
	ring     = drawtest.Ring
	rectRing = drawtest.RectRing
)

type point struct{ X, Y float64 }

func expect(t *testing.T, r Reading, pk *lexicon.Pack, want Kind, ids ...string) Verdict {
	t.Helper()
	v := Gate(r, pk)
	if v.Kind != want {
		t.Fatalf("verdict %v (%v: %s), want %v", v.Kind, v.IDs, v.Reason, want)
	}
	if ids != nil && !reflect.DeepEqual(v.IDs, ids) {
		t.Fatalf("IDs %v (%s), want %v", v.IDs, v.Reason, ids)
	}
	return v
}

func TestGateAngleBoundary(t *testing.T) {
	two := []string{"print(1)", "print(2)"}
	expect(t, Reading{Diagram: ring(two, 2.99, 90)}, nil, Reject, "s1")
	v := expect(t, Reading{Diagram: ring(two, 3.01, 90)}, nil, Accept)
	if want, _ := syntax.Parse("print(1)᛬ print(2)"); v.Program != syntax.Format(want) {
		t.Errorf("program %q", v.Program)
	}
	// 0.01 of the radius turns an anchor by 0.57°, past the 3° of the marker.
	expect(t, Reading{Diagram: ring(two, 3.01, 90), Sigma: 0.01}, nil, Confirm, "c", "s1")
	expect(t, Reading{Diagram: ring(two, 10, 90), Sigma: 0.01}, nil, Accept)
	// Between two anchors: 3.01° apart.
	expect(t, Reading{Diagram: ring(two, 90, 93.01)}, nil, Accept)
	expect(t, Reading{Diagram: ring(two, 90, 92.99)}, nil, Reject, "s2")
	expect(t, Reading{Diagram: ring(two, 90, 93.01), Sigma: 0.001}, nil, Confirm)
}

// TestGateSwappedSegments: two anchors 4° apart could have been drawn the
// other way round within the uncertainty, which is another valid program.
func TestGateSwappedSegments(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)"}, 100, 104)
	swapped := ring([]string{"print(1)", "print(2)"}, 104, 100)
	a, _ := LowerProgram(d, lexicon.Latin())
	b, err := LowerProgram(swapped, lexicon.Latin())
	if err != nil || a == b {
		t.Fatalf("swap should give another valid program: %q %q %v", a, b, err)
	}
	expect(t, Reading{Diagram: d}, nil, Accept)
	v := expect(t, Reading{Diagram: d, Sigma: 0.04}, nil, Confirm)
	for _, id := range []string{"s1", "s2"} {
		if !contains(v.IDs, id) {
			t.Errorf("IDs %v lack %s", v.IDs, id)
		}
	}
}

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// TestGateRelationCases reuses the containment cases of internal/spatial:
// with δ = 0 the gate answers as lowering does, and a case 1e-9 inside a
// margin needs confirmation as soon as δ > 0.
func TestGateRelationCases(t *testing.T) {
	b, err := os.ReadFile("../spatial/testdata/relation-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Relations []struct {
			Name string
			A, B struct {
				Center point
				Radius float64
			}
			Want string
		}
	}
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases.Relations {
		circle := func(id string, p point, r float64) spatial.Circle {
			o := spatial.Point(p)
			return spatial.Circle{ID: id, Center: o, Radius: r, Start: at(o, r, 0),
				Segments: []spatial.Segment{{ID: id + "-1", At: at(o, r, 200), Text: "print(1)"}}}
		}
		d := spatial.Diagram{Circles: []spatial.Circle{circle("a", c.A.Center, c.A.Radius), circle("b", c.B.Center, c.B.Radius)}}
		_, lowerErr := LowerProgram(d, lexicon.Latin())
		v := Gate(Reading{Diagram: d}, nil)
		if (lowerErr != nil) != (v.Kind == Reject) || v.Kind == Confirm {
			t.Errorf("%s: verdict %v, lowering error %v", c.Name, v.Kind, lowerErr)
		}
		switch c.Want {
		case "ambiguous":
			if v.Kind != Reject {
				t.Errorf("%s: ambiguous circles must be refused, got %v", c.Name, v.Kind)
			}
		case "apart":
			if v.Kind != Reject || !strings.Contains(v.Reason, "exactly one outermost") {
				t.Errorf("%s: two outermost circles: %v %s", c.Name, v.Kind, v.Reason)
			}
		}
		if v.Kind == Accept && strings.Contains(c.Name, "1e-9") {
			expect(t, Reading{Diagram: d, Sigma: 0.001}, nil, Confirm)
		}
	}
}

func TestGateRejectsBadReadings(t *testing.T) {
	ok := ring([]string{"print(1)"}, 90)
	nan := ring([]string{"print(1)"}, 90)
	nan.Circles[0].Segments[0].At.X = math.NaN()
	marker := ring([]string{"print(1)"}, 90)
	marker.Circles[0].Start = spatial.Point{X: 0, Y: -116}
	dup := ring([]string{"print(1)", "print(2)"}, 90, 180)
	dup.Circles[0].Segments[1].ID = "s1"
	bad := ring([]string{"print(1)"}, 90)
	bad.Circles[0].Segments[0].ID = "s 1"
	many := spatial.Diagram{Circles: make([]spatial.Circle, 1001)}
	for i := range many.Circles {
		many.Circles[i] = spatial.Circle{ID: "c" + strconv.Itoa(i), Radius: 1, Start: spatial.Point{Y: -1}}
	}
	for _, c := range []struct {
		name string
		r    Reading
		ids  []string
	}{
		{"empty diagram", Reading{}, nil},
		{"no statements", Reading{Diagram: ring(nil)}, []string{"c"}},
		{"NaN anchor", Reading{Diagram: nan}, []string{"s1"}},
		{"start marker outside the band", Reading{Diagram: marker}, []string{"c"}},
		{"duplicate ID", Reading{Diagram: dup}, []string{"s1"}},
		{"invalid ID", Reading{Diagram: bad}, nil},
		{"1001 circles", Reading{Diagram: many}, nil},
		{"NaN sigma", Reading{Diagram: ok, Sigma: math.NaN()}, nil},
		{"infinite sigma", Reading{Diagram: ok, Sigma: math.Inf(1)}, nil},
		{"negative sigma", Reading{Diagram: ok, Sigma: -0.01}, nil},
		{"sigma too large", Reading{Diagram: ok, Sigma: MaxSigma * 1.01}, nil},
		{"alternative for an unknown element", Reading{Diagram: ok, Alternatives: map[string][]string{"s9": {"print(2)"}}}, []string{"s9"}},
		{"type error", Reading{Diagram: ring([]string{"print(y)"}, 90), Alternatives: map[string][]string{"s1": {"print(z)"}}}, []string{"s1"}},
		{"syntax error", Reading{Diagram: ring([]string{"print(1"}, 90)}, []string{"s1"}},
	} {
		v := Gate(c.r, nil)
		if v.Kind != Reject || v.Program != "" || c.ids != nil && !reflect.DeepEqual(v.IDs, c.ids) || v.Reason == "" {
			t.Errorf("%s: %+v", c.name, v)
		}
		t.Logf("%s: %v %s", c.name, v.IDs, v.Reason)
	}
}

func TestGateAlternatives(t *testing.T) {
	young, _ := lexicon.Get("younger")
	// TRUE ᛋᛅᛏ read where FALSE ᚢᛋᛅᛏ was perhaps written: the two
	// differ by one rune (ADR 0016, 段階 4), and both readings run.
	d := ring([]string{"x := ᚢᛋᛅᛏ", "print(ᛋᛅᛏ)"}, 90, 180)
	expect(t, Reading{Diagram: d}, young, Accept)
	expect(t, Reading{Diagram: d, Alternatives: map[string][]string{"s2": {"print(ᚢᛋᛅᛏ)"}}}, young, Confirm, "s2")
	// An alternative that is invalid, the same text, or the same program
	// after formatting asks nothing.
	alt := map[string][]string{"s2": {"print(ᛋᛅᛏ)", "print( ᛋᛅᛏ )", "print(ᚢᛋᛅᛏᛅ)"}}
	expect(t, Reading{Diagram: d, Alternatives: alt}, young, Accept)
	// Two misreadings that are each invalid alone but valid together.
	two := ring([]string{"b := 1", "print(b)"}, 90, 180)
	expect(t, Reading{Diagram: two, Alternatives: map[string][]string{"s1": {"a := 1"}, "s2": {"print(a)"}}}, nil, Confirm, "s1", "s2")
	// A centre text: f could have been g.
	fn := spatial.Diagram{Circles: []spatial.Circle{
		{ID: "o", Radius: 100, Start: at(spatial.Point{}, 100, 0), Segments: []spatial.Segment{{ID: "s", At: at(spatial.Point{}, 100, 270), Text: "print(f())"}}},
		{ID: "f", Label: "FUNC f() Int", Center: at(spatial.Point{}, 50, 90), Radius: 20, Start: at(at(spatial.Point{}, 50, 90), 20, 0),
			Segments: []spatial.Segment{{ID: "r", At: at(at(spatial.Point{}, 50, 90), 20, 180), Text: "RETURN 1"}}},
		{ID: "g", Label: "FUNC g() Int", Center: at(spatial.Point{}, 50, 180), Radius: 20, Start: at(at(spatial.Point{}, 50, 180), 20, 0),
			Segments: []spatial.Segment{{ID: "q", At: at(at(spatial.Point{}, 50, 180), 20, 180), Text: "RETURN 2"}}},
	}}
	expect(t, Reading{Diagram: fn}, nil, Accept)
	expect(t, Reading{Diagram: fn, Alternatives: map[string][]string{"s": {"print(g())"}}}, nil, Confirm, "s")
	expect(t, Reading{Diagram: fn, Alternatives: map[string][]string{"f": {"FUNC h() Int"}}}, nil, Accept)
}

func TestGateOneCircleWithoutID(t *testing.T) {
	d := ring([]string{"print(1)"}, 3.2)
	d.Circles[0].ID = ""
	expect(t, Reading{Diagram: d, Sigma: 0.01}, nil, Confirm, "(circle)", "s1")
}

func TestGateKeepsReadingAndIsDeterministic(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)"}, 100, 104)
	r := Reading{Diagram: d, Sigma: 0.04, Alternatives: map[string][]string{"s1": {"print(7)"}}}
	before := Clone(d)
	v1, v2 := Gate(r, nil), Gate(r, nil)
	if !reflect.DeepEqual(v1, v2) {
		t.Errorf("two verdicts: %+v %+v", v1, v2)
	}
	if !reflect.DeepEqual(before, r.Diagram) {
		t.Error("Gate changed the reading")
	}
}

func TestCleanReason(t *testing.T) {
	in := "a\x1b[31mb‮c\nd\xff" + strings.Repeat("x", 400)
	got := Clean(in)
	for _, r := range got {
		if r == '\x1b' || r == '‮' || r == '\n' {
			t.Fatalf("control character kept: %q", got)
		}
	}
	if n := len([]rune(got)); n != maxReason+1 {
		t.Errorf("length %d", n)
	}
	// A reason that quotes a recognized text is cleaned too.
	v := Gate(Reading{Diagram: ring([]string{"print(᚛\x1b[2J\u202e᚜)"}, 90)}, nil)
	if v.Kind != Reject || strings.ContainsAny(v.Reason, "\x1b‮") {
		t.Errorf("%+v", v)
	}
}
