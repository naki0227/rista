package recogeval

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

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

// TestGateDoubts: a doubt always sends the reading to a person and names its
// element, whatever the program; without the field nothing changes.
func TestGateDoubts(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)"}, 90, 180)
	plain := expect(t, Reading{Diagram: d}, nil, Accept)
	if v := expect(t, Reading{Diagram: d, Doubts: []Doubt{}}, nil, Accept); !reflect.DeepEqual(v, plain) {
		t.Errorf("no doubts: %+v, want %+v", v, plain)
	}
	for _, c := range []struct {
		name   string
		doubts []Doubt
		ids    []string
		reason string
	}{
		{"missing", []Doubt{{Missing, "c", 0.4}}, []string{"c"}, "a boundary may be missing"},
		{"missing at the start marker", []Doubt{{Missing, "c", 0}}, []string{"c"}, "a boundary may be missing"},
		{"missing just before a full turn", []Doubt{{Missing, "c", math.Nextafter(1, 0)}}, []string{"c"}, "a boundary may be missing"},
		{"extra", []Doubt{{Extra, "s2", 0}}, []string{"s2"}, "a boundary may be one too many"},
		{"both, and two places in one circle", []Doubt{{Missing, "c", 0.9}, {Extra, "s1", 0}, {Missing, "c", 0.4}}, []string{"c", "s1"},
			"a boundary may be missing; a boundary may be one too many"},
	} {
		v := Gate(Reading{Diagram: d, Doubts: c.doubts}, nil)
		if v.Kind != Confirm || !reflect.DeepEqual(v.IDs, c.ids) || v.Reason != c.reason || v.Program != plain.Program {
			t.Errorf("%s: %+v", c.name, v)
		}
	}
	// With the other checks: their elements stay in the list.
	near := ring([]string{"print(1)", "print(2)"}, 3.01, 90)
	expect(t, Reading{Diagram: near, Sigma: 0.01, Doubts: []Doubt{{Extra, "s2", 0}}}, nil, Confirm, "c", "s1", "s2")
	// A reading that does not lower stays a Reject.
	expect(t, Reading{Diagram: ring([]string{"print(1"}, 90), Doubts: []Doubt{{Missing, "c", 0.5}}}, nil, Reject, "s1")
	// The circle of a one-circle diagram may have no ID.
	d.Circles[0].ID = ""
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Missing, "", 0.4}}}, nil, Confirm, "(circle)")
}

// TestGateDoubtReasons: the verdict says that a boundary may be missing or
// one too many however many other reasons there are, since only the first
// three are kept.
func TestGateDoubtReasons(t *testing.T) {
	r := Reading{
		Diagram:      ring([]string{"print(1)", "print(2)", "print(3)"}, 3.01, 90, 180),
		Alternatives: map[string][]string{"s1": {"print(7)"}, "s2": {"print(8)"}},
	}
	for _, sigma := range []float64{0, 0.01, 0.05, 0.2} {
		r.Sigma, r.Doubts = sigma, nil
		others := expect(t, r, nil, Confirm)
		if !strings.HasSuffix(others.Reason, "…") && sigma > 0 {
			t.Errorf("sigma %v: only %q; the case does not fill the reasons", sigma, others.Reason)
		}
		r.Doubts = []Doubt{{Extra, "s3", 0}, {Missing, "c", 0.4}}
		v := expect(t, r, nil, Confirm)
		for _, want := range []string{"a boundary may be missing", "a boundary may be one too many"} {
			if !strings.Contains(v.Reason, want) {
				t.Errorf("sigma %v: %q does not say %q", sigma, v.Reason, want)
			}
		}
		for _, id := range append(others.IDs, "c", "s3") {
			if !contains(v.IDs, id) {
				t.Errorf("sigma %v: IDs %v lack %s", sigma, v.IDs, id)
			}
		}
	}
}

func TestGateDoubtsInRectangle(t *testing.T) {
	d, pk := structDiagram(t)
	r := d.Rects[0]
	expect(t, Reading{Diagram: d}, pk, Accept)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Missing, r.ID, 0.5}}}, pk, Confirm, r.ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Extra, r.Fields[0].ID, 0}}}, pk, Confirm, r.Fields[0].ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Extra, r.ID, 0}}}, pk, Reject, r.ID)
	expect(t, Reading{Diagram: d, Doubts: []Doubt{{Missing, r.Fields[0].ID, 0.5}}}, pk, Reject, r.Fields[0].ID)
}

func TestGateRejectsBadDoubts(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)"}, 90, 180)
	many := make([]Doubt, maxDoubts+1)
	for i := range many {
		many[i] = Doubt{Missing, "c", float64(i) / float64(len(many))}
	}
	expect(t, Reading{Diagram: d, Doubts: many[:maxDoubts]}, nil, Confirm, "c")
	for _, c := range []struct {
		name   string
		doubts []Doubt
		ids    []string
		reason string
	}{
		{"unknown element", []Doubt{{Missing, "c9", 0.5}}, []string{"c9"}, "does not have"},
		{"unknown segment", []Doubt{{Extra, "s9", 0}}, []string{"s9"}, "does not have"},
		{"no ID", []Doubt{{Missing, "", 0.5}}, nil, "does not have"},
		{"control characters in an ID", []Doubt{{Missing, "c\x1b", 0.5}}, []string{"c\uFFFD"}, "does not have"},
		{"no kind", []Doubt{{ID: "c", At: 0.5}}, []string{"c"}, "missing or extra"},
		{"unknown kind", []Doubt{{Extra + 1, "c", 0.5}}, []string{"c"}, "missing or extra"},
		{"negative kind", []Doubt{{-1, "c", 0.5}}, []string{"c"}, "missing or extra"},
		{"missing at a segment", []Doubt{{Missing, "s1", 0.5}}, []string{"s1"}, "must name"},
		{"extra circle", []Doubt{{Extra, "c", 0}}, []string{"c"}, "must name"},
		{"a full turn", []Doubt{{Missing, "c", 1}}, []string{"c"}, "less than 1"},
		{"before the marker", []Doubt{{Missing, "c", -0.01}}, []string{"c"}, "less than 1"},
		{"NaN", []Doubt{{Missing, "c", math.NaN()}}, []string{"c"}, "less than 1"},
		{"infinite", []Doubt{{Missing, "c", math.Inf(1)}}, []string{"c"}, "less than 1"},
		{"a place for an extra one", []Doubt{{Extra, "s1", 0.25}}, []string{"s1"}, "no other place"},
		{"twice", []Doubt{{Missing, "c", 0.5}, {Extra, "s1", 0}, {Missing, "c", 0.5}}, []string{"c"}, "twice"},
		{"extra twice", []Doubt{{Extra, "s1", 0}, {Extra, "s1", 0}}, []string{"s1"}, "twice"},
		{"a bad one after a good one", []Doubt{{Missing, "c", 0.5}, {Missing, "c", 2}}, []string{"c"}, "less than 1"},
		{"too many", many, nil, "more than 1000"},
	} {
		v := Gate(Reading{Diagram: d, Doubts: c.doubts}, nil)
		if v.Kind != Reject || v.Program != "" || !reflect.DeepEqual(v.IDs, c.ids) || !strings.Contains(v.Reason, c.reason) {
			t.Errorf("%s: %+v", c.name, v)
		}
	}
}

// FuzzGateDoubts: the gate never panics on doubts, never accepts a reading
// that has one, and asks about its element or refuses it.
func FuzzGateDoubts(f *testing.F) {
	f.Add(1, "c", 0.5, 2, "s1", 0.0)
	f.Add(1, "c", 0.5, 1, "c", 0.5)
	f.Add(0, "", math.NaN(), -7, "s\x00", math.Inf(-1))
	f.Fuzz(func(t *testing.T, k1 int, id1 string, at1 float64, k2 int, id2 string, at2 float64) {
		ds := []Doubt{{DoubtKind(k1), id1, at1}, {DoubtKind(k2), id2, at2}}
		v := Gate(Reading{Diagram: ring([]string{"print(1)", "print(2)"}, 90, 180), Doubts: ds}, nil)
		good := ds[0] != ds[1]
		for _, d := range ds {
			circle := d.Kind == Missing && d.ID == "c" && d.At >= 0 && d.At < 1
			segment := d.Kind == Extra && (d.ID == "s1" || d.ID == "s2") && d.At == 0
			good = good && (circle || segment)
		}
		if good != (v.Kind == Confirm) || !good && v.Kind != Reject {
			t.Fatalf("%+v: %+v", ds, v)
		}
		if good && (!contains(v.IDs, id1) || !contains(v.IDs, id2)) {
			t.Fatalf("%s: IDs %v", strconv.Quote(id1+" "+id2), v.IDs)
		}
	})
}
