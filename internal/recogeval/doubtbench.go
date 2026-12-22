package recogeval

import (
	"strconv"
	"strings"
)

// The assumptions that the evaluation of doubts compares: how often a
// recognizer doubts a boundary that it missed, and how often one that it
// read rightly. No recognizer exists yet, so no value is a measurement or an
// expectation of one. The first of each is a recognizer that never doubts.
var (
	doubtRates      = []float64{0, 0.25, 0.5, 0.75, 0.9, 1}
	falseDoubtRates = []float64{0, 0.01, 0.05}
)

// DoubtConditions returns the last row of Conditions (missed segments and no
// other noise) under every pair of assumed rates. Apply draws the doubts
// apart from the other noise, so every row reads the same segments and the
// rows differ only in the doubts. The first row raises none and is that row.
func DoubtConditions() []Condition {
	cs := Conditions()
	missed := cs[len(cs)-1]
	var out []Condition
	for _, fr := range falseDoubtRates {
		for _, dr := range doubtRates {
			c := missed
			c.DoubtRate, c.FalseDoubtRate = dr, fr
			out = append(out, c)
		}
	}
	return out
}

// FormatDoubts writes a table of DoubtConditions in Markdown. Of the errors
// that a doubt sent to a person it counts apart those where every doubt was a
// false one: the person is asked, but about another place than the missed
// boundary. The last two columns compare with the first row, which raises no
// doubt: the share of its silent errors that remains, and the readings that a
// doubt sent to a person although their program was right.
func (t Table) FormatDoubts() string {
	var b strings.Builder
	b.WriteString("| 仮定: 見落としを疑う率 | 仮定: 正しい区切りを疑う率 | n | 一致 | 余計な確認 | 拒否（無効） | 要確認にした誤り | うち別の場所だけを指した | 黙った誤り | 残った黙った誤り | 増えた余計な確認（n あたり） |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|\n")
	f := func(v float64) string { return strconv.FormatFloat(v, 'g', 3, 64) }
	percent := func(k, n int) string {
		if n == 0 {
			return "-"
		}
		return strconv.FormatFloat(100*float64(k)/float64(n), 'f', 1, 64) + "%"
	}
	for _, r := range t.Rows {
		cells := []string{f(r.DoubtRate), f(r.FalseDoubtRate), strconv.Itoa(r.N)}
		for _, o := range []Outcome{Same, Needless, Rejected, Flagged} {
			cells = append(cells, strconv.Itoa(r.Counts[o]))
		}
		more := r.Counts[Needless] - t.Rows[0].Counts[Needless]
		cells = append(cells, t.elsewhere(r), strconv.Itoa(r.Counts[Silent]),
			percent(r.Counts[Silent], t.Rows[0].Counts[Silent]), "+"+strconv.Itoa(more)+"（"+percent(more, r.N)+"）")
		b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	return b.String()
}

// elsewhere counts the errors of r that only false doubts flagged: those that
// are silent in the row with the same doubts of missed boundaries and no
// false ones. "-" when the table has no such row.
func (t Table) elsewhere(r Row) string {
	for _, q := range t.Rows {
		if q.DoubtRate == r.DoubtRate && q.FalseDoubtRate == 0 {
			return strconv.Itoa(q.Counts[Silent] - r.Counts[Silent])
		}
	}
	return "-"
}
