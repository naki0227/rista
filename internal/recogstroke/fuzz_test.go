package recogstroke

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
)

// strokesOf decodes strokes: pairs of int16 coordinates, where x = 32767 is
// a new stroke and x = -32768 a NaN.
func strokesOf(b []byte) []Stroke {
	out := []Stroke{{}}
	for ; len(b) >= 4; b = b[4:] {
		x, y := int16(binary.LittleEndian.Uint16(b)), int16(binary.LittleEndian.Uint16(b[2:]))
		last := &out[len(out)-1]
		switch x {
		case math.MaxInt16:
			out = append(out, Stroke{})
		case math.MinInt16:
			*last = append(*last, Point{X: math.NaN(), Y: float64(y)})
		default:
			*last = append(*last, Point{X: float64(x) / 16, Y: float64(y) / 16})
		}
	}
	return out
}

func bytesOf(in []Stroke) []byte {
	var b []byte
	put := func(x, y int16) {
		b = binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(b, uint16(x)), uint16(y))
	}
	for i, s := range in {
		if i > 0 {
			put(math.MaxInt16, 0)
		}
		for _, p := range s {
			put(int16(p.X*16), int16(p.Y*16))
		}
	}
	return b
}

// FuzzRecognize: no panic; every stroke in exactly one place; every number
// finite except the start of a circle that has an issue; and a reading that
// was filled in is one that the gate understands: it refuses only what does
// not lower, never a doubt or the uncertainty.
func FuzzRecognize(f *testing.F) {
	f.Add(bytesOf(nested()))
	f.Add(bytesOf(rich()))
	f.Add(bytesOf(picture()))
	f.Add(bytesOf(join([]Stroke{ringStroke(0, 0, 100), ringStroke(9, 0, 80)}, start(0, 0, 100), word(0, 0, 100, 60, 4, 4), letters(200, 90, 10, 5, 3))))
	f.Add(bytesOf([]Stroke{{{X: 1, Y: 2}}}))
	f.Add(bytesOf(join([]Stroke{arcStroke(0, 0, 100, 90, 0, 170), arcStroke(0, 0, 100, 90, 180, 350)}, start(0, 0, 90))))
	f.Add([]byte{0, 0x80, 0, 0})
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 40000 {
			return
		}
		in := strokesOf(b)
		res, err := Recognize(in)
		var e *Error
		if err != nil && !errors.As(err, &e) {
			t.Fatalf("%T", err)
		}
		if e != nil && e.Kind != NoCircle {
			return
		}
		everyStrokeOnce(t, in, res)
		if e != nil {
			return
		}
		noStart := map[string]bool{}
		for _, i := range res.Issues {
			noStart[i.ID] = noStart[i.ID] || i.Kind == NoStart || i.Kind == ManyStarts || i.Kind == DoubtfulStart && !started(res, i.ID)
		}
		texts := map[string]string{}
		for _, c := range res.Reading.Diagram.Circles {
			ok := !math.IsNaN(c.Center.X+c.Center.Y+c.Radius) && !math.IsInf(c.Center.X+c.Center.Y+c.Radius, 0) && c.Radius > 0
			if !ok || math.IsNaN(c.Start.X) != noStart[c.ID] {
				t.Fatalf("%+v %+v", c, res.Issues)
			}
			for _, s := range c.Segments {
				if math.IsNaN(s.At.X + s.At.Y) {
					t.Fatalf("%+v", s)
				}
				texts[s.ID] = "print(1)"
			}
		}
		for _, s := range res.Centres {
			texts[s.ID] = "FUNC f()"
		}
		r, err := res.Fill(texts)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Diagram.Circles) > 5 {
			return // the gate is slow on large readings
		}
		v := recoggate.Gate(r, lexicon.Latin())
		_, lerr := recoggate.LowerProgram(r.Diagram, lexicon.Latin())
		if (v.Kind == recoggate.Reject) != (lerr != nil) {
			t.Fatalf("%+v, lowering %v, %+v", v, lerr, r.Doubts)
		}
		if len(r.Doubts) > 0 && v.Kind == recoggate.Accept {
			t.Fatalf("accepted with doubts: %+v", r.Doubts)
		}
	})
}

func started(res Result, id string) bool {
	for _, s := range res.Starts {
		if s.ID == id {
			return true
		}
	}
	return false
}
