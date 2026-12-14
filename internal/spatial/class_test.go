package spatial

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

// TestTreeClassNames checks that a program with a CLASS keeps its class
// names in the magic-circle tree (the class numbers belong to the program,
// ast.Program.Classes), so lowering the circle reaches the intended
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
