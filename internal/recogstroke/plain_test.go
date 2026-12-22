package recogstroke

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/recoggate"
)

// data writes strokes as the page does: [[x, y, x, y, …], …].
func data(strokes []Stroke) map[string]any {
	return map[string]any{"strokes": list(strokes, func(s Stroke) any {
		var flat []any
		for _, p := range s {
			flat = append(flat, p.X, p.Y)
		}
		return flat
	})}
}

func at(v any, path ...any) any {
	for _, p := range path {
		switch p := p.(type) {
		case string:
			v = v.(map[string]any)[p]
		case int:
			v = v.([]any)[p]
		}
	}
	return v
}

// The answer has all that Recognize says, and is JSON.
func TestReadNested(t *testing.T) {
	in := join(nested(), []Stroke{lineStroke(-20, -20, -10, -12)}) // a stain
	res := mustRead(t, in)
	got := Read(data(in))
	if _, err := json.Marshal(got); err != nil {
		t.Fatal(err)
	}
	for name, n := range map[string]int{"rings": len(res.Rings), "starts": len(res.Starts), "segments": len(res.Segments), "centres": len(res.Centres), "leftovers": len(res.Leftovers), "issues": len(res.Issues)} {
		if l := at(got, name).([]any); len(l) != n {
			t.Errorf("%s: %d, want %d", name, len(l), n)
		}
	}
	if len(res.Leftovers) != 1 || at(got, "noCircle") != false {
		t.Fatalf("%+v", got)
	}
	last := len(in) - 1
	if want := []any{last}; !reflect.DeepEqual(at(got, "leftovers", 0, "strokes"), want) || at(got, "leftovers", 0, "circle") != "r1" || at(got, "leftovers", 0, "max", "y") != -12.0 {
		t.Errorf("leftover %v", at(got, "leftovers", 0))
	}
	if d := at(got, "reading", "doubts", 0); at(d, "kind") != "missing" || at(d, "id") != "r1" || at(d, "at") != res.Reading.Doubts[0].At {
		t.Errorf("doubt %v", d)
	}
	if s := at(got, "segments", 0); at(s, "id") != "r1-s1" || !reflect.DeepEqual(at(s, "strokes"), []any{3, 4, 5, 6}) {
		t.Errorf("segment %v", s)
	}
}

// The reading, with texts, is one for the gate as it is.
func TestReadToGate(t *testing.T) {
	reading := at(Read(data(nested()[:10])), "reading")
	if v := recoggate.Check(reading, nil); v["error"] != nil {
		t.Fatal(v)
	}
	at(reading, "diagram", "circles", 0, "segments", 0).(map[string]any)["text"] = "x := 1"
	at(reading, "diagram", "circles", 0, "segments", 1).(map[string]any)["text"] = "print(x)"
	if v := recoggate.Check(reading, nil); v["verdict"] != "accept" || v["program"] != "x := 1᛬\nprint(x)᛬\n" {
		t.Fatal(v)
	}
}

// A circle without a clear start has null there, which the gate does not take, whatever the texts are.
func TestReadNoStart(t *testing.T) {
	in := join([]Stroke{ringStroke(0, 0, 100)}, word(0, 0, 100, 60, 4, 4))
	got := Read(data(in))
	if at(got, "reading", "diagram", "circles", 0, "start") != nil || !reflect.DeepEqual(at(got, "issues"), []any{map[string]any{"kind": "no-start", "id": "r1"}}) {
		t.Fatalf("%+v", got)
	}
	at(got, "reading", "diagram", "circles", 0, "segments", 0).(map[string]any)["text"] = "print(1)"
	if v := recoggate.Check(at(got, "reading"), nil); v["error"] == nil {
		t.Fatal(v)
	}
}

func TestReadNoCircle(t *testing.T) {
	got := Read(data([]Stroke{lineStroke(0, 0, 9, 9)}))
	if got["noCircle"] != true || len(at(got, "leftovers").([]any)) != 1 || at(got, "leftovers", 0, "circle") != "" || len(at(got, "reading", "diagram", "circles").([]any)) != 0 {
		t.Fatalf("%+v", got)
	}
}

func TestReadRefuses(t *testing.T) {
	flat := func(l ...any) any { return map[string]any{"strokes": []any{[]any{0.0, 0.0}, l}} }
	many := make([]any, MaxStrokes+1)
	for i := range many {
		many[i] = []any{0.0, 0.0}
	}
	long := make([]any, 2*MaxPoints)
	for i := range long {
		long[i] = 0.0
	}
	for name, c := range map[string]struct {
		in         any
		kind, want string
		stroke     int
	}{
		"nil":          {nil, "input", "must be an object", -1},
		"array":        {[]any{}, "input", "must be an object", -1},
		"no strokes":   {map[string]any{}, "input", "strokes must be an array", -1},
		"another name": {map[string]any{"strokes": []any{}, "stroke": 1.0}, "input", "not known", -1},
		"not a stroke": {map[string]any{"strokes": []any{1.0}}, "input", "strokes[0] must be an array", -1},
		"odd":          {flat(1.0), "input", "strokes[1] must have an x and a y", -1},
		"a string":     {flat("1", 1.0), "input", "strokes[1] must have numbers only", -1},
		"null":         {flat(1.0, nil), "input", "strokes[1] must have numbers only", -1},
		"empty":        {map[string]any{"strokes": []any{}}, "empty", "no strokes", -1},
		"empty stroke": {flat(), "empty", "stroke 1", 1},
		"NaN":          {flat(math.NaN(), 0.0), "bad-number", "stroke 1", 1},
		"infinite":     {flat(0.0, math.Inf(-1)), "bad-number", "stroke 1", 1},
		"far":          {flat(0.0, 2*MaxCoord), "bad-number", "stroke 1", 1},
		"many":         {map[string]any{"strokes": many}, "too-large", "more than 4000 strokes", -1},
		"long":         {flat(long...), "too-large", "more than 100000 points", 1},
	} {
		got := Read(c.in)
		if msg, _ := got["error"].(string); len(got) != 3 || got["kind"] != c.kind || got["stroke"] != c.stroke || !strings.Contains(msg, c.want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if got := Read(map[string]any{"strokes": many[1:]}); got["error"] != nil {
		t.Errorf("at the limit: %v", got["error"])
	}
}
