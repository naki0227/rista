//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"

	"github.com/naki0227/rista/internal/spatial"
)

// diagramFromJS reads either one circle or {circles: [circle, ...],
// rects: [rect, ...]}, where a circle is {id, center: {x, y}, radius,
// start: {x, y}, segments: [{id, x, y, text}]} (id is optional for a single
// circle) and a STRUCT rectangle is {id, label, corners: [{x, y} × 4],
// fields: [{id, x, y, text}]} (rects is optional). It
// avoids encoding/json, which keeps the TinyGo build small (ADR 0003);
// JavaScript parses any JSON text.
func diagramFromJS(v js.Value) (spatial.Diagram, error) {
	var d spatial.Diagram
	if v.Type() != js.TypeObject {
		return d, errors.New("circle: expected an object")
	}
	circles := v.Get("circles")
	if circles.Type() == js.TypeUndefined {
		c, err := circleFromJS(v)
		d.Circles = []spatial.Circle{c}
		return d, err
	}
	if !js.Global().Get("Array").Call("isArray", circles).Bool() {
		return d, errors.New("circle: circles must be an array")
	}
	const maxCircles = 1000
	if circles.Length() > maxCircles {
		return d, errors.New("circle: too many circles")
	}
	segments := 0
	for i := 0; i < circles.Length(); i++ {
		c, err := circleFromJS(circles.Index(i))
		if err != nil {
			return d, err
		}
		if segments += len(c.Segments); segments > maxSegments {
			return d, errors.New("circle: too many segments")
		}
		d.Circles = append(d.Circles, c)
	}
	rects := v.Get("rects")
	if rects.Type() == js.TypeUndefined {
		return d, nil
	}
	if !js.Global().Get("Array").Call("isArray", rects).Bool() {
		return d, errors.New("circle: rects must be an array")
	}
	if circles.Length()+rects.Length() > maxCircles {
		return d, errors.New("circle: too many circles and rectangles")
	}
	for i := 0; i < rects.Length(); i++ {
		r, err := rectFromJS(rects.Index(i))
		if err != nil {
			return d, err
		}
		if segments += len(r.Fields); segments > maxSegments {
			return d, errors.New("circle: too many segments")
		}
		d.Rects = append(d.Rects, r)
	}
	return d, nil
}

func rectFromJS(v js.Value) (spatial.Rect, error) {
	var r spatial.Rect
	if v.Type() != js.TypeObject {
		return r, errors.New("rect: expected an object")
	}
	id, label := v.Get("id"), v.Get("label")
	if id.Type() != js.TypeString || label.Type() != js.TypeString {
		return r, errors.New("rect: id and label must be strings")
	}
	r.ID, r.Label = id.String(), label.String()
	corners := v.Get("corners")
	if !js.Global().Get("Array").Call("isArray", corners).Bool() || corners.Length() != 4 {
		return r, errors.New("rect " + r.ID + ": corners must be an array of 4 points")
	}
	for i := range r.Corners {
		p, err := pointFromJS(corners.Index(i), "rect "+r.ID+" corner")
		if err != nil {
			return r, err
		}
		r.Corners[i] = p
	}
	var err error
	r.Fields, err = segmentsFromJS(v.Get("fields"), "rect "+r.ID+": fields")
	return r, err
}

const maxSegments = 1000

func circleFromJS(v js.Value) (spatial.Circle, error) {
	var c spatial.Circle
	if v.Type() != js.TypeObject {
		return c, errors.New("circle: expected an object")
	}
	if id := v.Get("id"); id.Type() == js.TypeString {
		c.ID = id.String()
	} else if id.Type() != js.TypeUndefined {
		return c, errors.New("circle: id must be a string")
	}
	if label := v.Get("label"); label.Type() == js.TypeString {
		c.Label = label.String()
	} else if label.Type() != js.TypeUndefined {
		return c, errors.New("circle: label must be a string")
	}
	var err error
	if c.Center, err = pointFromJS(v.Get("center"), "center"); err != nil {
		return c, err
	}
	if c.Start, err = pointFromJS(v.Get("start"), "start"); err != nil {
		return c, err
	}
	if c.Radius, err = number(v.Get("radius"), "radius"); err != nil {
		return c, err
	}
	c.Segments, err = segmentsFromJS(v.Get("segments"), "circle: segments")
	return c, err
}

// segmentsFromJS reads [{id, x, y, text}, ...]; what names the list in errors.
func segmentsFromJS(segs js.Value, what string) ([]spatial.Segment, error) {
	if !js.Global().Get("Array").Call("isArray", segs).Bool() {
		return nil, errors.New(what + " must be an array")
	}
	if segs.Length() > maxSegments {
		return nil, errors.New(what + ": too many")
	}
	out := make([]spatial.Segment, 0, segs.Length())
	for i := 0; i < segs.Length(); i++ {
		s := segs.Index(i)
		if s.Type() != js.TypeObject {
			return nil, errors.New(what + ": each must be an object")
		}
		id, text := s.Get("id"), s.Get("text")
		if id.Type() != js.TypeString || text.Type() != js.TypeString {
			return nil, errors.New(what + ": id and text must be strings")
		}
		at, err := pointFromJS(s, "segment "+id.String())
		if err != nil {
			return nil, err
		}
		out = append(out, spatial.Segment{ID: id.String(), At: at, Text: text.String()})
	}
	return out, nil
}

func pointFromJS(v js.Value, what string) (spatial.Point, error) {
	if v.Type() != js.TypeObject {
		return spatial.Point{}, errors.New("circle: " + what + " must have x and y")
	}
	x, err := number(v.Get("x"), what+".x")
	if err != nil {
		return spatial.Point{}, err
	}
	y, err := number(v.Get("y"), what+".y")
	return spatial.Point{X: x, Y: y}, err
}

func number(v js.Value, what string) (float64, error) {
	if v.Type() != js.TypeNumber {
		return 0, errors.New("circle: " + what + " must be a number")
	}
	return v.Float(), nil
}

// treeToJS converts a circle tree to {label, items: [{text} | {circle} |
// {struct: {label, fields}}]}.
func treeToJS(t *spatial.Tree) map[string]any {
	items := make([]any, len(t.Items))
	for i, it := range t.Items {
		if it.Child != nil {
			items[i] = map[string]any{"circle": treeToJS(it.Child)}
		} else if it.Struct != nil {
			fields := make([]any, len(it.Struct.Fields))
			for k, f := range it.Struct.Fields {
				fields[k] = f
			}
			items[i] = map[string]any{"struct": map[string]any{"label": it.Struct.Label, "fields": fields}}
		} else {
			items[i] = map[string]any{"text": it.Text}
		}
	}
	return map[string]any{"label": t.Label, "items": items}
}
