//go:build js && wasm

package main

import (
	"errors"
	"syscall/js"

	"github.com/naki0227/rista/internal/spatial"
)

// diagramFromJS reads either one circle or {circles: [circle, ...]}, where
// a circle is {id, center: {x, y}, radius, start: {x, y},
// segments: [{id, x, y, text}]} (id is optional for a single circle). It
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
	return d, nil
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
	segs := v.Get("segments")
	if !js.Global().Get("Array").Call("isArray", segs).Bool() {
		return c, errors.New("circle: segments must be an array")
	}
	if segs.Length() > maxSegments {
		return c, errors.New("circle: too many segments")
	}
	for i := 0; i < segs.Length(); i++ {
		s := segs.Index(i)
		if s.Type() != js.TypeObject {
			return c, errors.New("circle: each segment must be an object")
		}
		id, text := s.Get("id"), s.Get("text")
		if id.Type() != js.TypeString || text.Type() != js.TypeString {
			return c, errors.New("circle: segment id and text must be strings")
		}
		at, err := pointFromJS(s, "segment "+id.String())
		if err != nil {
			return c, err
		}
		c.Segments = append(c.Segments, spatial.Segment{ID: id.String(), At: at, Text: text.String()})
	}
	return c, nil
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

// treeToJS converts a circle tree to {label, items: [{text} | {circle}]}.
func treeToJS(t *spatial.Tree) map[string]any {
	items := make([]any, len(t.Items))
	for i, it := range t.Items {
		if it.Child != nil {
			items[i] = map[string]any{"circle": treeToJS(it.Child)}
		} else {
			items[i] = map[string]any{"text": it.Text}
		}
	}
	return map[string]any{"label": t.Label, "items": items}
}
