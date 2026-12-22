package recogeval

import (
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/recoggate"
	"github.com/naki0227/rista/internal/spatial"
)

func TestConfusionTable(t *testing.T) {
	table := confusions(t)
	if len(table) == 0 {
		t.Fatal("empty table")
	}
	packs, err := os.ReadFile("../../packs/younger.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range table {
		if strings.Contains(c.From+c.To, "×") {
			t.Errorf("%+v: × is in no pack", c)
		}
		if c.Note == "" {
			t.Errorf("%+v: no note", c)
		}
	}
	if !strings.Contains(string(packs), "ᛋᛅᛏ") {
		t.Error("the table names TRUE ᛋᛅᛏ of younger, which is gone")
	}
	for _, bad := range []string{
		"from\tto\tsource\tnote\na\tb\tguess\tn",
		"from\tto\tsource\tnote\na\ta\tmechanical\tn",
		"from\tto\tsource\tnote\n\tb\tmechanical\tn",
		"from\tto\tsource\tnote\na\tb\tmechanical",
	} {
		if _, err := ParseConfusions(bad); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
	if got, err := ParseConfusions("# only a comment\n"); err != nil || got != nil {
		t.Errorf("empty table: %v %v", got, err)
	}
}

func TestConfuse(t *testing.T) {
	table := []Confusion{{From: "1", To: "7"}, {From: "<drop>"}, {From: "<dup>"}}
	seen := map[string]bool{}
	for seed := int64(0); seed < 200; seed++ {
		rng := newRand(seed)
		got, ok := confuse(rng, "ᛅ1", table)
		if !ok || got == "ᛅ1" {
			t.Fatalf("%q %v", got, ok)
		}
		seen[got] = true
	}
	for _, want := range []string{"ᛅ7", "1", "ᛅ", "ᛅᛅ1", "ᛅ11"} {
		if !seen[want] {
			t.Errorf("never %q in %v", want, seen)
		}
	}
	if got, ok := confuse(newRand(1), "", table); ok || got != "" {
		t.Errorf("empty text: %q", got)
	}
	if got, ok := confuse(newRand(1), "x", []Confusion{{From: "1", To: "7"}}); ok || got != "x" {
		t.Errorf("no fitting pair: %q", got)
	}
}

func TestApplyWithoutNoise(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)"}, 90, 180)
	r := Apply(d, Noise{Seed: 3, Reported: 1, AltRate: 1, Confusions: confusions(t)})
	if !reflect.DeepEqual(r.Diagram, d) || r.Sigma != 0 || len(r.Alternatives) != 0 {
		t.Errorf("%+v", r)
	}
	if r := Apply(spatial.Diagram{}, Noise{Sigma: 0.05}); len(r.Diagram.Circles) != 0 {
		t.Errorf("%+v", r)
	}
	// Out-of-range Sigma is clamped, never a division by zero.
	for _, s := range []float64{-1, math.NaN(), 5} {
		r := Apply(d, Noise{Seed: 1, Sigma: s, Reported: 1})
		if !(r.Sigma >= 0 && r.Sigma <= MaxSigma) || math.IsNaN(r.Diagram.Circles[0].Radius) {
			t.Errorf("sigma %v: %+v", s, r)
		}
	}
}

// TestApplyBounds: under honest calibration the truth is within the
// reported uncertainty, which is what the gate relies on.
func TestApplyBounds(t *testing.T) {
	d := ring([]string{"print(1)", "print(2)", "print(3)"}, 90, 180, 270)
	for seed := int64(0); seed < 300; seed++ {
		r := Apply(d, Noise{Seed: seed, Sigma: 0.05, TextRate: 0.5, Reported: 1, AltRate: 1, Confusions: confusions(t)})
		if r2 := Apply(d, Noise{Seed: seed, Sigma: 0.05, TextRate: 0.5, Reported: 1, AltRate: 1, Confusions: confusions(t)}); !reflect.DeepEqual(r, r2) {
			t.Fatal("not deterministic")
		}
		c, o := d.Circles[0], r.Diagram.Circles[0]
		delta := r.Sigma*o.Radius + 1e-9
		if math.Abs(c.Radius-o.Radius) > delta || dist(c.Center, o.Center) > delta || dist(c.Start, o.Start) > delta {
			t.Fatalf("seed %d: circle moved past %v: %+v", seed, delta, o)
		}
		for i, s := range o.Segments {
			if dist(s.At, c.Segments[i].At) > delta {
				t.Fatalf("seed %d: anchor moved past %v", seed, delta)
			}
			if s.Text != c.Segments[i].Text && !reflect.DeepEqual(r.Alternatives[s.ID], []string{c.Segments[i].Text}) {
				t.Fatalf("seed %d: confused %q without its true text as an alternative: %v", seed, s.Text, r.Alternatives)
			}
		}
	}
}

func dist(a, b spatial.Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }

// TestHonestGeometry draws rings whose anchors are a few degrees apart, so
// that honest noise can swap them into another valid program, and checks
// that the gate lets none through while accepting whatever lowers would.
// Both orders must keep the 3° gap, so a swap needs a turn of 6° or more:
// the Sigmas are larger than those of the evaluation grid.
func TestHonestGeometry(t *testing.T) {
	gated, ungated, n := 0, 0, 0
	for _, gap := range []float64{4, 6, 7, 8, 10} {
		var texts []string
		var degs []float64
		for i := 0; i < 5; i++ {
			texts = append(texts, "print("+strconv.Itoa(i)+")")
			degs = append(degs, 20+float64(i)*gap)
		}
		d := ring(texts, degs...)
		truth, err := recoggate.LowerProgram(d, lexicon.Latin())
		if err != nil {
			t.Fatal(err)
		}
		for _, sigma := range []float64{0.05, 0.08, 0.12} {
			for seed := int64(0); seed < 100; seed++ {
				r := Apply(d, Noise{Seed: seed, Sigma: sigma, Reported: 1, AltRate: 1})
				n++
				if Classify(Gate(r, nil), truth) == Silent {
					gated++
					t.Errorf("gap %v° sigma %v seed %d: silent error", gap, sigma, seed)
				}
				if Classify(lowerOnly(r, lexicon.Latin()), truth) == Silent {
					ungated++
				}
			}
		}
	}
	t.Logf("%d readings: silent errors %d with the gate, %d without", n, gated, ungated)
	if ungated == 0 {
		t.Error("the readings never swap anchors; the test shows nothing")
	}
}

// TestApplyLabelsAndMissedSegments: a label gets confusions like a segment,
// with its true text as an alternative of the circle; a missed segment is
// left out and leaves no alternative behind.
func TestApplyLabelsAndMissedSegments(t *testing.T) {
	d := ring([]string{"print(f())", "print(1)"}, 90, 180)
	d.Circles[0].Label = "FUNC f() Int"
	table := []Confusion{{From: "f", To: "g"}}
	r := Apply(d, Noise{Seed: 1, TextRate: 1, Reported: 1, AltRate: 1, Confusions: table})
	if r.Diagram.Circles[0].Label != "FUNC g() Int" || !reflect.DeepEqual(r.Alternatives["c"], []string{"FUNC f() Int"}) {
		t.Errorf("label: %q %v", r.Diagram.Circles[0].Label, r.Alternatives)
	}
	if d.Circles[0].Label != "FUNC f() Int" {
		t.Error("Apply changed its input")
	}
	r = Apply(d, Noise{Seed: 1, TextRate: 1, DropRate: 1, Reported: 1, AltRate: 1, Confusions: table})
	if n := len(r.Diagram.Circles[0].Segments); n != 0 || r.Alternatives["s1"] != nil || len(d.Circles[0].Segments) != 2 {
		t.Errorf("DropRate 1 kept %d segments, alternatives %v", n, r.Alternatives)
	}
	dropped := 0
	for seed := int64(0); seed < 200; seed++ {
		r := Apply(d, Noise{Seed: seed, DropRate: 0.25, Reported: 1})
		dropped += 2 - len(r.Diagram.Circles[0].Segments)
	}
	if dropped < 60 || dropped > 140 {
		t.Errorf("DropRate 0.25 dropped %d of 400", dropped)
	}
}

// TestConfuseWords: a pair of words (more than one letter) only replaces a
// whole word, so ᛋᛅᛏ → ᚢᛋᛅᛏ never makes ᚢᚢᛋᛅᛏ. A pair of single glyphs is a
// confusion of strokes and applies inside words too.
func TestConfuseWords(t *testing.T) {
	sat := []Confusion{{From: "ᛋᛅᛏ", To: "ᚢᛋᛅᛏ"}}
	for _, text := range []string{"ᚢᛋᛅᛏ", "print(ᚢᛋᛅᛏ)", "ᛋᛅᛏᛅ", "x_ᛋᛅᛏ", "ᛋᛅᛏ1"} {
		if got, ok := confuse(newRand(1), text, sat); ok {
			t.Errorf("%q became %q", text, got)
		}
	}
	for text, want := range map[string]string{"print(ᛋᛅᛏ)": "print(ᚢᛋᛅᛏ)", "ᛋᛅᛏ": "ᚢᛋᛅᛏ", "ᚢᛋᛅᛏ := ᛋᛅᛏ": "ᚢᛋᛅᛏ := ᚢᛋᛅᛏ"} {
		if got, ok := confuse(newRand(1), text, sat); !ok || got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
	}
	if got, ok := confuse(newRand(1), "ᛁᚠ x", []Confusion{{From: "ᛁ", To: "|"}}); !ok || got != "|ᚠ x" {
		t.Errorf("a glyph inside a word: %q", got)
	}
}
