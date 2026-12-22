package recogstroke

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestBadInput(t *testing.T) {
	ring := ringStroke(0, 0, 1)
	many := make([]Stroke, MaxStrokes+1)
	for i := range many {
		many[i] = Stroke{{}}
	}
	for name, c := range map[string]struct {
		in     []Stroke
		kind   ErrorKind
		stroke int
	}{
		"nil":             {nil, Empty, -1},
		"empty stroke":    {[]Stroke{ring, {}}, Empty, 1},
		"one point":       {[]Stroke{{{X: 3, Y: 4}}}, NoCircle, -1},
		"same points":     {[]Stroke{{{X: 3, Y: 4}, {X: 3, Y: 4}}, {{X: 3, Y: 4}}}, NoCircle, -1},
		"line":            {[]Stroke{lineStroke(0, 0, 1, 1)}, NoCircle, -1},
		"denormal":        {[]Stroke{lineStroke(0, 0, 5e-324, 0)}, NoCircle, -1},
		"NaN":             {[]Stroke{ring, {{X: math.NaN()}}}, BadNumber, 1},
		"Inf":             {[]Stroke{{{Y: math.Inf(-1)}}}, BadNumber, 0},
		"NaN time":        {[]Stroke{{{T: math.NaN()}}}, BadNumber, 0},
		"huge":            {[]Stroke{{{X: 1e300}}}, BadNumber, 0},
		"too many":        {many, TooLarge, -1},
		"too many points": {[]Stroke{ring, make(Stroke, MaxPoints)}, TooLarge, 1},
	} {
		res, err := Recognize(c.in)
		var e *Error
		if !errors.As(err, &e) || e.Kind != c.kind || e.Stroke != c.stroke || e.Error() == "" {
			t.Errorf("%s: %v", name, err)
		}
		if c.kind == NoCircle {
			everyStrokeOnce(t, c.in, res)
		} else if !reflect.DeepEqual(res, Result{}) {
			t.Errorf("%s: %+v", name, res)
		}
	}
	// The largest coordinates still work.
	big := nested()
	for _, s := range big {
		for i := range s {
			s[i].X, s[i].Y = s[i].X*MaxCoord/200, s[i].Y*MaxCoord/200
		}
	}
	if res := mustRead(t, big); len(res.Rings) != 2 {
		t.Errorf("largest coordinates: %+v", res.Rings)
	}
}

// TestHostile: full inputs made to be slow end soon, read or refused.
func TestHostile(t *testing.T) {
	inputs := map[string][]Stroke{}
	for i := 0; i < MaxStrokes; i++ {
		f := float64(i)
		a := f * math.Pi / MaxStrokes
		inputs["star"] = append(inputs["star"], lineStroke(-math.Cos(a), -math.Sin(a), math.Cos(a), math.Sin(a)))
		inputs["arcs"] = append(inputs["arcs"], arcStroke(0, 0, 1+f*1e-6, 1, 0, 100))
		inputs["concentric"] = append(inputs["concentric"], arcStroke(0, 0, 1+f, 1+f, 0, 360)[:20])
		if i%2 == 0 {
			inputs["rings and lines"] = append(inputs["rings and lines"], ringStroke(0, 0, 1+f*1e-4)[:24*3+4])
		} else {
			inputs["rings and lines"] = append(inputs["rings and lines"], lineStroke(-math.Cos(a)*0.1, 1-math.Sin(a)*0.1, math.Cos(a)*0.1, 1+math.Sin(a)*0.1))
		}
		inputs["dots"] = append(inputs["dots"], Stroke{{X: f, Y: math.Mod(f*f, 997)}})
	}
	for name, in := range inputs {
		n := 0
		for i := range in {
			n += len(in[i])
		}
		for i := 0; n > MaxPoints; i++ {
			n -= len(in[i]) - len(in[i])/8 - 1
			in[i] = append(in[i][:len(in[i])/8:len(in[i])/8], in[i][len(in[i])-1])
		}
		begin := time.Now()
		res, err := Recognize(in)
		took := time.Since(begin)
		t.Logf("%s: %d points, %d circles, %v, %v", name, n, len(res.Rings), err, took.Round(time.Millisecond))
		if err == nil {
			everyStrokeOnce(t, in, res)
		}
		if took > 20*time.Second { // generous: the race detector and other jobs
			t.Errorf("%s took %v", name, took)
		}
	}
}
