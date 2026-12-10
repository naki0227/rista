package circlefile

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// program is the formatted program of a drawing in its pack.
func program(t *testing.T, f File) string {
	t.Helper()
	pk, ok := lexicon.Get(f.Pack)
	if !ok {
		t.Fatalf("pack %q", f.Pack)
	}
	prog, err := spatial.LowerDiagramIn(f.Diagram, pk)
	if err != nil {
		t.Fatalf("lower: %v", err)
	}
	return syntax.FormatIn(prog, pk)
}

func encode(t *testing.T, f File) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := Encode(&b, f); err != nil {
		t.Fatalf("encode: %v", err)
	}
	return b.Bytes()
}

// The goldens are the page's own files (scripts/make-circlefile-golden.mjs): Go reads them to the program
// they were drawn from and writes the same bytes the page wrote.
func TestGolden(t *testing.T) {
	names, _ := filepath.Glob("testdata/ok/*.ristc")
	if len(names) < 6 {
		t.Fatalf("goldens: %d", len(names))
	}
	for _, name := range names {
		t.Run(filepath.Base(name), func(t *testing.T) {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			f, err := Decode(bytes.NewReader(src))
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			code, err := os.ReadFile(strings.TrimSuffix(name, Extension) + ".rist")
			if err != nil {
				t.Fatal(err)
			}
			pk, _ := lexicon.Get(f.Pack)
			want, err := syntax.ParseIn(string(code), pk)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if got := program(t, f); got != syntax.FormatIn(want, pk) {
				t.Errorf("program:\n%s\nwant:\n%s", got, syntax.FormatIn(want, pk))
			}
			if got := encode(t, f); !bytes.Equal(got, src) {
				t.Errorf("Encode(Decode(x)) != x:\n%s", got)
			}
		})
	}
}

// turn rotates every point of d by deg degrees about the origin, scales by s and moves by (dx, dy).
func turn(d spatial.Diagram, deg, s, dx, dy float64) spatial.Diagram {
	a := deg * math.Pi / 180
	m := func(p spatial.Point) spatial.Point {
		return spatial.Point{X: s*(p.X*math.Cos(a)-p.Y*math.Sin(a)) + dx, Y: s*(p.X*math.Sin(a)+p.Y*math.Cos(a)) + dy}
	}
	var out spatial.Diagram
	for _, c := range d.Circles {
		c.Center, c.Start, c.Radius = m(c.Center), m(c.Start), c.Radius*s
		c.Segments = append([]spatial.Segment(nil), c.Segments...)
		for k := range c.Segments {
			c.Segments[k].At = m(c.Segments[k].At)
		}
		out.Circles = append(out.Circles, c)
	}
	return out
}

// Turned, scaled and moved, saved and opened: the same program ("回転/拡大縮小・再保存で意味が保たれる").
func TestTurnedRoundTrip(t *testing.T) {
	names, _ := filepath.Glob("testdata/ok/*.ristc")
	for _, name := range names {
		src, _ := os.ReadFile(name)
		f, err := Decode(bytes.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		want := program(t, f)
		for _, tr := range [][4]float64{{90, 1, 0, 0}, {137, 0.7, 12.345, -6}, {-23, 3.3, 1000, 1000}, {359, 1.01, 0, 0}} {
			g := f
			g.Diagram = turn(f.Diagram, tr[0], tr[1], tr[2], tr[3])
			var b bytes.Buffer
			if err := Encode(&b, g); err != nil {
				// Rounding may refuse; it must say so, never change the program.
				if !strings.HasPrefix(err.Error(), "rounding to 0.01 would") {
					t.Errorf("%s %v: %v", name, tr, err)
				}
				continue
			}
			h, err := Decode(&b)
			if err != nil {
				t.Fatalf("%s %v: %v", name, tr, err)
			}
			if got := program(t, h); got != want {
				t.Errorf("%s %v: program changed:\n%s", name, tr, got)
			}
		}
	}
}

const one = `{"id": "c1", "center": {"x": 0, "y": 0}, "radius": 100, "start": {"x": 0, "y": -100}, "segments": [{"id": "s1", "x": 100, "y": 0, "text": "print(1)"}]}`

func fileOf(fields string) string {
	return `{"format": "rista-circle", "version": 0, "pack": "latin", "circles": [` + one + `]` + fields + `}`
}

func TestDecodeRefuses(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"{", "not JSON: unexpected end of JSON input"},
		{"[]", "file: must be an object"},
		{strings.Replace(fileOf(""), `"rista-circle"`, `"rista"`, 1), `format must be "rista-circle"`},
		{strings.Replace(fileOf(""), `"version": 0`, `"version": 1`, 1), "version 1 was written by a newer Rista (this one reads 0)"},
		{strings.Replace(fileOf(""), `"version": 0`, `"version": 0.5`, 1), "version must be a whole number"},
		{strings.Replace(fileOf(""), `"version": 0`, `"version": "0"`, 1), "version must be a whole number"},
		{strings.Replace(fileOf(""), `"latin"`, `"auto"`, 1), `the pack must be named; "auto" is not allowed in a file`},
		{strings.Replace(fileOf(""), `"latin"`, `"klingon"`, 1), `unknown pack "klingon"`},
		{fileOf(`, "extra": 1`), `file: unknown key "extra"`},
		{`{"format": "rista-circle", "version": 0, "pack": "latin"}`, `file: missing key "circles"`},
		{strings.Replace(fileOf(""), `"radius": 100`, `"radius": 100, "colour": "red"`, 1), `circle 1: unknown key "colour"`},
		{strings.Replace(fileOf(""), `"id": "c1", `, ``, 1), `circle 1: missing key "id"`},
		{strings.Replace(fileOf(""), `"y": 0}, "radius"`, `"y": 0, "z": 0}, "radius"`, 1), `circle c1: center: unknown key "z"`},
		{strings.Replace(fileOf(""), `"radius": 100`, `"radius": "100"`, 1), "circle c1: the radius must be a number"},
		{strings.Replace(fileOf(""), `"radius": 100`, `"radius": 1e400`, 1), "circle c1: the radius must be a number"},
		{strings.Replace(fileOf(""), `[{"id": "s1", "x": 100, "y": 0, "text": "print(1)"}]`, `{}`, 1), "circle c1: segments must be an array"},
		{strings.Replace(fileOf(""), `[{"id": "s1", "x": 100, "y": 0, "text": "print(1)"}]`, `null`, 1), "circle c1: segments must be an array"},
		{strings.Replace(fileOf(""), `"text": "print(1)"`, `"text": 1`, 1), "circle c1: segment 1: the text must be a string"},
		{strings.Replace(fileOf(""), `"text": "print(1)"`, `"text": "a\u202eb"`, 1), "the text may not hold U+202E"},
		{strings.Replace(fileOf(""), `"text": "print(1)"`, `"text": "a\nb"`, 1), "the text may not hold U+000A"},
		{strings.Replace(fileOf(""), `"radius": 100`, `"radius": 100, "label": "\u2028"`, 1), "the text may not hold U+2028"},
		{strings.Replace(fileOf(""), `"x": 100`, `"x": 30`, 1), "segment s1: anchor is not on the circumference"},
		{strings.Replace(fileOf(""), `"x": 100, "y": 0`, `"x": 5, "y": -99.8`, 1), "segment s1: anchor is within 3.0° of the start marker, so its order is ambiguous"},
		{strings.Replace(fileOf(""), `"radius": 100`, `"radius": 1e7`, 1), "circle c1: coordinates must be finite and smaller than 1e7 in size"},
		{strings.Replace(fileOf(""), `"id": "s1"`, `"id": "c1"`, 1), "segment c1: duplicate segment or circle ID"},
		{strings.Replace(fileOf(""), `"id": "c1"`, `"id": "c 1"`, 1), "circle: circle IDs must be 1-64 characters of A-Z, a-z, 0-9, '-' or '_'"},
		{"\xff", "the file is not UTF-8"},
	} {
		_, err := Decode(strings.NewReader(c.src))
		if err == nil || err.Error() != c.want {
			t.Errorf("Decode(%.60q) = %v, want %q", c.src, err, c.want)
		}
	}
	big := fileOf("") + strings.Repeat(" ", MaxBytes)
	if _, err := Decode(strings.NewReader(big)); err == nil || err.Error() != "the file is larger than 1048576 bytes" {
		t.Errorf("big: %v", err)
	}
}

// Drafts with clear geometry are files (決定 2): no circle, two outermost circles, an empty circle, a text
// that does not parse. They save and open again with the same bytes.
func TestDrafts(t *testing.T) {
	two := `{"id": "c2", "center": {"x": 1000, "y": 0}, "radius": 100, "start": {"x": 1000, "y": -100}, "segments": [{"id": "s2", "x": 1100, "y": 0, "text": "IF"}]}`
	for _, src := range []string{
		`{"format": "rista-circle", "version": 0, "pack": "latin", "circles": []}`,
		`{"format": "rista-circle", "version": 0, "pack": "latin", "circles": [` + one + `, ` + two + `]}`,
		strings.Replace(fileOf(""), `[{"id": "s1", "x": 100, "y": 0, "text": "print(1)"}]`, `[]`, 1),
	} {
		f, err := Decode(strings.NewReader(src))
		if err != nil {
			t.Fatalf("%s: %v", src, err)
		}
		b := encode(t, f)
		g, err := Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("reopen: %v\n%s", err, b)
		}
		if !bytes.Equal(encode(t, g), b) {
			t.Errorf("saving again changed:\n%s", b)
		}
	}
}

// A file that only rounding makes unclear is refused when saving, naming the change (決定 3); everything
// that saves opens to the same shape. Small circles make rounding to 0.01 matter.
func TestQuantizeBoundary(t *testing.T) {
	refused, saved := 0, 0
	for k := 0; k < 400; k++ {
		a := (3.0 + float64(k)*0.0025) * math.Pi / 180 // the anchor just past the 3° gap after ᛭
		f := File{Pack: "latin", Diagram: spatial.Diagram{Circles: []spatial.Circle{{
			ID: "c1", Radius: 1, Start: spatial.Point{Y: -1},
			Segments: []spatial.Segment{{ID: "s1", At: spatial.Point{X: math.Sin(a), Y: -math.Cos(a)}, Text: "print(1)"}},
		}}}}
		var b bytes.Buffer
		err := Encode(&b, f)
		if err != nil {
			if !strings.HasPrefix(err.Error(), "rounding to 0.01 would refuse the drawing (segment s1: anchor is within 3.0° of the start marker") {
				t.Fatalf("k=%d: %v", k, err)
			}
			refused++
			continue
		}
		if _, err := Decode(&b); err != nil {
			t.Fatalf("k=%d: saved but does not open: %v", k, err)
		}
		saved++
	}
	if refused == 0 || saved == 0 {
		t.Errorf("refused %d, saved %d: the boundary was not crossed", refused, saved)
	}
}

func TestEncodeRefuses(t *testing.T) {
	f, err := Decode(strings.NewReader(fileOf("")))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		change func(*File)
		want   string
	}{
		{func(f *File) { f.Pack = "auto" }, `the pack must be named; "auto" is not allowed in a file`},
		{func(f *File) { f.Version = 1 }, "only version 0 can be written"},
		{func(f *File) { f.Diagram.Circles[0].Label = "a\x00" }, "the text may not hold U+0000"},
		{func(f *File) { f.Diagram.Circles[0].Radius = math.NaN() }, "circle c1: coordinates must be finite and smaller than 1e7 in size"},
	} {
		g := f
		g.Diagram.Circles = append([]spatial.Circle(nil), f.Diagram.Circles...)
		c.change(&g)
		if err := Encode(&bytes.Buffer{}, g); err == nil || err.Error() != c.want {
			t.Errorf("Encode = %v, want %q", err, c.want)
		}
	}
}

func FuzzDecode(f *testing.F) {
	names, _ := filepath.Glob("testdata/ok/*.ristc")
	for _, name := range names {
		src, _ := os.ReadFile(name)
		f.Add(src)
	}
	f.Add([]byte(fileOf("")))
	f.Fuzz(func(t *testing.T, src []byte) {
		file, err := Decode(bytes.NewReader(src))
		if err != nil {
			return
		}
		var b bytes.Buffer
		if err := Encode(&b, file); err != nil {
			if !strings.HasPrefix(err.Error(), "rounding to 0.01 would") {
				t.Fatalf("opened but does not save: %v", err)
			}
			return
		}
		again, err := Decode(bytes.NewReader(b.Bytes()))
		if err != nil {
			t.Fatalf("saved but does not open: %v\n%s", err, b.Bytes())
		}
		var c bytes.Buffer
		if err := Encode(&c, again); err != nil || !bytes.Equal(b.Bytes(), c.Bytes()) {
			t.Fatalf("saving again changed (%v):\n%s\n%s", err, b.Bytes(), c.Bytes())
		}
	})
}

// The numbers and strings are written as the page writes them (Math.round, JSON.stringify). 2.675 is
// 267.5 after the product is rounded, so it goes up as in JavaScript, also on arm64 (no FMA).
func TestCanonicalPieces(t *testing.T) {
	for _, c := range []struct {
		v    float64
		want string
	}{{-0.125, "-0.12"}, {0.125, "0.13"}, {-0.004, "0"}, {2.675, "2.68"}, {1234567.891, "1234567.89"}, {-100, "-100"}, {0.1 + 0.2, "0.3"}} {
		if got := num(r2(c.v)); got != c.want {
			t.Errorf("num(r2(%v)) = %s, want %s", c.v, got, c.want)
		}
	}
	if got := str("a\"b\\c\td\u0001ᚱ<&>"); got != `"a\"b\\c\td\u0001ᚱ<&>"` {
		t.Errorf("str = %s", got)
	}
}
