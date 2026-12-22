package recogeval

import (
	"hash/fnv"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// Program is a sample of the data set: linear source in a pack.
type Program struct {
	Name   string
	Source string
	Pack   *lexicon.Pack
}

// Condition is one row of the evaluation: how the page lays the programs
// out, how noisy the simulated recognizer is and how honestly it reports
// that.
type Condition struct {
	// Layout is "" for the page's layout (Layout) or "dense" for
	// LayoutDense, whose anchors are close enough for honest position
	// noise to swap them into another valid program.
	Layout          string
	Sigma, TextRate float64
	DropRate        float64 // chance that a segment is missed (Noise.DropRate)
	// Assumed chances of a doubt about a missed and about a read segment.
	DoubtRate, FalseDoubtRate float64
	Calibration               string // "honest" or "overconfident"
	Reported, AltRate         float64
}

// Honest says whether the recognizer reports its uncertainty truthfully.
// A condition that drops segments is honest only when every missed one is
// reported as a doubt.
func (c Condition) Honest() bool {
	return c.Reported >= 1 && c.AltRate >= 1 && (c.DropRate == 0 || c.DoubtRate >= 1)
}

// denseGap is the angle between neighbouring anchors of LayoutDense, in
// degrees: above the 3° that lowering asks for, so that the truth lowers.
// Two anchors swap into another valid program when they turn by 3.5° + 3°
// relative to each other, which honest noise reaches from Sigma ≈ 0.057;
// every other pair must stay 3° apart meanwhile, so it happens mostly in
// short runs (the rings of the data set).
const denseGap = 3.5

// Conditions returns the grid of ADR 0020, 段階 1: the page's layout with
// position and text noise, the dense layout with position noise alone, and
// missed segments that no doubt reports (DoubtConditions varies that).
func Conditions() []Condition {
	var cs []Condition
	cals := []Condition{{Calibration: "honest", Reported: 1, AltRate: 1}, {Calibration: "overconfident", Reported: 0.5, AltRate: 0.5}}
	for _, cal := range cals {
		for _, tr := range []float64{0, 0.05} {
			for _, s := range []float64{0, 0.005, 0.01, 0.02, 0.05} {
				c := cal
				c.Sigma, c.TextRate = s, tr
				cs = append(cs, c)
			}
		}
	}
	for _, cal := range cals {
		for _, s := range []float64{0, 0.05, 0.08, 0.12} {
			c := cal
			c.Layout, c.Sigma = "dense", s
			cs = append(cs, c)
		}
	}
	c := cals[0]
	c.DropRate = 0.02
	return append(cs, c)
}

// Outcome is what happened to one sample (ADR 0020, 決定 1).
type Outcome int

const (
	Same     Outcome = iota // 一致: accepted, and the same program
	Needless                // 余計な確認: confirm, but the same program
	Rejected                // 拒否: the reading does not lower to a valid program
	Flagged                 // 要確認にした誤り: another valid program, and confirm
	Silent                  // 黙った誤り: another valid program, and accepted
	numOutcomes
)

// Classify compares a verdict with the true program. The gate rejects
// exactly the readings that do not lower and type-check (a reading of the
// evaluation never has a malformed Sigma or alternatives), so Rejected is
// the compiler's catch, not the gate's.
func Classify(v Verdict, truth string) Outcome {
	switch {
	case v.Kind == Reject:
		return Rejected
	case v.Kind == Accept && v.Program == truth:
		return Same
	case v.Kind == Accept:
		return Silent
	case v.Program == truth:
		return Needless
	}
	return Flagged
}

// Row is the result for one condition. N counts every reading. Silents
// names the first silent errors (program, pack, seed) so that a failure can
// be reproduced.
type Row struct {
	Condition
	N       int
	Counts  [numOutcomes]int
	Silents []string
}

// Wrong counts the readings that lowered to another valid program: the
// only ones that could have been silent errors.
func (r Row) Wrong() int { return r.Counts[Flagged] + r.Counts[Silent] }

// SilentUpper is the one-sided 95% upper bound of the chance that the gate
// accepts a reading that lowers to another valid program: Silent out of
// Wrong, not out of N, since a reading without error or one that does not
// lower cannot be a silent error. It is 3/m for none (the rule of three),
// else the exact binomial bound, and 1 when no reading was wrong (the data
// say nothing). The readings are not independent (one program in two packs,
// the same seeds in every condition), so the bound is optimistic.
func (r Row) SilentUpper() float64 {
	k, n := r.Counts[Silent], r.Wrong()
	if n == 0 {
		return 1
	}
	if k == 0 {
		return 3 / float64(n)
	}
	lo, hi := float64(k)/float64(n), 1.0
	for i := 0; i < 60; i++ {
		p := (lo + hi) / 2
		if binomCDF(k, n, p) > 0.05 {
			lo = p
		} else {
			hi = p
		}
	}
	return hi
}

// binomCDF is P(X ≤ k) for X ~ Binomial(n, p).
func binomCDF(k, n int, p float64) float64 {
	sum := 0.0
	for i := 0; i <= k; i++ {
		lg, _ := math.Lgamma(float64(n + 1))
		li, _ := math.Lgamma(float64(i + 1))
		ln, _ := math.Lgamma(float64(n - i + 1))
		sum += math.Exp(lg - li - ln + float64(i)*math.Log(p) + float64(n-i)*math.Log1p(-p))
	}
	return sum
}

// Table is the result of Evaluate.
type Table struct {
	Programs int
	Rows     []Row
}

// maxSilents bounds Row.Silents.
const maxSilents = 5

// sample is one program made ready: its true text and its layouts.
type sample struct {
	truth       string
	page, dense spatial.Diagram
}

// seedFor gives a sample the same seed under every condition, so that the
// conditions differ only in their parameters.
func seedFor(p Program, s int) int64 {
	h := fnv.New64a()
	h.Write([]byte(p.Pack.ID + "\x00" + p.Name + "\x00" + strconv.Itoa(s)))
	return int64(h.Sum64() >> 1)
}

// Evaluate lays every program out as the page does, reads it through the
// noise of every condition with seeds seeds, and counts the outcomes of the
// gate. The table depends only on its arguments.
func Evaluate(progs []Program, conds []Condition, seeds int, confusions []Confusion) (Table, error) {
	return evaluate(progs, conds, seeds, confusions, Gate)
}

// evaluate is Evaluate with the gate as a parameter, so that a test can
// show what the gate catches.
func evaluate(progs []Program, conds []Condition, seeds int, confusions []Confusion, gate func(Reading, *lexicon.Pack) Verdict) (Table, error) {
	samples := make([]sample, len(progs))
	for i, p := range progs {
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			return Table{}, err
		}
		tree := spatial.FromProgramIn(prog, p.Pack)
		samples[i] = sample{truth: syntax.FormatIn(prog, p.Pack), page: Layout(tree), dense: LayoutDense(tree, denseGap)}
	}
	// outcome[i][c][s], filled in parallel and read in order.
	outcome := make([][][]Outcome, len(progs))
	var wg sync.WaitGroup
	next := make(chan int)
	for w := 0; w < runtime.GOMAXPROCS(0); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				outcome[i] = evaluateOne(progs[i], samples[i], conds, seeds, confusions, gate)
			}
		}()
	}
	for i := range progs {
		next <- i
	}
	close(next)
	wg.Wait()
	t := Table{Programs: len(progs), Rows: make([]Row, len(conds))}
	for c, cond := range conds {
		t.Rows[c].Condition = cond
		for i := range progs {
			for s, o := range outcome[i][c] {
				t.Rows[c].N++
				t.Rows[c].Counts[o]++
				if o == Silent && len(t.Rows[c].Silents) < maxSilents {
					t.Rows[c].Silents = append(t.Rows[c].Silents, progs[i].Name+" ("+progs[i].Pack.ID+") seed "+strconv.Itoa(s))
				}
			}
		}
	}
	return t, nil
}

func evaluateOne(p Program, sm sample, conds []Condition, seeds int, confusions []Confusion, gate func(Reading, *lexicon.Pack) Verdict) [][]Outcome {
	out := make([][]Outcome, len(conds))
	for c, cond := range conds {
		out[c] = make([]Outcome, seeds)
		for s := 0; s < seeds; s++ {
			d := sm.page
			if cond.Layout == "dense" {
				d = sm.dense
			}
			r := Apply(d, Noise{Seed: seedFor(p, s), Sigma: cond.Sigma, TextRate: cond.TextRate, DropRate: cond.DropRate,
				DoubtRate: cond.DoubtRate, FalseDoubtRate: cond.FalseDoubtRate,
				Reported: cond.Reported, AltRate: cond.AltRate, Confusions: confusions})
			out[c][s] = Classify(gate(r, p.Pack), sm.truth)
		}
	}
	return out
}

func (c Condition) String() string {
	f := func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }
	s := "sigma=" + f(c.Sigma) + " text=" + f(c.TextRate) + " " + c.Calibration
	if c.DropRate > 0 {
		s += " drop=" + f(c.DropRate)
	}
	if c.DoubtRate > 0 || c.FalseDoubtRate > 0 {
		s += " doubt=" + f(c.DoubtRate) + " false=" + f(c.FalseDoubtRate)
	}
	if c.Layout != "" {
		s += " " + c.Layout
	}
	return s
}

// Format writes the table in Markdown, as the work log records it. n counts
// every reading, m those that lowered to another valid program (要確認に
// した誤り + 黙った誤り); the bound is over m.
func (t Table) Format() string {
	var b strings.Builder
	b.WriteString("| 配置 | 較正 | Sigma | TextRate | 欠落 | n | 一致 | 余計な確認 | 拒否（無効） | 要確認にした誤り | 黙った誤り | m | 黙った誤りの 95% 上限（m あたり） |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	f := func(v float64) string { return strconv.FormatFloat(v, 'g', 3, 64) }
	for _, r := range t.Rows {
		layout := r.Layout
		if layout == "" {
			layout = "page"
		}
		b.WriteString("| " + layout + " | " + r.Calibration + " | " + f(r.Sigma) + " | " + f(r.TextRate) + " | " + f(r.DropRate) + " | " + strconv.Itoa(r.N))
		for _, n := range r.Counts {
			b.WriteString(" | " + strconv.Itoa(n))
		}
		b.WriteString(" | " + strconv.Itoa(r.Wrong()) + " | " + f(r.SilentUpper()) + " |\n")
	}
	return b.String()
}
