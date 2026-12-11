package circlefile

import (
	"bytes"
	"encoding/json"
	"strconv"

	"github.com/naki0227/rista/internal/spatial"
)

// The rectangles of STRUCTs in a file (試案, 2026-12-11; specification/spatial-grammar.md 「四角形のレコード」):
// the optional top-level key "rects", an array of {id, label, corners: [4 points clockwise from the
// top-left corner], fields: [segments]}, after the circles. A file without rectangles leaves the key out,
// so the files written before rectangles are written the same. Like a circle's, the keys are exact, the
// texts are checked, and the geometry must be clear (spatial.Structure).

// decodeRects reads the value of "rects".
func decodeRects(raw json.RawMessage) ([]spatial.Rect, error) {
	var rects []json.RawMessage
	if err := value(raw, &rects, "rects must be an array"); err != nil || rects == nil {
		return nil, fail("rects must be an array")
	}
	out := make([]spatial.Rect, 0, len(rects))
	for i, raw := range rects {
		r, err := decodeRect(raw, i+1)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, nil
}

func decodeRect(raw json.RawMessage, n int) (spatial.Rect, error) {
	var r spatial.Rect
	m, err := object(raw, "rect", "rect "+strconv.Itoa(n))
	if err != nil {
		return r, err
	}
	if err := value(m["id"], &r.ID, "rect "+strconv.Itoa(n)+": the id must be a string"); err != nil {
		return r, err
	}
	where := "rect " + r.ID
	if err := value(m["label"], &r.Label, where+": the label must be a string"); err != nil {
		return r, err
	}
	if err := checkText(r.Label); err != nil {
		return r, err
	}
	var corners []json.RawMessage
	if err := value(m["corners"], &corners, where+": corners must be an array of 4 points"); err != nil || len(corners) != 4 {
		return r, fail(where + ": corners must be an array of 4 points")
	}
	for k, raw := range corners {
		if r.Corners[k], err = decodePoint(raw, where+": corner "+strconv.Itoa(k+1)); err != nil {
			return r, err
		}
	}
	var fields []json.RawMessage
	if err := value(m["fields"], &fields, where+": fields must be an array"); err != nil || fields == nil {
		return r, fail(where + ": fields must be an array")
	}
	r.Fields, err = decodeSegments(fields, where+": field ")
	return r, err
}

// quantizeRects rounds the corners and field anchors as Quantize rounds the circles.
func quantizeRects(rs []spatial.Rect) []spatial.Rect {
	if rs == nil {
		return nil
	}
	out := make([]spatial.Rect, len(rs))
	for i, r := range rs {
		for k := range r.Corners {
			r.Corners[k] = round2(r.Corners[k])
		}
		r.Fields = append([]spatial.Segment(nil), r.Fields...)
		for k := range r.Fields {
			r.Fields[k].At = round2(r.Fields[k].At)
		}
		out[i] = r
	}
	return out
}

// checkRectTexts refuses what Decode refuses in the texts of the rectangles.
func checkRectTexts(rs []spatial.Rect) error {
	for _, r := range rs {
		if err := checkText(r.Label); err != nil {
			return err
		}
		for _, s := range r.Fields {
			if err := checkText(s.Text); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeRects writes ",\n  \"rects\": [...]" as JSON.stringify does, or nothing when there is no rectangle.
func writeRects(b *bytes.Buffer, rs []spatial.Rect) {
	if len(rs) == 0 {
		return
	}
	const in = "      "
	b.WriteString(",\n  \"rects\": [\n")
	for i, r := range rs {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString("    {\n" + in + "\"id\": " + str(r.ID) + ",\n" + in + "\"label\": " + str(r.Label) + ",\n" + in + "\"corners\": [\n")
		for k, p := range r.Corners {
			if k > 0 {
				b.WriteString(",\n")
			}
			b.WriteString(in + "  " + point(p, in+"  "))
		}
		b.WriteString("\n" + in + "],\n" + in + "\"fields\": ")
		writeSegments(b, r.Fields, in)
		b.WriteString("\n    }")
	}
	b.WriteString("\n  ]")
}
