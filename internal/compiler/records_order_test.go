package compiler

import (
	"cmp"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// rec is a record of TestRecordOrder: STRUCT R { s String᛬ x Int᛬ b Bool }.
type rec struct {
	s string
	x int
	b bool
}

func (r rec) rista() string {
	b := "FALSE"
	if r.b {
		b = "TRUE"
	}
	return "R(᚛" + r.s + "᚜᛫ " + strconv.Itoa(r.x) + "᛫ " + b + ")"
}

func (r rec) line() string {
	return r.s + ":" + strconv.Itoa(r.x) + ":" + strconv.FormatBool(r.b) + "\n"
}

// compareRec is the order of records: the fields in the order of the
// STRUCT, a String by code point and FALSE before TRUE.
func compareRec(p, q rec) int {
	b := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	return cmp.Or(strings.Compare(p.s, q.s), cmp.Compare(p.x, q.x), cmp.Compare(b(p.b), b(q.b)))
}

// TestRecordOrder runs random records through sort, a heap, a set and a
// map in the interpreter and checks the order against compareRec.
func TestRecordOrder(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	words := []string{"", "a", "b", "ab", "ba", "é", "ᚠ"}
	for round := 0; round < 20; round++ {
		n := 1 + r.Intn(40)
		rs := make([]rec, n)
		var b strings.Builder
		b.WriteString("STRUCT R { s String᛬ x Int᛬ b Bool }᛬ VAR a []R᛬ VAR h Heap[R]᛬ VAR q Set[R]᛬ VAR m Map[R]Int᛬ ")
		for i := range rs {
			rs[i] = rec{words[r.Intn(len(words))], r.Intn(5) - 2, r.Intn(2) == 1}
			v := rs[i].rista()
			b.WriteString("push(a᛫ " + v + ")᛬ push(h᛫ " + v + ")᛬ add(q᛫ " + v + ")᛬ m[" + v + "] = get(m᛫ " + v + "᛫ 0) + 1᛬ ")
		}
		show := "print(e.s + ᚛:᚜ + toString(e.x) + ᚛:᚜ + toString(e.b))"
		b.WriteString("sort(a)᛬ FOR e IN a { " + show + " }᛬ print(᚛-᚜)᛬ ")
		b.WriteString("FOR len(h) > 0 { e := pop(h)᛬ " + show + " }᛬ print(᚛-᚜)᛬ ")
		b.WriteString("FOR e IN keys(q) { " + show + "᛬ print(m[e]) }")
		src := strings.ReplaceAll(b.String(), "FOR e IN a {", "VAR i Int᛬ FOR i < len(a) { e := a[i]᛬ i = i + 1᛬")
		src = strings.ReplaceAll(src, "FOR e IN keys(q) {", "ks := keys(q)᛬ VAR j Int᛬ FOR j < len(ks) { e := ks[j]᛬ j = j + 1᛬")
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		out, err := c.Run()
		if err != nil {
			t.Fatalf("%v\n%s", err, src)
		}
		sorted := slices.Clone(rs)
		slices.SortFunc(sorted, compareRec)
		var want strings.Builder
		for _, e := range sorted {
			want.WriteString(e.line())
		}
		want.WriteString("-\n")
		for _, e := range sorted {
			want.WriteString(e.line())
		}
		want.WriteString("-\n")
		for i, e := range sorted {
			if i > 0 && compareRec(sorted[i-1], e) == 0 {
				continue
			}
			count := 0
			for _, f := range rs {
				if compareRec(e, f) == 0 {
					count++
				}
			}
			want.WriteString(e.line() + strconv.Itoa(count) + "\n")
		}
		if out != want.String() {
			t.Fatalf("round %d: got\n%s\nwant\n%s\n%s", round, out, want.String(), src)
		}
	}
}
