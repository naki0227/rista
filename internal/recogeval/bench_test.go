package recogeval

import (
	"reflect"
	"testing"
	"time"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
)

// lowerOnly is a gate without the gate: it accepts whatever lowers and
// type-checks. The tests use it to show that the thresholds would fail.
func lowerOnly(r Reading, pk *lexicon.Pack) Verdict {
	text, err := recoggate.LowerProgram(r.Diagram, pk)
	if err != nil {
		return Verdict{Kind: Reject, Reason: err.Error()}
	}
	return Verdict{Kind: Accept, Program: text}
}

// TestBench runs the evaluation of ADR 0020, 段階 1 and fails on its
// thresholds: every sample is 一致 without noise, and no silent error under
// honest calibration. go test -run TestBench -v prints the table;
// RISTA_RECOG_FULL=1 runs the whole data set with five seeds.
func TestBench(t *testing.T) {
	full := fullRun()
	seeds := 2
	if full {
		seeds = 5
	}
	progs, skipped := programs(t, full)
	start := time.Now()
	tab, err := Evaluate(progs, Conditions(), seeds, confusions(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("programs %d (skipped %d: %v), seeds %d, %v\n%s", len(progs), len(skipped), skipped, seeds, time.Since(start).Round(time.Millisecond), tab.Format())
	for _, r := range tab.Rows {
		for _, s := range r.Silents {
			t.Logf("silent: %v: %s", r.Condition, s)
		}
	}
	thresholds(t, tab)
	overconfident, dropped := 0, 0
	for _, r := range tab.Rows {
		switch {
		case r.DropRate > 0:
			dropped += r.Counts[Silent]
		case !r.Honest():
			overconfident += r.Counts[Silent]
		}
	}
	// Reported, not thresholds: if they were 0 the data could not show
	// what a person's confirmation is for (ADR 0020, Q1).
	t.Logf("silent errors under overconfidence: %d; with missed segments: %d", overconfident, dropped)
}

// thresholds are the CI thresholds of ADR 0020, 段階 1.
func thresholds(t *testing.T, tab Table) {
	t.Helper()
	positionWrong := 0
	for _, r := range tab.Rows {
		if r.N == 0 {
			t.Errorf("%v: no samples", r.Condition)
		}
		if r.Sigma == 0 && r.TextRate == 0 && r.DropRate == 0 && r.Counts[Same] != r.N {
			t.Errorf("%v: %v of %d without noise, want all 一致", r.Condition, r.Counts, r.N)
		}
		if r.Honest() && r.Counts[Silent] > 0 {
			t.Errorf("%v: %d silent errors under honest calibration: %v", r.Condition, r.Counts[Silent], r.Silents)
		}
		if r.Honest() && r.TextRate == 0 {
			positionWrong += r.Wrong()
		}
	}
	// Without readings that position noise alone turns into another valid
	// program, the second threshold could not fail for positions.
	if positionWrong == 0 {
		t.Error("position noise never gave another valid program under honest calibration; the bench shows nothing about the perturbation check")
	}
}

// TestBenchNeedsTheGate shows that the thresholds measure the gate: with
// a gate that accepts whatever lowers, the same data has silent errors
// under honest calibration.
func TestBenchNeedsTheGate(t *testing.T) {
	progs, _ := programs(t, false)
	conds := []Condition{{Sigma: 0, TextRate: 0.05, Calibration: "honest", Reported: 1, AltRate: 1}}
	tab, err := evaluate(progs, conds, 2, confusions(t), lowerOnly)
	if err != nil {
		t.Fatal(err)
	}
	if tab.Rows[0].Counts[Silent] == 0 {
		t.Errorf("no silent errors without the gate: %v", tab.Rows[0].Counts)
	}
}

func TestBenchDeterministic(t *testing.T) {
	progs, _ := programs(t, false)
	progs = progs[:4]
	conds := Conditions()
	a, err := Evaluate(progs, conds, 1, confusions(t))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Evaluate(progs, conds, 1, confusions(t))
	if !reflect.DeepEqual(a, b) {
		t.Errorf("two tables:\n%s\n%s", a.Format(), b.Format())
	}
}

func TestEvaluateEdges(t *testing.T) {
	tab, err := Evaluate(nil, Conditions(), 2, nil)
	if err != nil || len(tab.Rows) != len(Conditions()) || tab.Rows[0].N != 0 || tab.Rows[0].SilentUpper() != 1 {
		t.Errorf("no programs: %+v %v", tab, err)
	}
	if _, err := Evaluate([]Program{{Name: "bad", Source: "print(", Pack: lexicon.Latin()}}, Conditions(), 1, nil); err == nil {
		t.Error("a program that does not parse must be an error")
	}
}

func TestClassifyAndBound(t *testing.T) {
	for _, c := range []struct {
		v    Verdict
		want Outcome
	}{
		{Verdict{Kind: Accept, Program: "p"}, Same},
		{Verdict{Kind: Accept, Program: "q"}, Silent},
		{Verdict{Kind: Confirm, Program: "p"}, Needless},
		{Verdict{Kind: Confirm, Program: "q"}, Flagged},
		{Verdict{Kind: Reject}, Rejected},
		{Verdict{Kind: Reject, Program: "p"}, Rejected},
	} {
		if got := Classify(c.v, "p"); got != c.want {
			t.Errorf("%+v: %v, want %v", c.v, got, c.want)
		}
	}
	// The bound counts only the readings that lowered to another valid
	// program (flagged or silent); same or invalid readings could not have
	// been silent errors.
	for _, c := range []struct {
		k, flagged, others int
		want               float64
	}{{0, 300, 5000, 0.01}, {1, 99, 0, 0.0466}, {5, 95, 1000, 0.1023}, {0, 0, 890, 1}} {
		r := Row{N: c.k + c.flagged + c.others}
		r.Counts[Silent] = c.k
		r.Counts[Flagged] = c.flagged
		r.Counts[Same] = c.others
		if got := r.SilentUpper(); got < c.want-5e-4 || got > c.want+5e-4 {
			t.Errorf("bound %d/%d+%d = %v, want %v", c.k, c.flagged, c.others, got, c.want)
		}
		if r.Wrong() != c.k+c.flagged {
			t.Errorf("wrong %d", r.Wrong())
		}
	}
	if s := (Condition{Sigma: 0.02, TextRate: 0.05, Calibration: "honest"}).String(); s != "sigma=0.02 text=0.05 honest" {
		t.Error(s)
	}
}
