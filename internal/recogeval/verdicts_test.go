package recogeval

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

var updateVerdicts = flag.Bool("update", false, "rewrite ../recoggate/testdata/verdicts.json")

const verdictsFile = "../recoggate/testdata/verdicts.json"

// verdictCase is a reading and the answer of the host's gate. The page's WASM
// must give the same answer in both of its builds
// (scripts/check-recognize-wasm.mjs reads the same file).
type verdictCase struct {
	Name    string         `json:"name"`
	Reading any            `json:"reading"`
	Options any            `json:"options"`
	Want    map[string]any `json:"want"`
}

// plain is v as JSON data, which is what a reading of the page is.
func plain(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func plainReading(t *testing.T, r Reading) any {
	xy := func(p spatial.Point) map[string]any { return map[string]any{"x": p.X, "y": p.Y} }
	texts := func(l []spatial.Segment) []any {
		out := []any{}
		for _, s := range l {
			out = append(out, map[string]any{"id": s.ID, "x": s.At.X, "y": s.At.Y, "text": s.Text})
		}
		return out
	}
	circles, rects, doubts := []any{}, []any{}, []any{}
	for _, c := range r.Diagram.Circles {
		circles = append(circles, map[string]any{"id": c.ID, "label": c.Label, "center": xy(c.Center), "radius": c.Radius, "start": xy(c.Start), "segments": texts(c.Segments)})
	}
	for _, b := range r.Diagram.Rects {
		corners := []any{}
		for _, p := range b.Corners {
			corners = append(corners, xy(p))
		}
		rects = append(rects, map[string]any{"id": b.ID, "label": b.Label, "corners": corners, "fields": texts(b.Fields)})
	}
	for _, d := range r.Doubts {
		kind := "extra"
		if d.Kind == Missing {
			kind = "missing"
		}
		doubts = append(doubts, map[string]any{"kind": kind, "id": d.ID, "at": d.At})
	}
	alts := r.Alternatives
	if alts == nil {
		alts = map[string][]string{}
	}
	return plain(t, map[string]any{"diagram": map[string]any{"circles": circles, "rects": rects}, "sigma": r.Sigma, "alternatives": alts, "doubts": doubts})
}

// verdictCases are readings of the simulated recognizer from small programs
// of the data set, and readings that are refused.
func verdictCases(t *testing.T) []verdictCase {
	var out []verdictCase
	table := confusions(t)
	noises := []Noise{
		{},
		{Sigma: 0.01, Reported: 1},
		{Sigma: 0.05, Reported: 1, TextRate: 0.2, AltRate: 1, Confusions: table},
		{DropRate: 0.2, DoubtRate: 1, FalseDoubtRate: 0.1, Reported: 1},
	}
	progs, _ := programs(t, false)
	for i, p := range progs {
		if strings.HasPrefix(p.Name, "ring ") && i%7 != 0 {
			continue
		}
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			t.Fatal(err)
		}
		tree := spatial.FromProgramIn(prog, p.Pack)
		if recoggate.CountPoints(Layout(tree)) > 30 {
			continue
		}
		for k, n := range noises {
			d := Layout(tree)
			if k%2 == 1 && strings.HasPrefix(p.Name, "ring ") {
				d = LayoutDense(tree, denseGap)
			}
			n.Seed = int64(100*i + k)
			out = append(out, verdictCase{Name: p.Name + " (" + p.Pack.ID + ") noise " + strconv.Itoa(k), Reading: plainReading(t, Apply(d, n)), Options: map[string]any{"pack": p.Pack.ID}})
		}
	}
	// Refused before the gate, and by the gate.
	good := plainReading(t, Reading{Diagram: ring([]string{"print(1)", "print(2)"}, 90, 180)}).(map[string]any)
	change := func(name string, f func(r map[string]any)) {
		r := plain(t, good).(map[string]any)
		f(r)
		out = append(out, verdictCase{Name: name, Reading: r})
	}
	change("no sigma", func(r map[string]any) { delete(r, "sigma") })
	change("sigma too large", func(r map[string]any) { r["sigma"] = 0.26 })
	change("misspelled doubts", func(r map[string]any) { r["doubt"] = r["doubts"] })
	change("no circles", func(r map[string]any) { r["diagram"] = map[string]any{"circles": []any{}} })
	change("a doubt of an unknown element", func(r map[string]any) {
		r["doubts"] = []any{map[string]any{"kind": "extra", "id": "s9\u202e"}}
	})
	change("a doubt past the turn", func(r map[string]any) {
		r["doubts"] = []any{map[string]any{"kind": "missing", "id": "c", "at": 1.0}}
	})
	change("not a diagram", func(r map[string]any) { r["diagram"] = "<b>x</b>" })
	return out
}

// near compares two JSON values; numbers may differ in the last digits, since
// some processors round a product and a sum together.
func near(a, b any) bool {
	switch x := a.(type) {
	case float64:
		y, ok := b.(float64)
		return ok && math.Abs(x-y) <= 1e-9*math.Max(1, math.Abs(x))
	case []any:
		y, ok := b.([]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for i := range x {
			if !near(x[i], y[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		y, ok := b.(map[string]any)
		if !ok || len(x) != len(y) {
			return false
		}
		for k := range x {
			if _, ok := y[k]; !ok || !near(x[k], y[k]) {
				return false
			}
		}
		return true
	}
	return a == b
}

// TestVerdictCases keeps the shared cases: the host's gate still answers as
// the file says. -update makes the cases again.
func TestVerdictCases(t *testing.T) {
	if *updateVerdicts {
		lines := []string{}
		for _, c := range verdictCases(t) {
			c.Want = recoggate.Check(c.Reading, c.Options)
			b, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			lines = append(lines, string(b))
		}
		if err := os.WriteFile(verdictsFile, []byte("[\n"+strings.Join(lines, ",\n")+"\n]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := os.ReadFile(verdictsFile)
	if err != nil {
		t.Fatal(err)
	}
	var cases []verdictCase
	if err := json.Unmarshal(b, &cases); err != nil {
		t.Fatal(err)
	}
	count := map[any]int{}
	doubted := 0
	for _, c := range cases {
		got := plain(t, recoggate.Check(c.Reading, c.Options)).(map[string]any)
		if !near(got, c.Want) {
			t.Errorf("%s: %v, want %v", c.Name, got, c.Want)
		}
		count[got["verdict"]]++
		if ds, _ := got["doubts"].([]any); len(ds) > 0 {
			doubted++
		}
	}
	// The cases must exercise every answer; nil is an error.
	if count["accept"] < 10 || count["confirm"] < 10 || count["reject"] < 10 || count[nil] < 3 || doubted < 5 {
		t.Errorf("%d cases: %v, %d with doubts", len(cases), count, doubted)
	}
	t.Logf("%d cases: %v, %d with doubts", len(cases), count, doubted)
}
