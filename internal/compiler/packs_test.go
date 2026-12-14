package compiler

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
	"github.com/naki0227/rista/internal/syntax"
)

// TestPackEquivalence converts every example and golden program to each
// pack and checks that the program means the same (ADR 0016, 段階 1): the
// same AST apart from positions (compared as latin text), the same output
// and runtime error from the interpreter, and the same generated C++.
//
// Runtime errors and the C++ carry source positions. Both texts are laid
// out by the formatter, so the lines agree; the columns differ where a
// reserved word has another length in the pack (ᛋᚴᛁᛚᛅ has five letters,
// RETURN six), so the columns are masked before comparing.
func TestPackEquivalence(t *testing.T) {
	var paths []string
	for _, pattern := range []string{"../../examples/*.rist", "testdata/*.rist"} {
		p, err := filepath.Glob(pattern)
		if err != nil || len(p) == 0 {
			t.Fatalf("no programs for %s: %v", pattern, err)
		}
		paths = append(paths, p...)
	}
	for _, path := range paths {
		src := readFile(t, path)
		input := ""
		if b, err := os.ReadFile(strings.TrimSuffix(path, ".rist") + ".in"); err == nil {
			input = string(b)
		}
		// Conversion lays the program out again, so the latin baseline is the
		// formatted program: positions then agree in lines.
		formatted, err := syntax.Convert(src, lexicon.Latin(), lexicon.Latin())
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		base, err := Compile(formatted)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		wantOut, wantErr := base.RunInput(input)
		for _, p := range lexicon.All() {
			text, err := syntax.Convert(src, lexicon.Latin(), p)
			if syntax.NoSpellingYet(err) { // a CLASS in the younger pack (ADR 0024, D0024-13)
				continue
			}
			if err != nil {
				t.Errorf("%s to %s: %v", path, p.ID, err)
				continue
			}
			c, err := CompileIn(text, p)
			if err != nil {
				t.Errorf("%s in %s: %v", path, p.ID, err)
				continue
			}
			if got, want := syntax.Format(c.Program), syntax.Format(base.Program); got != want {
				t.Errorf("%s in %s: different AST:\n%s", path, p.ID, got)
			}
			out, runErr := c.RunInput(input)
			if out != wantOut || maskCols(errText(runErr)) != maskCols(errText(wantErr)) {
				t.Errorf("%s in %s: output %q, %v; want %q, %v", path, p.ID, out, runErr, wantOut, wantErr)
			}
			if maskCols(c.CPP()) != maskCols(base.CPP()) {
				t.Errorf("%s in %s: different C++", path, p.ID)
			}
			if p == lexicon.Latin() && (c.CPP() != base.CPP() || errText(runErr) != errText(wantErr)) {
				t.Errorf("%s: the latin pack changed a position", path)
			}
		}
	}
}

// cols matches a position line:column at the start of an error or quoted
// in the C++.
var cols = regexp.MustCompile(`(^|")([0-9]+):[0-9]+([:"])`)

func maskCols(s string) string { return cols.ReplaceAllString(s, "$1$2:_$3") }

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestCompileInErrors: a program is read in the pack it is compiled in.
func TestCompileInErrors(t *testing.T) {
	d, _ := lexicon.Get("younger")
	if _, err := CompileIn("VAR x Int = 1᛬print(x)", d); err == nil {
		t.Error("the draft pack read the latin VAR")
	}
	if _, err := CompileIn("ᛒᚱᛅᚢᛏᛅ x Int = 1᛬print(x)", lexicon.Latin()); err == nil {
		t.Error("the latin pack read the draft VAR")
	}
	c, err := CompileIn("ᛒᚱᛅᚢᛏᛅ ᛏᛅᛚᛅ ᚼᛅᛁᛚᛏᛅᛚᛅ = 41᛬ᛁᚠ ᛋᛅᛏ { ᛏᛅᛚᛅ = ᛏᛅᛚᛅ + 1 }᛬print(ᛏᛅᛚᛅ)", d)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.Run(); out != "42\n" || err != nil {
		t.Errorf("Run = %q, %v", out, err)
	}
	// A runic identifier becomes a valid C++ name, like any other name.
	if cpp := c.CPP(); !strings.Contains(cpp, "41") {
		t.Errorf("C++ lost the program:\n%s", cpp)
	}
}
