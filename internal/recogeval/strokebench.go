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
	// Two lines, as wide apart as the band of ±15% allows but for the errors of
	// the pen, with ᛭ and the letters between them.
	band := func(f func(*Pen)) Pen {
		p := base
		p.Outer, p.Inner, p.Base, p.Mark = 1.12, 0.85, 0.9, 0.985
		f(&p)
		return p
	}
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
		{"crossing letters", "", with(func(p *Pen) { p.Cross = true })},
		{"on the ring", "", with(func(p *Pen) { p.Cross, p.Base = true, 1 })},
		{"across the ring", "", with(func(p *Pen) { p.Cross, p.Base = true, 0.97 })},
		{"no start", "", with(func(p *Pen) { p.Cross, p.Base, p.NoStart = true, 0.97, true })},
		{"tremor", "", with(func(p *Pen) { p.Tremor = 0.003 })},
		{"moved texts", "", with(func(p *Pen) { p.Shift = 0.2 })},
		{"band", "", band(func(p *Pen) {})},
		{"narrow band", "", band(func(p *Pen) { p.Outer, p.Inner, p.Base, p.Mark, p.Large = 1, 0.88, 0.91, 1, 0.055 })},
		{"full band", "", band(func(p *Pen) { p.Fill, p.Large, p.Base = 0.9, 0.16, 0.89 })},
		{"shaky band", "", band(func(p *Pen) { p.Wobble, p.Jitter = 0.08, 0.02 })},
		{"band, 3 pieces", "", band(func(p *Pen) { p.Pieces, p.Break = 3, 10 })},
		{"band, crossing letters", "", band(func(p *Pen) { p.Cross = true })},
		{"band, no start", "", band(func(p *Pen) { p.Cross, p.NoStart = true, true })},
		{"band, lone cross", "", band(func(p *Pen) { p.Lone = 0.985 })},
		{"band, lone cross on a line", "", band(func(p *Pen) { p.Lone = 1.12 })},
		{"outside two lines", "", band(func(p *Pen) { p.Outer, p.Inner, p.Base, p.Mark = 1, 0.93, 0, 1 })},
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
	// AnchorHolds of the Anchors of the texts that were read as one are within
	// Sigma of where the text was begun.
	SigmaHolds, Points   int
	AnchorHolds, Anchors int
	// Hasty and Exact are the outcomes for two people who fill in the texts.
	Hasty, Exact Outcomes
}

// EvaluateStrokes draws every program with seeds seeds, reads the strokes,
// fills in the texts as two people would, and asks the gate. It is slower
// than Evaluate and runs in order.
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
					row.Hasty.Unread++
					row.Exact.Unread++
					continue
				}
				h, e := outcomes(d, ink, res, texts, p, truth, p.Name+" ("+p.Pack.ID+") seed "+strconv.Itoa(s))
				row.Hasty.add(h)
				row.Exact.add(e)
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
	line("条件", "図", "円", "円の適合率", "円の再現率", "見落とした円（余りに出た）", "᛭", "包含", "読み順", "余り", "Sigma の内側", "アンカーが Sigma の内側")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		m := r.CirclesMatched
		line(r.Name, it(r.N), it(r.Circles), of(m, r.CirclesRead), of(m, r.Circles), it(r.Circles-m)+"（"+it(r.CirclesShown)+"）", of(r.Starts, m), of(r.Parents, m), of(r.Orders, m), it(r.Leftovers), of(r.SigmaHolds, r.Points), of(r.AnchorHolds, r.Anchors))
	}
	b.WriteString("\n")
	line("条件", "区切り", "1 対 1", "見落とし（疑い）", "分割（疑い）", "併合（疑い）", "余分")
	b.WriteString("|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		line(r.Name, it(r.Texts), it(r.TextsMatched),
			it(r.Missed)+"（"+it(r.MissedDoubted)+"）", it(r.Split)+"（"+it(r.SplitDoubted)+"）", it(r.Merged)+"（"+it(r.MergedDoubted)+"）",
			it(r.Spurious))
	}
	b.WriteString("\n")
	line("条件", "人", "埋められない", "一致", "余計な確認", "拒否（無効）", "要確認にした誤り", "黙った誤り", "疑いが無ければ黙った誤り")
	b.WriteString("|---|---|---|---|---|---|---|---|---|\n")
	for _, r := range rows {
		for i, o := range []Outcomes{r.Hasty, r.Exact} {
			cells := []string{r.Name, []string{"見落とす", "字のとおり"}[i], it(o.Unread)}
			for _, n := range o.Counts {
				cells = append(cells, it(n))
			}
			line(append(cells, it(o.OnlyDoubts))...)
		}
	}
	return b.String()
}
