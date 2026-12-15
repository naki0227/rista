package compiler

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/naki0227/rista/internal/ast"
)

// TestRecordTablePerProgram checks that the STRUCTs of one compilation do
// not use up the STRUCTs of the next (ADR 0015, 4): the page compiles a new
// program while the user types STRUCT P { x Int } → { x Int᛬ y Int } …,
// and a test runner compiles many. The table of records belongs to the
// program, so more separate compilations than ast.MaxRecords, each with a
// STRUCT of its own, all compile and run.
func TestRecordTablePerProgram(t *testing.T) {
	for i := range ast.MaxRecords + 1000 {
		name := "P" + strconv.Itoa(i)
		src := "STRUCT " + name + " { x Int }᛬ p := " + name + "(" + strconv.Itoa(i) + ")᛬ print(p.x)"
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("compilation %d: %v", i, err)
		}
		out, err := c.Run()
		if want := strconv.Itoa(i) + "\n"; err != nil || out != want {
			t.Fatalf("compilation %d: Run = %q, %v; want %q", i, out, err, want)
		}
	}
}

// TestKeyedMapTablePerProgram checks the table of the pairs (R, V) of the
// maps keyed by a record (ast/keyed.go) the same way. The records come
// from a pool of 100 + 90 definitions, which a table shared by the
// programs would keep once each, so only the 9,000 different pairs could
// fill it.
func TestKeyedMapTablePerProgram(t *testing.T) {
	for i := range 9000 {
		k, v := "K"+strconv.Itoa(i%100), "V"+strconv.Itoa(i/100)
		src := "STRUCT " + k + " { k Int }᛬ STRUCT " + v + " { v Int }᛬ VAR m Map[" + k + "]" + v + "᛬ m[" + k + "(1)] = " + v + "(" + strconv.Itoa(i) + ")᛬ print(m[" + k + "(1)].v)"
		c, err := Compile(src)
		if err != nil {
			t.Fatalf("compilation %d: %v", i, err)
		}
		out, err := c.Run()
		if want := strconv.Itoa(i) + "\n"; err != nil || out != want {
			t.Fatalf("compilation %d: Run = %q, %v; want %q", i, out, err, want)
		}
	}
}

// TestRecordSameNameTwoPrograms checks two programs that declare a STRUCT
// of one name with different fields, both kept and run in turns: the
// number of the record belongs to the program, so both are record 1, and
// each program reads its own fields, its own C++ and its own names.
func TestRecordSameNameTwoPrograms(t *testing.T) {
	a, err := Compile("STRUCT P { x Int }᛬ p := P(1)᛬ VAR h Heap[P]᛬ push(h᛫ p)᛬ print(p.x)᛬ print(pop(h).x)")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Compile("STRUCT Q { s String }᛬ STRUCT P { s String᛬ q Q᛬ n Int }᛬ p := P(᚛a᚜᛫ Q(᚛b᚜)᛫ 2)᛬ VAR m Map[P]Int᛬ m[p] = 3᛬ print(p.n)᛬ print(p.q.s)᛬ print(m[p])")
	if err != nil {
		t.Fatal(err)
	}
	if a.Info.Records["P"] != b.Info.Records["Q"] {
		t.Errorf("record numbers %d, %d: the first STRUCT of each program is record 1", a.Info.Records["P"], b.Info.Records["Q"])
	}
	for _, tt := range []struct {
		c    *Compiled
		want string
	}{{a, "1\n1\n"}, {b, "2\nb\n3\n"}, {a, "1\n1\n"}} {
		if out, err := tt.c.Run(); err != nil || out != tt.want {
			t.Errorf("Run = %q, %v; want %q", out, err, tt.want)
		}
	}
	if cpp := a.CPP(); !strings.Contains(cpp, "std::int64_t m_x{};") || strings.Contains(cpp, "m_q") {
		t.Errorf("C++ of the first program:\n%s", cpp)
	}
	if cpp := b.CPP(); !strings.Contains(cpp, "r_Q m_q{};") || strings.Contains(cpp, "m_x") {
		t.Errorf("C++ of the second program:\n%s", cpp)
	}
	if got := a.Info.TypeName(ast.ArrayOf(a.Info.Records["P"])); got != "[]P" {
		t.Errorf("TypeName = %q", got)
	}
	if got := b.Info.TypeName(ast.MapOf(ast.Int, b.Info.Records["Q"])); got != "Map[Int]Q" {
		t.Errorf("TypeName = %q", got)
	}
	if _, err := Compile("STRUCT P { x Int }᛬ p := P(1)᛬ print(p.n)"); err == nil || err.Error() != "1:39: P has no field n" {
		t.Errorf("field of another program's P: %v", err)
	}
}

// TestRecordTableOneProgram checks the bound of one program: ast.MaxRecords
// STRUCTs compile, and one more is an error at its name.
func TestRecordTableOneProgram(t *testing.T) {
	var b strings.Builder
	for i := range ast.MaxRecords {
		b.WriteString("STRUCT R" + strconv.Itoa(i) + " { v Int }᛬ ")
	}
	b.WriteString("print(R0(7).v)")
	c, err := Compile(b.String())
	if err != nil {
		t.Fatalf("%d STRUCTs: %v", ast.MaxRecords, err)
	}
	if out, err := c.Run(); err != nil || out != "7\n" {
		t.Fatalf("Run = %q, %v", out, err)
	}
	src := strings.Replace(b.String(), "print(", "STRUCT Z { v Int }᛬ print(", 1)
	_, err = Compile(src)
	at := strings.Index(src, "STRUCT Z") + len("STRUCT ")
	want := "1:" + strconv.Itoa(len([]rune(src[:at]))+1) + ": too many STRUCTs in one program (at most 8191)"
	if err == nil || err.Error() != want {
		t.Errorf("%d STRUCTs: error = %v, want %q", ast.MaxRecords+1, err, want)
	}
}

// TestKeyedMapTableOneProgram checks the bound of the pairs of one
// program: 91 × 91 records make 8,281 different Map[K]V, of which the
// first ast.MaxRecords are allowed.
func TestKeyedMapTableOneProgram(t *testing.T) {
	var b strings.Builder
	for i := range 91 {
		n := strconv.Itoa(i)
		b.WriteString("STRUCT K" + n + " { k Int }᛬ STRUCT V" + n + " { v Int }᛬ ")
	}
	decl := func(i int) string {
		return "VAR m" + strconv.Itoa(i) + " Map[K" + strconv.Itoa(i%91) + "]V" + strconv.Itoa(i/91) + "᛬ "
	}
	for i := range ast.MaxRecords {
		b.WriteString(decl(i))
	}
	ok := b.String() + "print(1)"
	if _, err := Compile(ok); err != nil {
		t.Fatalf("%d maps: %v", ast.MaxRecords, err)
	}
	_, err := Compile(b.String() + decl(ast.MaxRecords) + "print(1)")
	// The error points at the word Map of the type, as the STRUCT error
	// points at the STRUCT's name, not at the token after the type.
	col := utf8.RuneCountInString(b.String()) + 1 + len("VAR m8191 ")
	want := "1:" + strconv.Itoa(col) + ": too many different Map types keyed by a STRUCT in one program (at most 8191)"
	if err == nil || err.Error() != want {
		t.Errorf("%d maps: error = %v, want %q", ast.MaxRecords+1, err, want)
	}
	// The same in a parameter list, where the token after the type is ᛫.
	_, err = Compile(b.String() + "FUNC f(x Map[K1]V90᛫ y Int) {}᛬ print(1)")
	col = utf8.RuneCountInString(b.String()) + 1 + len("FUNC f(x ")
	want = "1:" + strconv.Itoa(col) + ": too many different Map types keyed by a STRUCT in one program (at most 8191)"
	if err == nil || err.Error() != want {
		t.Errorf("parameter: error = %v, want %q", err, want)
	}
}

// TestRecordTableConcurrent compiles and runs programs with STRUCTs and
// maps keyed by them in several goroutines at once; with go test -race it
// checks that compilations share no table.
func TestRecordTableConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				n := strconv.Itoa(g*1000 + i)
				src := "STRUCT P" + n + " { x Int᛬ s String }᛬ STRUCT Q { p P" + n + " }᛬ VAR m Map[P" + n + "]Q᛬ k := P" + n + "(" + n + "᛫ ᚛s᚜)᛬ m[k] = Q(k)᛬ print(m[k].p.x)"
				c, err := Compile(src)
				if err != nil {
					errs <- err.Error()
					return
				}
				if out, err := c.Run(); err != nil || out != n+"\n" {
					errs <- "Run = " + out
					return
				}
				_ = c.CPP()
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}
}
