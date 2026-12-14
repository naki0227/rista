package spatial

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestTreeClassNames checks that a program with a CLASS keeps its class
// names in the magic-circle tree (the class numbers belong to the program,
// ast.Program.Table), so lowering the circle reaches the intended
// "cannot hold a CLASS yet" error instead of an undefined type.
func TestTreeClassNames(t *testing.T) {
	prog, err := syntax.Parse("CLASS Node { v Int᛬ next Node }᛬ FUNC f(n Node) Int { RETURN n.v }᛬ VAR m Node = Node(1᛫ NIL)᛬ print(f(m))")
	if err != nil {
		t.Fatal(err)
	}
	tree := FromProgram(prog)
	var texts []string
	var walk func(t *Tree)
	walk = func(t *Tree) {
		texts = append(texts, t.Label)
		for _, it := range t.Items {
			texts = append(texts, it.Text)
			if it.Child != nil {
				walk(it.Child)
			}
		}
	}
	walk(tree)
	all := strings.Join(texts, "\n")
	for _, want := range []string{"next Node", "FUNC f(n Node) Int", "VAR m Node = Node(1᛫ NIL)"} {
		if !strings.Contains(all, want) {
			t.Errorf("tree texts lack %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "class#") {
		t.Errorf("tree texts hold a class number:\n%s", all)
	}
	_, err = LowerDiagram(layoutForTest(tree))
	if err == nil || !strings.Contains(err.Error(), "cannot hold a CLASS yet") {
		t.Errorf("LowerDiagram error = %v, want the CLASS error of ADR 0024", err)
	}
}

// TestTreeClassMethods: a CLASS with methods (ADR 0024, 段階 2) is still
// refused by the magic circle with the same error, whatever its methods
// hold, and a method call at the top level goes into the tree as text.
func TestTreeClassMethods(t *testing.T) {
	prog, err := syntax.Parse("CLASS Node { v Int᛬ next Node᛬ FUNC sum() Int { IF SELF.next == NIL { RETURN SELF.v }᛬ RETURN SELF.v + SELF.next.sum() } }᛬ n := Node(1᛫ NIL)᛬ n.sum()᛬ print(n.sum())")
	if err != nil {
		t.Fatal(err)
	}
	tree := FromProgram(prog)
	if got := tree.Items[2].Text; got != "n.sum()" {
		t.Errorf("item 2 = %q", got)
	}
	_, err = LowerDiagram(layoutForTest(tree))
	if err == nil || !strings.Contains(err.Error(), "cannot hold a CLASS yet") {
		t.Errorf("LowerDiagram error = %v, want the CLASS error of ADR 0024", err)
	}
}

// TestTreeRecordNames checks that the magic-circle tree writes records,
// and maps keyed by them, by the names of the program's table
// (ast.Program.Table), whose numbers belong to the program, and that
// lowering the circle, whose rectangles and segments are parsed one at a
// time into one shared table, gives the same program back.
func TestTreeRecordNames(t *testing.T) {
	if _, err := syntax.Parse("STRUCT Q { s String }᛬ print(1)"); err != nil {
		t.Fatal(err)
	}
	prog, err := syntax.Parse("STRUCT P { x Int }᛬ STRUCT Q { p P }᛬ FUNC f(q Q) Int { RETURN q.p.x }᛬ VAR m Map[P][]Q᛬ print(f(Q(P(1))))")
	if err != nil {
		t.Fatal(err)
	}
	tree := FromProgram(prog)
	var texts []string
	for _, it := range tree.Items {
		texts = append(texts, it.Text)
		if it.Child != nil {
			texts = append(texts, it.Child.Label)
		}
		if it.Struct != nil {
			texts = append(texts, it.Struct.Label)
			texts = append(texts, it.Struct.Fields...)
		}
	}
	all := strings.Join(texts, "\n")
	for _, want := range []string{"STRUCT Q", "p P", "FUNC f(q Q) Int", "VAR m Map[P][]Q"} {
		if !strings.Contains(all, want) {
			t.Errorf("tree texts lack %q:\n%s", want, all)
		}
	}
	if strings.Contains(all, "record#") || strings.Contains(all, "invalid") {
		t.Errorf("tree texts hold a record number:\n%s", all)
	}
	if got, want := lowerDiagram(t, layoutForTest(tree)), syntax.Format(prog); got != want {
		t.Errorf("round trip:\n%s\nwant:\n%s", got, want)
	}
}

// TestTreeInterface: an INTERFACE (ADR 0024, 段階 4) goes into the tree
// as text with its method signatures and is refused by the magic circle
// like a CLASS, whichever of the two comes first.
func TestTreeInterface(t *testing.T) {
	for _, src := range []string{
		"INTERFACE Shape { FUNC area() Int }᛬ CLASS Sq { s Int᛬ FUNC area() Int { RETURN SELF.s } }᛬ VAR x Shape = Sq(2)᛬ print(x.area())",
		"CLASS Sq { s Int᛬ FUNC area() Int { RETURN SELF.s } }᛬ INTERFACE Shape { FUNC area() Int }᛬ VAR x Shape = Sq(2)᛬ print(x.area())",
	} {
		prog, err := syntax.Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		tree := FromProgram(prog)
		var all []string
		for _, it := range tree.Items {
			all = append(all, it.Text)
		}
		text := strings.Join(all, "\n")
		for _, want := range []string{"FUNC area() Int᛬", "VAR x Shape = Sq(2)", "x.area()"} {
			if !strings.Contains(text, want) {
				t.Errorf("tree texts lack %q:\n%s", want, text)
			}
		}
		_, err = LowerDiagram(layoutForTest(tree))
		want := "cannot hold a CLASS yet"
		if strings.HasPrefix(src, "INTERFACE") {
			want = "cannot hold an INTERFACE yet"
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("LowerDiagram error = %v, want %q", err, want)
		}
	}
}
