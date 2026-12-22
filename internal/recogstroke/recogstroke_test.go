package recogstroke

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// The drawings of the tests: a ring as an arc, straight strokes and ᛭.

func arcStroke(cx, cy, rx, ry, from, to float64) Stroke {
	var s Stroke
	for i := 0; i <= 90; i++ {
		a := (from + (to-from)*float64(i)/90 - 90) * math.Pi / 180
		s = append(s, Point{X: cx + rx*math.Cos(a), Y: cy + ry*math.Sin(a)})
	}
	return s
}

func ringStroke(cx, cy, r float64) Stroke { return arcStroke(cx, cy, r, r, 0, 360) }

func lineStroke(x0, y0, x1, y1 float64) Stroke { return Stroke{{X: x0, Y: y0}, {X: x1, Y: y1}} }

func start(cx, cy, r float64) []Stroke {
	h := 0.07 * r
	return []Stroke{lineStroke(cx-h, cy-r, cx+h, cy-r), lineStroke(cx, cy-r-h, cx, cy-r+h)}
}

// word draws n staves outside the ring from the angle deg on, step degrees
// apart.
func word(cx, cy, r, deg, step float64, n int) []Stroke {
	var out []Stroke
	for i := 0; i < n; i++ {
		a := (deg + float64(i)*step - 90) * math.Pi / 180
		out = append(out, lineStroke(cx+1.03*r*math.Cos(a), cy+1.03*r*math.Sin(a), cx+1.13*r*math.Cos(a), cy+1.13*r*math.Sin(a)))
	}
	return out
}

func join(parts ...[]Stroke) []Stroke {
	var out []Stroke
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func mustRead(t *testing.T, in []Stroke) Result {
	t.Helper()
	res, err := Recognize(in)
	if err != nil {
		t.Fatal(err)
	}
	everyStrokeOnce(t, in, res)
	return res
}

// everyStrokeOnce is the promise that nothing is dropped silently.
func everyStrokeOnce(t *testing.T, in []Stroke, res Result) {
	t.Helper()
	n := make([]int, len(in))
	for _, ss := range [][]Source{res.Rings, res.Starts, res.Segments, res.Centres} {
		for _, s := range ss {
			for _, i := range s.Strokes {
				n[i]++
			}
		}
	}
	for _, l := range res.Leftovers {
		for _, i := range l.Strokes {
			n[i]++
		}
	}
	for i, k := range n {
		if k != 1 {
			t.Fatalf("stroke %d is in %d places", i, k)
		}
	}
}

func near(a, b spatial.Point, d float64) bool { return math.Hypot(a.X-b.X, a.Y-b.Y) <= d }

// nested is a circle with two texts and a circle with one text inside.
func nested() []Stroke {
	return join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 60, 4, 4), word(0, 0, 100, 250, 4, 3),
		[]Stroke{ringStroke(0, 50, 20)}, start(0, 50, 20), word(0, 50, 20, 90, 5, 3))
}

func TestNested(t *testing.T) {
	res := mustRead(t, nested())
	cs := res.Reading.Diagram.Circles
	if len(cs) != 2 || cs[0].ID != "r1" || cs[1].ID != "r2" || !near(cs[0].Center, spatial.Point{}, 0.5) || !near(cs[1].Center, spatial.Point{Y: 50}, 0.2) ||
		math.Abs(cs[0].Radius-100) > 0.5 || math.Abs(cs[1].Radius-20) > 0.2 || !near(cs[0].Start, spatial.Point{Y: -100}, 0.5) {
		t.Fatalf("circles %+v", cs)
	}
	if len(cs[0].Segments) != 2 || len(cs[1].Segments) != 1 || cs[0].Segments[0].ID != "r1-s1" || cs[0].Segments[1].ID != "r1-s2" {
		t.Fatalf("segments %+v", cs)
	}
	a := math.Pi / 6 // 60° clockwise from the top is 30° above the x axis
	if want := (spatial.Point{X: 100 * math.Cos(a), Y: -100 * math.Sin(a)}); !near(cs[0].Segments[0].At, want, 1) {
		t.Errorf("anchor %v, want %v", cs[0].Segments[0].At, want)
	}
	if want := []int{3, 4, 5, 6}; !reflect.DeepEqual(res.Segments[0].Strokes, want) || res.Segments[0].ID != "r1-s1" {
		t.Errorf("source %+v", res.Segments[0])
	}
	if len(res.Leftovers)+len(res.Issues)+len(res.Reading.Doubts)+len(res.Centres) != 0 {
		t.Errorf("%+v", res)
	}
	if s := res.Reading.Sigma; s != minSigma {
		t.Errorf("sigma %v", s)
	}
	for _, c := range cs {
		for _, s := range c.Segments {
			if s.Text != "" {
				t.Errorf("%s has a text", s.ID)
			}
		}
	}

	// Without texts the reading does not lower, and Fill says why.
	pk := lexicon.Latin()
	if v := recoggate.Gate(res.Reading, pk); v.Kind != recoggate.Reject {
		t.Errorf("without texts: %+v", v)
	}
	_, err := res.Fill(map[string]string{"r1-s1": "IF TRUE", "r1-s2": " ", "r9\u202e": "x"})
	var fe *FillError
	if !errors.As(err, &fe) || !reflect.DeepEqual(fe.Unfilled, []string{"r1-s2", "r2-s1"}) || !reflect.DeepEqual(fe.Unknown, []string{"r9\u202e"}) {
		t.Errorf("%v", err)
	}
	if want := "no text for r1-s2, r2-s1; no such element: r9�"; err.Error() != want {
		t.Errorf("%q", err)
	}
	r, err := res.Fill(map[string]string{"r1-s1": "IF TRUE", "r2-s1": "print(1)", "r1-s2": "print(2)"})
	if err != nil {
		t.Fatal(err)
	}
	if v := recoggate.Gate(r, pk); v.Kind != recoggate.Accept || v.Program != "IF TRUE {\n    print(1)᛬\n}\nprint(2)᛬\n" {
		t.Errorf("%+v", v)
	}
	if cs[0].Segments[0].Text != "" {
		t.Error("Fill changed the result")
	}
}

func TestImperfectRings(t *testing.T) {
	rest := join(start(0, 0, 100), word(0, 0, 100, 90, 4, 4))
	for name, c := range map[string]struct {
		rings  []Stroke
		n      int // strokes of the ring; 0 for no circle
		issues []Issue
	}{
		"closed":           {[]Stroke{ringStroke(0, 0, 100)}, 1, nil},
		"counterclockwise": {[]Stroke{arcStroke(0, 0, 100, 100, 360, 0)}, 1, nil},
		"overshoot":        {[]Stroke{arcStroke(0, 0, 100, 100, 30, 420)}, 1, nil},
		"small gap":        {[]Stroke{arcStroke(0, 0, 100, 100, 10, 350)}, 1, nil},
		"open":             {[]Stroke{arcStroke(0, 0, 100, 100, 40, 320)}, 1, []Issue{{OpenRing, "r1"}}},
		"too open":         {[]Stroke{arcStroke(0, 0, 100, 100, 50, 310)}, 0, nil},
		"ellipse":          {[]Stroke{arcStroke(0, 0, 104, 97, 0, 360)}, 1, nil},
		"too flat":         {[]Stroke{arcStroke(0, 0, 130, 85, 0, 360)}, 0, nil},
		"two halves":       {[]Stroke{arcStroke(0, 0, 100, 100, 5, 175), arcStroke(0, 0, 100, 100, 355, 185)}, 2, nil},
		"five pieces": {[]Stroke{arcStroke(0, 0, 100, 100, 5, 65), arcStroke(0, 0, 100, 100, 145, 210), arcStroke(0, 0, 100, 100, 75, 140),
			arcStroke(0, 0, 100, 100, 290, 350), arcStroke(0, 0, 100, 100, 215, 280)}, 5, nil},
		"drawn over again": {[]Stroke{ringStroke(0, 0, 100), arcStroke(0, 0, 101, 101, 30, 80)}, 2, []Issue{{ExtraInk, "r1"}}},
		"square":           {[]Stroke{{{X: -90, Y: -90}, {X: 90, Y: -90}, {X: 90, Y: 90}, {X: -90, Y: 90}, {X: -90, Y: -90}}}, 0, nil},
	} {
		in := join(c.rings, rest)
		res, err := Recognize(in)
		everyStrokeOnce(t, in, res)
		if c.n == 0 {
			var e *Error
			if !errors.As(err, &e) || e.Kind != NoCircle || len(res.Leftovers) == 0 {
				t.Errorf("%s: %+v %v", name, res, err)
			}
			continue
		}
		if err != nil || len(res.Rings) != 1 || len(res.Rings[0].Strokes) != c.n || !reflect.DeepEqual(res.Issues, c.issues) || len(res.Segments) != 1 || len(res.Starts) != 1 {
			t.Errorf("%s: %+v %v", name, res, err)
		}
	}
}

func TestStartMarkers(t *testing.T) {
	ring := []Stroke{ringStroke(0, 0, 100)}
	text := word(0, 0, 100, 90, 4, 3)
	plus := func(y float64) []Stroke { return []Stroke{lineStroke(-5, y, 5, y), lineStroke(0, y-5, 0, y+5)} }
	turned := func(deg float64) []Stroke {
		x, y := 7*math.Cos(deg*math.Pi/180), 7*math.Sin(deg*math.Pi/180)
		return []Stroke{lineStroke(-x, -100-y, x, -100+y), lineStroke(y, -100-x, -y, -100+x)}
	}
	for name, c := range map[string]struct {
		marks []Stroke
		kind  IssueKind // 0 for a found marker
	}{
		"on the ring":     {start(0, 0, 100), 0},
		"turned by 30":    {turned(30), 0},
		"beside the ring": {plus(-109), NoStart}, // a + in a text
		"none":            {nil, NoStart},
		"two":             {join(start(0, 0, 100), []Stroke{lineStroke(-107, 0, -93, 0), lineStroke(-100, -7, -100, 7)}), ManyStarts},
		"a T":             {[]Stroke{lineStroke(-7, -100, 7, -100), lineStroke(0, -100, 0, -114)}, NoStart},
	} {
		res := mustRead(t, join(ring, c.marks, text))
		s := res.Reading.Diagram.Circles[0].Start
		if c.kind == 0 {
			if len(res.Issues) != 0 || !near(s, spatial.Point{Y: -100}, 1) {
				t.Errorf("%s: %v %+v", name, s, res.Issues)
			}
			continue
		}
		if !math.IsNaN(s.X) || !reflect.DeepEqual(res.Issues, []Issue{{c.kind, "r1"}}) {
			t.Errorf("%s: %v %+v", name, s, res.Issues)
		}
		// Whatever is typed, the gate refuses a circle without a start.
		texts := map[string]string{}
		for i, sg := range res.Segments {
			texts[sg.ID] = "print(" + string(rune('0'+i)) + ")"
		}
		r, err := res.Fill(texts)
		if err != nil {
			t.Fatal(name, err)
		}
		if v := recoggate.Gate(r, lexicon.Latin()); v.Kind != recoggate.Reject {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// TestGaps walks the gap between two words across the thresholds.
func TestGaps(t *testing.T) {
	for _, c := range []struct {
		gap  float64 // in letters of the word, which are 0.1 of the radius high
		n    int
		kind recoggate.DoubtKind
	}{{1.4, 1, 0}, {1.6, 1, recoggate.Missing}, {2.1, 1, recoggate.Missing}, {2.3, 2, recoggate.Extra}, {2.9, 2, recoggate.Extra}, {3.1, 2, 0}, {8, 2, 0}} {
		second := 60 + 3*4 + c.gap*0.1*180/math.Pi
		res := mustRead(t, join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 60, 4, 4), word(0, 0, 100, second, 4, 4)))
		if len(res.Segments) != c.n {
			t.Errorf("gap %v: %d segments", c.gap, len(res.Segments))
		}
		ds := res.Reading.Doubts
		if c.kind == 0 {
			if len(ds) != 0 {
				t.Errorf("gap %v: %+v", c.gap, ds)
			}
			continue
		}
		if len(ds) != 1 || ds[0].Kind != c.kind {
			t.Fatalf("gap %v: %+v", c.gap, ds)
		}
		if mid := (72 + second) / 2 / 360; c.kind == recoggate.Missing && (ds[0].ID != "r1" || math.Abs(ds[0].At-mid) > 0.003) {
			t.Errorf("gap %v: %+v, want at %v", c.gap, ds[0], mid)
		}
		if c.kind == recoggate.Extra && ds[0].ID != "r1-s2" {
			t.Errorf("gap %v: %+v", c.gap, ds[0])
		}
	}
}

// TestUnlikeLetters: a gap is wide or not next to the smaller letters, and a
// dot is not a small letter.
func TestUnlikeLetters(t *testing.T) {
	ring := join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100))
	at := func(deg, r float64) Point {
		a := (deg - 90) * math.Pi / 180
		return Point{X: r * math.Cos(a), Y: r * math.Sin(a)}
	}
	small := func(deg float64) Stroke { return Stroke{at(deg, 103), at(deg, 105)} }
	dot := func(deg, r float64) Stroke { return Stroke{at(deg, r)} }
	for name, c := range map[string]struct {
		in     []Stroke
		n      int
		doubts int
	}{
		"small, then large": {join([]Stroke{small(60), small(61), small(62)}, word(0, 0, 100, 67, 4, 3)), 2, 1},
		"large, then small": {join(word(0, 0, 100, 60, 4, 3), []Stroke{small(73), small(74), small(75), small(76)}), 2, 1},
		"dot in a word":     {join(word(0, 0, 100, 60, 4, 2), []Stroke{dot(68, 108)}, word(0, 0, 100, 72, 4, 2)), 1, 0},
		"colon in a word":   {join(word(0, 0, 100, 60, 4, 2), []Stroke{dot(69, 105), dot(69, 111)}, word(0, 0, 100, 74, 4, 2)), 1, 0},
		"colon first":       {join([]Stroke{dot(60, 105), dot(60, 111)}, word(0, 0, 100, 65, 4, 2)), 1, 0},
		"dots alone":        {[]Stroke{dot(60, 105), dot(60, 111), dot(90, 105)}, 2, 0},
	} {
		res := mustRead(t, join(ring, c.in))
		if len(res.Segments) != c.n || len(res.Reading.Doubts) != c.doubts {
			t.Errorf("%s: %+v %+v", name, res.Segments, res.Reading.Doubts)
		}
	}
}

func TestLeftoversAndCentres(t *testing.T) {
	stain := lineStroke(50, 0, 56, 3)
	far := lineStroke(200, 0, 206, 3)
	name := []Stroke{lineStroke(-8, -4, -8, 4), lineStroke(0, -4, 0, 4), lineStroke(8, -4, 8, 4)}
	in := join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 200, 4, 3), []Stroke{stain, far}, name)
	res := mustRead(t, in)
	if len(res.Leftovers) != 2 || res.Leftovers[0].Circle != "r1" || !reflect.DeepEqual(res.Leftovers[0].Strokes, []int{6}) || res.Leftovers[1].Circle != "r1" {
		t.Errorf("leftovers %+v", res.Leftovers)
	}
	if len(res.Centres) != 1 || res.Centres[0].ID != "r1" || !reflect.DeepEqual(res.Centres[0].Strokes, []int{8, 9, 10}) || res.Centres[0].Min != (spatial.Point{X: -8, Y: -4}) {
		t.Errorf("centres %+v", res.Centres)
	}
	if ds := res.Reading.Doubts; len(ds) != 2 || ds[0].Kind != recoggate.Missing || math.Abs(ds[0].At-0.25) > 0.02 {
		t.Errorf("doubts %+v", ds)
	}
	var fe *FillError
	if _, err := res.Fill(map[string]string{"r1-s1": "print(1)"}); !errors.As(err, &fe) || !reflect.DeepEqual(fe.Unfilled, []string{"r1"}) {
		t.Errorf("%v", err)
	}

	// A rectangle is not read: it is one leftover with its texts.
	box := []Stroke{lineStroke(30, -15, 60, -15), lineStroke(60, -15, 60, 15), lineStroke(60, 15, 30, 15), lineStroke(30, 15, 30, -15), lineStroke(35, -8, 35, -2)}
	res = mustRead(t, join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 200, 4, 3), box))
	if len(res.Reading.Diagram.Rects) != 0 || len(res.Leftovers) != 1 || len(res.Leftovers[0].Strokes) != 5 || len(res.Reading.Doubts) != 1 {
		t.Errorf("rectangle: %+v", res)
	}
	r, err := res.Fill(map[string]string{"r1-s1": "print(1)"})
	if err != nil {
		t.Fatal(err)
	}
	if v := recoggate.Gate(r, lexicon.Latin()); v.Kind != recoggate.Confirm {
		t.Errorf("a leftover must be confirmed: %+v", v)
	}
}

// TestSmallCircles: a loop beside a ring is a letter, but one with its own
// start marker is a circle even close to another ring.
func TestSmallCircles(t *testing.T) {
	base := join([]Stroke{ringStroke(0, 0, 100)}, start(0, 0, 100), word(0, 0, 100, 90, 4, 3))
	res := mustRead(t, join(base, []Stroke{ringStroke(0, 109, 4)}))
	if len(res.Rings) != 1 || len(res.Segments) != 2 {
		t.Errorf("a letter o: %+v", res)
	}
	res = mustRead(t, join(base, []Stroke{ringStroke(0, 0, 30)}, start(0, 0, 30), []Stroke{ringStroke(0, 38, 3)}, start(0, 38, 3)))
	if len(res.Rings) != 3 || len(res.Starts) != 3 {
		t.Errorf("a small circle near a ring: %+v", res)
	}
}
