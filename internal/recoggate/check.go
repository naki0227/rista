package recoggate

import "github.com/naki0227/rista/internal/spatial"

// Check is the gate for a reading that comes from outside: it reads the
// reading and the options from plain data (input.go) and returns plain data,
// which the page's WASM hands to JavaScript as it is. It returns
//
//	{error}  when the reading is not one: the shape, a number that is not
//	         finite, or a limit. Nothing was checked.
//	{verdict, program, ids, reason, elements, doubts}  otherwise.
//
// verdict is "accept", "confirm" or "reject"; program, ids and reason are
// those of Verdict. elements has every circle, segment, rectangle and field
// of the reading, in its order: {id, kind, in, x, y, reasons}. in is the ID
// of the circle or the rectangle that a segment or a field belongs to (""
// for a shape), x and y the centre or the anchor, and reasons why the gate
// asks about it, often none. doubts has the doubts of the reading as {kind,
// id, at, x, y} with the point to look at; it is empty on a reject, whose
// doubts may be the malformed part.
//
// The answer is that of Gate, except that a reading of more than pageWork is
// a "confirm" of every element, which Gate may accept.
//
// All elements are there because a person confirms every one of them before
// the program runs, also when the verdict is "accept" (D0020-1). The texts
// are not cleaned for display: ids are those of the input, and program holds
// recognized text. The page must not write them as HTML.
func Check(reading, options any) map[string]any {
	pk, err := readPack(options)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	r, err := readReading(reading)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	v := gateWithin(r, pk, pageWork)
	why := v.Reasons
	if v.Kind == Reject {
		why = map[string][]string{}
		for _, id := range v.IDs {
			why[id] = []string{v.Reason}
		}
	}
	return map[string]any{
		"verdict":  v.Kind.String(),
		"program":  v.Program,
		"ids":      anys(v.IDs),
		"reason":   v.Reason,
		"elements": elements(r.Diagram, why),
		"doubts":   places(r, v.Kind),
	}
}

func anys(l []string) []any {
	out := make([]any, len(l))
	for i, s := range l {
		out[i] = s
	}
	return out
}

func elements(d spatial.Diagram, why map[string][]string) []any {
	out := []any{}
	add := func(kind, id, in string, at spatial.Point) {
		out = append(out, map[string]any{"id": id, "kind": kind, "in": in, "x": at.X, "y": at.Y, "reasons": anys(why[id])})
	}
	for _, c := range d.Circles {
		add("circle", c.ID, "", c.Center)
		for _, s := range c.Segments {
			add("segment", s.ID, c.ID, s.At)
		}
	}
	for _, r := range d.Rects {
		add("rect", r.ID, "", middle(r))
		for _, f := range r.Fields {
			add("field", f.ID, r.ID, f.At)
		}
	}
	return out
}

// places says where on the drawing each doubt is.
func places(r Reading, k Kind) []any {
	out := []any{}
	if k == Reject {
		return out
	}
	at := map[string]func(float64) spatial.Point{}
	for _, c := range r.Diagram.Circles {
		at[c.ID] = func(f float64) spatial.Point { return turned(c, f) }
		for _, s := range c.Segments {
			at[s.ID] = func(float64) spatial.Point { return s.At }
		}
	}
	for _, b := range r.Diagram.Rects {
		at[b.ID] = func(f float64) spatial.Point { return down(b, f) }
		for _, s := range b.Fields {
			at[s.ID] = func(float64) spatial.Point { return s.At }
		}
	}
	for _, d := range r.Doubts {
		kind := "extra"
		if d.Kind == Missing {
			kind = "missing"
		}
		p := at[d.ID](d.At) // the gate refuses a doubt of an unknown element
		out = append(out, map[string]any{"kind": kind, "id": d.ID, "at": d.At, "x": p.X, "y": p.Y})
	}
	return out
}
