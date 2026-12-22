package recogstroke

import (
	"math"
	"reflect"
	"strconv"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// gateOf fills in a valid statement everywhere and asks the gate, so that
// nothing but the structure can stop the reading.
func gateOf(t *testing.T, res Result) recoggate.Verdict {
	t.Helper()
	texts := map[string]string{}
	for i, s := range res.Segments {
		texts[s.ID] = "print(" + strconv.Itoa(i) + ")"
	}
	r, err := res.Fill(texts)
	if err != nil {
		t.Fatal(err)
	}
	return recoggate.Gate(r, lexicon.Latin())
}

// TestLetterLikeStart: an X that touches the ring looks like ᛭. When the real
// one is missing or cannot be read, the program would begin at the letter, in
// the wrong order; the gate must not accept that.
func TestLetterLikeStart(t *testing.T) {
	ring := []Stroke{ringStroke(0, 0, 100)}
	x := []Stroke{{pointAt(200, 96), pointAt(206, 108)}, {pointAt(206, 96), pointAt(200, 108)}}
	rest := join(word(0, 0, 100, 90, 4, 4), x, word(0, 0, 100, 210, 4, 2), word(0, 0, 100, 300, 4, 3))
	oneStroke := []Stroke{{{X: -7, Y: -100}, {X: 7, Y: -100}, {X: 0, Y: -93}, {X: 0, Y: -107}}}
	doubt := recoggate.Doubt{Kind: recoggate.Missing, ID: "r1"}
	for name, c := range map[string]struct {
		in     []Stroke
		starts int
		issue  IssueKind
		gate   recoggate.Kind
	}{
		"no marker":            {join(ring, rest), 1, DoubtfulStart, recoggate.Confirm},
		"a marker in 1 stroke": {join(ring, oneStroke, rest), 1, DoubtfulStart, recoggate.Confirm},
		"X inside a word":      {join(ring, x, word(0, 0, 100, 192.5, 4, 2), word(0, 0, 100, 209.5, 4, 2)), 0, DoubtfulStart, recoggate.Reject},
		"X between words":      {join(ring, x, word(0, 0, 100, 189.5, 4, 2), word(0, 0, 100, 209.5, 4, 2)), 1, DoubtfulStart, recoggate.Confirm},
		"X after a word":       {join(ring, word(0, 0, 100, 192, 4, 2), x), 1, DoubtfulStart, recoggate.Confirm},
		"both":                 {join(ring, start(0, 0, 100), rest), 0, ManyStarts, recoggate.Reject},
		"a marker, no X":       {join(ring, start(0, 0, 100), word(0, 0, 100, 90, 4, 4)), 1, 0, recoggate.Accept},
	} {
		res := mustRead(t, c.in)
		var want []Issue
		if c.issue != 0 {
			want = []Issue{{c.issue, "r1"}}
		}
		if len(res.Starts) != c.starts || !reflect.DeepEqual(res.Issues, want) {
			t.Errorf("%s: %+v %+v", name, res.Starts, res.Issues)
		}
		if ds := res.Reading.Doubts; c.gate == recoggate.Confirm && (len(ds) == 0 || ds[0] != doubt) {
			t.Errorf("%s: %+v", name, res.Reading.Doubts)
		}
		if v := gateOf(t, res); v.Kind != c.gate {
			t.Errorf("%s: %+v", name, v)
		}
	}

	// The marker of a circle is not a letter beside that of another one.
	res := mustRead(t, []Stroke{ringStroke(0, 0, 100), lineStroke(-7, -100, 7, -100), lineStroke(0, -107, 0, -93),
		ringStroke(30, -100, 15), lineStroke(16, -100, 14, -100.1), lineStroke(15, -101, 15, -99)})
	if len(res.Rings) != 2 || len(res.Starts) != 2 || len(res.Issues) != 0 {
		t.Errorf("two markers side by side: %+v", res)
	}
}

// TestExtraInk: what is drawn in the same stroke as the ring, or over it, is
// a part of the ring, and must not pass without a doubt where it is.
func TestExtraInk(t *testing.T) {
	rest := join(start(0, 0, 100), word(0, 0, 100, 90, 4, 4))
	letters := func(n int, high float64) Stroke {
		s := arcStroke(0, 0, 100, 100, 40, 400)
		for i := 0; i < n; i++ {
			s = append(s, pointAt(40+4*float64(i), 103+high), pointAt(42+4*float64(i), 103))
		}
		return s
	}
	wavy := func(size float64) Stroke {
		var s Stroke
		for i := 0; i <= 360; i++ {
			s = append(s, pointAt(float64(i), 100+size*math.Sin(5*float64(i)*math.Pi/180)))
		}
		return s
	}
	for name, c := range map[string]struct {
		rings []Stroke
		n     int // strokes of the ring
		at    float64
		extra bool
	}{
		"1 letter":           {[]Stroke{letters(1, 10)}, 1, 40, true},
		"3 letters":          {[]Stroke{letters(3, 10)}, 1, 40, true},
		"12 letters":         {[]Stroke{letters(12, 10)}, 1, 40, true},
		"small letters":      {[]Stroke{letters(4, 4)}, 1, 40, true},
		"a flat letter":      {[]Stroke{ringStroke(0, 0, 100), arcStroke(0, 0, 102.5, 102.5, 180, 215)}, 2, 197.5, true},
		"a ring drawn twice": {[]Stroke{ringStroke(0, 0, 100), ringStroke(0, 0, 98)}, 2, 0, true},
		"a wavy ring":        {[]Stroke{wavy(8)}, 1, 0, false},
		"an overshoot":       {[]Stroke{arcStroke(0, 0, 100, 100, 30, 420)}, 1, 0, false},
	} {
		res := mustRead(t, join(c.rings, rest))
		ds := res.Reading.Doubts
		if len(res.Rings) != 1 || len(res.Rings[0].Strokes) != c.n || len(res.Segments) != 1 {
			t.Errorf("%s: %+v", name, res)
		}
		if !c.extra {
			if len(ds)+len(res.Issues) != 0 {
				t.Errorf("%s: %+v %+v", name, ds, res.Issues)
			}
			continue
		}
		if !reflect.DeepEqual(res.Issues, []Issue{{ExtraInk, "r1"}}) || len(ds) != 1 || ds[0].Kind != recoggate.Missing || ds[0].ID != "r1" {
			t.Fatalf("%s: %+v %+v", name, ds, res.Issues)
		}
		if off := math.Abs(math.Remainder(ds[0].At*360-c.at, 360)); c.at > 0 && off > 5 {
			t.Errorf("%s: the doubt is %v° off", name, off)
		}
		if v := gateOf(t, res); v.Kind != recoggate.Confirm {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// TestTextAcrossStart: ᛭ parts a text that runs across it, which is doubted
// like the same gap elsewhere.
func TestTextAcrossStart(t *testing.T) {
	ring := join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100))
	// Letters 20 high, so that a gap that is doubted is clear of ᛭ itself.
	text := func(deg float64) (out []Stroke) {
		for i := 0.0; i < 3; i++ {
			out = append(out, tilted(deg+6*i, 113, 20, 0))
		}
		return out
	}
	// The gap goes from -before to after, in degrees.
	for _, c := range []struct {
		before, after float64
		doubted       bool
	}{{17, 17, true}, {17, 18, false}, {40, 40, false}} {
		res := mustRead(t, join(ring, text(360-c.before-12), text(180), text(c.after)))
		if len(res.Segments) != 3 {
			t.Fatalf("%+v: %+v", c, res.Segments)
		}
		var want []recoggate.Doubt
		if c.doubted {
			want = []recoggate.Doubt{{Kind: recoggate.Extra, ID: "r1-s3"}}
		}
		if !reflect.DeepEqual(res.Reading.Doubts, want) {
			t.Errorf("%+v: %+v", c, res.Reading.Doubts)
		}
	}
	// One text alone has nothing on the other side.
	if res := mustRead(t, join(ring, word(0, 0, 100, 30, 4, 75))); len(res.Segments) != 1 || len(res.Reading.Doubts) != 0 {
		t.Errorf("one long text: %+v", res.Reading.Doubts)
	}
}

// TestHighStrokes: a stroke beyond ownBand belongs to a text only when it is
// beside a stroke within, not beside another high one, in either order.
func TestHighStrokes(t *testing.T) {
	base := join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 90, 4, 3))
	near, far := tilted(90, 120, 10, 0), tilted(90, 129, 6, 0)
	for _, high := range [][]Stroke{{near, far}, {far, near}} {
		res := mustRead(t, join(base, high))
		if len(res.Segments) != 1 || len(res.Segments[0].Strokes) != 4 || len(res.Leftovers) != 1 {
			t.Errorf("%+v %+v", res.Segments, res.Leftovers)
		}
	}
}

// TestEqualRings: circles of one size keep their IDs when the page is turned,
// where rounding alone would order them.
func TestEqualRings(t *testing.T) {
	in := []Stroke{ringStroke(0, 0, 100)}
	for i := 0; i < 5; i++ {
		c := pointAt(72*float64(i), 60)
		in = append(in, ringStroke(c.X, c.Y, 20))
	}
	for deg := 0.0; deg < 360; deg += 7 {
		turned, _ := moved(in, deg, 1, 0, 0)
		res := mustRead(t, turned)
		for i, s := range res.Rings {
			if !reflect.DeepEqual(s.Strokes, []int{i}) {
				t.Fatalf("turned by %v°: circle %s is stroke %v", deg, s.ID, s.Strokes)
			}
		}
	}
}

// TestOrderOfStrokes: the same strokes in another order read the same.
func TestOrderOfStrokes(t *testing.T) {
	in := rich()
	base := mustRead(t, in)
	n := len(in)
	for _, step := range []int{n - 1, 5, 7, 11} { // all prime to n
		mixed, name := make([]Stroke, n), make([]int, n)
		for i := range in {
			k := (i*step + 3) % n
			mixed[k], name[k] = in[i], i
		}
		for _, k := range name {
			if mixed[(k*step+3)%n] == nil {
				t.Fatalf("step %d is not prime to %d", step, n)
			}
		}
		res := mustRead(t, mixed)
		for _, ss := range [][]Source{res.Rings, res.Starts, res.Segments, res.Centres} {
			for _, s := range ss {
				renamed(s.Strokes, name)
			}
		}
		for _, l := range res.Leftovers {
			renamed(l.Strokes, name)
		}
		sameReading(t, "mixed by "+strconv.Itoa(step), base, res, func(p spatial.Point) spatial.Point { return p }, 1)
	}
}
