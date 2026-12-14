package interp

import (
	"math"
	"os"
	"reflect"
	"strconv"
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
// any k (at k = 14 a tenth no longer did). A STRUCT is a rectangle in a
// child's place, inside a circle of the child's radius, with its fields from
// the top down.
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
			x, y := cx+0.55*r*math.Cos(a), cy+0.55*r*math.Sin(a)
			if it.Child != nil {
				ch := it.Child
				later = append(later, func() { place(ch, x, y, child) })
				continue
			}
			if st := it.Struct; st != nil {
				d.Rects = append(d.Rects, rectAt(id+"-r"+strconv.Itoa(i), st, x, y, child))
				continue
			}
			c.Segments = append(c.Segments, spatial.Segment{ID: id + "-" + strconv.Itoa(i), At: spatial.Point{X: cx + r*math.Cos(a), Y: cy + r*math.Sin(a)}, Text: it.Text})
		}
		d.Circles = append(d.Circles, c)
		for _, f := range later {
			f()
		}
	}
	place(tree, 0, 0, 1e6)
	return d
}

// rectAt is a rectangle for st centred at (x, y) whose corners are on the
// circle of radius rad around it, with its fields evenly from the top down.
func rectAt(id string, st *spatial.TreeStruct, x, y, rad float64) spatial.Rect {
	w, h := 1.6*rad, 1.2*rad // half the diagonal is rad
	left, top := x-w/2, y-h/2
	r := spatial.Rect{ID: id, Label: st.Label, Corners: [4]spatial.Point{{X: left, Y: top}, {X: left + w, Y: top}, {X: left + w, Y: top + h}, {X: left, Y: top + h}}}
	for k, f := range st.Fields {
		r.Fields = append(r.Fields, spatial.Segment{ID: id + "-" + strconv.Itoa(k), Text: f,
			At: spatial.Point{X: left + 0.1*w, Y: top + h*float64(k+1)/float64(len(st.Fields)+1)}})
	}
	return r
}

// circlePrograms are the examples in dirs, those with a CLASS or an
// INTERFACE among them (ADR 0024, 段階 5), a program with every kind of
// statement in a function, and programs whose fragments share the
// program's table, by name.
func circlePrograms(t *testing.T, dirs []string) map[string]string {
	t.Helper()
	files := examplePaths(t, dirs)
	srcs := map[string]string{"nested": `FUNC f(a Int᛫ b Bool) Int { IF b { RETURN a } ELSE IF a > 0 { RETURN 1 } ELSE { {} } RETURN 0 }᛬
VAR i Int᛬ FOR i < 3 { i = i + 1᛬ IF i == 2 { CONTINUE } FOR { BREAK } }᛬ print(f(i᛫ TRUE))`,
		// Every rectangle and segment is parsed on its own, into the one table of the program.
		"keyed": `STRUCT P { x Int᛬ y Int }᛬ STRUCT Q { p P }᛬ FUNC g(a Map[P]Int᛫ q Q) Int { RETURN a[q.p] }᛬
VAR m Map[P]Int᛬ m[P(1᛫ 2)] = 3᛬ n := m᛬ VAR s Set[Q]᛬ add(s᛫ Q(P(1᛫ 2)))᛬ print(g(n᛫ first(s)))`,
		// A class used before its circle, a class and an interface that name each other, and a method
		// whose body has blocks: every circle is numbered as the linear parser numbers the program.
		"objects": `VAR h Node᛬ FUNC total(s []Shape) Int { t := 0᛬ i := 0᛬ FOR i < len(s) { t = t + s[i].area()᛬ i = i + 1 }᛬ RETURN t }᛬
INTERFACE Shape { FUNC area() Int᛬ FUNC next() Node }᛬
CLASS Node { v Int᛬ nx Node᛬ m Map[Int]Node᛬ FUNC area() Int { IF SELF.nx == NIL { RETURN SELF.v } ELSE { RETURN SELF.v + SELF.nx.area() } }᛬ FUNC next() Node { RETURN SELF.nx } }᛬
STRUCT P { x Int }᛬ CLASS Box { p P᛬ FUNC area() Int { RETURN SELF.p.x }᛬ FUNC next() Node { RETURN NIL } }᛬
VAR m Map[Int]Node᛬ h = Node(1᛫ NIL᛫ m)᛬ h = Node(2᛫ h᛫ m)᛬ VAR s []Shape᛬ push(s᛫ h)᛬ push(s᛫ Box(P(4)))᛬ print(total(s))᛬ print(s[0].next().next() == NIL)`}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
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

// diagramIDs are the IDs of the circles, segments, rectangles and fields of d.
func diagramIDs(d spatial.Diagram) map[string]bool {
	ids := map[string]bool{}
	for _, r := range d.Rects {
		ids[r.ID] = true
		for _, f := range r.Fields {
			ids[f.ID] = true
		}
	}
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
