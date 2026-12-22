package recogeval

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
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

func contains(ids []string, id string) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// TestGateZeroSigmaIsLowering: with δ = 0 and no alternatives the gate
// answers as LowerDiagramIn and the type checker do, on every program.
func TestGateZeroSigmaIsLowering(t *testing.T) {
	progs, _ := programs(t, false)
	for _, p := range progs {
		prog, _ := syntax.ParseIn(p.Source, p.Pack)
		d := Layout(spatial.FromProgramIn(prog, p.Pack))
		v := expect(t, Reading{Diagram: d}, p.Pack, Accept)
		if want := syntax.FormatIn(prog, p.Pack); v.Program != want {
			t.Errorf("%s: %q, want %q", p.Name, v.Program, want)
		}
		d.Circles[0].Start.Y *= 2 // off the circumference
		v = expect(t, Reading{Diagram: d}, p.Pack, Reject)
		if _, err := spatial.LowerDiagramIn(d, p.Pack); err == nil || v.Reason != recoggate.Clean(err.Error()) {
			t.Errorf("%s: reason %q, lowering %v", p.Name, v.Reason, err)
		}
	}
}

// blocks is a program of n IF blocks with m statements each.
func blocks(n, m int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteString("IF TRUE {\n")
		for j := 0; j < m; j++ {
			b.WriteString("print(" + strconv.Itoa(j) + ")᛬\n")
		}
		b.WriteString("}᛬\n")
	}
	return b.String()
}

// TestGateTooManyPoints: the perturbation check takes time that grows with
// the square of the points (about 3.4 s for 483 points, 14 s for 963), so a
// larger reading is sent to a person as a whole instead.
func TestGateTooManyPoints(t *testing.T) {
	prog, err := syntax.Parse(blocks(21, 21))
	if err != nil {
		t.Fatal(err)
	}
	d := Layout(spatial.FromProgram(prog))
	if n := recoggate.CountPoints(d); n <= 500 || n > 600 {
		t.Fatalf("%d points; the case needs a few more than 500", n)
	}
	v := expect(t, Reading{Diagram: d, Sigma: 0.01}, nil, Confirm)
	if len(v.IDs) != len(d.Circles)+recoggate.CountPoints(d)-3*len(d.Circles) || !strings.Contains(v.Reason, "points to check one by one") {
		t.Errorf("%d IDs: %s", len(v.IDs), v.Reason)
	}
	expect(t, Reading{Diagram: d}, nil, Accept) // δ = 0: nothing to move
}

// TestGateRecordsLaidOut: the page's layout of a program with STRUCTs passes
// the gate at a small honest uncertainty, in every pack, and every element of
// a rectangle is counted.
func TestGateRecordsLaidOut(t *testing.T) {
	src := `STRUCT Edge { to Int᛬ cost Int }᛬ STRUCT P { e Edge᛬ ok Bool }᛬
VAR h Heap[Edge]᛬ push(h᛫ Edge(1᛫ 2))᛬ p := P(top(h)᛫ TRUE)᛬ IF p.ok { print(p.e.cost) }`
	for _, pk := range lexicon.All() {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(spatial.FromProgramIn(prog, pk))
		n := recoggate.CountPoints(spatial.Diagram{Circles: d.Circles})
		if got := recoggate.CountPoints(d); got != n+2*4+2+2 {
			t.Errorf("%s: %d points, want %d", pk.ID, got, n+12)
		}
		for _, sigma := range []float64{0, 0.005} {
			expect(t, Reading{Diagram: d, Sigma: sigma}, pk, Accept)
		}
	}
}

// TestGateWideRect measures a review question: δ is relative to the circle
// around a rectangle, so a rectangle much wider than high shakes its fields
// by more than its line gap sooner. In the page's layout (lines 18 apart,
// radius about 300 here) the gate accepts at Sigma 0.01 (δ ≈ 3) and asks at
// 0.05 (δ ≈ 15): it errs on the side of asking, never of a silent error.
func TestGateWideRect(t *testing.T) {
	src := `STRUCT P { e Int᛬ ok Bool᛬ aVeryLongFieldNameThatMakesTheRectangleMuchWiderThanItsLabel Int }᛬ p := P(1᛫ TRUE᛫ 7)᛬ IF p.ok { print(p.e) }`
	for _, pk := range lexicon.All() {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(spatial.FromProgramIn(prog, pk))
		if r := recoggate.RectRadius(d.Rects[0]); r < 10*boxLine {
			t.Fatalf("%s: radius %v; the rectangle is not wide", pk.ID, r)
		}
		expect(t, Reading{Diagram: d, Sigma: 0.01}, pk, Accept)
		if v := Gate(Reading{Diagram: d, Sigma: 0.05}, pk); v.Kind != Confirm {
			t.Errorf("%s: Sigma 0.05 gives %v, want confirm", pk.ID, v.Kind)
		}
	}
}

// TestApplyRects: the simulated recognizer moves every corner and field
// anchor of a rectangle within Sigma × its radius, can misread its label and
// fields and report the truth as an alternative the gate takes, and leaves a
// drawing without rectangles exactly as before.
func TestApplyRects(t *testing.T) {
	d := rectRing(10, 30)
	const sigma = 0.05
	bound := sigma * recoggate.RectRadius(d.Rects[0])
	table := []Confusion{{From: "Int", To: "Bool", Source: "mechanical", Note: "test"}}
	r := Apply(d, Noise{Seed: 7, Sigma: sigma, TextRate: 1, Reported: 1, AltRate: 1, Confusions: table})
	got := r.Diagram.Rects[0]
	for k, p := range got.Corners {
		q := d.Rects[0].Corners[k]
		if m := math.Hypot(p.X-q.X, p.Y-q.Y); m > bound+1e-9 || m == 0 {
			t.Errorf("corner %d moved %v, want in (0, %v]", k, m, bound)
		}
	}
	for k, f := range got.Fields {
		if f.Text != "b Bool" && f.Text != "a Bool" {
			t.Errorf("field %d reads %q, want it misread", k, f.Text)
		}
		if alt := r.Alternatives[f.ID]; len(alt) != 1 || alt[0] != d.Rects[0].Fields[k].Text {
			t.Errorf("field %d alternatives %v", k, alt)
		}
	}
	if d.Rects[0].Fields[0].Text != "a Int" {
		t.Fatal("Apply changed its input")
	}
	// The alternatives name fields, which the gate knows: it asks rather
	// than refusing the reading.
	if v := Gate(r, nil); v.Kind == Reject && strings.Contains(v.Reason, "does not have") {
		t.Errorf("gate refused the fields' alternatives: %v", v)
	}
	// Same Noise, same reading.
	if again := Apply(d, Noise{Seed: 7, Sigma: sigma, TextRate: 1, Reported: 1, AltRate: 1, Confusions: table}); !reflect.DeepEqual(again, r) {
		t.Error("Apply is not deterministic with rectangles")
	}
	// Without rectangles the random numbers are drawn as before.
	plain := rectRing(10, 30)
	plain.Rects = nil
	withRects := Apply(d, Noise{Seed: 3, Sigma: sigma, Reported: 1})
	without := Apply(plain, Noise{Seed: 3, Sigma: sigma, Reported: 1})
	if !reflect.DeepEqual(withRects.Diagram.Circles, without.Diagram.Circles) {
		t.Error("adding a rectangle changed how the circles are disturbed")
	}
}

// structDiagram is a drawing with circles and one rectangle.
func structDiagram(t testing.TB) (spatial.Diagram, *lexicon.Pack) {
	t.Helper()
	progs, _ := programs(t, false)
	for _, p := range progs {
		if p.Name == "record 0" && p.Pack.ID == "latin" {
			prog, err := syntax.ParseIn(p.Source, p.Pack)
			if err != nil {
				t.Fatal(err)
			}
			d := Layout(spatial.FromProgramIn(prog, p.Pack))
			if len(d.Rects) == 1 {
				return d, p.Pack
			}
		}
	}
	t.Fatal("no drawing with one rectangle")
	return spatial.Diagram{}, nil
}

// boundaries counts the segments and fields of d.
func boundaries(d spatial.Diagram) (n int) {
	for _, c := range d.Circles {
		n += len(c.Segments)
	}
	for _, r := range d.Rects {
		n += len(r.Fields)
	}
	return n
}

func TestGateDoubtsInRectangle(t *testing.T) {
	d, pk := structDiagram(t)
	r := d.Rects[0]
	expect(t, Reading{Diagram: d}, pk, Accept)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Kind: Missing, ID: r.ID, At: 0.5}}}, pk, Confirm, r.ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Kind: Extra, ID: r.Fields[0].ID, At: 0}}}, pk, Confirm, r.Fields[0].ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Kind: Extra, ID: r.ID, At: 0}}}, pk, Reject, r.ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Kind: Missing, ID: r.Fields[0].ID, At: 0.5}}}, pk, Reject, r.Fields[0].ID)
}
