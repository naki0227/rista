package recogeval

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// fullRun says whether the long evaluation runs: every program that
// compiles in internal/compiler/testdata and five seeds
// (RISTA_RECOG_FULL=1). The default is the examples and two seeds.
func fullRun() bool { return os.Getenv("RISTA_RECOG_FULL") == "1" }

func confusions(t testing.TB) []Confusion {
	t.Helper()
	b, err := os.ReadFile("testdata/confusions.tsv")
	if err != nil {
		t.Fatal(err)
	}
	c, err := ParseConfusions(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// rings are short programs of 2 or 3 print statements, n of them. In the
// dense layout they are tight rings in which honest position noise can swap
// two anchors into another valid program, which longer programs almost never
// show: some other anchor leaves its band or its 3° first.
func rings(n int) []string {
	var out []string
	for i := 0; i < n; i++ {
		var st []string
		for j := 0; j < 2+i%2; j++ {
			st = append(st, "print("+strconv.Itoa(10*i+j)+")")
		}
		out = append(out, strings.Join(st, "᛬ ")+"\n")
	}
	return out
}

// records are programs with STRUCTs, which the page draws as rectangles: the
// gate must see their corners and fields too.
var records = []string{
	"STRUCT P { x Int᛬ y Int }᛬ p := P(3᛫ 4)᛬ print(p.x * p.x + p.y * p.y)\n",
	"STRUCT E { to Int᛬ cost Int }᛬ VAR h Heap[E]᛬ push(h᛫ E(2᛫ 5))᛬ push(h᛫ E(1᛫ 7))᛬ print(top(h).to)\n",
	"STRUCT A { n Int }᛬ STRUCT B { a A᛬ ok Bool }᛬ b := B(A(1)᛫ TRUE)᛬ IF b.ok { print(b.a.n) }\n",
	"STRUCT S { name String᛬ k Int }᛬ VAR m Map[Int]S᛬ m[1] = S(᚛a᚜᛫ 2)᛬ print(m[1].name)᛬ print(m[1].k)\n",
}

// programs returns the data set in both packs: the examples (and in the
// full run the compiler's testdata) and the rings. Programs that do not
// compile (the error cases of the compiler tests), programs that a magic
// circle cannot hold yet (a CLASS or an INTERFACE, ADR 0024 段階 5) and
// programs that cannot be converted to a pack are left out and counted in
// skipped.
func programs(t testing.TB, full bool) (progs []Program, skipped []string) {
	t.Helper()
	files, err := filepath.Glob("../../examples/*.rist")
	if err != nil {
		t.Fatal(err)
	}
	if full {
		more, err := filepath.Glob("../compiler/testdata/*.rist")
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, more...)
	}
	sort.Strings(files)
	latin := lexicon.Latin()
	younger, ok := lexicon.Get("younger")
	if !ok {
		t.Fatal("no younger pack")
	}
	type source struct{ name, text string }
	var srcs []source
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		// The name seeds the noise (seedFor), so it is written with / on every OS: on
		// Windows Glob gives ..\..\examples\x.rist, and the data set would differ.
		name := filepath.ToSlash(f)
		srcs = append(srcs, source{strings.Replace(strings.TrimPrefix(name, "../../"), "../", "internal/", 1), string(b)})
	}
	n := 40
	if full {
		n = 100
	}
	for i, r := range rings(n) {
		srcs = append(srcs, source{"ring " + strconv.Itoa(i), r})
	}
	for i, r := range records {
		srcs = append(srcs, source{"record " + strconv.Itoa(i), r})
	}
	for _, sr := range srcs {
		name, b := sr.name, sr.text
		prog, err := syntax.Parse(string(b))
		if err == nil {
			_, err = check.Check(prog)
		}
		if err != nil {
			skipped = append(skipped, name+" (latin: does not compile)")
			continue
		}
		if hasClass(prog) {
			skipped = append(skipped, name+" (a magic circle cannot hold a CLASS or an INTERFACE yet)")
			continue
		}
		progs = append(progs, Program{Name: name, Source: string(b), Pack: latin})
		src, err := syntax.Convert(string(b), latin, younger)
		if err != nil {
			skipped = append(skipped, name+" (younger: "+err.Error()+")")
			continue
		}
		progs = append(progs, Program{Name: name, Source: src, Pack: younger})
	}
	return progs, skipped
}

// hasClass reports whether prog declares a CLASS or an INTERFACE, which a
// magic circle cannot hold yet (internal/spatial refuses it; ADR 0024 段階 5).
func hasClass(prog *ast.Program) bool {
	for _, s := range prog.Stmts {
		switch s.(type) {
		case *ast.ClassDecl, *ast.InterfaceDecl:
			return true
		}
	}
	return false
}
