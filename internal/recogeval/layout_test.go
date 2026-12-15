package recogeval

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

type jsTree struct {
	Label string `json:"label"`
	Items []struct {
		Text   string  `json:"text"`
		Circle *jsTree `json:"circle"`
		Struct *struct {
			Label  string   `json:"label"`
			Fields []string `json:"fields"`
		} `json:"struct"`
	} `json:"items"`
}

func (t *jsTree) tree() *spatial.Tree {
	out := &spatial.Tree{Label: t.Label}
	for _, it := range t.Items {
		if it.Circle != nil {
			out.Items = append(out.Items, spatial.TreeItem{Child: it.Circle.tree()})
		} else if it.Struct != nil {
			out.Items = append(out.Items, spatial.TreeItem{Struct: &spatial.TreeStruct{Label: it.Struct.Label, Fields: it.Struct.Fields}})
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

type jsSegment struct {
	ID   string  `json:"id"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Text string  `json:"text"`
}

type jsDiagram struct {
	Rects []struct {
		ID      string      `json:"id"`
		Label   string      `json:"label"`
		Corners []jsPoint   `json:"corners"`
		Fields  []jsSegment `json:"fields"`
	} `json:"rects"`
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
	for _, r := range d.Rects {
		sr := spatial.Rect{ID: r.ID, Label: r.Label}
		for i := 0; i < 4 && i < len(r.Corners); i++ {
			sr.Corners[i] = spatial.Point(r.Corners[i])
		}
		for _, s := range r.Fields {
			sr.Fields = append(sr.Fields, spatial.Segment{ID: s.ID, At: spatial.Point{X: s.X, Y: s.Y}, Text: s.Text})
		}
		out.Rects = append(out.Rects, sr)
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
		if !reflect.DeepEqual(got.Rects, want.Rects) {
			t.Errorf("%s: rectangles %+v, want %+v", c.Name, got.Rects, want.Rects)
		}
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

// TestLayoutRecords lays out programs with STRUCTs, in both packs, and
// lowers them back, in every pack: each STRUCT is a rectangle.
func TestLayoutRecords(t *testing.T) {
	// A field much wider than the label puts the corners farthest out.
	src := `STRUCT Edge { to Int᛬ cost Int᛬ name String }᛬ STRUCT P { e Edge᛬ ok Bool᛬ aVeryLongFieldNameThatMakesTheRectangleMuchWiderThanItsLabel Int }᛬
FUNC f(p P) Int { RETURN p.e.cost }᛬
VAR h Heap[Edge]᛬ push(h᛫ Edge(1᛫ 2᛫ ᚛a᚜))᛬ p := P(top(h)᛫ TRUE᛫ 7)᛬ IF p.ok { print(f(p)) }`
	for _, pk := range lexicon.All() {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		tree := spatial.FromProgramIn(prog, pk)
		d := Layout(tree)
		if len(d.Rects) != 2 {
			t.Fatalf("%s: %d rectangles, want 2", pk.ID, len(d.Rects))
		}
		got, err := spatial.LowerDiagramIn(d, pk)
		if err != nil {
			t.Fatalf("%s: %v", pk.ID, err)
		}
		if g, w := syntax.Format(got), syntax.Format(prog); g != w {
			t.Errorf("%s: round trip\n%s\nwant\n%s", pk.ID, g, w)
		}
	}
}
