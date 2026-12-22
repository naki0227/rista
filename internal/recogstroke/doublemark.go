package recogstroke

import "math"

// mark is a cross that may be the start marker of a pair: on one of the
// lines or over both, or only between them.
type mark struct {
	*cross
	onLine bool
}

// between says whether x crosses between the lines. One as large as a circle
// is no marker, as on a line.
func (p *pair) between(x *cross) bool {
	d := dist(x.at, p.c)
	return d >= p.inner.r && d <= p.outer.r && x.size <= crossLarge*p.outer.r
}

// over says that x reaches over both lines, which no letter between them does.
func (p *pair) over(x *cross) bool {
	d := dist(x.at, p.c)
	return x.size/2 > math.Max(p.outer.r-d, d-p.inner.r)
}

// around is the circle of two lines that x is between, or nil.
func (r *reader) around(x *cross) *ring {
	for i := len(r.rings) - 1; i >= 0; i-- { // the smallest first
		if g := r.rings[i]; g.pair != nil && g.pair.between(x) {
			return g
		}
	}
	return nil
}

// choose finds the start marker of a pair among its marks. A + or an ᚷ in a
// text between the lines crosses like ᛭, so a mark is taken for sure only when
// it is clear of the texts: on a line as on any ring, and between them by a gap
// that always parts two texts, since a cross alone is no text. If none is, the
// likeliest is taken and doubted: one on a line before one that is not, and
// then the one with more room. Two that are equally likely are for a person.
func (r *reader) choose(g *ring) {
	// 0 is clear, 1 and 2 are on a line, and 3 to 5 only between them.
	var found [6][]*cross
	lines := 0 // on a line and not in a word
	for _, m := range g.pair.marks {
		before, after := r.beside(g, m.cross)
		near, far := math.Min(before, after), math.Max(before, after)
		how := 0
		switch {
		case far <= markInside:
			continue
		case far <= markClear:
			how = 2
		case near <= markClear:
			how = 1
		}
		switch {
		case m.onLine:
			lines++
		case how > 0:
			how += 3
		case !r.alone(g, m.cross):
			how = 3
		}
		found[how] = append(found[how], m.cross)
	}
	// Those only between the lines with room on one side at least, which a + in
	// a word has not: one may be ᛭, when what is taken is an ornament.
	others := len(found[3]) + len(found[4])
	for how, marks := range found {
		if len(marks) == 0 {
			continue
		}
		if g.starts = len(marks); g.starts == 1 {
			g.start = marks[0]
			// Another one on a line, beside a text, may be the real one.
			if _, ok := r.near(g, marks[0]); ok || g.pair.over(marks[0]) {
				lines--
			}
			g.startNear = how > 0 || lines > 0 || others > 0
		}
		return
	}
}

// alone says that no stroke of a text on g is within the widest doubted gap of x.
func (r *reader) alone(g *ring, x *cross) bool {
	for i := range r.shapes {
		if q := g.level(r.shapes[i].mid); r.taken[i] || i == x.a || i == x.b || q < bandIn || q > bandOut {
			continue
		}
		reach := doubtTo * math.Max(x.size, r.shapes[i].size)
		if math.Min(r.apart(i, x.a, reach), r.apart(i, x.b, reach)) < reach {
			return false
		}
	}
	return true
}
