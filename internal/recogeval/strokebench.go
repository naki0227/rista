package recogeval

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// StrokeCondition is one row of the evaluation of recogstroke: a layout and
// a pen. The strokes are synthetic, so no row is a result on handwriting.
type StrokeCondition struct {
	Name   string
	Layout string // as Condition.Layout
	Pen    Pen
}

// StrokeConditions returns the rows of ADR 0020, 段階 3.
func StrokeConditions() []StrokeCondition {
	base := Pen{Wobble: 0.02, Jitter: 0.005, Ellipse: 0.03, Pieces: 1, Break: 5, Fill: 0.6, Large: 0.1, Loose: 0.3}
	with := func(f func(*Pen)) Pen { p := base; f(&p); return p }
	return []StrokeCondition{
		{"clean", "", Pen{Pieces: 1, Fill: 0.6, Large: 0.1}},
		{"base", "", base},
		{"shaky", "", with(func(p *Pen) { p.Wobble, p.Jitter = 0.08, 0.02 })},
		{"ellipse", "", with(func(p *Pen) { p.Ellipse = 0.1 })},
		{"flat ellipse", "", with(func(p *Pen) { p.Ellipse = 0.2 })},
		{"3 pieces", "", with(func(p *Pen) { p.Pieces, p.Break = 3, 10 })},
		{"8 pieces", "", with(func(p *Pen) { p.Pieces, p.Break = 8, 15 })},
		{"open", "", with(func(p *Pen) { p.Break = 60 })},
		{"loose spaces", "", with(func(p *Pen) { p.Loose = 1.5 })},
		{"crowded", "", with(func(p *Pen) { p.Fill = 0.9 })},
		{"big letters", "", with(func(p *Pen) { p.Fill, p.Large = 0.8, 0.22 })},
		{"touching", "", with(func(p *Pen) { p.Fill, p.Large = 0.92, 0.22 })},
		{"dense", "dense", base},
		{"stains", "", with(func(p *Pen) { p.Stains = 3 })},
	}
}

// StrokeRow counts, for one condition, how the reading compares with what
// was drawn, layer by layer. Things are matched by geometry; one that could
// be matched with two others is counted as unmatched.
type StrokeRow struct {
	Name string
	N    int
	// Circles: drawn, read, and matched one to one; of the matched ones,
	// those whose start marker was found, whose parent is the matched one,
	// and whose elements are all matched and in the true order.
	Circles, CirclesRead, CirclesMatched, Starts, Parents, Orders int
	// Texts drawn on rings, and what became of them: read as one, missed
	// (or on an unmatched circle), read as more than one, and texts that
	// share a read segment with another. Doubted counts those of the last
	// three where a doubt names the place.
	Texts, TextsMatched, Missed, Split, Merged int
	MissedDoubted, SplitDoubted, MergedDoubted int
	Spurious                                   int // read segments where nothing was written
	Leftovers                                  int
	// CirclesShown are the unmatched circles with a stroke of their ring in
	// a Leftover, where a person can see it.
	CirclesShown int
	// Points are the centres, radii and start markers of the matched
	// circles; SigmaHolds of them are within the reported Sigma of d.
	SigmaHolds, Points int
	Counts             [numOutcomes]int
	Unread             int // an element had no true text, or no circle was found
	// OnlyDoubts are the 要確認にした誤り that would have been silent
	// errors if the recognizer had raised no doubt.
	OnlyDoubts int
	Silents    []string
}

// EvaluateStrokes draws every program with seeds seeds, reads the strokes,
// fills in the true texts as a person would who looks at each element alone,
// and asks the gate. It is slower than Evaluate and runs in order.
func EvaluateStrokes(progs []Program, conds []StrokeCondition, seeds int) ([]StrokeRow, error) {
	rows := make([]StrokeRow, len(conds))
	for k, c := range conds {
		rows[k].Name = c.Name
	}
	for _, p := range progs {
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			return nil, err
		}
		truth := syntax.FormatIn(prog, p.Pack)
		tree := spatial.FromProgramIn(prog, p.Pack)
		for k, c := range conds {
			d := Layout(tree)
			if c.Layout == "dense" {
				d = LayoutDense(tree, denseGap)
			}
			for s := 0; s < seeds; s++ {
				ink := Ink(d, c.Pen, seedFor(p, s))
				row := &rows[k]
				row.N++
				res, err := recogstroke.Recognize(ink.Strokes)
				texts := row.compare(d, ink, res)
				if err != nil {
					row.Unread++
					continue
				}
				r, err := res.Fill(texts)
				if err != nil {
					row.Unread++
					continue
				}
				o := Classify(Gate(r, p.Pack), truth)
				row.Counts[o]++
				if o == Flagged && len(r.Doubts) > 0 {
					r.Doubts = nil
					if Classify(Gate(r, p.Pack), truth) == Silent {
						row.OnlyDoubts++
					}
				}
				if o == Silent && len(row.Silents) < maxSilents {
					row.Silents = append(row.Silents, p.Name+" ("+p.Pack.ID+") seed "+strconv.Itoa(s))
				}
			}
		}
	}
	return rows, nil
}

// FormatStrokes writes the rows in Markdown.
func FormatStrokes(rows []StrokeRow) string {
	var b strings.Builder
	line := func(cells ...string) { b.WriteString("| " + strings.Join(cells, " | ") + " |\n") }
	of := func(k, n int) string {
		if n == 0 {
			return "-"
		}
		return strconv.FormatFloat(float64(k)/float64(n), 'f', 3, 64)
	}
	it := strconv.Itoa
	line("条件", "図", "円", "円の適合率", "円の再現率", "見落とした円（余りに出た）", "᛭", "包含", "読み順", "余り", "Sigma の内側")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		m := r.CirclesMatched
		line(r.Name, it(r.N), it(r.Circles), of(m, r.CirclesRead), of(m, r.Circles), it(r.Circles-m)+"（"+it(r.CirclesShown)+"）", of(r.Starts, m), of(r.Parents, m), of(r.Orders, m), it(r.Leftovers), of(r.SigmaHolds, r.Points))
	}
	b.WriteString("\n")
	line("条件", "区切り", "1 対 1", "見落とし（疑い）", "分割（疑い）", "併合（疑い）", "余分", "埋められない", "一致", "余計な確認", "拒否（無効）", "要確認にした誤り", "黙った誤り", "疑いが無ければ黙った誤り")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		cells := []string{r.Name, it(r.Texts), it(r.TextsMatched),
			it(r.Missed) + "（" + it(r.MissedDoubted) + "）", it(r.Split) + "（" + it(r.SplitDoubted) + "）", it(r.Merged) + "（" + it(r.MergedDoubted) + "）",
			it(r.Spurious), it(r.Unread)}
		for _, n := range r.Counts {
			cells = append(cells, it(n))
		}
		line(append(cells, it(r.OnlyDoubts))...)
	}
	return b.String()
}
