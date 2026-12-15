package circlefile

import (
	"bytes"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
)

// turn rotates every point of d (corners and fields of rectangles too) by deg degrees about the origin, scales by s and moves by (dx, dy).
func turn(d spatial.Diagram, deg, s, dx, dy float64) spatial.Diagram {
	a := deg * math.Pi / 180
	m := func(p spatial.Point) spatial.Point {
		return spatial.Point{X: s*(p.X*math.Cos(a)-p.Y*math.Sin(a)) + dx, Y: s*(p.X*math.Sin(a)+p.Y*math.Cos(a)) + dy}
	}
	segs := func(ss []spatial.Segment) []spatial.Segment {
		ss = append([]spatial.Segment(nil), ss...)
		for k := range ss {
			ss[k].At = m(ss[k].At)
		}
		return ss
	}
	var out spatial.Diagram
	for _, c := range d.Circles {
		c.Center, c.Start, c.Radius, c.Segments = m(c.Center), m(c.Start), c.Radius*s, segs(c.Segments)
		out.Circles = append(out.Circles, c)
	}
	for _, r := range d.Rects {
		for k := range r.Corners {
			r.Corners[k] = m(r.Corners[k])
		}
		r.Fields = segs(r.Fields)
		out.Rects = append(out.Rects, r)
	}
	return out
}

// rect is a STRUCT rectangle inside the circle one, at 270° from its start marker.
const rect = `{"id": "r1", "label": "STRUCT P", "corners": [{"x": -55, "y": -12}, {"x": -25, "y": -12}, {"x": -25, "y": 12}, {"x": -55, "y": 12}],` +
	` "fields": [{"id": "f1", "x": -53, "y": -4, "text": "a Int"}, {"id": "f2", "x": -53, "y": 4, "text": "b Bool"}]}`

func rectFile(r string) string { return fileOf(`, "rects": [` + r + `]`) }

// canonicalRect is rectFile(rect) as the page writes it (JSON.stringify with two spaces).
const canonicalRect = `{
  "format": "rista-circle",
  "version": 0,
  "pack": "latin",
  "circles": [
    {
      "id": "c1",
      "center": {
        "x": 0,
        "y": 0
      },
      "radius": 100,
      "start": {
        "x": 0,
        "y": -100
      },
      "segments": [
        {
          "id": "s1",
          "x": 100,
          "y": 0,
          "text": "print(1)"
        }
      ]
    }
  ],
  "rects": [
    {
      "id": "r1",
      "label": "STRUCT P",
      "corners": [
        {
          "x": -55,
          "y": -12
        },
        {
          "x": -25,
          "y": -12
        },
        {
          "x": -25,
          "y": 12
        },
        {
          "x": -55,
          "y": 12
        }
      ],
      "fields": [
        {
          "id": "f1",
          "x": -53,
          "y": -4,
          "text": "a Int"
        },
        {
          "id": "f2",
          "x": -53,
          "y": 4,
          "text": "b Bool"
        }
      ]
    }
  ]
}
`

// A file keeps its rectangles: they open to the STRUCT of the program, save in the canonical form, and
// open again to the same bytes, also turned and scaled.
func TestRectsRoundTrip(t *testing.T) {
	f, err := Decode(strings.NewReader(rectFile(rect)))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Diagram.Rects) != 1 || len(f.Diagram.Rects[0].Fields) != 2 || f.Diagram.Rects[0].Corners[2] != (spatial.Point{X: -25, Y: 12}) {
		t.Fatalf("rects: %+v", f.Diagram.Rects)
	}
	if got, want := program(t, f), "print(1)᛬\nSTRUCT P {\n    a Int᛬\n    b Bool᛬\n}\n"; got != want {
		t.Errorf("program:\n%s\nwant:\n%s", got, want)
	}
	b := encode(t, f)
	if string(b) != canonicalRect {
		t.Errorf("Encode:\n%s", b)
	}
	g, err := Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encode(t, g), b) {
		t.Error("saving again changed the bytes")
	}
	for _, tr := range [][4]float64{{90, 1, 0, 0}, {137, 0.7, 12.345, -6}, {-23, 3.3, 1000, 1000}} {
		h := f
		h.Diagram = turn(f.Diagram, tr[0], tr[1], tr[2], tr[3])
		var b bytes.Buffer
		if err := Encode(&b, h); err != nil {
			t.Fatalf("%v: %v", tr, err)
		}
		k, err := Decode(&b)
		if err != nil {
			t.Fatalf("%v: %v", tr, err)
		}
		if got := program(t, k); got != program(t, f) {
			t.Errorf("%v: program changed:\n%s", tr, got)
		}
	}
}

// A file without rectangles is read and written as before: no key "rects", and an empty list is left out.
func TestNoRects(t *testing.T) {
	for _, src := range []string{fileOf(""), fileOf(`, "rects": []`)} {
		f, err := Decode(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		if len(f.Diagram.Rects) != 0 {
			t.Errorf("rects: %+v", f.Diagram.Rects)
		}
		if b := encode(t, f); bytes.Contains(b, []byte("rects")) {
			t.Errorf("%s:\n%s", src, b)
		}
	}
}

func TestDecodeRefusesRects(t *testing.T) {
	r := func(old, new string) string { return rectFile(strings.Replace(rect, old, new, 1)) }
	for _, c := range []struct{ src, want string }{
		{fileOf(`, "rects": {}`), "rects must be an array"},
		{fileOf(`, "rects": null`), "rects must be an array"},
		{rectFile(`1`), "rect 1: must be an object"},
		{r(`"label"`, `"colour": "red", "label"`), `rect 1: unknown key "colour"`},
		{r(`"label": "STRUCT P", `, ``), `rect 1: missing key "label"`},
		{r(`"id": "r1"`, `"id": 1`), "rect 1: the id must be a string"},
		{r(`"STRUCT P"`, `null`), "rect r1: the label must be a string"},
		{r(`"STRUCT P"`, `"STRUCT \u202eP"`), "the text may not hold U+202E"},
		{r(`{"x": -55, "y": 12}]`, `{"x": -55, "y": 12}, {"x": 0, "y": 0}]`), "rect r1: corners must be an array of 4 points"},
		{r(`"corners": [{"x": -55, "y": -12}, {"x": -25, "y": -12}, {"x": -25, "y": 12}, {"x": -55, "y": 12}]`, `"corners": 5`), "rect r1: corners must be an array of 4 points"},
		{r(`{"x": -25, "y": 12}`, `{"x": -25}`), `rect r1: corner 3: missing key "y"`},
		{r(`{"x": -25, "y": 12}`, `{"x": -25, "y": "12"}`), "rect r1: corner 3: y must be a number"},
		{rectFile(`{"id": "r1", "label": "", "corners": [{"x": -55, "y": -12}, {"x": -25, "y": -12}, {"x": -25, "y": 12}, {"x": -55, "y": 12}], "fields": "a Int"}`), "rect r1: fields must be an array"},
		{r(`"text": "b Bool"`, `"text": 2`), "rect r1: field 2: the text must be a string"},
		{r(`"text": "b Bool"`, `"text": "b\u0007"`), "the text may not hold U+0007"},
		{r(`"text": "b Bool"`, `"text": "b Bool", "w": 1`), `rect r1: field 2: unknown key "w"`},
		// The geometry (spatial.Structure).
		{r(`"id": "r1"`, `"id": "c1"`), "circle c1: duplicate segment, circle or rectangle ID"},
		{r(`"id": "f2"`, `"id": "s1"`), "segment s1: duplicate segment or circle ID"},
		{r(`{"x": -25, "y": 12}`, `{"x": -15, "y": 12}`), "circle r1: is not a rectangle: a corner is not close to a right angle"},
		{r(`"x": -53, "y": 4`, `"x": -53, "y": 40`), "segment f2: anchor is not inside rectangle r1"},
		{r(`"x": -53, "y": 4`, `"x": -53, "y": -3`), "segment f2: is too close to the line of f1, so the order of the fields is ambiguous"},
		{r(`"x": -25, "y": 12}`, `"x": -25, "y": 1e7}`), "circle r1: coordinates must be finite and smaller than 1e7 in size"},
		{`{"format": "rista-circle", "version": 0, "pack": "latin", "circles": [], "rects": [` + rect + `]}`,
			"circle r1: the outermost shape must be a circle; draw the rectangle of a STRUCT inside it"},
	} {
		_, err := Decode(strings.NewReader(c.src))
		if err == nil || err.Error() != c.want {
			t.Errorf("Decode(…%.80q) = %v, want %q", c.src[min(len(c.src), 220):], err, c.want)
		}
	}
	// A draft: an empty rectangle without a label is a file.
	if _, err := Decode(strings.NewReader(rectFile(`{"id": "r1", "label": "", "corners": [{"x": -55, "y": -12}, {"x": -25, "y": -12}, {"x": -25, "y": 12}, {"x": -55, "y": 12}], "fields": []}`))); err != nil {
		t.Errorf("an empty rectangle: %v", err)
	}
}

func TestEncodeRefusesRects(t *testing.T) {
	f, err := Decode(strings.NewReader(rectFile(rect)))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		change func(*spatial.Rect)
		want   string
	}{
		{func(r *spatial.Rect) { r.Label = "STRUCT\tP" }, "the text may not hold U+0009"},
		{func(r *spatial.Rect) { r.Fields[0].Text = "a\u2066" }, "the text may not hold U+2066"},
		{func(r *spatial.Rect) { r.Corners[1], r.Corners[3] = r.Corners[3], r.Corners[1] }, "circle r1: corners must go clockwise"},
	} {
		g := f
		g.Diagram.Rects = []spatial.Rect{f.Diagram.Rects[0]}
		g.Diagram.Rects[0].Fields = append([]spatial.Segment(nil), f.Diagram.Rects[0].Fields...)
		c.change(&g.Diagram.Rects[0])
		if err := Encode(&bytes.Buffer{}, g); err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("Encode = %v, want %q", err, c.want)
		}
	}
}

// Rounding to 0.01 that would bring two fields of a small rectangle too close is refused, naming them;
// everything that saves opens to the same shape (決定 3).
func TestQuantizeRects(t *testing.T) {
	refused, saved := 0, 0
	for k := 0; k < 100; k++ {
		y := 0.4705 + float64(k)*0.0001 // f2 rounds to 0.47 or 0.48, f1 to 0.45; the even spacing is 0.1, the gap 0.025
		f := File{Pack: "latin", Diagram: spatial.Diagram{
			Circles: []spatial.Circle{{ID: "c1", Radius: 1, Start: spatial.Point{Y: -1},
				Segments: []spatial.Segment{{ID: "s1", At: spatial.Point{X: 1}, Text: "print(1)"}}}},
			Rects: []spatial.Rect{{ID: "r1", Label: "STRUCT P",
				Corners: [4]spatial.Point{{X: -0.1, Y: 0.4}, {X: 0.1, Y: 0.4}, {X: 0.1, Y: 0.6}, {X: -0.1, Y: 0.6}},
				Fields:  []spatial.Segment{{ID: "f1", At: spatial.Point{X: -0.08, Y: 0.4451}, Text: "a Int"}, {ID: "f2", At: spatial.Point{X: -0.08, Y: y}, Text: "b Int"}}}},
		}}
		if _, err := spatial.Structure(f.Diagram); err != nil {
			continue // too close already
		}
		var b bytes.Buffer
		if err := Encode(&b, f); err != nil {
			if !strings.HasPrefix(err.Error(), "rounding to 0.01 would refuse the drawing (segment f2: is too close to the line of f1") {
				t.Fatalf("y=%s: %v", strconv.FormatFloat(y, 'f', -1, 64), err)
			}
			refused++
			continue
		}
		g, err := Decode(&b)
		if err != nil {
			t.Fatalf("saved but does not open: %v", err)
		}
		before, _ := spatial.Structure(f.Diagram)
		after, _ := spatial.Structure(g.Diagram)
		if !same(before.Order["r1"], after.Order["r1"]) || !same(before.Order["c1"], after.Order["c1"]) {
			t.Errorf("y=%v: the shape changed", y)
		}
		saved++
	}
	// scripts/check-editor-file.mjs makes the same drawings and counts the same (rectRefused, rectSaved).
	if refused != 45 || saved != 55 {
		t.Errorf("refused %d, saved %d, want 45 and 55 as the page", refused, saved)
	}
}
