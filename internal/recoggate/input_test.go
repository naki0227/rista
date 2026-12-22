package recoggate

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
)

// TestCheckRefusesBadShapes: data that is not a reading gives an error that
// says where, and never a verdict.
func TestCheckRefusesBadShapes(t *testing.T) {
	good := `{"diagram":{"circles":[` + goodCircle + `],"rects":[` + goodRect + `]},"sigma":0.01,"alternatives":{"s":["print(2)"]},"doubts":[{"kind":"missing","id":"c","at":0.5}]}`
	if got := Check(parse(t, good), nil); got["error"] != nil || got["verdict"] != "confirm" {
		t.Fatalf("the reading that the cases change: %v", got)
	}
	for _, c := range []struct{ from, to, want string }{
		{good, `null`, "reading must be an object"},
		{good, `[]`, "reading must be an object"},
		{good, `"x"`, "reading must be an object"},
		{good, `{}`, "reading.diagram is missing"},
		{`"sigma":0.01,`, ``, "reading.sigma is missing"},
		{`"sigma":0.01`, `"sigma":"0.01"`, "sigma must be a finite number"},
		{`"sigma":0.01`, `"sigma":null`, "sigma must be a finite number"},
		{`"doubts"`, `"doubt"`, "reading has a name that is not known"},
		{`"circles"`, `"circle"`, "diagram.circles is missing"},
		{`"rects"`, `"rect"`, "diagram has a name that is not known"},
		{`[` + goodCircle + `]`, `{}`, "diagram.circles must be an array"},
		{goodCircle, `7`, "diagram.circles[0] must be an object"},
		{`"center":{"x":0,"y":0}`, `"center":{"x":0}`, "diagram.circles[0].center.y is missing"},
		{`"center":{"x":0,"y":0},`, ``, "diagram.circles[0].center is missing"},
		{`"radius":100`, `"radius":true`, "diagram.circles[0].radius must be a finite number"},
		{`"id":"c",`, `"id":3,`, "diagram.circles[0].id must be a string"},
		{`"id":"c",`, `"id":"c","label":[],`, "diagram.circles[0].label must be a string"},
		{`"id":"c"`, `"id":"` + strings.Repeat("c", 65) + `"`, "diagram.circles[0].id is longer than 64 bytes"},
		{`"text":"print(1)"`, `"text":null`, "diagram.circles[0].segments[0].text must be a string"},
		{`"text":"print(1)"`, `"text":"` + strings.Repeat("ᛁ", 1366) + `"`, "segments[0].text is longer than 4096 bytes"},
		{`{"x":-40,"y":10},`, ``, "diagram.rects[0].corners must have 4 points"},
		{`{"x":-40,"y":10},`, `{"x":-40,"y":10},{"x":-40,"y":10},`, "diagram.rects[0].corners has more than 4 items"},
		{`{"x":-40,"y":10},`, `[],`, "diagram.rects[0].corners[0] must be an object"},
		{`"label":"STRUCT P",`, ``, "diagram.rects[0].label is missing"},
		{`{"s":["print(2)"]}`, `[]`, "alternatives must be an object"},
		{`{"s":["print(2)"]}`, `{"s":"print(2)"}`, "alternatives.s must be an array"},
		{`{"s":["print(2)"]}`, `{"s":[1]}`, "alternatives.s[0] must be a string"},
		{`{"s":["print(2)"]}`, `{"` + strings.Repeat("s", 65) + `":[]}`, "a name is longer than 64 bytes"},
		{`{"s":["print(2)"]}`, `{"s\u001b":[1]}`, "alternatives.s\uFFFD[0] must be a string"},
		{`[{"kind":"missing"`, `[1,{"kind":"missing"`, "doubts[0] must be an object"},
		{`"kind":"missing"`, `"kind":1`, `doubts[0].kind must be "missing" or "extra"`},
		{`,"at":0.5`, ``, "doubts[0].at is missing"},
		{`"at":0.5`, `"at":"0.5"`, "doubts[0].at must be a finite number"},
		{`"at":0.5`, `"at":0.5,"note":1`, "doubts[0] has a name that is not known"},
	} {
		if !strings.Contains(good, c.from) {
			t.Fatalf("%q is not in the reading", c.from)
		}
		got := Check(parse(t, strings.Replace(good, c.from, c.to, 1)), nil)
		if msg, _ := got["error"].(string); len(got) != 1 || !strings.Contains(msg, c.want) {
			t.Errorf("%q for %q: %v, want an error with %q", c.to, c.from, got, c.want)
		}
	}
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		d := plainRing([]string{"print(1)"}, 90)
		d["circles"].([]any)[0].(map[string]any)["segments"].([]any)[0].(map[string]any)["x"] = bad
		if got := Check(map[string]any{"diagram": d, "sigma": 0.0}, nil); got["error"] != "diagram.circles[0].segments[0].x must be a finite number" {
			t.Errorf("%v: %v", bad, got)
		}
		if got := Check(map[string]any{"diagram": plainRing([]string{"print(1)"}, 90), "sigma": bad}, nil); got["error"] != "sigma must be a finite number" {
			t.Errorf("%v: %v", bad, got)
		}
	}
	for _, c := range []struct{ options, want string }{
		{`7`, "options must be an object"},
		{`{"pack":7}`, "options.pack must be a string"},
		{`{"pack":"elder"}`, `options.pack "elder" is not a pack`},
		{`{"lang":"latin"}`, "options has a name that is not known"},
	} {
		if got := Check(parse(t, good), parse(t, c.options)); got["error"] != c.want {
			t.Errorf("%s: %v", c.options, got)
		}
	}
	for _, ok := range []string{`null`, `{}`, `{"pack":null}`} {
		if got := Check(parse(t, good), parse(t, ok)); got["error"] != nil {
			t.Errorf("%s: %v", ok, got)
		}
	}
}

// TestCheckLimits: a reading at a limit reaches the gate, one beyond it is
// refused.
func TestCheckLimits(t *testing.T) {
	list := func(n int, item func(i int) any) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = item(i)
		}
		return out
	}
	with := func(change func(r, circle map[string]any)) any {
		d := plainRing([]string{"print(1)"}, 90)
		r := map[string]any{"diagram": d, "sigma": 0.0}
		change(r, d["circles"].([]any)[0].(map[string]any))
		return r
	}
	circle := func(i int) any {
		return map[string]any{"id": "c" + strconv.Itoa(i), "center": plainPoint(spatial.Point{}), "radius": 1.0, "start": plainPoint(spatial.Point{Y: -1}), "segments": []any{}}
	}
	segment := func(i int) any {
		return map[string]any{"id": "s" + strconv.Itoa(i), "x": 100.0, "y": 0.0, "text": "print(1)"}
	}
	for _, c := range []struct {
		name  string
		limit int
		make  func(n int) any
		want  string
	}{
		{"circles", maxShapes, func(n int) any {
			return with(func(r, _ map[string]any) { r["diagram"].(map[string]any)["circles"] = list(n, circle) })
		}, "circles has more than 1000 items"},
		{"circles and rectangles", maxShapes - 1, func(n int) any {
			return with(func(r, _ map[string]any) {
				r["diagram"].(map[string]any)["rects"] = list(n, func(int) any { return parse(t, goodRect) })
				for _, b := range r["diagram"].(map[string]any)["rects"].([]any) {
					b.(map[string]any)["fields"] = []any{}
				}
			})
		}, "rects has more than 999 items"},
		{"segments", maxTexts, func(n int) any {
			return with(func(_, c map[string]any) { c["segments"] = list(n, segment) })
		}, "segments has more than 1000 items"},
		{"segments of all circles", maxTexts - 1, func(n int) any {
			return with(func(r, c map[string]any) {
				other := circle(1).(map[string]any)
				other["segments"] = list(n, segment)
				d := r["diagram"].(map[string]any)
				d["circles"] = append(d["circles"].([]any), other)
			})
		}, "more than 1000 segments and fields together"},
		{"alternatives", maxAlternatives, func(n int) any {
			return with(func(r, _ map[string]any) {
				r["alternatives"] = map[string]any{"s1": list(n/2, func(int) any { return "x" }), "c": list(n-n/2, func(int) any { return "x" })}
			})
		}, "alternatives has more than 1000 texts"},
		{"doubts", maxDoubts, func(n int) any {
			return with(func(r, _ map[string]any) {
				r["doubts"] = list(n, func(i int) any {
					return map[string]any{"kind": "missing", "id": "c", "at": float64(i) / float64(n)}
				})
			})
		}, "doubts has more than 1000 items"},
		{"one text", maxText, func(n int) any {
			return with(func(_, c map[string]any) {
				c["segments"].([]any)[0].(map[string]any)["text"] = "print(1)" + strings.Repeat(" ", n-8)
			})
		}, "text is longer than 4096 bytes"},
		{"all texts", maxTextsAll, func(n int) any {
			return with(func(r, _ map[string]any) {
				alts := list(15, func(int) any { return strings.Repeat("x", maxText) })
				r["alternatives"] = map[string]any{"s1": append(alts, strings.Repeat("x", n-8-15*maxText))}
			})
		}, "longer than 65536 bytes together"},
	} {
		if got := Check(c.make(c.limit), nil); got["error"] != nil {
			t.Errorf("%s: %d is refused: %v", c.name, c.limit, got["error"])
		}
		if msg, _ := Check(c.make(c.limit+1), nil)["error"].(string); !strings.Contains(msg, c.want) {
			t.Errorf("%s: %d gives %q, want %q", c.name, c.limit+1, msg, c.want)
		}
	}
}
