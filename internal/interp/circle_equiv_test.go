package interp

import (
	"math"
	"os"
	"reflect"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/spatial"
	"github.com/naki0227/rista/internal/syntax"
)

// circleLayout places the items of tree evenly on circles, as the page
// does, so that LowerDiagram reads them back in order. A child circle's
// radius is at most a tenth of its parent's, and smaller when the circle
// has many items: two children next to each other, 0.55r from the centre
// and 360/(k+1) degrees apart, are 1.1r·sin(π/(k+1)) apart, which must stay
// above (r1+r2)(1+RadiusTolerance). With 0.4r·sin(π/(k+1)) that holds for
// any k (at k = 14 a tenth no longer did).
func circleLayout(tree *spatial.Tree) spatial.Diagram {
	var d spatial.Diagram
	n := 0
	var place func(t *spatial.Tree, cx, cy, r float64)
	place = func(t *spatial.Tree, cx, cy, r float64) {
		n++
		id := "c" + string(rune('a'+n/26)) + string(rune('a'+n%26))
		c := spatial.Circle{ID: id, Label: t.Label, Center: spatial.Point{X: cx, Y: cy}, Radius: r, Start: spatial.Point{X: cx, Y: cy - r}}
		k := len(t.Items)
		child := r * math.Min(0.1, 0.4*math.Sin(math.Pi/float64(k+1)))
		var later []func()
		for i, it := range t.Items {
			a := (float64(i+1)*360/float64(k+1) - 90) * math.Pi / 180
			if it.Child != nil {
				ch, x, y := it.Child, cx+0.55*r*math.Cos(a), cy+0.55*r*math.Sin(a)
				later = append(later, func() { place(ch, x, y, child) })
				continue
			}
			c.Segments = append(c.Segments, spatial.Segment{ID: id + "-" + string(rune('a'+i)), At: spatial.Point{X: cx + r*math.Cos(a), Y: cy + r*math.Sin(a)}, Text: it.Text})
		}
		d.Circles = append(d.Circles, c)
		for _, f := range later {
			f()
		}
	}
	place(tree, 0, 0, 1e6)
	return d
}

// circlePrograms are the examples in dirs and a program with every kind of
// statement in a function, by name. An example with a CLASS is left out:
// a magic circle cannot hold one yet (ADR 0024, 段階 5), which
// internal/spatial tests.
func circlePrograms(t *testing.T, dirs []string) map[string]string {
	t.Helper()
	files := examplePaths(t, dirs)
	srcs := map[string]string{"nested": `FUNC f(a Int᛫ b Bool) Int { IF b { RETURN a } ELSE IF a > 0 { RETURN 1 } ELSE { {} } RETURN 0 }᛬
VAR i Int᛬ FOR i < 3 { i = i + 1᛬ IF i == 2 { CONTINUE } FOR { BREAK } }᛬ print(f(i᛫ TRUE))`}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if hasClass(string(b)) {
			continue
		}
		srcs[exampleName(f)] = string(b)
	}
	return srcs
}

// lowerBoth parses src as linear source and as the circle that the page
// would draw of it (FromProgram, circleLayout, LowerDiagram).
func lowerBoth(t *testing.T, name, src string) (lin, cir *ast.Program, li, ci *check.Info, d spatial.Diagram) {
	t.Helper()
	lin, err := syntax.Parse(src)
	if err != nil {
		t.Fatal(name, err)
	}
	if li, err = check.Check(lin); err != nil {
		t.Fatal(name, err)
	}
	d = circleLayout(spatial.FromProgram(lin))
	if cir, err = spatial.LowerDiagram(d); err != nil {
		t.Fatal(name, err)
	}
	if ci, err = check.Check(cir); err != nil {
		t.Fatal(name, err)
	}
	return lin, cir, li, ci, d
}

// diagramIDs are the IDs of the circles and segments of d.
func diagramIDs(d spatial.Diagram) map[string]bool {
	ids := map[string]bool{}
	for _, c := range d.Circles {
		ids[c.ID] = true
		for _, s := range c.Segments {
			ids[s.ID] = true
		}
	}
	return ids
}

// TestCircleCodeEqualsLinear: linear source and the circle drawn of it
// compile to the same instructions (ADR 0018 段階 0). Only the positions
// differ: every instruction of the circle that can fail is reported at an
// ID of the diagram, so a step debugger can show where a circle run is.
func TestCircleCodeEqualsLinear(t *testing.T) {
	for name, src := range circlePrograms(t, exampleDirs) {
		lin, cir, li, ci, d := lowerBoth(t, name, src)
		pl, pc := compile(lin, li), compile(cir, ci)
		if !reflect.DeepEqual(pl.code, pc.code) || !reflect.DeepEqual(pl.consts, pc.consts) ||
			!reflect.DeepEqual(pl.funcs, pc.funcs) || pl.main != pc.main {
			t.Errorf("%s: the circle compiles to other code", name)
			continue
		}
		ids := diagramIDs(d)
		for i, p := range pc.pos {
			if p == (ast.Pos{}) {
				if pc.code[i].op != opHalt {
					t.Errorf("%s: instruction %d has no position", name, i)
				}
				continue
			}
			if !ids[p.Unit] {
				t.Errorf("%s: instruction %d is at %q, which is not in the diagram", name, i, p.Unit)
			}
			if lp := pl.pos[i]; lp.Unit != "" || (lp == ast.Pos{}) != (p == ast.Pos{}) {
				t.Errorf("%s: instruction %d is at %v in linear source", name, i, lp)
			}
		}
	}
}

// hasClass reports whether src declares a CLASS or an INTERFACE, which a
// magic circle cannot hold yet.
func hasClass(src string) bool {
	prog, err := syntax.Parse(src)
	if err != nil {
		return false
	}
	for _, s := range prog.Stmts {
		switch s.(type) {
		case *ast.ClassDecl, *ast.InterfaceDecl:
			return true
		}
	}
	return false
}
