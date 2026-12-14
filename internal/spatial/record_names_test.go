package spatial

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/syntax"
)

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
