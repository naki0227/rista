package recogeval

import (
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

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
	for _, c := range conds {
		if c.FalseDoubtRate > 0 {
			continue
		}
		n := partlyDoubted(t, progs, c, seeds)
		t.Logf("%v: %d flagged errors also miss a boundary that no doubt names", c, n)
		if (c.DoubtRate == 0 || c.DoubtRate == 1) && n != 0 {
			t.Errorf("%v: %d errors doubted in part", c, n)
		}
	}
	base := tab.Rows[0]
	if base.Counts != before.Counts || base.Counts[Silent] == 0 {
		t.Errorf("without doubts: %v, want the row of Conditions %v with silent errors", base.Counts, before.Counts)
	}
	honest := 0
	for i, r := range tab.Rows {
		if r.Honest() {
			honest++
		}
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
	if honest != len(falseDoubtRates) {
		t.Errorf("%d honest rows, want one for each of the %d rates of false doubts", honest, len(falseDoubtRates))
	}
}

// partlyDoubted counts the errors of c that the gate flagged although the
// reading missed a boundary that no doubt names: a person is asked about one
// missed boundary, and another stays unsaid. c raises no false doubt.
func partlyDoubted(t *testing.T, progs []Program, c Condition, seeds int) (n int) {
	t.Helper()
	for _, p := range progs {
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			t.Fatal(err)
		}
		d := Layout(spatial.FromProgramIn(prog, p.Pack))
		for s := 0; s < seeds; s++ {
			r := Apply(d, Noise{Seed: seedFor(p, s), DropRate: c.DropRate, DoubtRate: c.DoubtRate, Reported: c.Reported, AltRate: c.AltRate})
			missed := boundaries(d) - boundaries(r.Diagram)
			if len(r.Doubts) == 0 || len(r.Doubts) >= missed {
				continue
			}
			if Classify(Gate(r, p.Pack), syntax.FormatIn(prog, p.Pack)) == Flagged {
				n++
			}
		}
	}
	return n
}

// TestDoubtConditions pins the grid of the documents (ADR 0020, 2026-12-22).
func TestDoubtConditions(t *testing.T) {
	var got [][2]float64
	for _, c := range DoubtConditions() {
		got = append(got, [2]float64{c.DoubtRate, c.FalseDoubtRate})
		if c.DropRate != 0.02 || c.Sigma != 0 || c.TextRate != 0 || c.Layout != "" {
			t.Errorf("%v: other noise than missed boundaries", c)
		}
	}
	want := [][2]float64{
		{0, 0}, {0.25, 0}, {0.5, 0}, {0.75, 0}, {0.9, 0}, {1, 0},
		{0, 0.01}, {0.25, 0.01}, {0.5, 0.01}, {0.75, 0.01}, {0.9, 0.01}, {1, 0.01},
		{0, 0.05}, {0.25, 0.05}, {0.5, 0.05}, {0.75, 0.05}, {0.9, 0.05}, {1, 0.05},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%v, want %v", got, want)
	}
}

// TestHonest: a condition that misses boundaries is honest only when every
// one of them is doubted; one that misses none needs no doubt.
func TestHonest(t *testing.T) {
	for _, c := range []struct {
		drop, doubt, reported, alt float64
		want                       bool
	}{
		{0, 0, 1, 1, true},
		{0.02, 0, 1, 1, false},
		{0.02, 0.9, 1, 1, false},
		{0.02, 1, 1, 1, true},
		{0.02, 1, 0.5, 1, false},
		{0.02, 1, 1, 0.5, false},
	} {
		if got := (Condition{DropRate: c.drop, DoubtRate: c.doubt, Reported: c.reported, AltRate: c.alt}).Honest(); got != c.want {
			t.Errorf("%+v: %v", c, got)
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
