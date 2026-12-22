package recogeval

import (
	"errors"
	"math"
	"math/rand"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// Confusion turns one occurrence of From into To in a text. From may be
// "<drop>" or "<dup>", which drop or double one character. A From of more
// than one letter is a word and only replaces a whole word (not one inside
// ᚢᛋᛅᛏ or ᛋᛅᛏᛅ); a From of one glyph is a confusion of strokes and applies
// anywhere.
type Confusion struct {
	From, To, Source, Note string
}

// ParseConfusions reads a confusion table: tab-separated from, to, source,
// note, after a header row; lines starting with # are comments.
func ParseConfusions(s string) ([]Confusion, error) {
	var out []Confusion
	header := true
	for _, line := range strings.Split(s, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if header {
			header = false
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[0] == "" || f[0] == f[1] || f[2] != "document" && f[2] != "mechanical" {
			return nil, errors.New("confusions: bad row " + line)
		}
		out = append(out, Confusion{From: f[0], To: f[1], Source: f[2], Note: f[3]})
	}
	return out, nil
}

// Noise describes a simulated recognizer. Positions are bounded, not
// Gaussian, so that "honest" has a meaning: the truth is always within the
// Sigma the recognizer reports when Reported is 1.
type Noise struct {
	Seed int64
	// Sigma bounds the position error, relative to the observed radius:
	// each point is moved uniformly in a disc of radius Sigma × r, and the
	// drawn radius is the observed one times 1 + u·Sigma, u uniform in
	// [-1, 1]. It is clamped to [0, MaxSigma].
	Sigma float64
	// TextRate is the chance that a segment's text, or a circle's label,
	// gets one confusion.
	TextRate float64
	// DropRate is the chance that a segment is missed: it is left out of
	// the reading.
	DropRate float64
	// DoubtRate is the chance that a missed segment is reported as a
	// Missing doubt at its place, and FalseDoubtRate the chance that a
	// segment that was read is reported as Extra. Both are assumptions to
	// compare, not measurements of a recognizer.
	DoubtRate, FalseDoubtRate float64
	// Reported is the factor on Sigma that the reading reports (1 honest,
	// 0.5 overconfident).
	Reported float64
	// AltRate is the chance that the true text of a confused segment is
	// reported as an alternative (1 honest).
	AltRate float64
	// Confusions are the slips to choose from (testdata/confusions.tsv).
	Confusions []Confusion
}

// Apply returns what the simulated recognizer reads from d. The same
// diagram and Noise give the same Reading.
func Apply(d spatial.Diagram, n Noise) Reading {
	rng := newRand(n.Seed)
	sigma := math.Min(math.Max(n.Sigma, 0), MaxSigma)
	if math.IsNaN(n.Sigma) {
		sigma = 0
	}
	out := recoggate.Clone(d)
	alts := map[string][]string{}
	doubts := newDoubter(n)
	for ci := range out.Circles {
		c := &out.Circles[ci]
		u := 2*rng.Float64() - 1
		c.Radius /= 1 + u*sigma // the drawn radius is the observed one × (1 + u·Sigma)
		jitter(rng, &c.Center, sigma*c.Radius)
		jitter(rng, &c.Start, sigma*c.Radius)
		if c.Label != "" && rng.Float64() < n.TextRate {
			if t, ok := confuse(rng, c.Label, n.Confusions); ok {
				if rng.Float64() < n.AltRate && c.ID != "" {
					alts[c.ID] = []string{c.Label}
				}
				c.Label = t
			}
		}
		for si := range c.Segments {
			s := &c.Segments[si]
			jitter(rng, &s.At, sigma*c.Radius)
			if rng.Float64() >= n.TextRate {
				continue
			}
			if t, ok := confuse(rng, s.Text, n.Confusions); ok {
				if rng.Float64() < n.AltRate {
					alts[s.ID] = []string{s.Text}
				}
				s.Text = t
			}
		}
		if n.DropRate > 0 {
			kept := c.Segments[:0]
			for _, s := range c.Segments {
				if rng.Float64() >= n.DropRate {
					kept = append(kept, s)
				} else {
					doubts.dropped(c.ID, recoggate.TurnOf(*c, s.At))
					delete(alts, s.ID)
				}
			}
			c.Segments = kept
		}
		for _, s := range c.Segments {
			doubts.kept(s.ID)
		}
	}
	// Rectangles come after every circle, so that a drawing without them
	// draws the same random numbers as before they existed.
	for ri := range out.Rects {
		r := &out.Rects[ri]
		delta := sigma * recoggate.RectRadius(*r)
		for k := range r.Corners {
			jitter(rng, &r.Corners[k], delta)
		}
		misread(rng, n, r.ID, &r.Label, alts)
		for fi := range r.Fields {
			f := &r.Fields[fi]
			jitter(rng, &f.At, delta)
			misread(rng, n, f.ID, &f.Text, alts)
		}
		if n.DropRate > 0 {
			kept := r.Fields[:0]
			for _, f := range r.Fields {
				if rng.Float64() >= n.DropRate {
					kept = append(kept, f)
				} else {
					doubts.dropped(r.ID, recoggate.DownOf(*r, f.At))
					delete(alts, f.ID)
				}
			}
			r.Fields = kept
		}
		for _, f := range r.Fields {
			doubts.kept(f.ID)
		}
	}
	return Reading{Diagram: out, Sigma: n.Reported * sigma, Alternatives: alts, Doubts: doubts.doubts()}
}

// misread gives *text one confusion with chance TextRate, and reports the
// true text as an alternative of id with chance AltRate.
func misread(rng *rand.Rand, n Noise, id string, text *string, alts map[string][]string) {
	if *text == "" || rng.Float64() >= n.TextRate {
		return
	}
	if t, ok := confuse(rng, *text, n.Confusions); ok {
		if rng.Float64() < n.AltRate {
			alts[id] = []string{*text}
		}
		*text = t
	}
}

// jitter moves p uniformly within a disc of radius r.
func jitter(rng *rand.Rand, p *spatial.Point, r float64) {
	d := r * math.Sqrt(rng.Float64())
	a := 2 * math.Pi * rng.Float64()
	p.X += d * math.Cos(a)
	p.Y += d * math.Sin(a)
}

// confuse applies one confusion that fits text, chosen uniformly, at an
// occurrence chosen uniformly.
func confuse(rng *rand.Rand, text string, table []Confusion) (string, bool) {
	var fits []Confusion
	for _, c := range table {
		if (c.From == "<drop>" || c.From == "<dup>") && text != "" || len(occurrences(text, c.From)) > 0 {
			fits = append(fits, c)
		}
	}
	if len(fits) == 0 {
		return text, false
	}
	c := fits[rng.Intn(len(fits))]
	switch c.From {
	case "<drop>", "<dup>":
		runes := []rune(text)
		i := rng.Intn(len(runes))
		if c.From == "<drop>" {
			return string(runes[:i]) + string(runes[i+1:]), true
		}
		return string(runes[:i+1]) + string(runes[i:]), true
	}
	at := occurrences(text, c.From)
	i := at[rng.Intn(len(at))]
	return text[:i] + c.To + text[i+len(c.From):], true
}

// occurrences returns the byte offsets of from in text; for a word, only
// those that are not part of a longer word.
func occurrences(text, from string) []int {
	word := utf8.RuneCountInString(from) > 1
	for _, r := range from {
		word = word && unicode.IsLetter(r)
	}
	inWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	var at []int
	for i := 0; i+len(from) <= len(text); {
		k := strings.Index(text[i:], from)
		if k < 0 {
			break
		}
		j := i + k
		before, _ := utf8.DecodeLastRuneInString(text[:j])
		after, _ := utf8.DecodeRuneInString(text[j+len(from):])
		if !word || (j == 0 || !inWord(before)) && (j+len(from) == len(text) || !inWord(after)) {
			at = append(at, j)
		}
		_, size := utf8.DecodeRuneInString(text[j:])
		i = j + size
	}
	return at
}

func newRand(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }
