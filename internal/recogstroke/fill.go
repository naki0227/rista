package recogstroke

import (
	"sort"
	"strings"

	"github.com/naki0227/rista/internal/recoggate"
)

// FillError lists what keeps a reading from the gate: elements that have
// strokes but no text yet, and texts for elements that are not there.
type FillError struct{ Unfilled, Unknown []string }

func (e *FillError) Error() string {
	msg := ""
	if len(e.Unfilled) > 0 {
		msg = "no text for " + strings.Join(e.Unfilled, ", ")
	}
	if len(e.Unknown) > 0 {
		if msg != "" {
			msg += "; "
		}
		msg += "no such element: " + recoggate.Clean(strings.Join(e.Unknown, ", "))
	}
	return msg
}

// Fill puts the texts that a person typed into the reading: a segment's text
// under its ID, and the text at the centre of a circle under the circle's
// ID. Every segment and every circle of Centres needs a text that is not
// blank, or the error is a *FillError and nothing is to be run; a circle
// that is not in Centres may be given one all the same. The result goes to
// recoggate.Gate, with the doubts and the uncertainty as they were read, and
// the person confirms every element after that whatever the verdict is. The
// Result itself is not changed.
func (res Result) Fill(texts map[string]string) (recoggate.Reading, error) {
	out := res.Reading
	out.Diagram = recoggate.Clone(res.Reading.Diagram)
	out.Doubts = append([]recoggate.Doubt(nil), res.Reading.Doubts...)
	needed := map[string]bool{}
	for _, s := range res.Centres {
		needed[s.ID] = true
	}
	var e FillError
	known := map[string]bool{}
	put := func(id string, text *string, need bool) {
		known[id] = true
		*text = texts[id]
		if need && strings.TrimSpace(*text) == "" {
			e.Unfilled = append(e.Unfilled, id)
		}
	}
	for i := range out.Diagram.Circles {
		c := &out.Diagram.Circles[i]
		put(c.ID, &c.Label, needed[c.ID])
		for k := range c.Segments {
			put(c.Segments[k].ID, &c.Segments[k].Text, true)
		}
	}
	for id := range texts {
		if !known[id] {
			e.Unknown = append(e.Unknown, id)
		}
	}
	if len(e.Unfilled)+len(e.Unknown) > 0 {
		sort.Strings(e.Unknown)
		return recoggate.Reading{}, &e
	}
	return out, nil
}
