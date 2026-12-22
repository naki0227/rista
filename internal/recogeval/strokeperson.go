package recogeval

import (
	"reflect"
	"sort"
	"strings"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
)

// Two people fill in the texts of a reading, and neither is a model of a real
// one. The hasty one looks at each segment, types the drawn statement that it
// overlaps most and overlooks that it holds a second one, or half of one. The
// exact one types the letters that are in the segment and no others. A real
// person who confirms every element is somewhere between, or better.

// exact returns the texts that the exact person types: the letters of each
// segment in the order they were written, with a space where letters or a
// space were left out. The texts at the centres are those of hasty.
func (ink Inked) exact(res recogstroke.Result, hasty map[string]string) map[string]string {
	fill := map[string]string{}
	for _, c := range res.Reading.Diagram.Circles {
		if t := hasty[c.ID]; t != "" {
			fill[c.ID] = t
		}
	}
	for _, s := range res.Segments {
		var ls []InkedLetter
		seen := map[InkedLetter]bool{}
		for _, i := range s.Strokes {
			if l, ok := ink.Letters[i]; ok && !seen[l] {
				seen[l] = true
				ls = append(ls, l)
			}
		}
		sort.Slice(ls, func(i, j int) bool {
			return ls[i].Text < ls[j].Text || ls[i].Text == ls[j].Text && ls[i].At < ls[j].At
		})
		var b strings.Builder
		for i, l := range ls {
			if i > 0 && (l.Text != ls[i-1].Text || l.At != ls[i-1].At+1) {
				b.WriteByte(' ')
			}
			b.WriteRune(l.Ch)
		}
		if b.Len() > 0 {
			fill[s.ID] = b.String()
		}
	}
	return fill
}

// Outcomes counts what became of the readings that one person filled in.
type Outcomes struct {
	Counts [numOutcomes]int
	Unread int // an element had no true text, or no circle was found
	// OnlyDoubts are the 要確認にした誤り that would have been silent
	// errors if the recognizer had raised no doubt.
	OnlyDoubts int
	Silents    []string
}

func (o *Outcomes) add(p Outcomes) {
	for i, n := range p.Counts {
		o.Counts[i] += n
	}
	o.Unread += p.Unread
	o.OnlyDoubts += p.OnlyDoubts
	if len(o.Silents) < maxSilents {
		o.Silents = append(o.Silents, p.Silents...)
	}
}

// outcomes lets both people fill in one reading and asks the gate.
func outcomes(d spatial.Diagram, ink Inked, res recogstroke.Result, hasty map[string]string, p Program, truth, name string) (h, e Outcomes) {
	of := func(texts map[string]string) (out Outcomes) {
		r, err := res.Fill(texts)
		if err != nil {
			out.Unread++
			return out
		}
		o := Classify(Gate(r, p.Pack), truth)
		out.Counts[o]++
		if o == Silent {
			out.Silents = []string{name}
		}
		if o == Flagged && len(r.Doubts) > 0 {
			r.Doubts = nil
			if Classify(Gate(r, p.Pack), truth) == Silent {
				out.OnlyDoubts++
			}
		}
		return out
	}
	h = of(hasty)
	if t := ink.exact(res, hasty); !reflect.DeepEqual(t, hasty) {
		return h, of(t)
	}
	return h, h // the gate is the slow part
}
