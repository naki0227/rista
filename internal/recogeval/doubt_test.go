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

// TestDoubtPlaces: the place that the simulated recognizer reports is where
// the missed boundary was, and stays when the drawing turns, grows or moves.
func TestDoubtPlaces(t *testing.T) {
	o := spatial.Point{X: 5, Y: -3}
	for _, turned := range []float64{0, 77, 200} {
		c := spatial.Circle{Center: o, Radius: 40, Start: at(o, 40, turned)}
		for _, deg := range []float64{0, 4, 90, 180, 270, 359} {
			if got := turnOf(c, at(o, 40, turned+deg)); math.Abs(got-deg/360) > 1e-9 && math.Abs(got-deg/360) < 1-1e-9 || got < 0 || got >= 1 {
				t.Errorf("turned %v: %v° is at %v", turned, deg, got)
			}
		}
	}
	// A rectangle on its side: its top runs down the screen.
	r := spatial.Rect{Corners: [4]spatial.Point{{X: 100, Y: 0}, {X: 100, Y: 50}, {X: 0, Y: 50}, {X: 0, Y: 0}}}
	for _, c := range []struct {
		p    spatial.Point
		want float64
	}{{spatial.Point{X: 75, Y: 9}, 0.25}, {spatial.Point{X: 104, Y: 9}, 0}, {spatial.Point{X: -4, Y: 9}, math.Nextafter(1, 0)}} {
		if got := downOf(r, c.p); got != c.want {
			t.Errorf("%v is at %v, want %v", c.p, got, c.want)
		}
	}
}

// TestApplyDoubts: every missed boundary is doubted at rate 1 and none at
// rate 0, the rates leave the rest of the reading alone, and a higher rate
// keeps the doubts of a lower one.
func TestApplyDoubts(t *testing.T) {
	d, pk := structDiagram(t)
	count := func(d spatial.Diagram) (n int) {
		for _, c := range d.Circles {
			n += len(c.Segments)
		}
		for _, r := range d.Rects {
			n += len(r.Fields)
		}
		return n
	}
	missedInRect := 0
	for seed := int64(0); seed < 200; seed++ {
		n := Noise{Seed: seed, Sigma: 0.01, DropRate: 0.3, Reported: 1}
		none := Apply(d, n)
		if none.Doubts != nil {
			t.Fatalf("seed %d: doubts at rate 0: %v", seed, none.Doubts)
		}
		var before map[Doubt]bool
		for _, rate := range []float64{0.3, 0.7, 1} {
			n.DoubtRate, n.FalseDoubtRate = rate, rate
			r := Apply(d, n)
			now := map[Doubt]bool{}
			for _, x := range r.Doubts {
				now[x] = true
			}
			for x := range before {
				if !now[x] {
					t.Fatalf("seed %d: rate %v lost %v", seed, rate, x)
				}
			}
			before = now
			if rate == 1 {
				missed, extra := 0, 0
				for _, x := range r.Doubts {
					if x.Kind == Extra {
						extra++
						continue
					}
					missed++
					if x.ID == d.Rects[0].ID {
						missedInRect++
					}
				}
				if missed != count(d)-count(r.Diagram) || extra != count(r.Diagram) {
					t.Fatalf("seed %d: %d missing and %d extra for %d of %d boundaries", seed, missed, extra, count(r.Diagram), count(d))
				}
				if v := Gate(r, pk); v.Kind == Accept || strings.Contains(v.Reason, "doubted boundar") {
					t.Fatalf("seed %d: the simulated doubts are malformed or pass: %+v", seed, v)
				}
			}
			r.Doubts = nil
			if !reflect.DeepEqual(r, none) {
				t.Fatalf("seed %d: rate %v changed the reading", seed, rate)
			}
		}
	}
	if missedInRect == 0 {
		t.Error("no field was missed; the test shows nothing about rectangles")
	}
}

// TestBenchDoubts shows how the silent errors of missed boundaries change
// under assumed rates of doubt. The rates are assumptions: the table says
// what a recognizer with them would cost and save, not how one performs.
func TestBenchDoubts(t *testing.T) {
	full := fullRun()
	seeds := 2
	if full {
		seeds = 5
	}
	progs, _ := programs(t, full)
	conds := DoubtConditions()
	old := Conditions()
	old = old[len(old)-1:]
	tab, err := Evaluate(progs, append(old, conds...), seeds, confusions(t))
	if err != nil {
		t.Fatal(err)
	}
	before := tab.Rows[0]
	tab.Rows = tab.Rows[1:]
	t.Logf("programs %d, seeds %d; the rates are assumptions, not measurements\n%s", len(progs), seeds, tab.FormatDoubts())
	base := tab.Rows[0]
	if base.Counts != before.Counts || base.Counts[Silent] == 0 {
		t.Errorf("without doubts: %v, want the row of Conditions %v with silent errors", base.Counts, before.Counts)
	}
	for i, r := range tab.Rows {
		if r.Counts[Rejected] != base.Counts[Rejected] || r.Wrong() != base.Wrong() {
			t.Errorf("%v: %v; the doubts must not change what was read (%v)", r.Condition, r.Counts, base.Counts)
		}
		if r.Honest() && r.Counts[Silent] > 0 {
			t.Errorf("%v: %d silent errors although every missed boundary was doubted: %v", r.Condition, r.Counts[Silent], r.Silents)
		}
		if r.FalseDoubtRate == 0 && r.Counts[Needless] != base.Counts[Needless] {
			t.Errorf("%v: needless confirmations without a false doubt: %v", r.Condition, r.Counts)
		}
		if i%len(doubtRates) > 0 && r.Counts[Silent] > tab.Rows[i-1].Counts[Silent] {
			t.Errorf("%v: more silent errors than at a lower rate: %v", r.Condition, r.Counts)
		}
	}
}

func TestFormatDoubts(t *testing.T) {
	row := func(dr, fr float64, counts ...int) Row {
		r := Row{Condition: Condition{DropRate: 0.02, DoubtRate: dr, FalseDoubtRate: fr}, N: 20}
		copy(r.Counts[:], counts)
		return r
	}
	rows := []Row{row(0, 0, 14, 0, 2, 0, 4), row(0.5, 0, 14, 0, 2, 2, 2), row(0.5, 0.01, 11, 3, 2, 3, 1)}
	got := strings.Split(Table{Rows: rows}.FormatDoubts(), "\n")
	if want := "| 0.5 | 0.01 | 20 | 11 | 3 | 2 | 3 | 1 | 1 | 25.0% | +3（15.0%） |"; len(got) != 6 || got[4] != want {
		t.Errorf("%q, want %q", got, want)
	}
	if s := (Table{Rows: []Row{row(1, 1)}}).FormatDoubts(); !strings.Contains(s, "| 0 | - | 0 | - | +0（0.0%） |") {
		t.Error(s)
	}
	if s := (Condition{DropRate: 0.02, DoubtRate: 0.5, Calibration: "honest"}).String(); s != "sigma=0 text=0 honest drop=0.02 doubt=0.5 false=0" {
		t.Error(s)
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
