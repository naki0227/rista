package recogstroke

import (
	"errors"
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// Read is Recognize for strokes that come from outside, as recoggate.Check is
// the gate: it reads {strokes: [[x, y, x, y, …], …]} from plain data
// (map[string]any, []any and float64) and returns plain data, which the page's
// WASM hands to JavaScript as it is. It returns
//
//	{error, kind, stroke}  when nothing was read. kind is "input" for what is
//	         not strokes, else "empty", "too-large", "bad-number" or
//	         "too-complex"; stroke is the index of the stroke at fault or -1.
//	{reading, noCircle, rings, doubles, starts, segments, centres, leftovers, issues}  otherwise.
//
// reading has the shape that recoggate.Check takes, with every text empty,
// but for one thing: the start of a circle without a clear marker is null, not
// NaN, so that such a reading is no reading for the gate either. noCircle says
// that no circle was found; everything is then in leftovers. The sources are
// {id, strokes, min, max}, the doubles {id, outer, inner} with a {center, radius}
// for either line, the leftovers {circle, strokes, min, max} and the
// issues {kind, id} with "no-start", "many-starts", "open-ring",
// "doubtful-start", "extra-ink", "same-centre" or "doubtful-rings". Whoever shows the answer shows the
// leftovers and the issues too: the gate does not see an open ring.
func Read(v any) map[string]any {
	strokes, err := strokesFrom(v)
	if err != nil {
		return map[string]any{"error": err.Error(), "kind": "input", "stroke": -1}
	}
	res, err := Recognize(strokes)
	var e *Error
	if errors.As(err, &e) && e.Kind != NoCircle {
		return map[string]any{"error": e.Error(), "kind": errorKinds[e.Kind], "stroke": e.Stroke}
	}
	return map[string]any{
		"reading":  readingData(res.Reading),
		"noCircle": e != nil,
		"rings":    sourcesData(res.Rings),
		"doubles": list(res.Doubles, func(d Double) any {
			return map[string]any{"id": d.ID, "outer": lineData(d.Outer), "inner": lineData(d.Inner)}
		}),
		"starts":    sourcesData(res.Starts),
		"segments":  sourcesData(res.Segments),
		"centres":   sourcesData(res.Centres),
		"leftovers": list(res.Leftovers, func(l Leftover) any { return drawnData("circle", l.Circle, l.Strokes, l.Min, l.Max) }),
		"issues":    list(res.Issues, func(i Issue) any { return map[string]any{"kind": issueKinds[i.Kind], "id": i.ID} }),
	}
}

var errorKinds = [...]string{Empty: "empty", TooLarge: "too-large", BadNumber: "bad-number", TooComplex: "too-complex"}

var issueKinds = [...]string{NoStart: "no-start", ManyStarts: "many-starts", OpenRing: "open-ring", DoubtfulStart: "doubtful-start", ExtraInk: "extra-ink", SameCentre: "same-centre", DoubtfulRings: "doubtful-rings"}

// strokesFrom reads the shape. The number of strokes and points and the size of
// the numbers are for Recognize to check.
func strokesFrom(v any) ([]Stroke, error) {
	m, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("the input must be an object")
	}
	in, ok := m["strokes"].([]any)
	if !ok {
		return nil, errors.New("strokes must be an array")
	}
	if len(m) != 1 {
		return nil, errors.New("the input has a name that is not known")
	}
	out := make([]Stroke, len(in))
	for i, e := range in {
		path := "strokes[" + strconv.Itoa(i) + "]"
		s, ok := e.([]any)
		if !ok {
			return nil, errors.New(path + " must be an array")
		}
		if len(s)%2 != 0 {
			return nil, errors.New(path + " must have an x and a y for every point")
		}
		out[i] = make(Stroke, len(s)/2)
		for k := range out[i] {
			x, okX := s[2*k].(float64)
			y, okY := s[2*k+1].(float64)
			if !okX || !okY {
				return nil, errors.New(path + " must have numbers only")
			}
			out[i][k] = Point{X: x, Y: y}
		}
	}
	return out, nil
}

func readingData(r recoggate.Reading) map[string]any {
	return map[string]any{
		"diagram": map[string]any{"circles": list(r.Diagram.Circles, func(c spatial.Circle) any {
			var start any
			if !math.IsNaN(c.Start.X) && !math.IsNaN(c.Start.Y) {
				start = pointData(c.Start)
			}
			return map[string]any{
				"id": c.ID, "label": c.Label, "center": pointData(c.Center), "radius": c.Radius, "start": start,
				"segments": list(c.Segments, func(s spatial.Segment) any {
					return map[string]any{"id": s.ID, "x": s.At.X, "y": s.At.Y, "text": s.Text}
				}),
			}
		})},
		"sigma": r.Sigma,
		"doubts": list(r.Doubts, func(d recoggate.Doubt) any {
			if d.Kind == recoggate.Missing {
				return map[string]any{"kind": "missing", "id": d.ID, "at": d.At}
			}
			return map[string]any{"kind": "extra", "id": d.ID}
		}),
	}
}

func pointData(p spatial.Point) map[string]any { return map[string]any{"x": p.X, "y": p.Y} }

func lineData(l Line) map[string]any {
	return map[string]any{"center": pointData(l.Center), "radius": l.Radius}
}

func sourcesData(l []Source) []any {
	return list(l, func(s Source) any { return drawnData("id", s.ID, s.Strokes, s.Min, s.Max) })
}

func drawnData(name, id string, strokes []int, lo, hi spatial.Point) map[string]any {
	return map[string]any{name: id, "strokes": list(strokes, func(i int) any { return i }), "min": pointData(lo), "max": pointData(hi)}
}

func list[T any](l []T, f func(T) any) []any {
	out := make([]any, len(l))
	for i, e := range l {
		out[i] = f(e)
	}
	return out
}
