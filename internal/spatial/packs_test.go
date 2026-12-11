package spatial

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// relabel returns d with every segment text and centre text replaced
// through words, which maps latin texts to their draft spelling.
func relabel(d Diagram, words map[string]string) Diagram {
	var out Diagram
	for _, c := range d.Circles {
		c.Segments = append([]Segment(nil), c.Segments...)
		for i := range c.Segments {
			if w, ok := words[c.Segments[i].Text]; ok {
				c.Segments[i].Text = w
			}
		}
		if w, ok := words[c.Label]; ok {
			c.Label = w
		}
		out.Circles = append(out.Circles, c)
	}
	return out
}

// draftWords spells the texts of nested() and the function diagram below
// in the younger-draft pack.
var draftWords = map[string]string{
	"VAR i Int": "ᛒᚱᛅᚢᛏᛅ i Int", "FOR i < 3": "ᛘᛁᚦᛅᚾ i < 3", "IF i == 2": "ᛁᚠ i == 2", "ELSE": "ᛅᚾᛅᚱᛋ",
	"FUNC twice(x Int) Int": "ᚢᛁᚱᚴ twice(x Int) Int", "RETURN x * 2": "ᛋᚴᛁᛚᛅ x * 2",
	"IF x > 1": "ᛁᚠ x > 1", "ELSE IF x == 1": "ᛅᚾᛅᚱᛋ ᛁᚠ x == 1", "b := TRUE": "b := ᛋᛅᛏ", "BREAK": "ᛋᛚᛁᛏᛅ", "FOR": "ᛘᛁᚦᛅᚾ",
}

func funcDiagram() Diagram {
	root := ring("main", 0, 0, 100, []string{"x := 1", "print(twice(x))"}, []float64{150, 270})
	fAt := inside(root, 80, 0.5)
	body := ring("body", fAt.X, fAt.Y, 25, []string{"RETURN x * 2"}, []float64{90})
	body.Label = "FUNC twice(x Int) Int"
	return Diagram{Circles: []Circle{root, body}}
}

// TestDraftCircleLowersLikeLatin: a magic circle labelled in the draft pack
// lowers to the same program as the latin circle.
func TestDraftCircleLowersLikeLatin(t *testing.T) {
	d, _ := lexicon.Get("younger-draft")
	for name, diagram := range map[string]Diagram{"nested": nested(), "func": funcDiagram()} {
		want, err := LowerDiagram(diagram)
		if err != nil {
			t.Fatal(err)
		}
		draft := relabel(diagram, draftWords)
		got, err := LowerDiagramIn(draft, d)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if syntax.Format(got) != syntax.Format(want) {
			t.Errorf("%s lowered:\n%s\nwant:\n%s", name, syntax.Format(got), syntax.Format(want))
		}
		// The latin texts are not reserved words in the draft, nor the
		// other way round.
		if _, err := LowerDiagramIn(diagram, d); err == nil {
			t.Errorf("%s: the draft pack read the latin circle", name)
		}
		if _, err := LowerDiagram(draft); err == nil {
			t.Errorf("%s: the latin pack read the draft circle", name)
		}
	}
}

// TestFromProgramIn writes the circle texts in the pack, and each text reads
// back in that pack.
func TestFromProgramIn(t *testing.T) {
	d, _ := lexicon.Get("younger-draft")
	prog, err := syntax.Parse("FUNC twice(x Int) Int { RETURN x * 2 }᛬x := 1᛬" +
		"FOR { IF x > 1 { BREAK } ELSE IF x == 1 { b := TRUE } ELSE {} }")
	if err != nil {
		t.Fatal(err)
	}
	latin, draft := FromProgram(prog), FromProgramIn(prog, d)
	var walk func(l, r *Tree)
	walk = func(l, r *Tree) {
		if want := draftWords[l.Label]; l.Label != "" && r.Label != want {
			t.Errorf("label %q, want %q", r.Label, want)
		}
		if len(l.Items) != len(r.Items) {
			t.Fatalf("%d items, want %d", len(r.Items), len(l.Items))
		}
		for i := range l.Items {
			if l.Items[i].Child != nil {
				walk(l.Items[i].Child, r.Items[i].Child)
				continue
			}
			want, ok := draftWords[l.Items[i].Text]
			if !ok {
				want = l.Items[i].Text
			}
			if r.Items[i].Text != want {
				t.Errorf("text %q, want %q", r.Items[i].Text, want)
			}
		}
	}
	walk(latin, draft)
	if strings.Contains(draft.Items[0].Child.Label, "FUNC") {
		t.Errorf("the function label is latin: %q", draft.Items[0].Child.Label)
	}
}

// TestFromProgramInConditions: the conditions on the circles of IF, ELSE IF
// and FOR are written in the pack too.
func TestFromProgramInConditions(t *testing.T) {
	d, _ := lexicon.Get("younger-draft")
	prog, err := syntax.Parse("FOR FALSE { IF TRUE { BREAK } ELSE IF FALSE { BREAK } }")
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	var walk func(tr *Tree)
	walk = func(tr *Tree) {
		labels = append(labels, tr.Label)
		for _, it := range tr.Items {
			labels = append(labels, it.Text)
			if it.Child != nil {
				walk(it.Child)
			}
		}
	}
	walk(FromProgramIn(prog, d))
	got := strings.Join(labels, " ")
	for _, want := range []string{"ᛘᛁᚦᛅᚾ ᚱᛅᚾᚴᛏ", "ᛁᚠ ᛋᛅᛏ", "ᛅᚾᛅᚱᛋ ᛁᚠ ᚱᛅᚾᚴᛏ"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in the labels %q", want, got)
		}
	}
	if strings.Contains(got, "TRUE") || strings.Contains(got, "FALSE") {
		t.Errorf("latin words in the labels %q", got)
	}
}
