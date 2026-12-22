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

// letters draws n staves of the given height that stand along the circle at r
// from the angle deg on, turned with it, step degrees apart.
func letters(deg, r, high, step float64, n int) (out []Stroke) {
	for i := 0; i < n; i++ {
		out = append(out, tilted(deg+float64(i)*step, r, high, 0))
	}
	return out
}

// plus is ᛭ of the given size at the angle deg and the distance r.
func plus(deg, r, size float64) []Stroke {
	return []Stroke{tilted(deg, r, size, 0), tilted(deg, r, size, 90)}
}

func issuesOf(res Result, id string) (out []IssueKind) {
	for _, i := range res.Issues {
		if i.ID == id {
			out = append(out, i.Kind)
		}
	}
	return out
}

// TestDoubleRing: two lines with one ᛭ are one circle wherever the ᛭ and the
// texts stand, and every place is lawful, so that the gate accepts it.
func TestDoubleRing(t *testing.T) {
	band := join(letters(60, 88, 12, 5, 4), letters(200, 88, 12, 5, 3))
	for name, c := range map[string]struct {
		inner float64
		rest  []Stroke
	}{
		"᛭ on the outer line":              {76, join(plus(0, 100, 14), band)},
		"᛭ on the inner line":              {76, join(plus(0, 76, 14), band)},
		"᛭ between":                        {76, join(plus(0, 88, 14), band)},
		"᛭ across both lines":              {76, join(plus(0, 88, 34), band)},
		"texts outside":                    {92, join(plus(0, 100, 14), word(0, 0, 100, 60, 4, 4), word(0, 0, 100, 200, 4, 3))},
		"texts inside":                     {96, join(plus(0, 100, 14), letters(60, 90.5, 9, 4, 4), letters(200, 90.5, 9, 4, 3))},
		"texts across a thin band":         {96, join(plus(0, 98, 14), letters(60, 97, 14, 5, 4), letters(200, 99, 14, 5, 3))},
		"letters that reach over a line":   {76, join(plus(0, 100, 14), letters(60, 80, 12, 5, 4), letters(200, 88, 12, 5, 3))},
		"an X of a word on the inner line": {76, join(plus(0, 100, 14), letters(60, 88, 12, 5, 4), letters(193, 84, 12, 7, 1), []Stroke{tilted(200, 80, 14, 45), tilted(200, 80, 14, -45)}, letters(207, 84, 12, 7, 1))},
		"lines drawn in two strokes":       {76, join(plus(0, 88, 14), band)},
	} {
		lines := []Stroke{ringStroke(0, 0, 100), ringStroke(0, 0, c.inner)}
		if name == "lines drawn in two strokes" {
			lines = []Stroke{arcStroke(0, 0, 100, 100, 5, 170), arcStroke(0, 0, 100, 100, 175, 350), arcStroke(0, 0, c.inner, c.inner, 5, 170), arcStroke(0, 0, c.inner, c.inner, 175, 350)}
		}
		res := mustRead(t, join(lines, c.rest))
		n := len(lines)
		if len(res.Rings) != 1 || len(res.Rings[0].Strokes) != n || len(res.Starts) != 1 || len(res.Segments) != 2 || len(res.Leftovers)+len(res.Issues)+len(res.Reading.Doubts) != 0 {
			t.Errorf("%s: %+v", name, res)
			continue
		}
		if want := []int{n + 2, n + 3, n + 4, n + 5}; !reflect.DeepEqual(res.Segments[0].Strokes, want) {
			t.Errorf("%s: the first text is %v", name, res.Segments[0].Strokes)
		}
		q := res.Reading.Diagram.Circles[0]
		if want := math.Min(100, c.inner/0.85); math.Abs(q.Radius-want) > 0.5 {
			t.Errorf("%s: radius %v, want %v", name, q.Radius, want)
		}
		if d := res.Doubles; len(d) != 1 || d[0].ID != "r1" || math.Abs(d[0].Outer.Radius-100) > 0.5 || math.Abs(d[0].Inner.Radius-c.inner) > 0.5 {
			t.Errorf("%s: lines %+v", name, d)
		}
		if v := gateOf(t, res); v.Kind != recoggate.Accept || v.Program != "print(0)᛬\nprint(1)᛬\n" {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// TestNotOneCircle: what has a ᛭ of its own on each line, or lines that are
// too far apart, or a third line, stays apart and is stopped.
func TestNotOneCircle(t *testing.T) {
	outer, text := ringStroke(0, 0, 100), letters(60, 88, 12, 5, 4)
	for name, c := range map[string]struct {
		in    []Stroke
		rings int
	}{
		"a block with its ᛭":             {join([]Stroke{outer, ringStroke(0, 0, 80)}, plus(0, 100, 14), plus(180, 80, 11), text), 2},
		"two ᛭ one above the other":      {join([]Stroke{outer, ringStroke(0, 0, 78)}, plus(0, 100, 14), plus(0, 78, 11), text), 2},
		"too far apart":                  {join([]Stroke{outer, ringStroke(0, 0, 60)}, plus(0, 100, 14), text), 2},
		"a third line":                   {join([]Stroke{outer, ringStroke(0, 0, 92), ringStroke(0, 0, 80)}, plus(0, 100, 14), letters(60, 86, 8, 5, 4)), 3},
		"a chain of three lines":         {join([]Stroke{outer, ringStroke(0, 0, 80), ringStroke(0, 0, 62)}, plus(0, 100, 14), letters(60, 90, 8, 5, 4)), 3},
		"a small one about the centre":   {join([]Stroke{outer, ringStroke(0, 0, 30)}, plus(0, 100, 14), plus(0, 30, 4), text), 2},
		"a small one beside the centre":  {join([]Stroke{outer, ringStroke(0, 14, 30)}, plus(0, 100, 14), plus(90, 30, 4), text), 2},
		"four lines, in two wide groups": {join([]Stroke{outer, ringStroke(0, 0, 90), ringStroke(0, 0, 60), ringStroke(0, 0, 54)}, plus(0, 100, 14), text), 2},
	} {
		res := mustRead(t, c.in)
		if len(res.Rings) != c.rings {
			t.Errorf("%s: %+v", name, res)
			continue
		}
		same := 0
		for _, i := range res.Issues {
			if i.Kind == SameCentre {
				same++
			}
		}
		if same != c.rings-1 {
			t.Errorf("%s: issues %+v", name, res.Issues)
		}
		if v := gateOf(t, res); v.Kind != recoggate.Reject {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// TestDoubtfulRings: a second line that may be a block without its ᛭ is read as
// a line, but the gate does not accept it.
func TestDoubtfulRings(t *testing.T) {
	outer := ringStroke(0, 0, 100)
	for name, c := range map[string]struct {
		in []Stroke
		at []float64 // of the doubts, in degrees
	}{
		"texts outside and between":          {join([]Stroke{outer, ringStroke(0, 0, 80)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4), letters(200, 88, 10, 5, 3)), []float64{60}},
		"texts between and inside":           {join([]Stroke{outer, ringStroke(0, 0, 94)}, plus(0, 100, 14), letters(60, 97, 4, 2, 4), letters(200, 89, 6, 3, 3)), []float64{200}},
		"texts outside and inside":           {join([]Stroke{outer, ringStroke(0, 0, 96)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4), letters(200, 90, 8, 4, 3)), []float64{200}},
		"both rows at one place":             {join([]Stroke{outer, ringStroke(0, 0, 80)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4), letters(60, 90, 10, 4, 4)), []float64{60}},
		"the inner line to one side":         {join([]Stroke{outer, ringStroke(12, 0, 80)}, plus(0, 100, 14), letters(200, 90, 10, 5, 3)), []float64{90}},
		"the lines cross":                    {join([]Stroke{outer, ringStroke(0, 9, 92)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4)), []float64{180}},
		"the lines cross, without a doubted": {join([]Stroke{outer, ringStroke(0, 9, 92)}, word(0, 0, 100, 60, 4, 4)), nil},
	} {
		res := mustRead(t, c.in)
		if len(res.Rings) != 1 || !reflect.DeepEqual(issuesOf(res, "r1")[len(issuesOf(res, "r1"))-1:], []IssueKind{DoubtfulRings}) || len(res.Reading.Doubts) != len(c.at) {
			t.Errorf("%s: %+v", name, res)
			continue
		}
		for i, d := range res.Reading.Doubts {
			if d.Kind != recoggate.Missing || math.Abs(d.At*360-c.at[i]) > 4 {
				t.Errorf("%s: doubt %+v, want at %v°", name, d, c.at[i])
			}
		}
		want := recoggate.Confirm
		if c.at == nil {
			want = recoggate.Reject // no ᛭
		}
		if v := gateOf(t, res); v.Kind != want {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// TestMarksInTheBand: a + in a text between the lines looks like ᛭. It is
// never taken for it without a doubt.
func TestMarksInTheBand(t *testing.T) {
	lines := []Stroke{ringStroke(0, 0, 100), ringStroke(0, 0, 76)}
	// sum is "ll + ll" with the + at the angle deg and the letters from gap
	// degrees beside it.
	sum := func(deg, gap float64) []Stroke {
		return join(letters(deg-gap-5, 88, 10, 5, 2), plus(deg, 88, 10), letters(deg+gap, 88, 10, 5, 2))
	}
	for name, c := range map[string]struct {
		in     []Stroke
		at     float64 // where the start is, or -1
		issues []IssueKind
	}{
		"᛭ and a + in a word":                       {join(lines, plus(0, 88, 14), sum(100, 6)), 0, nil},
		"᛭ and a + with room":                       {join(lines, plus(0, 88, 14), sum(100, 12)), 0, nil},
		"᛭ on a line and a + with room":             {join(lines, plus(0, 100, 14), sum(100, 12)), 0, nil},
		"᛭ near a text and a +":                     {join(lines, plus(0, 100, 14), letters(12, 88, 10, 5, 2), sum(100, 12)), 0, []IssueKind{DoubtfulStart}},
		"only a + in a word":                        {join(lines, sum(100, 6)), -1, []IssueKind{NoStart}},
		"only a + with room":                        {join(lines, sum(100, 12)), 100, []IssueKind{DoubtfulStart}},
		"two +":                                     {join(lines, sum(100, 12), sum(250, 12)), -1, []IssueKind{ManyStarts}},
		"two ᛭":                                     {join(lines, plus(0, 88, 14), plus(180, 88, 14), letters(90, 88, 10, 5, 2)), -1, []IssueKind{ManyStarts}},
		"two ᛭ on one line":                         {join(lines, plus(0, 100, 14), plus(180, 100, 14), letters(90, 88, 10, 5, 2)), -1, []IssueKind{ManyStarts}},
		"a clear ᛭ and one at a text":               {join(lines, plus(0, 88, 14), plus(90, 76, 10), letters(100, 88, 10, 5, 2)), 0, []IssueKind{DoubtfulStart}},
		"a clear ᛭ on a line, and one at a text":    {join(lines, plus(0, 100, 14), plus(90, 100, 10), letters(100, 88, 10, 5, 2)), 0, []IssueKind{DoubtfulStart}},
		"᛭ with room on one side and a + with less": {join(lines, plus(0, 88, 14), letters(12, 88, 10, 5, 2), sum(100, 12)), 0, []IssueKind{DoubtfulStart}},
		"᛭ with less than a gap and a + with less":  {join(lines, plus(0, 88, 14), letters(20, 88, 10, 5, 2), plus(100, 88, 10), letters(112, 88, 10, 5, 2)), 0, []IssueKind{DoubtfulStart}},
		"a lone cross and ᛭ near a text":            {join(lines, plus(180, 88, 12), plus(0, 88, 12), letters(13, 88, 12, 5, 3)), 180, []IssueKind{DoubtfulStart}},
		"a lone cross on a line and ᛭ near a text":  {join(lines, plus(180, 100, 12), plus(0, 88, 12), letters(13, 88, 12, 5, 3)), 180, []IssueKind{DoubtfulStart}},
		"a lone cross and ᛭ less near":              {join(lines, plus(180, 88, 12), plus(0, 88, 12), letters(20, 88, 12, 5, 3)), 180, []IssueKind{DoubtfulStart}},
		"᛭ on a line and a + as near to a text":     {join(lines, plus(0, 100, 14), letters(12, 88, 10, 5, 2), plus(100, 88, 10), letters(112, 88, 10, 5, 2)), 0, []IssueKind{DoubtfulStart}},
	} {
		res := mustRead(t, c.in)
		if len(res.Rings) != 1 || !reflect.DeepEqual(issuesOf(res, "r1"), c.issues) {
			t.Errorf("%s: %+v", name, res)
			continue
		}
		s := res.Reading.Diagram.Circles[0].Start
		if c.at < 0 {
			if !math.IsNaN(s.X) {
				t.Errorf("%s: a start at %v", name, s)
			}
			continue
		}
		if p := pointAt(c.at, res.Reading.Diagram.Circles[0].Radius); !near(s, spatial.Point{X: p.X, Y: p.Y}, 1) {
			t.Errorf("%s: the start is %v, want %v", name, s, p)
		}
		if v := gateOf(t, res); (v.Kind == recoggate.Accept) != (c.issues == nil) {
			t.Errorf("%s: %+v", name, v)
		}
	}
}

// picture is drawn after the owner's: letters all along the band between two
// lines, and four circles with two lines inside, which come close to the inner
// line and have a signature at the centre.
func picture() []Stroke {
	in := join([]Stroke{ringStroke(0, 0, 272), ringStroke(0, 0, 207)}, plus(0, 239, 24))
	for i := 0.0; i < 8; i++ {
		in = append(in, letters(25+41*i, 239, 30, 5.5, 4)...)
	}
	for i := 0.0; i < 4; i++ {
		c := pointAt(36+90*i, 154)
		in = append(in, ringStroke(c.X, c.Y, 41), ringStroke(c.X, c.Y, 36), lineStroke(c.X-3, c.Y-41, c.X+3, c.Y-41), lineStroke(c.X, c.Y-44, c.X, c.Y-38),
			lineStroke(c.X-4, c.Y-9, c.X-4, c.Y+9), lineStroke(c.X-4, c.Y-9, c.X+5, c.Y-4))
	}
	return in
}

func TestPicture(t *testing.T) {
	res := mustRead(t, picture())
	if len(res.Rings) != 5 || len(res.Doubles) != 5 || len(res.Starts) != 5 || len(res.Segments) != 8 || len(res.Centres) != 4 || len(res.Leftovers)+len(res.Issues)+len(res.Reading.Doubts) != 0 {
		t.Fatalf("%d %d %d %d %d %+v %+v %+v", len(res.Rings), len(res.Doubles), len(res.Starts), len(res.Segments), len(res.Centres), res.Leftovers, res.Issues, res.Reading.Doubts)
	}
	texts := map[string]string{}
	for i, s := range res.Segments {
		texts[s.ID] = "print(" + strconv.Itoa(i) + ")"
	}
	for i, s := range res.Centres {
		texts[s.ID] = "FUNC f" + strconv.Itoa(i) + "()"
	}
	r, err := res.Fill(texts)
	if err != nil {
		t.Fatal(err)
	}
	// The circles inside have a place: only their being empty is at fault.
	if _, err := recoggate.LowerProgram(r.Diagram, lexicon.Latin()); err != nil {
		t.Error(err)
	}
}

// TestDoubleInvariance: neither the angle of the page nor the order of the
// strokes changes how two lines are read.
func TestDoubleInvariance(t *testing.T) {
	askew := join([]Stroke{ringStroke(0, 0, 100), ringStroke(12, 3, 80)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4), letters(200, 90, 10, 5, 3))
	for _, in := range [][]Stroke{picture(), askew} {
		base := mustRead(t, in)
		for _, c := range []struct{ deg, scale, dx, dy float64 }{{37, 1, 0, 0}, {90, 1, 0, 0}, {181, 1, 0, 0}, {0, 1e-3, 0, 0}, {0, 3e4, 0, 0}, {123, 0.37, -800, 90}} {
			turned, f := moved(in, c.deg, c.scale, c.dx, c.dy)
			sameReading(t, "", base, mustRead(t, turned), f, c.scale)
		}
		n := len(in)
		mixed, name := make([]Stroke, n), make([]int, n)
		for i := range in {
			mixed[n-1-i], name[n-1-i] = in[i], i
		}
		res := mustRead(t, mixed)
		// Circles of one size go by their strokes, so only what does not hang
		// on their IDs is compared.
		if len(res.Rings) != len(base.Rings) || len(res.Segments) != len(base.Segments) || len(res.Doubles) != len(base.Doubles) || !reflect.DeepEqual(issuesOf(res, "r1"), issuesOf(base, "r1")) {
			t.Fatalf("mixed: %+v", res)
		}
		for i := range base.Segments {
			if renamed(res.Segments[i].Strokes, name); !reflect.DeepEqual(res.Segments[i].Strokes, base.Segments[i].Strokes) {
				t.Errorf("mixed: %+v, want %+v", res.Segments[i], base.Segments[i])
			}
		}
	}
}

// TestTroubleOfOneLine: what is wrong with either line is said of the circle.
func TestTroubleOfOneLine(t *testing.T) {
	rest := join(plus(0, 100, 14), letters(60, 90, 10, 5, 4))
	hook := func(r float64) Stroke { return append(ringStroke(0, 0, r), pointAt(2, r+8)) }
	open := func(r float64) Stroke { return arcStroke(0, 0, r, r, 100, 410) }
	for name, c := range map[string]struct {
		outer, inner Stroke
		want         IssueKind
	}{
		"outer open":    {open(100), ringStroke(0, 0, 80), OpenRing},
		"inner open":    {ringStroke(0, 0, 100), open(80), OpenRing},
		"more in outer": {hook(100), ringStroke(0, 0, 80), ExtraInk},
		"more in inner": {ringStroke(0, 0, 100), hook(80), ExtraInk},
	} {
		if res := mustRead(t, join([]Stroke{c.outer, c.inner}, rest)); len(res.Doubles) != 1 || !reflect.DeepEqual(res.Issues, []Issue{{c.want, "r1"}}) {
			t.Errorf("%s: %+v", name, res)
		}
	}
}

// TestSigmaOfBothLines: the uncertainty is that of the worse line.
func TestSigmaOfBothLines(t *testing.T) {
	round, oval := ringStroke(0, 0, 100), arcStroke(0, 0, 104, 96, 0, 360)
	small, flat := ringStroke(0, 0, 80), arcStroke(0, 0, 83, 77, 0, 360)
	for _, lines := range [][]Stroke{{round, flat}, {oval, small}} {
		if res := mustRead(t, join(lines, plus(0, 88, 34))); len(res.Doubles) != 1 || res.Reading.Sigma < 0.04 {
			t.Errorf("%+v", res)
		}
	}
}

// TestSmallDoubles: a letter of two loops is a letter, unless it has a ᛭.
func TestSmallDoubles(t *testing.T) {
	base := join([]Stroke{ringStroke(0, 0, 100)}, plus(0, 100, 14), word(0, 0, 100, 60, 4, 4))
	loops := []Stroke{ringStroke(0, 50, 9), ringStroke(0, 50, 7.2)}
	mark := []Stroke{lineStroke(-1, 41.9, 1, 41.9), lineStroke(0, 40.9, 0, 42.9)}
	if res := mustRead(t, join(base, loops)); len(res.Rings) != 1 || len(res.Leftovers) != 1 {
		t.Errorf("two loops: %+v", res)
	}
	if res := mustRead(t, join(base, loops, mark)); len(res.Rings) != 2 || len(res.Starts) != 2 || len(res.Doubles) != 1 {
		t.Errorf("two loops with ᛭: %+v", res)
	}
}
