package spatial

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

// relationCases is testdata/relation-cases.json. The same file is read by
// scripts/check-circle-invariance.mjs, which checks web/geometry.mjs
// against it, so the page and the compiler agree at the tolerance edges.
type relationCases struct {
	Relations []struct {
		Name string
		A, B jsonCircle
		Want string
	}
	Gaps []struct {
		Name   string
		Points []struct{ X, Y float64 }
		At     int // index of the first point too close, or -1
	}
	Parents []struct {
		Name    string
		Circles []jsonCircle
		Parents map[string]*string // as the page draws them (web/geometry.mjs)
		GoError string             // when set, tree refuses the drawing with this error
	}
}

type jsonCircle struct {
	ID     string
	Center struct{ X, Y float64 }
	Radius float64
}

func (j jsonCircle) circle() Circle {
	c := Point{j.Center.X, j.Center.Y}
	return Circle{ID: j.ID, Center: c, Radius: j.Radius, Start: Point{c.X, c.Y - j.Radius}}
}

func loadRelationCases(t *testing.T) relationCases {
	t.Helper()
	data, err := os.ReadFile("testdata/relation-cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases relationCases
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Relations) == 0 || len(cases.Gaps) == 0 || len(cases.Parents) == 0 {
		t.Fatal("relation-cases.json has an empty section")
	}
	return cases
}

func relationName(a, b Circle) string {
	contains, inside, apart := relation(a, b)
	switch {
	case contains:
		return "contains"
	case inside:
		return "inside"
	case apart:
		return "apart"
	}
	return "ambiguous"
}

// TestRelationCases pins containment and separation 1e-9 on either side of
// d + rB·1.15 = rA·0.85 and d = (rA + rB)·1.15, the reading-order gaps at
// 2.99° and 3.01° (and which segment is reported), the choice of the
// smallest containing circle, and a touching pair that the page draws
// unnested while lowering refuses it.
func TestRelationCases(t *testing.T) {
	cases := loadRelationCases(t)
	for _, tc := range cases.Relations {
		if got := relationName(tc.A.circle(), tc.B.circle()); got != tc.Want {
			t.Errorf("%s: relation = %s, want %s", tc.Name, got, tc.Want)
		}
	}
	for _, tc := range cases.Gaps {
		c := Circle{Center: Point{0, 0}, Radius: 100, Start: Point{0, -100}}
		for i, p := range tc.Points {
			c.Segments = append(c.Segments, Segment{ID: "s" + string(rune('1'+i)), At: Point{p.X, p.Y}, Text: "print(1)"})
		}
		_, err := Lower(c)
		if tc.At < 0 {
			if err != nil {
				t.Errorf("%s: Lower error = %v, want none", tc.Name, err)
			}
			continue
		}
		var e *Error
		if want := "s" + string(rune('1'+tc.At)); !errors.As(err, &e) || e.ID != want {
			t.Errorf("%s: Lower error = %v, want one about segment %s", tc.Name, err, want)
		}
	}
	for _, tc := range cases.Parents {
		var d Diagram
		for _, j := range tc.Circles {
			c := j.circle()
			// A segment keeps the outermost circle from being empty.
			c.Segments = []Segment{{ID: c.ID + "-1", At: Point{c.Center.X, c.Center.Y + c.Radius}, Text: "print(1)"}}
			d.Circles = append(d.Circles, c)
		}
		root, err := tree(d)
		if tc.GoError != "" {
			// The page draws it unnested; lowering refuses it.
			if err == nil || !strings.Contains(err.Error(), tc.GoError) {
				t.Errorf("%s: tree error = %v, want %q", tc.Name, err, tc.GoError)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: %v", tc.Name, err)
		}
		got := map[string]*string{root.circle.ID: nil}
		stack := []*node{root}
		for len(stack) > 0 {
			n := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, ch := range n.children {
				id := n.circle.ID
				got[ch.circle.ID] = &id
				stack = append(stack, ch)
			}
		}
		for id, want := range tc.Parents {
			g, ok := got[id]
			if !ok || (g == nil) != (want == nil) || (g != nil && *g != *want) {
				t.Errorf("%s: parent of %s = %v, want %v", tc.Name, id, g, want)
			}
		}
		if len(got) != len(tc.Parents) {
			t.Errorf("%s: %d circles, want %d", tc.Name, len(got), len(tc.Parents))
		}
	}
}
