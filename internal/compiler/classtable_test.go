package compiler

import (
	"strconv"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/ast"
)

// TestClassTablePerProgram checks that the classes of one compilation do
// not use up the classes of the next (ADR 0024, 段階 1): a long-lived
// process, such as the page while the user types N, No, Nod, Node, compiles
// many programs, each declaring classes of new names. The table belongs to
// the program, so 5,000 separate compilations, more than ast.MaxClasses,
// all declare their class and run.
func TestClassTablePerProgram(t *testing.T) {
	for i := range 5000 {
		name := "C" + strconv.Itoa(i)
		src := "CLASS " + name + " { v Int᛬ next " + name + " }᛬ a := " + name + "(" + strconv.Itoa(i) + "᛫ NIL)᛬ print(a.v)"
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

// TestClassSameNameTwoPrograms checks that two programs may declare a
// class of one name with different fields, compiled one after the other
// and both kept: each program reads its own fields.
func TestClassSameNameTwoPrograms(t *testing.T) {
	a, err := Compile("CLASS P { x Int }᛬ p := P(1)᛬ print(p.x)")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Compile("CLASS Q { s String }᛬ CLASS P { s String᛬ q Q᛬ n Int }᛬ p := P(᚛a᚜᛫ NIL᛫ 2)᛬ print(p.n)")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		c    *Compiled
		want string
	}{{a, "1\n"}, {b, "2\n"}, {a, "1\n"}} {
		if out, err := tt.c.Run(); err != nil || out != tt.want {
			t.Errorf("Run = %q, %v; want %q", out, err, tt.want)
		}
	}
	if _, err := Compile("CLASS P { x Int }᛬ p := P(1)᛬ print(p.s)"); err == nil || err.Error() != "1:38: P has no field s" {
		t.Errorf("field of another program's P: %v", err)
	}
}

// TestClassTableOneProgram checks the bound of one program: ast.MaxClasses
// classes compile, and one more is an error at its declaration.
func TestClassTableOneProgram(t *testing.T) {
	var b strings.Builder
	for i := range ast.MaxClasses {
		b.WriteString("CLASS C" + strconv.Itoa(i) + " { v Int }᛬ ")
	}
	b.WriteString("print(C0(7).v)")
	c, err := Compile(b.String())
	if err != nil {
		t.Fatalf("%d classes: %v", ast.MaxClasses, err)
	}
	if out, err := c.Run(); err != nil || out != "7\n" {
		t.Fatalf("Run = %q, %v", out, err)
	}
	src := strings.Replace(b.String(), "print(", "CLASS Z { v Int }᛬ print(", 1)
	_, err = Compile(src)
	if want := "too many CLASSes in one program (at most " + strconv.Itoa(ast.MaxClasses) + ")"; err == nil || !strings.HasSuffix(err.Error(), want) {
		t.Errorf("%d classes: error = %v, want %q", ast.MaxClasses+1, err, want)
	}
}

// TestClassKeyedMapPair checks two programs whose maps keyed by a STRUCT
// hold classes of one number but different names and fields: both maps
// are pair 1 of their program's table (ast/keyed.go), which keeps only
// the class's number, and each program reads the class with its own table.
func TestClassKeyedMapPair(t *testing.T) {
	const k = "STRUCT K { k Int }᛬ "
	a, err := Compile(k + "CLASS X { v Int }᛬ VAR m Map[K]X᛬ m[K(1)] = X(5)᛬ print(m[K(1)].v)")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Compile(k + "CLASS Y { s String᛬ n Int }᛬ VAR m Map[K]Y᛬ m[K(1)] = Y(᚛y᚜᛫ 6)᛬ print(m[K(1)].n)")
	if err != nil {
		t.Fatal(err)
	}
	if b.Info.Table.Classes[0] != "Y" || a.Info.Table.Classes[0] != "X" {
		t.Fatalf("class tables %q, %q", a.Info.Table.Classes, b.Info.Table.Classes)
	}
	for _, tt := range []struct {
		c    *Compiled
		want string
	}{{a, "5\n"}, {b, "6\n"}, {a, "5\n"}} {
		if out, err := tt.c.Run(); err != nil || out != tt.want {
			t.Errorf("Run = %q, %v; want %q", out, err, tt.want)
		}
	}
	if _, err := Compile(k + "CLASS X { v Int }᛬ VAR m Map[K]X᛬ print(m[K(1)].n)"); err == nil || !strings.HasSuffix(err.Error(), "X has no field n") {
		t.Errorf("field of the other program's class: %v", err)
	}
}

// TestClassTableUsedBeforeOverLimit checks that a class past ast.MaxClasses
// that is used before its CLASS is reported as one too many, not as an
// undefined type.
func TestClassTableUsedBeforeOverLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("VAR z Z᛬ ")
	for i := range ast.MaxClasses {
		b.WriteString("CLASS C" + strconv.Itoa(i) + " { v Int }᛬ ")
	}
	b.WriteString("CLASS Z { v Int }᛬ print(1)")
	_, err := Compile(b.String())
	if want := "too many CLASSes in one program (at most " + strconv.Itoa(ast.MaxClasses) + ")"; err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("error = %v, want %q", err, want)
	}
}
