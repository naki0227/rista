package recogeval

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/naki0227/rista/internal/recogstroke"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// strokePrograms splits the data set into programs without and with a
// STRUCT, whose rectangle the recognizer does not read. By default it takes
// half of the programs, one pack of each in turn.
func strokePrograms(t *testing.T) (plain, records []Program) {
	t.Helper()
	all, _ := programs(t, fullRun())
	for i, p := range all {
		if !fullRun() && i%4 != 0 && i%4 != 3 {
			continue
		}
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			t.Fatal(err)
		}
		if len(Layout(spatial.FromProgramIn(prog, p.Pack)).Rects) > 0 {
			records = append(records, p)
		} else {
			plain = append(plain, p)
		}
	}
	return plain, records
}

// golden are the bounds of the rows of TestBenchStrokes, a little below what
// was measured on 2026-12-22 in the default and the full run (work log): a
// change that reads worse fails here. They say nothing about handwriting.
var golden = map[string]struct {
	recall, starts, orders, texts float64 // at least
}{
	"clean":            {1, 1, 1, 1},
	"base":             {0.99, 0.99, 0.98, 0.99},
	"shaky":            {0.98, 0.97, 0.95, 0.98},
	"ellipse":          {0.98, 0.98, 0.92, 0.97},
	"flat ellipse":     {0.45, 0.95, 0.70, 0.40},
	"3 pieces":         {0.94, 0.93, 0.90, 0.95},
	"8 pieces":         {0.92, 0.92, 0.85, 0.93},
	"open":             {0.96, 0.96, 0.94, 0.96},
	"loose spaces":     {0.99, 0.99, 0.40, 0.55},
	"crowded":          {0.99, 0.99, 0.70, 0.60},
	"big letters":      {0.99, 0.99, 0.80, 0.85},
	"touching":         {0.99, 0.99, 0.30, 0.38},
	"dense":            {0.99, 0.99, 0.95, 0.98},
	"stains":           {0.98, 0.98, 0.65, 0.97},
	"crossing letters": {0.99, 0.99, 0.98, 0.99},
	"on the ring":      {0.99, 0.75, 0.75, 0.99},
	"across the ring":  {0.99, 0.08, 0.08, 0.99},
	"no start":         {0.88, 0, 0, 0.92},
	"tremor":           {0.48, 0.90, 0.68, 0.62},
	"moved texts":      {0.99, 0.99, 0.98, 0.99},

	"band":                       {0.99, 0.90, 0.88, 0.99},
	"narrow band":                {0.99, 0.98, 0.97, 0.99},
	"full band":                  {0.99, 0.84, 0.45, 0.60},
	"shaky band":                 {0.98, 0.90, 0.88, 0.98},
	"band, 3 pieces":             {0.94, 0.89, 0.86, 0.95},
	"band, crossing letters":     {0.99, 0.90, 0.88, 0.99},
	"band, no start":             {0.86, 0, 0, 0.80},
	"band, lone cross":           {0.99, 0.90, 0, 0.90},
	"band, lone cross on a line": {0.99, 0.90, 0, 0.90},
	"outside two lines":          {0.99, 0.99, 0.98, 0.99},
}

// maxSilent are the rows that are known to have silent errors, with the most
// that is let through, of all readings. In "touching" the gap between two
// texts is no wider than one between two words, so nothing in the strokes
// tells them apart; only the person who confirms the reading can.
var maxSilent = map[string]float64{"touching": 0.08}

// TestBenchStrokes is the evaluation of ADR 0020, 段階 3, on synthetic
// strokes. go test -run TestBenchStrokes -v prints the tables;
// RISTA_RECOG_FULL=1 runs the whole data set with three seeds.
func TestBenchStrokes(t *testing.T) {
	seeds := 1
	if fullRun() {
		seeds = 3
	}
	plain, records := strokePrograms(t)
	start := time.Now()
	rows, err := EvaluateStrokes(plain, StrokeConditions(), seeds)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d programs, %d seeds, %v\n%s", len(plain), seeds, time.Since(start).Round(time.Millisecond), FormatStrokes(rows))
	onlyDoubts := 0
	for _, r := range rows {
		g, ok := golden[r.Name]
		if !ok {
			t.Fatalf("no bounds for %s", r.Name)
		}
		rate := func(what string, k, n int, least float64) {
			if n == 0 || float64(k) < least*float64(n) {
				t.Errorf("%s: %s %d of %d, want at least %v", r.Name, what, k, n, least)
			}
		}
		rate("circle recall", r.CirclesMatched, r.Circles, g.recall)
		rate("circle precision", r.CirclesMatched, r.CirclesRead, 0.98)
		rate("start markers", r.Starts, r.CirclesMatched, g.starts)
		rate("reading order", r.Orders, r.CirclesMatched, g.orders)
		rate("texts", r.TextsMatched, r.Texts, g.texts)
		h, e := r.Hasty.Counts, r.Exact.Counts
		switch {
		case strings.HasPrefix(r.Name, "band, lone cross"):
			// The ornament is taken for ᛭, so the start is not within Sigma and the
			// program is another one. It is never accepted, and never silently wrong.
			if h[Same]+e[Same] > 0 || h[Flagged] == 0 {
				t.Errorf("%s: %v %v", r.Name, h, e)
			}
		case r.Name == "band, no start":
			// A + between the lines may be taken for ᛭, with a doubt. When it is in
			// the only text of a circle, a person who types the whole statement
			// gets the right program, and is asked. None may be accepted.
			if h[Same]+e[Same]+e[Needless] > 0 {
				t.Errorf("%s: a drawing without ᛭ was accepted: %v %v", r.Name, h, e)
			}
		case r.Name == "no start":
			// Without ᛭ the letters that are taken for it are far from its place.
			if h[Same]+e[Same]+h[Needless]+e[Needless] > 0 {
				t.Errorf("%s: a drawing without ᛭ came out right: %v %v", r.Name, h, e)
			}
		default:
			rate("points within Sigma", r.SigmaHolds, r.Points, 0.97)
		}
		if r.TextsMatched+r.Missed+r.Split+r.Merged != r.Texts {
			t.Errorf("%s: the texts do not add up: %+v", r.Name, r)
		}
		if n := r.Hasty.Counts[Silent]; float64(n) > maxSilent[r.Name]*float64(r.N) {
			t.Errorf("%s: %d silent errors: %v", r.Name, n, r.Hasty.Silents)
		}
		if n := r.Exact.Counts[Silent]; n > 0 {
			t.Errorf("%s: %d silent errors of the exact person: %v", r.Name, n, r.Exact.Silents)
		}
		onlyDoubts += r.Hasty.OnlyDoubts
	}
	if n := rows[0]; n.Spurious+n.Leftovers+n.Hasty.Unread != 0 {
		t.Errorf("clean: %+v", n)
	}
	// Without one, the data would not show that the doubts are needed.
	if onlyDoubts == 0 {
		t.Error("no error was caught by a doubt alone")
	}

	// A STRUCT is never read, so no program with one may come out right or
	// be accepted, and its strokes must be left over.
	rows, err = EvaluateStrokes(records, StrokeConditions()[:2], seeds)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("with STRUCT: %d programs\n%s", len(records), FormatStrokes(rows))
	for _, r := range rows {
		if o := r.Hasty.Counts; o[Same]+o[Needless]+o[Silent] > 0 || r.Leftovers < r.N {
			t.Errorf("%s with STRUCT: %+v", r.Name, r)
		}
	}
}

func TestStrokesDeterministic(t *testing.T) {
	plain, _ := strokePrograms(t)
	conds := StrokeConditions()
	run := func() []StrokeRow {
		rows, err := EvaluateStrokes(plain[len(plain)-4:], conds, 2)
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	if a, b := run(), run(); !reflect.DeepEqual(a, b) {
		t.Errorf("two results:\n%s\n%s", FormatStrokes(a), FormatStrokes(b))
	}
	if _, err := EvaluateStrokes([]Program{{Name: "bad", Source: "print(", Pack: plain[0].Pack}}, conds, 1); err == nil {
		t.Error("a program that does not parse must be an error")
	}
	for _, c := range conds {
		if strings.TrimSpace(c.Name) == "" {
			t.Error("a condition without a name")
		}
	}
}

// TestCompareCounts gives the comparison readings that are wrong in a known
// way, so that the counts of the table can be trusted.
func TestCompareCounts(t *testing.T) {
	c := spatial.Circle{ID: "c1", Radius: 100, Start: spatial.Point{Y: -100}}
	for i, a := range []float64{90, 200} {
		c.Segments = append(c.Segments, spatial.Segment{ID: "c1-" + string(rune('1'+i)), At: polar(c.Center, 100, a), Text: []string{"one", "two"}[i]})
	}
	d := spatial.Diagram{Circles: []spatial.Circle{c}}
	ink := Ink(d, Pen{Pieces: 1, Fill: 0.6, Large: 0.1}, 1)
	good, err := recogstroke.Recognize(ink.Strokes)
	if err != nil || len(good.Segments) != 2 {
		t.Fatalf("%+v %v", good, err)
	}
	both := append(append([]int(nil), good.Segments[0].Strokes...), good.Segments[1].Strokes...)
	n := len(good.Segments[0].Strokes) / 2
	with := func(f func(*recogstroke.Result)) recogstroke.Result {
		r := good
		q := good.Reading.Diagram.Circles[0]
		q.Segments = append([]spatial.Segment(nil), q.Segments...)
		r.Reading.Diagram.Circles = []spatial.Circle{q}
		r.Segments = append([]recogstroke.Source(nil), r.Segments...)
		f(&r)
		return r
	}
	cut := func(r *recogstroke.Result, n int) {
		r.Segments = r.Segments[:n]
		r.Reading.Diagram.Circles[0].Segments = r.Reading.Diagram.Circles[0].Segments[:n]
	}
	at := func(deg float64) []Doubt { return []Doubt{{Kind: Missing, ID: "r1", At: deg / 360}} }
	for name, x := range map[string]struct {
		res  recogstroke.Result
		want StrokeRow
	}{
		"good":            {good, StrokeRow{TextsMatched: 2, Orders: 1}},
		"missed":          {with(func(r *recogstroke.Result) { cut(r, 1) }), StrokeRow{TextsMatched: 1, Missed: 1}},
		"missed, doubted": {with(func(r *recogstroke.Result) { cut(r, 1); r.Reading.Doubts = at(202) }), StrokeRow{TextsMatched: 1, Missed: 1, MissedDoubted: 1}},
		"doubt elsewhere": {with(func(r *recogstroke.Result) { cut(r, 1); r.Reading.Doubts = at(20) }), StrokeRow{TextsMatched: 1, Missed: 1}},
		"merged":          {with(func(r *recogstroke.Result) { cut(r, 1); r.Segments[0].Strokes = both }), StrokeRow{Merged: 2}},
		"merged, doubted": {with(func(r *recogstroke.Result) { cut(r, 1); r.Segments[0].Strokes = both; r.Reading.Doubts = at(150) }), StrokeRow{Merged: 2, MergedDoubted: 2}},
		"split": {with(func(r *recogstroke.Result) {
			s := r.Segments[0].Strokes
			r.Segments[0].Strokes, r.Segments[1].Strokes = s[:n], s[n:]
		}), StrokeRow{Missed: 1, Split: 1}},
		"split, doubted": {with(func(r *recogstroke.Result) {
			s := r.Segments[0].Strokes
			r.Segments[0].Strokes, r.Segments[1].Strokes = s[:n], s[n:]
			r.Reading.Doubts = []Doubt{{Kind: Extra, ID: "r1-s2"}}
		}), StrokeRow{Missed: 1, Split: 1, SplitDoubted: 1}},
		"no circle": {recogstroke.Result{}, StrokeRow{Missed: 2}},
		"two circles alike": {with(func(r *recogstroke.Result) {
			r.Reading.Diagram.Circles = append(r.Reading.Diagram.Circles, r.Reading.Diagram.Circles[0])
		}), StrokeRow{Missed: 2}},
	} {
		var row StrokeRow
		row.compare(d, ink, x.res)
		got := StrokeRow{TextsMatched: row.TextsMatched, Orders: row.Orders, Missed: row.Missed, Split: row.Split, Merged: row.Merged,
			MissedDoubted: row.MissedDoubted, SplitDoubted: row.SplitDoubted, MergedDoubted: row.MergedDoubted}
		if !reflect.DeepEqual(got, x.want) {
			t.Errorf("%s: %+v, want %+v", name, got, x.want)
		}
	}
}
