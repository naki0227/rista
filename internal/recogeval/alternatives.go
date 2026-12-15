package recogeval

import (
	"sort"
	"strconv"
)

// target is where an alternative text goes: a segment, or the label of a
// circle when seg is -1; with rect, a field or the label of a rectangle.
type target struct {
	circle, seg int
	rect        bool
}

func (g *gate) targets() map[string]target {
	t := map[string]target{}
	for ci, c := range g.r.Diagram.Circles {
		if c.ID != "" {
			t[c.ID] = target{ci, -1, false}
		}
		for si, s := range c.Segments {
			t[s.ID] = target{ci, si, false}
		}
	}
	for ri, r := range g.r.Diagram.Rects {
		t[r.ID] = target{ri, -1, true}
		for fi, f := range r.Fields {
			t[f.ID] = target{ri, fi, true}
		}
	}
	return t
}

// checkAlternatives refuses alternatives for elements that the diagram
// does not have, and too many of them: such a reading is malformed.
func (g *gate) checkAlternatives() (Verdict, bool) {
	t := g.targets()
	n := 0
	for _, id := range sortedKeys(g.r.Alternatives) {
		if _, ok := t[id]; !ok {
			return Verdict{Kind: Reject, IDs: []string{clean(id)}, Reason: "alternative texts for an element that the reading does not have"}, true
		}
		n += len(g.r.Alternatives[id])
	}
	if n > maxAlternatives {
		return Verdict{Kind: Reject, Reason: "more than " + strconv.Itoa(maxAlternatives) + " alternative texts"}, true
	}
	return Verdict{}, false
}

func sortedKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// alternatives tries each alternative alone, then the first differing
// alternative of every element together: two misread texts can each make
// the program invalid alone and give another valid program together.
func (g *gate) alternatives() {
	t := g.targets()
	d := clone(g.r.Diagram)
	text := func(tg target) *string {
		if tg.rect {
			if tg.seg < 0 {
				return &d.Rects[tg.circle].Label
			}
			return &d.Rects[tg.circle].Fields[tg.seg].Text
		}
		if tg.seg < 0 {
			return &d.Circles[tg.circle].Label
		}
		return &d.Circles[tg.circle].Segments[tg.seg].Text
	}
	var together []string
	for _, id := range sortedKeys(g.r.Alternatives) {
		p := text(t[id])
		orig := *p
		first := true
		for _, alt := range g.r.Alternatives[id] {
			if alt == orig {
				continue
			}
			if first {
				together = append(together, id)
				first = false
			}
			*p = alt
			if got, err := lowerProgram(d, g.pk); err == nil && got != g.base {
				g.flag("another text the recognizer could have read gives another valid program", id)
			}
		}
		*p = orig
	}
	if len(together) < 2 {
		return
	}
	for _, id := range together {
		p := text(t[id])
		for _, alt := range g.r.Alternatives[id] {
			if alt != *p {
				*p = alt
				break
			}
		}
	}
	if got, err := lowerProgram(d, g.pk); err == nil && got != g.base {
		g.flag("the other texts together give another valid program", together...)
	}
}
