package recoggate

import (
	"strconv"

	"github.com/naki0227/rista/internal/spatial"
)

// The diagram of an untrusted reading (input.go).

func (in *input) point(v any, path string) spatial.Point {
	m := in.object(v, path, "x", "y", "...")
	if m == nil {
		return spatial.Point{}
	}
	return spatial.Point{X: in.number(m["x"], path+".x"), Y: in.number(m["y"], path+".y")}
}

func (in *input) segments(v any, path string, total *int) []spatial.Segment {
	l := in.list(v, path, maxTexts)
	if *total += len(l); *total > maxTexts {
		in.fail(path, "makes more than "+strconv.Itoa(maxTexts)+" segments and fields together")
		return nil
	}
	out := make([]spatial.Segment, 0, len(l))
	for i, e := range l {
		p := index(path, i)
		m := in.object(e, p, "id", "x", "y", "text", "...")
		if m == nil {
			return nil
		}
		out = append(out, spatial.Segment{
			ID:   in.str(m["id"], p+".id", maxID),
			At:   spatial.Point{X: in.number(m["x"], p+".x"), Y: in.number(m["y"], p+".y")},
			Text: in.text(m["text"], p+".text"),
		})
		if in.err != nil {
			return nil
		}
	}
	return out
}

func (in *input) diagram(v any, path string) spatial.Diagram {
	var d spatial.Diagram
	m := in.object(v, path, "circles", "?rects")
	if m == nil {
		return d
	}
	total := 0
	circles := in.list(m["circles"], path+".circles", maxShapes)
	for i, e := range circles {
		p := index(path+".circles", i)
		c := in.object(e, p, "?id", "?label", "center", "radius", "start", "segments", "...")
		if c == nil {
			return d
		}
		sc := spatial.Circle{Center: in.point(c["center"], p+".center"), Radius: in.number(c["radius"], p+".radius"), Start: in.point(c["start"], p+".start")}
		if id, ok := c["id"]; ok {
			sc.ID = in.str(id, p+".id", maxID)
		}
		if label, ok := c["label"]; ok {
			sc.Label = in.text(label, p+".label")
		}
		sc.Segments = in.segments(c["segments"], p+".segments", &total)
		if in.err != nil {
			return d
		}
		d.Circles = append(d.Circles, sc)
	}
	rects, ok := m["rects"]
	if !ok {
		return d
	}
	for i, e := range in.list(rects, path+".rects", maxShapes-len(circles)) {
		p := index(path+".rects", i)
		r := in.object(e, p, "id", "label", "corners", "fields", "...")
		if r == nil {
			return d
		}
		sr := spatial.Rect{ID: in.str(r["id"], p+".id", maxID), Label: in.text(r["label"], p+".label")}
		corners := in.list(r["corners"], p+".corners", len(sr.Corners))
		if len(corners) != len(sr.Corners) {
			in.fail(p+".corners", "must have 4 points")
			return d
		}
		for k, c := range corners {
			sr.Corners[k] = in.point(c, index(p+".corners", k))
		}
		sr.Fields = in.segments(r["fields"], p+".fields", &total)
		if in.err != nil {
			return d
		}
		d.Rects = append(d.Rects, sr)
	}
	return d
}
