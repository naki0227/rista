package recogeval

import (
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

// TestDoubtPlaces: the place that the simulated recognizer reports is where
// the missed boundary was, and stays when the drawing turns, grows or moves.
func TestDoubtPlaces(t *testing.T) {
	o := spatial.Point{X: 5, Y: -3}
	for _, turned := range []float64{0, 77, 200} {
		c := spatial.Circle{Center: o, Radius: 40, Start: at(o, 40, turned)}
		for _, deg := range []float64{0, 4, 90, 180, 270, 359} {
			if got := recoggate.TurnOf(c, at(o, 40, turned+deg)); math.Abs(got-deg/360) > 1e-9 && math.Abs(got-deg/360) < 1-1e-9 || got < 0 || got >= 1 {
				t.Errorf("turned %v: %v° is at %v", turned, deg, got)
			}
		}
	}
	// A rectangle on its side: its top runs down the screen.
	r := spatial.Rect{Corners: [4]spatial.Point{{X: 100, Y: 0}, {X: 100, Y: 50}, {X: 0, Y: 50}, {X: 0, Y: 0}}}
	for _, c := range []struct {
		p    spatial.Point
		want float64
	}{{spatial.Point{X: 75, Y: 9}, 0.25}, {spatial.Point{X: 104, Y: 9}, 0}, {spatial.Point{X: -4, Y: 9}, math.Nextafter(1, 0)}} {
		if got := recoggate.DownOf(r, c.p); got != c.want {
			t.Errorf("%v is at %v, want %v", c.p, got, c.want)
		}
	}
}

// TestApplyDoubtPlaces: at rate 1 the doubts are exactly the boundaries that
// the reading lacks, each at its own circle or rectangle and at the place
// where this test drew it, and exactly the boundaries that it has.
func TestApplyDoubtPlaces(t *testing.T) {
	want := map[string]Doubt{} // the doubt when the boundary is missed
	circle := func(id string, o spatial.Point, r, turned float64, degs ...float64) spatial.Circle {
		c := spatial.Circle{ID: id, Center: o, Radius: r, Start: at(o, r, turned)}
		for i, deg := range degs {
			s := spatial.Segment{ID: id + "-" + strconv.Itoa(i+1), At: at(o, r, turned+deg), Text: "print(1)"}
			c.Segments = append(c.Segments, s)
			want[s.ID] = Doubt{Kind: Missing, ID: id, At: deg / 360}
		}
		return c
	}
	d := spatial.Diagram{Circles: []spatial.Circle{
		circle("a", spatial.Point{}, 100, 0, 36, 126, 288),
		circle("b", spatial.Point{X: 30, Y: 20}, 25, 200, 72, 252),
	}}
	// A rectangle on its side: its top is the side x = 400, 80 down to x = 320.
	box := spatial.Rect{ID: "r", Corners: [4]spatial.Point{{X: 400, Y: 0}, {X: 400, Y: 50}, {X: 320, Y: 50}, {X: 320, Y: 0}}}
	for i, down := range []float64{0.25, 0.75} {
		f := spatial.Segment{ID: "r-" + strconv.Itoa(i+1), At: spatial.Point{X: 400 - 80*down, Y: 6}, Text: "x Int"}
		box.Fields = append(box.Fields, f)
		want[f.ID] = Doubt{Kind: Missing, ID: "r", At: down}
	}
	d.Rects = []spatial.Rect{box}

	missed := map[string]bool{}
	for seed := int64(0); seed < 100; seed++ {
		r := Apply(d, Noise{Seed: seed, DropRate: 0.4, DoubtRate: 1, FalseDoubtRate: 1, Reported: 1})
		read := map[string]bool{}
		for _, c := range r.Diagram.Circles {
			for _, s := range c.Segments {
				read[s.ID] = true
			}
		}
		for _, f := range r.Diagram.Rects[0].Fields {
			read[f.ID] = true
		}
		left := append([]Doubt(nil), r.Doubts...)
		for id, w := range want {
			if read[id] {
				w = Doubt{Kind: Extra, ID: id}
			} else {
				missed[id] = true
			}
			found := false
			for i, x := range left {
				if x.Kind == w.Kind && x.ID == w.ID && math.Abs(x.At-w.At) < 1e-9 {
					left, found = append(left[:i], left[i+1:]...), true
					break
				}
			}
			if !found {
				t.Fatalf("seed %d: no doubt %+v for %s in %+v", seed, w, id, r.Doubts)
			}
		}
		if len(left) > 0 {
			t.Fatalf("seed %d: doubts of nothing: %+v", seed, left)
		}
	}
	if len(missed) != len(want) {
		t.Errorf("only %v were ever missed", missed)
	}
}

// TestDoubter: the doubts come in one order whatever the order they were
// raised in, and two boundaries missed at one place are one doubt.
func TestDoubter(t *testing.T) {
	d := newDoubter(Noise{DoubtRate: 1, FalseDoubtRate: 1})
	d.kept("b")
	d.dropped("b", 0.5)
	d.dropped("b", 0)
	d.dropped("b", 0.5)
	d.dropped("a", 0.75)
	want := []Doubt{{Kind: Missing, ID: "a", At: 0.75}, {Kind: Missing, ID: "b", At: 0}, {Kind: Missing, ID: "b", At: 0.5}, {Kind: Extra, ID: "b", At: 0}}
	if got := d.doubts(); !reflect.DeepEqual(got, want) {
		t.Errorf("%+v, want %+v", got, want)
	}
}

// TestDoubtsAreIndependent: the table of the doubts assumes that whether a
// missed boundary is doubted does not depend on the other noise. So the
// doubts have random numbers of their own, and the share that is doubted is
// the rate.
func TestDoubtsAreIndependent(t *testing.T) {
	d, _ := structDiagram(t)
	const rate = 0.25
	missed, doubted := 0, 0
	for seed := int64(0); seed < 3000; seed++ {
		n := Noise{Seed: seed, DropRate: 0.3, DoubtRate: 1}
		if noise, doubts := newRand(seed), newDoubter(n); noise.Float64() == doubts.draw() {
			t.Fatalf("seed %d: the doubts draw the random numbers of the noise", seed)
		}
		missed += len(Apply(d, n).Doubts)
		n.DoubtRate = rate
		doubted += len(Apply(d, n).Doubts)
	}
	// Four standard deviations of a binomial share.
	if got, slack := float64(doubted)/float64(missed), 4*math.Sqrt(rate*(1-rate)/float64(missed)); math.Abs(got-rate) > slack {
		t.Errorf("%d of %d missed boundaries doubted: %.3f, want %v ± %.3f", doubted, missed, got, rate, slack)
	}
}

// TestApplyDoubts: every missed boundary is doubted at rate 1 and none at
// rate 0, the rates leave the rest of the reading alone, and a higher rate
// keeps the doubts of a lower one.
func TestApplyDoubts(t *testing.T) {
	d, pk := structDiagram(t)
	missedInRect := 0
	for seed := int64(0); seed < 200; seed++ {
		n := Noise{Seed: seed, Sigma: 0.01, DropRate: 0.3, Reported: 1}
		none := Apply(d, n)
		if none.Doubts != nil {
			t.Fatalf("seed %d: doubts at rate 0: %v", seed, none.Doubts)
		}
		var before map[Doubt]bool
		for _, rate := range []float64{0.3, 0.7, 1} {
			n.DoubtRate, n.FalseDoubtRate = rate, rate
			r := Apply(d, n)
			now := map[Doubt]bool{}
			for _, x := range r.Doubts {
				now[x] = true
			}
			for x := range before {
				if !now[x] {
					t.Fatalf("seed %d: rate %v lost %v", seed, rate, x)
				}
			}
			before = now
			if rate == 1 {
				missed, extra := 0, 0
				for _, x := range r.Doubts {
					if x.Kind == Extra {
						extra++
						continue
					}
					missed++
					if x.ID == d.Rects[0].ID {
						missedInRect++
					}
				}
				if missed != boundaries(d)-boundaries(r.Diagram) || extra != boundaries(r.Diagram) {
					t.Fatalf("seed %d: %d missing and %d extra for %d of %d boundaries", seed, missed, extra, boundaries(r.Diagram), boundaries(d))
				}
				if v := Gate(r, pk); v.Kind == Accept || strings.Contains(v.Reason, "doubted boundar") {
					t.Fatalf("seed %d: the simulated doubts are malformed or pass: %+v", seed, v)
				}
			}
			r.Doubts = nil
			if !reflect.DeepEqual(r, none) {
				t.Fatalf("seed %d: rate %v changed the reading", seed, rate)
			}
		}
	}
	if missedInRect == 0 {
		t.Error("no field was missed; the test shows nothing about rectangles")
	}
}
