package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// draftFizz is a program in the younger-draft pack (ADR 0016).
const draftFizz = "ᛒᚱᛅᚢᛏᛅ i Int᛬ ᛘᛁᚦᛅᚾ i < 3 { i = i + 1᛬ ᛁᚠ i == 2 { ᚠᚱᛅᛘ } ᛅᚾᛅᚱᛋ { print(i > 2 == ᛋᛅᛏ) } }"

func TestPacksCommand(t *testing.T) {
	code, out, errOut := call(t, "", "packs")
	want := "ID             SCRIPT   STATUS\n" +
		"latin          latin    stable\n" +
		"younger-draft  younger  draft (試案)\n"
	if code != 0 || out != want || errOut != "" {
		t.Errorf("got %d %q %q", code, out, errOut)
	}
}

func TestPackFlag(t *testing.T) {
	if code, out, errOut := call(t, "", "run", "-pack", "younger-draft", "-"); code != 1 || out != "" || !strings.Contains(errOut, "empty input") {
		t.Errorf("empty: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := call(t, draftFizz, "run", "-pack", "younger-draft", "-"); code != 0 || out != "false\ntrue\n" || errOut != "" {
		t.Errorf("run: %d %q %q", code, out, errOut)
	}
	if code, out, errOut := call(t, draftFizz, "check", "-pack=younger-draft", "-"); code != 0 || out != "" || errOut != "" {
		t.Errorf("check: %d %q %q", code, out, errOut)
	}
	if code, out, _ := call(t, draftFizz, "cpp", "-pack", "younger-draft", "-"); code != 0 || !strings.Contains(out, "int main()") {
		t.Errorf("cpp: %d %q", code, out)
	}
	// The same program, written in latin, gives the same C++ but for the
	// positions in its messages: the reserved words differ in length.
	latin := "VAR i Int᛬ FOR i < 3 { i = i + 1᛬ IF i == 2 { CONTINUE } ELSE { print(i > 2 == TRUE) } }"
	_, want, _ := call(t, latin, "cpp", "-")
	pos := regexp.MustCompile(`"[0-9]+:[0-9]+"`)
	if _, got, _ := call(t, draftFizz, "cpp", "-pack", "younger-draft", "-"); pos.ReplaceAllString(got, "") != pos.ReplaceAllString(want, "") {
		t.Errorf("cpp differs between packs:\n%s\n%s", got, want)
	}
	// Without -pack the source is latin, so runic reserved words are errors.
	if code, _, errOut := call(t, draftFizz, "check", "-"); code != 1 || !strings.HasPrefix(errOut, "<stdin>:1:1: unexpected character U+16D2, expected a statement") {
		t.Errorf("latin default: %d %q", code, errOut)
	}
	// A latin reserved word is not one in the draft.
	if code, _, errOut := call(t, "VAR x Int", "check", "-pack", "younger-draft", "-"); code != 1 || !strings.HasPrefix(errOut, "<stdin>:1:5: unexpected \"x\"") {
		t.Errorf("latin in the draft: %d %q", code, errOut)
	}
	if code, out, errOut := call(t, "print(1)", "run", "-pack", "latin", "-"); code != 0 || out != "1\n" || errOut != "" {
		t.Errorf("explicit latin: %d %q %q", code, out, errOut)
	}
}

func TestFmtPack(t *testing.T) {
	const canonical = "ᛒᚱᛅᚢᛏᛅ i Int᛬\nᛘᛁᚦᛅᚾ i < 3 {\n    i = i + 1᛬\n    ᛁᚠ i == 2 {\n        ᚠᚱᛅᛘ᛬\n    } ᛅᚾᛅᚱᛋ {\n        print(i > 2 == ᛋᛅᛏ)᛬\n    }\n}\n"
	if code, out, errOut := call(t, draftFizz, "fmt", "-pack", "younger-draft", "-"); code != 0 || out != canonical || errOut != "" {
		t.Errorf("fmt in the draft: %d %q %q", code, out, errOut)
	}
	code, latin, errOut := call(t, draftFizz, "fmt", "-pack", "younger-draft", "-to", "latin", "-")
	const wantLatin = "VAR i Int᛬\nFOR i < 3 {\n    i = i + 1᛬\n    IF i == 2 {\n        CONTINUE᛬\n    } ELSE {\n        print(i > 2 == TRUE)᛬\n    }\n}\n"
	if code != 0 || latin != wantLatin || errOut != "" {
		t.Errorf("to latin: %d %q %q", code, latin, errOut)
	}
	// -pack defaults to latin, so -to alone converts from latin.
	if code, out, errOut := call(t, latin, "fmt", "-to", "younger-draft", "-"); code != 0 || out != canonical || errOut != "" {
		t.Errorf("from latin: %d %q %q", code, out, errOut)
	}
	if code, out, _ := call(t, latin, "fmt", "-to", "latin", "-"); code != 0 || out != latin {
		t.Errorf("latin to latin: %d %q", code, out)
	}
}

// TestFmtConvertExamples converts every example to each pack and back.
func TestFmtConvertExamples(t *testing.T) {
	paths, err := filepath.Glob("../../examples/*.rist")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		code, draft, errOut := call(t, string(src), "fmt", "-to", "younger-draft", "-")
		if code != 0 {
			t.Errorf("%s: %d %q", path, code, errOut)
			continue
		}
		if code, back, errOut := call(t, draft, "fmt", "-pack", "younger-draft", "-to", "latin", "-"); code != 0 || back != string(src) {
			t.Errorf("%s: round trip %d %q\n%s", path, code, errOut, back)
		}
		input, _ := os.ReadFile(strings.TrimSuffix(path, ".rist") + ".in")
		dir := t.TempDir()
		file := filepath.Join(dir, "draft.rist")
		if err := os.WriteFile(file, []byte(draft), 0o644); err != nil {
			t.Fatal(err)
		}
		_, want, _ := call(t, string(input), "run", path)
		if code, got, errOut := call(t, string(input), "run", "-pack", "younger-draft", file); code != 0 || got != want {
			t.Errorf("%s: run in the draft %d %q %q, want %q", path, code, got, errOut, want)
		}
	}
}

func TestConvertRefused(t *testing.T) {
	tests := []struct{ src, args, want string }{
		{"if := 1᛬ print(if)", "-to younger-draft",
			`<stdin>:1:1: cannot convert to pack younger-draft: the identifier "if" transliterates like the reserved word "ᛁᚠ"; rename it first` + "\n"},
		{"x := 1᛬ sat := 2", "-to younger-draft",
			`<stdin>:1:9: cannot convert to pack younger-draft: the identifier "sat" transliterates like the reserved word "ᛋᛅᛏ"; rename it first` + "\n"},
		{"ᛒᛁᚾᛏ := 1᛬ print(ᛒᛁᚾᛏ)", "-pack younger-draft -to latin",
			`<stdin>:1:1: cannot convert to pack latin: the identifier "ᛒᛁᚾᛏ" has characters that the pack does not allow in an identifier` + "\n"},
		{"VAR x Int", "-pack younger-draft -to latin", `<stdin>:1:5: unexpected "x"`},
	}
	for _, tt := range tests {
		args := append([]string{"fmt"}, strings.Fields(tt.args)...)
		code, out, errOut := call(t, tt.src, append(args, "-")...)
		if code != 1 || out != "" || !strings.HasPrefix(errOut, tt.want) {
			t.Errorf("%q %s: %d %q %q", tt.src, tt.args, code, out, errOut)
		}
	}
}

func TestPackUsageErrors(t *testing.T) {
	const list = "the packs are latin, younger-draft (see rista packs)\n"
	tests := []struct {
		args []string
		msg  string // the line before the usage, "" for none
	}{
		{[]string{"run", "-pack", "elder", "-"}, `rista: unknown pack "elder"; ` + list},
		{[]string{"fmt", "-pack", "latin", "-to", "Latin", "-"}, `rista: unknown pack "Latin"; ` + list},
		{[]string{"fmt", "-to", "", "-"}, `rista: unknown pack ""; ` + list},
		{[]string{"run", "-to", "latin", "-"}, "rista: -to is only for fmt\n"},
		{[]string{"cpp", "-to", "younger-draft", "-"}, "rista: -to is only for fmt\n"},
		{[]string{"run", "-pack"}, "rista: flag needs an argument: -pack\n"},
		{[]string{"check", "-lang", "latin", "-"}, "rista: flag provided but not defined: -lang\n"},
		{[]string{"run", "-", "-pack", "latin"}, ""},
		{[]string{"run", "-pack", "latin"}, ""},
		{[]string{"run", "-h"}, ""},
		{[]string{"packs", "-"}, "rista: packs takes no arguments\n"},
		{[]string{"packs", "-pack", "latin"}, "rista: packs takes no arguments\n"},
	}
	for _, tt := range tests {
		code, out, errOut := call(t, "print(1)", tt.args...)
		if code != 2 || out != "" || errOut != tt.msg+usage+"\n" {
			t.Errorf("%v: %d %q %q", tt.args, code, out, errOut)
		}
	}
}
