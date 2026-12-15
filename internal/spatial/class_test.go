package spatial

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// treeTexts returns the centre texts and segment texts of tree, depth first.
func treeTexts(tree *Tree) string {
	var texts []string
	var walk func(t *Tree)
	walk = func(t *Tree) {
		texts = append(texts, t.Label)
		for _, it := range t.Items {
			texts = append(texts, it.Text)
			if it.Child != nil {
				walk(it.Child)
			}
			if it.Struct != nil {
				texts = append(texts, it.Struct.Label)
				texts = append(texts, it.Struct.Fields...)
			}
		}
	}
	walk(tree)
	return strings.Join(texts, "\n")
}

// roundTrip lays src out with layoutForTest in pack pk and checks that
// lowering it gives back the same program.
func roundTrip(t *testing.T, src string, pk *lexicon.Pack) *Tree {
	t.Helper()
	prog, err := syntax.ParseIn(src, pk)
	if err != nil {
		t.Fatal(err)
	}
	tree := FromProgramIn(prog, pk)
	got, err := lowerIn(layoutForTest(tree), pk)
	if err != nil {
		t.Fatalf("%s: %v", pk.ID, err)
	}
	if want := syntax.FormatIn(prog, pk); got != want {
		t.Errorf("%s round trip:\n%s\nwant:\n%s", pk.ID, got, want)
	}
	return tree
}

// TestTreeClassNames: a CLASS is a circle with CLASS Name at its centre and
// its fields on the circumference (ADR 0024, 10). Its class names are
// written by name, not by their number in the program's table, and a
// function and a variable may use the class.
func TestTreeClassNames(t *testing.T) {
	tree := roundTrip(t, "CLASS Node { v Int᛬ next Node }᛬ FUNC f(n Node) Int { RETURN n.v }᛬ VAR m Node = Node(1᛫ NIL)᛬ print(f(m))", lexicon.Latin())
	all := treeTexts(tree)
	for _, want := range []string{"CLASS Node\nv Int\nnext Node", "FUNC f(n Node) Int", "VAR m Node = Node(1᛫ NIL)"} {
		if !strings.Contains(all, want) {
			t.Errorf("tree texts lack %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "class#") {
		t.Errorf("tree texts hold a class number:\n%s", all)
	}
}

// TestTreeClassMethods: each method of a CLASS is a circle inside the class
// circle with its signature at the centre, after the fields, and its body
// follows the rules of a function circle.
func TestTreeClassMethods(t *testing.T) {
	tree := roundTrip(t, "CLASS Node { v Int᛬ next Node᛬ FUNC sum() Int { IF SELF.next == NIL { RETURN SELF.v }᛬ RETURN SELF.v + SELF.next.sum() }᛬ FUNC set(x Int) { SELF.v = x } }᛬ n := Node(1᛫ NIL)᛬ n.set(4)᛬ print(n.sum())", lexicon.Latin())
	cls := tree.Items[0].Child
	if cls == nil || cls.Label != "CLASS Node" || len(cls.Items) != 4 {
		t.Fatalf("class circle = %+v", cls)
	}
	if cls.Items[0].Text != "v Int" || cls.Items[1].Text != "next Node" {
		t.Errorf("fields = %q, %q", cls.Items[0].Text, cls.Items[1].Text)
	}
	if m := cls.Items[2].Child; m == nil || m.Label != "FUNC sum() Int" || m.Items[0].Text != "IF SELF.next == NIL" {
		t.Errorf("method circle = %+v", m)
	}
	if got := tree.Items[2].Text; got != "n.set(4)" {
		t.Errorf("item 2 = %q", got)
	}
}

// TestTreeInterface: an INTERFACE is a circle with INTERFACE Name at its
// centre and one method signature per segment, whichever of it and a
// class that has its methods comes first.
func TestTreeInterface(t *testing.T) {
	for _, src := range []string{
		"INTERFACE Shape { FUNC area() Int᛬ FUNC scale(k Int) Shape }᛬ CLASS Sq { s Int᛬ FUNC area() Int { RETURN SELF.s }᛬ FUNC scale(k Int) Shape { RETURN Sq(SELF.s * k) } }᛬ VAR x Shape = Sq(2)᛬ print(x.scale(3).area())",
		"CLASS Sq { s Int᛬ FUNC area() Int { RETURN SELF.s }᛬ FUNC scale(k Int) Shape { RETURN Sq(SELF.s * k) } }᛬ INTERFACE Shape { FUNC area() Int᛬ FUNC scale(k Int) Shape }᛬ VAR x Shape = Sq(2)᛬ print(x.scale(3).area())",
	} {
		all := treeTexts(roundTrip(t, src, lexicon.Latin()))
		for _, want := range []string{"INTERFACE Shape\nFUNC area() Int\nFUNC scale(k Int) Shape", "VAR x Shape = Sq(2)", "x.scale(3).area()"} {
			if !strings.Contains(all, want) {
				t.Errorf("tree texts lack %q:\n%s", want, all)
			}
		}
	}
}

// TestClassCircleInPacks: the circles of classes and interfaces are written
// and read in every pack, with CLASS and INTERFACE in the pack's spelling.
func TestClassCircleInPacks(t *testing.T) {
	const src = "INTERFACE Shape { FUNC area() Int }᛬ CLASS Sq { s Int᛬ next Sq᛬ FUNC area() Int { RETURN SELF.s } }᛬ VAR x Shape = Sq(2᛫ NIL)᛬ print(x.area())"
	prog, err := syntax.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, pk := range lexicon.All() {
		text := syntax.FormatIn(prog, pk)
		tree := roundTrip(t, text, pk)
		if want := pk.Form(lexicon.MClass) + " Sq"; tree.Items[1].Child.Label != want {
			t.Errorf("%s: class label %q, want %q", pk.ID, tree.Items[1].Child.Label, want)
		}
		if want := pk.Form(lexicon.MInterface) + " Shape"; tree.Items[0].Child.Label != want {
			t.Errorf("%s: interface label %q, want %q", pk.ID, tree.Items[0].Child.Label, want)
		}
	}
}

// TestClassCircleInvariance: moving, scaling and turning a drawing with a
// class and an interface keeps its program; a mirror image reverses the
// order of the fields, which is the order of the values Name(...) takes.
func TestClassCircleInvariance(t *testing.T) {
	prog, err := syntax.Parse("INTERFACE Shape { FUNC area() Int }᛬ CLASS R { w Int᛬ h Int᛬ FUNC area() Int { RETURN SELF.w * SELF.h }᛬ FUNC wide() Bool { RETURN SELF.w > SELF.h } }᛬ VAR x Shape = R(2᛫ 5)᛬ print(x.area())")
	if err != nil {
		t.Fatal(err)
	}
	d, want := layoutForTest(FromProgram(prog)), syntax.Format(prog)
	for _, s := range []float64{1e-3, 7.5} {
		for _, deg := range []float64{0, 33, 180, 271} {
			got, err := lowerIn(transformDiagram(d, similarity(s, deg, 1e5, -3e4)), lexicon.Latin())
			if err != nil || got != want {
				t.Errorf("scale %g, turn %g: %v\n%s", s, deg, err, got)
			}
		}
	}
	mirror := transformDiagram(d, func(p Point) Point { return Point{-p.X, p.Y} })
	if got, err := lowerIn(mirror, lexicon.Latin()); err == nil && got == want {
		t.Errorf("the mirror image reads the same:\n%s", got)
	}
}
