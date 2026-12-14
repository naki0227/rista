package recogeval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

type jsTree struct {
	Label string `json:"label"`
	Items []struct {
		Text   string  `json:"text"`
		Circle *jsTree `json:"circle"`
	} `json:"items"`
}

func (t *jsTree) tree() *spatial.Tree {
	out := &spatial.Tree{Label: t.Label}
	for _, it := range t.Items {
		if it.Circle != nil {
			out.Items = append(out.Items, spatial.TreeItem{Child: it.Circle.tree()})
		} else {
			out.Items = append(out.Items, spatial.TreeItem{Text: it.Text})
		}
	}
	return out
}

type jsPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type jsDiagram struct {
	Circles []struct {
		ID       string  `json:"id"`
		Label    string  `json:"label"`
		Center   jsPoint `json:"center"`
		Radius   float64 `json:"radius"`
		Start    jsPoint `json:"start"`
		Segments []struct {
			ID   string  `json:"id"`
			X    float64 `json:"x"`
			Y    float64 `json:"y"`
			Text string  `json:"text"`
		} `json:"segments"`
	} `json:"circles"`
}

func (d jsDiagram) diagram() spatial.Diagram {
	var out spatial.Diagram
	for _, c := range d.Circles {
		sc := spatial.Circle{ID: c.ID, Label: c.Label, Center: spatial.Point(c.Center), Radius: c.Radius, Start: spatial.Point(c.Start)}
		for _, s := range c.Segments {
			sc.Segments = append(sc.Segments, spatial.Segment{ID: s.ID, At: spatial.Point{X: s.X, Y: s.Y}, Text: s.Text})
		}
		out.Circles = append(out.Circles, sc)
	}
	return out
}

// TestLayoutGolden checks Layout against diagrams that web/layout.mjs drew
// (scripts/check-recog-layout.mjs checks the JS side against the same file).
func TestLayoutGolden(t *testing.T) {
	b, err := os.ReadFile("testdata/layout-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []struct {
			Name    string    `json:"name"`
			Tree    jsTree    `json:"tree"`
			Diagram jsDiagram `json:"diagram"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Cases) < 3 {
		t.Fatalf("only %d golden cases", len(golden.Cases))
	}
	for _, c := range golden.Cases {
		got, want := Layout(c.Tree.tree()), c.Diagram.diagram()
		if len(got.Circles) != len(want.Circles) {
			t.Errorf("%s: %d circles, want %d", c.Name, len(got.Circles), len(want.Circles))
			continue
		}
		for i := range got.Circles {
			g, w := got.Circles[i], want.Circles[i]
			if g.ID != w.ID || g.Label != w.Label || g.Center != w.Center || g.Radius != w.Radius || g.Start != w.Start || len(g.Segments) != len(w.Segments) {
				t.Errorf("%s: circle %d is %+v, want %+v", c.Name, i, g, w)
				continue
			}
			for j := range g.Segments {
				if g.Segments[j] != w.Segments[j] {
					t.Errorf("%s: segment %+v, want %+v", c.Name, g.Segments[j], w.Segments[j])
				}
			}
		}
	}
}

// TestLayoutRoundTrip lowers the layout of every program of the data set
// back to the program, in both packs.
func TestLayoutRoundTrip(t *testing.T) {
	progs, _ := programs(t, fullRun())
	for _, p := range progs {
		prog, err := syntax.ParseIn(p.Source, p.Pack)
		if err != nil {
			t.Fatal(p.Name, err)
		}
		got, err := spatial.LowerDiagramIn(Layout(spatial.FromProgramIn(prog, p.Pack)), p.Pack)
		if err != nil {
			t.Errorf("%s (%s): %v", p.Name, p.Pack.ID, err)
			continue
		}
		if g, w := syntax.FormatIn(got, p.Pack), syntax.FormatIn(prog, p.Pack); g != w {
			t.Errorf("%s (%s): round trip\n%s\nwant\n%s", p.Name, p.Pack.ID, g, w)
		}
	}
}

func TestLayoutEmptyAndRounding(t *testing.T) {
	d := Layout(&spatial.Tree{})
	if len(d.Circles) != 1 || d.Circles[0].Radius != 46 || len(d.Circles[0].Segments) != 0 || d.Circles[0].ID != "c1" {
		t.Errorf("empty tree: %+v", d)
	}
	// Math.round rounds halves up, also below zero.
	for _, c := range []struct{ in, want float64 }{{0.125, 0.13}, {-0.125, -0.12}, {-0.135, -0.13}, {1.005, 1}} {
		if got := round(c.in); got != c.want {
			t.Errorf("round(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// TestLayoutGoldenTrees: the trees of the golden file that are named after
// an example are what the compiler makes of it today, so the file cannot go
// stale when FromProgramIn or the example changes.
func TestLayoutGoldenTrees(t *testing.T) {
	b, err := os.ReadFile("testdata/layout-golden.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []struct {
			Name string `json:"name"`
			Tree jsTree `json:"tree"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &golden); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, c := range golden.Cases {
		if !strings.HasPrefix(c.Name, "examples/") {
			continue
		}
		n++
		src, err := os.ReadFile("../../" + c.Name)
		if err != nil {
			t.Fatal(err)
		}
		prog, err := syntax.Parse(string(src))
		if err != nil {
			t.Fatal(c.Name, err)
		}
		if got := spatial.FromProgram(prog); !reflect.DeepEqual(got, c.Tree.tree()) {
			t.Errorf("%s: the golden tree is stale; run node scripts/check-recog-layout.mjs --write after updating it", c.Name)
		}
	}
	// The examples with a CLASS or an INTERFACE are not in the file: a magic circle cannot hold them yet.
	files, _ := filepath.Glob("../../examples/*.rist")
	drawable := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		prog, err := syntax.Parse(string(src))
		if err != nil {
			t.Fatal(f, err)
		}
		if !hasClass(prog) {
			drawable++
		}
	}
	if n != drawable {
		t.Errorf("%d examples in the golden file, %d in examples/ that a magic circle can hold", n, drawable)
	}
}
