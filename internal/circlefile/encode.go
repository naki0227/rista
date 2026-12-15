package circlefile

import (
	"bytes"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/spatial"
)

// Quantize returns f with every coordinate and radius rounded to 0.01 as the page rounds
// (Math.round(v * 100) / 100), the corners and fields of rectangles too. It refuses, naming the circles
// and rectangles, when the geometry of f is not clear, or when rounding would make it refuse or change
// the parent or reading order of a circle, or the parent or order of the fields of a rectangle (決定 3). Texts
// are not changed, so a drawing that keeps its shape keeps its program.
func Quantize(f File) (File, error) {
	before, err := spatial.Structure(f.Diagram)
	if err != nil {
		return File{}, err
	}
	out := f
	out.Diagram.Circles = make([]spatial.Circle, len(f.Diagram.Circles))
	for i, c := range f.Diagram.Circles {
		c.Center, c.Start, c.Radius = round2(c.Center), round2(c.Start), r2(c.Radius)
		c.Segments = append([]spatial.Segment(nil), c.Segments...)
		for k := range c.Segments {
			c.Segments[k].At = round2(c.Segments[k].At)
		}
		out.Diagram.Circles[i] = c
	}
	out.Diagram.Rects = quantizeRects(f.Diagram.Rects)
	after, err := spatial.Structure(out.Diagram)
	if err != nil {
		return File{}, fail("rounding to 0.01 would refuse the drawing (" + err.Error() + "); move that item before saving")
	}
	changed := func(id string) bool {
		return before.Parent[id] != after.Parent[id] || !same(before.Order[id], after.Order[id])
	}
	var circles, rects []string
	for _, c := range f.Diagram.Circles {
		if changed(c.ID) {
			circles = append(circles, c.ID)
		}
	}
	for _, r := range f.Diagram.Rects {
		if changed(r.ID) {
			rects = append(rects, r.ID)
		}
	}
	var what []string
	if len(circles) > 0 {
		what = append(what, "circle "+strings.Join(circles, ", "))
	}
	if len(rects) > 0 {
		what = append(what, "rectangle "+strings.Join(rects, ", "))
	}
	if len(what) > 0 {
		return File{}, fail("rounding to 0.01 would change how " + strings.Join(what, " and ") + " reads; move its items before saving")
	}
	return out, nil
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// r2 rounds to 0.01 as JavaScript's Math.round(v * 100) / 100 does: halves go up, not away from zero.
// The conversion rounds the product to float64 before it is compared: without it, arm64 may fuse the
// product into x-f (FMA) and decide 2.675 the other way (CI, 2026-12-10).
func r2(v float64) float64 {
	x := float64(v * 100)
	f := math.Floor(x)
	if x-f >= 0.5 {
		f++
	}
	return f / 100
}

func round2(p spatial.Point) spatial.Point { return spatial.Point{X: r2(p.X), Y: r2(p.Y)} }

// Encode writes f in the canonical form, the bytes the page writes (JSON.stringify with two spaces): keys
// in a fixed order, numbers rounded to 0.01 in their shortest form, the saved order of circles and
// segments, then the rectangles, if any, in their saved order (rects.go), LF and a final newline. An
// empty label of a circle is left out. It refuses what Decode refuses and what
// Quantize refuses, so what it writes opens again.
func Encode(w io.Writer, f File) error {
	if f.Version != Version {
		return fail("only version " + strconv.Itoa(Version) + " can be written")
	}
	if err := checkPack(f.Pack); err != nil {
		return err
	}
	for _, c := range f.Diagram.Circles {
		if err := checkText(c.Label); err != nil {
			return err
		}
		for _, s := range c.Segments {
			if err := checkText(s.Text); err != nil {
				return err
			}
		}
	}
	if err := checkRectTexts(f.Diagram.Rects); err != nil {
		return err
	}
	q, err := Quantize(f)
	if err != nil {
		return err
	}
	var b bytes.Buffer
	b.WriteString("{\n  \"format\": " + str(Format) + ",\n  \"version\": " + strconv.Itoa(Version) + ",\n  \"pack\": " + str(f.Pack) + ",\n  \"circles\": ")
	if len(q.Diagram.Circles) == 0 {
		b.WriteString("[]")
	} else {
		b.WriteString("[\n")
		for i, c := range q.Diagram.Circles {
			if i > 0 {
				b.WriteString(",\n")
			}
			writeCircle(&b, c)
		}
		b.WriteString("\n  ]")
	}
	writeRects(&b, q.Diagram.Rects)
	b.WriteString("\n}\n")
	if b.Len() > MaxBytes {
		return fail("the file would be larger than " + strconv.Itoa(MaxBytes) + " bytes")
	}
	_, err = w.Write(b.Bytes())
	return err
}

func writeCircle(b *bytes.Buffer, c spatial.Circle) {
	const in = "      "
	b.WriteString("    {\n" + in + "\"id\": " + str(c.ID) + ",\n")
	b.WriteString(in + "\"center\": " + point(c.Center, in) + ",\n")
	b.WriteString(in + "\"radius\": " + num(c.Radius) + ",\n")
	b.WriteString(in + "\"start\": " + point(c.Start, in) + ",\n")
	if c.Label != "" {
		b.WriteString(in + "\"label\": " + str(c.Label) + ",\n")
	}
	b.WriteString(in + "\"segments\": ")
	writeSegments(b, c.Segments, in)
	b.WriteString("\n    }")
}

// writeSegments writes the segments of a circle or the fields of a rectangle, whose keys are indented
// by in.
func writeSegments(b *bytes.Buffer, segs []spatial.Segment, in string) {
	if len(segs) == 0 {
		b.WriteString("[]")
		return
	}
	b.WriteString("[\n")
	for k, s := range segs {
		if k > 0 {
			b.WriteString(",\n")
		}
		sin := in + "    "
		b.WriteString(in + "  {\n" + sin + "\"id\": " + str(s.ID) + ",\n" + sin + "\"x\": " + num(s.At.X) + ",\n" +
			sin + "\"y\": " + num(s.At.Y) + ",\n" + sin + "\"text\": " + str(s.Text) + "\n" + in + "  }")
	}
	b.WriteString("\n" + in + "]")
}

func point(p spatial.Point, in string) string {
	return "{\n" + in + "  \"x\": " + num(p.X) + ",\n" + in + "  \"y\": " + num(p.Y) + "\n" + in + "}"
}

// num writes a number as JavaScript does for the values a file holds (|v| < 1e7, multiples of 0.01):
// the shortest decimal that reads back, and 0 for -0.
func num(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// str writes a string as JSON.stringify does: quotes, backslashes and control characters escaped,
// everything else as it is.
func str(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				h := strconv.FormatInt(int64(r), 16)
				b.WriteString(`\u` + strings.Repeat("0", 4-len(h)) + h)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
