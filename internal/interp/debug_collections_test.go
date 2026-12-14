//go:build ristadebug

package interp

import (
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// lastVars steps src to its end and returns the variables of the top
// level at the last pause, as "name=value" lines, shown at width.
func lastVars(t *testing.T, src string, width int) string {
	t.Helper()
	prog, info := load(t, src)
	s, err := Debug(prog, info, "", DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	var last []string
	for !s.Done() {
		last = last[:0]
		fs := s.Frames(width, 1)
		for _, v := range fs[len(fs)-1].Vars {
			last = append(last, v.Name+"="+v.Value)
		}
		s.Step(1)
	}
	if s.Err() != nil {
		t.Fatalf("%s: %v", src, s.Err())
	}
	return strings.Join(last, "\n")
}

// TestShowCollections: a Heap in the order it is stored, a Set and a Map
// in the order of their keys, the size first; a deleted key is not shown.
func TestShowCollections(t *testing.T) {
	src := `VAR h Heap[Int]᛬ push(h᛫ 5)᛬ push(h᛫ 1)᛬ push(h᛫ 3)᛬ push(h᛫ 0)᛬
VAR s Set[Int]᛬ add(s᛫ 5)᛬ add(s᛫ -1)᛬ add(s᛫ 3)᛬ delete(s᛫ 3)᛬ add(s᛫ 9)᛬
VAR m Map[String]Float᛬ m[᚛b᚜] = 2.5᛬ m[᚛a\᚜᚜] = -0.5᛬ m[᚛c᚜] = 1.0᛬ delete(m᛫ ᚛c᚜)᛬
VAR z []Int᛬ VAR g Map[Int][]Int᛬ g[2] = [7᛫ 8]᛬ g[1] = z᛬
VAR e Set[String]᛬
print(0)`
	want := `h=(size 4) [0 1 3 5]
s=(size 3) {-1 5 9}
m=(size 2) {᚛a\᚜᚜: -0.5 ᚛b᚜: 2.5}
z=[]
g=(size 2) {1: [] 2: [7 8]}
e=(size 0) {}`
	if got := lastVars(t, src, 60); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestShowCollectionCut: a long Set or Map is cut at the width, after the
// size, and only the keys that fit are visited, so a pause stays fast.
func TestShowCollectionCut(t *testing.T) {
	big, read := newSet(ast.Int, ""), 0
	for k := range 1 << 20 {
		big.add(value{i: int64(k)}, &read)
	}
	for _, tt := range []struct {
		width int
		want  string
	}{
		{30, "(size 1048576) {0 1 2 3 4 5 6…"},
		{17, "(size 1048576) {…"},
		{8, "(size 1…"},
	} {
		if got := show(value{a: big}, ast.SetOf(ast.Int), tt.width); got != tt.want {
			t.Errorf("width %d: %q, want %q", tt.width, got, tt.want)
		}
	}
	// The cut must not depend on the tree's shape: the walk visits the
	// keys in order, whatever the root is.
	m := newCollection(ast.MapOf(ast.Int, ast.String), nil)
	for _, k := range []int64{50, 20, 80, 10, 30, 70, 90} {
		m.add(value{i: k}, &read)
		m.tree.vals.push(value{s: box("")})
	}
	if got := show(value{a: m}, ast.MapOf(ast.Int, ast.String), 26); got != "(size 7) {10: ᚛᚜ 20: ᚛᚜ 3…" {
		t.Errorf("map cut: %q", got)
	}
}

// TestShowRecords: a record with its fields in the order of the STRUCT, a
// field that is a record nested, and an array of records.
func TestShowRecords(t *testing.T) {
	src := `STRUCT P { x Int᛬ s String }᛬ STRUCT E { p P᛬ w Float᛬ ok Bool }᛬
VAR z E᛬ e := E(P(3᛫ ᚛a᚜)᛫ -0.5᛫ TRUE)᛬ ps := [e.p᛫ z.p]᛬
print(0)`
	want := `z=E{p: P{x: 0 s: ᚛᚜} w: 0 ok: false}
e=E{p: P{x: 3 s: ᚛a᚜} w: -0.5 ok: true}
ps=[P{x: 3 s: ᚛a᚜} P{x: 0 s: ᚛᚜}]`
	if got := lastVars(t, src, 60); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if got := lastVars(t, src, 12); !strings.HasPrefix(got, "z=E{p: P{x: 0…\n") {
		t.Errorf("cut: got\n%s", got)
	}
}

// TestShowObjects: an object shows its class without its fields, which
// may hold the object itself (ADR 0024, 段階 1), and NIL shows as NIL.
func TestShowObjects(t *testing.T) {
	src := `CLASS N { v Int᛬ next N }᛬ VAR z N᛬ n := N(1᛫ z)᛬ n.next = n᛬ ns := [n᛫ z]᛬
print(0)`
	want := `z=NIL
n=N{…}
ns=[N{…} NIL]`
	if got := lastVars(t, src, 60); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// TestShowOrderedRecords: heaps, sets and maps of records (ADR 0015,
// stage 3) show their records like an array does.
func TestShowOrderedRecords(t *testing.T) {
	src := `STRUCT P { x Int᛬ s String }᛬
VAR h Heap[P]᛬ push(h᛫ P(2᛫ ᚛b᚜))᛬ push(h᛫ P(1᛫ ᚛a᚜))᛬
VAR q Set[P]᛬ add(q᛫ P(2᛫ ᚛b᚜))᛬ add(q᛫ P(1᛫ ᚛a᚜))᛬
VAR m Map[P]Int᛬ m[P(1᛫ ᚛a᚜)] = 7᛬
print(0)`
	got := lastVars(t, src, 200)
	for _, want := range []string{"P{x: 1 s: ᚛a᚜}", "P{x: 2 s: ᚛b᚜}", "7"} {
		if !strings.Contains(got, want) {
			t.Errorf("got\n%s\nwant it to contain %s", got, want)
		}
	}
}
