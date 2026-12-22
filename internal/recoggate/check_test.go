package recoggate

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
)

// parse reads JSON text as the page's WASM reads a value of JavaScript.
func parse(t testing.TB, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("%v in %s", err, s)
	}
	return v
}

// plainRing is ring as the plain data of a diagram.
func plainRing(texts []string, degs ...float64) map[string]any {
	c := ring(texts, degs...).Circles[0]
	segs := []any{}
	for _, s := range c.Segments {
		segs = append(segs, map[string]any{"id": s.ID, "x": s.At.X, "y": s.At.Y, "text": s.Text})
	}
	return map[string]any{"circles": []any{map[string]any{
		"id": "c", "center": plainPoint(c.Center), "radius": c.Radius, "start": plainPoint(c.Start), "segments": segs,
	}}}
}

func plainPoint(p spatial.Point) map[string]any { return map[string]any{"x": p.X, "y": p.Y} }

const (
	goodCircle = `{"id":"c","center":{"x":0,"y":0},"radius":100,"start":{"x":0,"y":-100},"segments":[{"id":"s","x":100,"y":0,"text":"print(1)"}]}`
	goodRect   = `{"id":"r","label":"STRUCT P","corners":[{"x":-40,"y":10},{"x":40,"y":10},{"x":40,"y":50},{"x":-40,"y":50}],"fields":[{"id":"f","x":-34,"y":30,"text":"a Int"}]}`
)

// TestCheckVerdicts: the answer has the verdict of Gate, every element with
// its reasons, and the point of every doubt.
func TestCheckVerdicts(t *testing.T) {
	near := plainRing([]string{"print(1)", "print(2)"}, 3.01, 90)
	got := Check(map[string]any{"diagram": near, "sigma": 0.01, "doubts": []any{
		map[string]any{"kind": "missing", "id": "c", "at": 0.5},
		map[string]any{"kind": "extra", "id": "s2"},
	}}, nil)
	v := Gate(Reading{Diagram: ring([]string{"print(1)", "print(2)"}, 3.01, 90), Sigma: 0.01,
		Doubts: []Doubt{{Missing, "c", 0.5}, {Extra, "s2", 0}}}, nil)
	if got["verdict"] != "confirm" || got["program"] != v.Program || got["reason"] != v.Reason || !reflect.DeepEqual(got["ids"], anys(v.IDs)) {
		t.Errorf("%v, want %+v", got, v)
	}
	els := got["elements"].([]any)
	var ids []string
	for _, e := range els {
		m := e.(map[string]any)
		ids = append(ids, m["kind"].(string)+" "+m["id"].(string)+" in "+m["in"].(string))
		if flagged := contains(v.IDs, m["id"].(string)); flagged != (len(m["reasons"].([]any)) > 0) {
			t.Errorf("%v: flagged %v", m, flagged)
		}
	}
	if want := []string{"circle c in ", "segment s1 in c", "segment s2 in c"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("elements %q, want %q", ids, want)
	}
	if r := els[2].(map[string]any)["reasons"]; !reflect.DeepEqual(r, []any{"a boundary may be one too many"}) {
		t.Errorf("reasons of s2: %v", r)
	}
	ds := got["doubts"].([]any)
	first, second := ds[0].(map[string]any), ds[1].(map[string]any)
	if first["kind"] != "missing" || math.Hypot(first["x"].(float64), first["y"].(float64)-100) > 1e-9 {
		t.Errorf("half a turn from the top is the bottom: %v", first)
	}
	if second["kind"] != "extra" || second["x"].(float64) < 99 {
		t.Errorf("an extra boundary is at its anchor: %v", second)
	}
	// Accept lists every element all the same: a person confirms them all.
	plain := Check(map[string]any{"diagram": plainRing([]string{"print(1)", "print(2)"}, 90, 180), "sigma": 0.01}, nil)
	if plain["verdict"] != "accept" || len(plain["elements"].([]any)) != 3 || len(plain["ids"].([]any)) != 0 {
		t.Errorf("%v", plain)
	}
	// A reject names its element and why.
	bad := Check(map[string]any{"diagram": plainRing([]string{"print(1"}, 90), "sigma": 0.0}, nil)
	if bad["verdict"] != "reject" || bad["program"] != "" || !reflect.DeepEqual(bad["elements"].([]any)[1].(map[string]any)["reasons"], []any{bad["reason"]}) {
		t.Errorf("%v", bad)
	}
}

// TestCheckRect: rectangles and their fields are elements too, and a doubt
// of a rectangle is on its middle line. Names that a drawing of the page has
// besides are ignored.
func TestCheckRect(t *testing.T) {
	src := `{"diagram":{"circles":[` + goodCircle + `],"rects":[` + strings.Replace(goodRect, `"id":"r"`, `"id":"r","level":2`, 1) + `]},"sigma":0,
		"alternatives":{"f":["a Bool"]},"doubts":[{"kind":"missing","id":"r","at":0.25}]}`
	got := Check(parse(t, src), parse(t, `{"pack":"latin"}`))
	if got["verdict"] != "confirm" || !reflect.DeepEqual(got["ids"], []any{"f", "r"}) {
		t.Fatalf("%v", got)
	}
	els := got["elements"].([]any)
	r, f := els[2].(map[string]any), els[3].(map[string]any)
	if r["kind"] != "rect" || r["x"] != 0.0 || r["y"] != 30.0 || f["kind"] != "field" || f["in"] != "r" {
		t.Errorf("%v %v", r, f)
	}
	if d := got["doubts"].([]any)[0].(map[string]any); d["x"] != 0.0 || d["y"] != 20.0 {
		t.Errorf("a quarter of the way down: %v", d)
	}
}

// TestPlacesAreTurnOf: the points of Missing doubts are the inverse of the
// places that a recognizer reports.
func TestPlacesAreTurnOf(t *testing.T) {
	c := spatial.Circle{Center: spatial.Point{X: 5, Y: -3}, Radius: 40, Start: at(spatial.Point{X: 5, Y: -3}, 40, 77)}
	r := spatial.Rect{Corners: [4]spatial.Point{{X: 100, Y: 0}, {X: 100, Y: 50}, {X: 0, Y: 50}, {X: 0, Y: 0}}}
	for _, f := range []float64{0.01, 0.25, 0.5, 0.99} {
		if got := TurnOf(c, turned(c, f)); math.Abs(got-f) > 1e-9 {
			t.Errorf("circle: %v came back as %v", f, got)
		}
		if got := DownOf(r, down(r, f)); math.Abs(got-f) > 1e-9 {
			t.Errorf("rectangle: %v came back as %v", f, got)
		}
	}
}

func TestCheckOneCircleWithoutID(t *testing.T) {
	src := strings.Replace(`{"diagram":{"circles":[`+goodCircle+`]},"sigma":0,"doubts":[{"kind":"missing","id":"","at":0.5}]}`, `"id":"c",`, "", 1)
	got := Check(parse(t, src), nil)
	if !reflect.DeepEqual(got["ids"], []any{"(circle)"}) || len(got["elements"].([]any)[0].(map[string]any)["reasons"].([]any)) != 1 {
		t.Errorf("%v", got)
	}
}

// FuzzCheck: no JSON makes Check panic, and the answer is one of its two
// shapes.
func FuzzCheck(f *testing.F) {
	f.Add(`{"diagram":{"circles":[`+goodCircle+`],"rects":[`+goodRect+`]},"sigma":0.01,"alternatives":{"s":["print(2)"]},"doubts":[{"kind":"extra","id":"s"}]}`, `{"pack":"younger"}`)
	f.Add(`{"diagram":{"circles":[]},"sigma":0}`, `null`)
	f.Add(`{"diagram":{"circles":[`+strings.ReplaceAll(goodCircle, "100", "1e308")+`]},"sigma":0.25}`, `{}`)
	f.Fuzz(func(t *testing.T, reading, options string) {
		var r, o any
		if json.Unmarshal([]byte(reading), &r) != nil || json.Unmarshal([]byte(options), &o) != nil {
			return
		}
		got := Check(r, o)
		if _, bad := got["error"]; bad {
			if len(got) != 1 {
				t.Fatalf("an error with a verdict: %v", got)
			}
			return
		}
		if v := got["verdict"]; v != "accept" && v != "confirm" && v != "reject" || len(got) != 6 {
			t.Fatalf("%v", got)
		}
		if len(got["doubts"].([]any)) > 0 && got["verdict"] != "confirm" {
			t.Fatalf("doubts without a confirmation: %v", got)
		}
	})
}

// TestCheckWork: a reading that would take too long is sent to a person as a
// whole, whatever Gate says, and never accepted; its doubts stay.
func TestCheckWork(t *testing.T) {
	texts, degs := make([]string, 100), make([]float64, 100)
	for i := range texts {
		texts[i] = "print(1" + strings.Repeat("+1", 17) + ")"
		degs[i] = float64(i+1) * 360 / 101
	}
	r := Reading{Diagram: ring(texts, degs...), Sigma: 0.0001}
	expect(t, r, nil, Accept)
	reading := map[string]any{"diagram": plainRing(texts, degs...), "sigma": 0.0001, "doubts": []any{map[string]any{"kind": "extra", "id": "s7"}}}
	got := Check(reading, nil)
	if got["verdict"] != "confirm" || len(got["ids"].([]any)) != 101 || got["reason"] != "a boundary may be one too many; the reading is too large to check part by part" {
		t.Errorf("%v %v", got["verdict"], got["reason"])
	}
	for _, e := range got["elements"].([]any) {
		if len(e.(map[string]any)["reasons"].([]any)) == 0 {
			t.Fatalf("no reason for %v", e)
		}
	}
	// The limit itself: at the work of a reading it is checked, below it is not.
	small := Reading{Diagram: ring([]string{"print(1)", "print(2)"}, 90, 180), Sigma: 0.01, Alternatives: map[string][]string{"s1": {"("}}}
	g := newGate(t, small)
	if v := gateWithin(small, nil, g.work()); v.Kind != Accept {
		t.Errorf("at the limit: %+v", v)
	}
	if v := gateWithin(small, nil, g.work()-1); v.Kind != Confirm || len(v.IDs) != 3 {
		t.Errorf("beyond the limit: %+v", v)
	}
	// 1 + 1 alternative + 32 joint + 22 for the circle + 2 × 12, times 16 bytes + 2 × 8.
	if w := g.work(); w != 80*32 {
		t.Errorf("work %d", w)
	}
}
