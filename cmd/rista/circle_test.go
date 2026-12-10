package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const goldens = "../../internal/circlefile/testdata/ok/"

// A magic-circle file runs, checks, compiles and formats as the linear program it was drawn from
// (ADR 0017, 段階 4). Its pack comes from the file, so no -pack is needed.
func TestCircleFile(t *testing.T) {
	names, _ := filepath.Glob(goldens + "*.ristc")
	if len(names) < 6 {
		t.Fatalf("goldens: %d", len(names))
	}
	pos := regexp.MustCompile(`"[^"]*[0-9]+:[0-9]+"`)
	for _, name := range names {
		linear := strings.TrimSuffix(name, ".ristc") + ".rist"
		pack := "latin"
		if strings.Contains(name, "younger") {
			pack = "younger-draft"
		}
		input := ""
		if strings.Contains(name, "strings") {
			input = "ᚱᛁᛊᛏᚨ 2026\n"
		}
		_, wantOut, wantErr := call(t, input, "run", "-pack", pack, linear)
		code, out, errOut := call(t, input, "run", name)
		if code != 0 || out != wantOut || errOut != "" || wantErr != "" {
			t.Errorf("%s run: %d %q %q (linear %q %q)", name, code, out, errOut, wantOut, wantErr)
		}
		if code, out, errOut := call(t, "", "check", name); code != 0 || out != "" || errOut != "" {
			t.Errorf("%s check: %d %q %q", name, code, out, errOut)
		}
		// The C++ is the same but for the positions in its messages, which name segments.
		_, wantCPP, _ := call(t, "", "cpp", "-pack", pack, linear)
		if code, out, _ := call(t, "", "cpp", name); code != 0 || pos.ReplaceAllString(out, "") != pos.ReplaceAllString(wantCPP, "") {
			t.Errorf("%s cpp differs", name)
		}
		_, wantFmt, _ := call(t, "", "fmt", "-pack", pack, linear)
		if code, out, errOut := call(t, "", "fmt", "-linear", name); code != 0 || out != wantFmt {
			t.Errorf("%s fmt -linear: %d %q %q, want %q", name, code, out, errOut, wantFmt)
		}
		file, _ := os.ReadFile(name)
		if code, out, errOut := call(t, "", "fmt", name); code != 0 || out != string(file) {
			t.Errorf("%s fmt: %d %q", name, code, errOut)
		}
		if code, _, errOut := call(t, input, "run", "-pack", pack, name); code != 0 || errOut != "" {
			t.Errorf("%s -pack %s: %d %q", name, pack, code, errOut)
		}
	}
}

func TestCircleFileRefuses(t *testing.T) {
	fizz := goldens + "fizzbuzz.ristc"
	for _, c := range []struct {
		args []string
		code int
		err  string
	}{
		{[]string{"run", "-pack", "younger-draft", fizz}, 2, "rista: " + fizz + " is written in pack latin, but -pack is younger-draft; leave -pack out or give -pack latin\n"},
		{[]string{"fmt", "-to", "younger-draft", fizz}, 2, "rista: -to is not for magic-circle files; fmt -linear prints the program, which fmt -to can convert\n"},
		{[]string{"fmt", "-linear", goldens + "fizzbuzz.rist"}, 2, "rista: -linear is only for fmt of a magic-circle file (.ristc)\n"},
		{[]string{"run", "-linear", fizz}, 2, "rista: -linear is only for fmt of a magic-circle file (.ristc)\n"},
		{[]string{"run", "missing.ristc"}, 1, "missing.ristc: open missing.ristc: "}, // the rest is the OS's words,
	} {
		code, out, errOut := call(t, "", c.args...)
		if code != c.code || out != "" || !strings.HasPrefix(errOut, c.err) {
			t.Errorf("%v: %d %q %q, want %d %q", c.args, code, out, errOut, c.code, c.err)
		}
	}
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	auto := write("auto.ristc", `{"format": "rista-circle", "version": 0, "pack": "auto", "circles": []}`)
	if code, _, errOut := call(t, "", "run", auto); code != 1 || errOut != auto+": the pack must be named; \"auto\" is not allowed in a file\n" {
		t.Errorf("auto: %d %q", code, errOut)
	}
	// A draft opens and formats, but does not run: it has no circle.
	empty := write("empty.ristc", `{"format": "rista-circle", "version": 0, "pack": "latin", "circles": []}`)
	if code, out, _ := call(t, "", "fmt", empty); code != 0 || out != "{\n  \"format\": \"rista-circle\",\n  \"version\": 0,\n  \"pack\": \"latin\",\n  \"circles\": []\n}\n" {
		t.Errorf("draft fmt: %d %q", code, out)
	}
	if code, _, errOut := call(t, "", "run", empty); code != 1 || errOut != empty+": circle: no circles\n" {
		t.Errorf("draft run: %d %q", code, errOut)
	}
	// A runtime error names the segment.
	src := `{"format": "rista-circle", "version": 0, "pack": "latin", "circles": [{"id": "c1", "center": {"x": 0, "y": 0}, "radius": 100, "start": {"x": 0, "y": -100}, "segments": [{"id": "s1", "x": 100, "y": 0, "text": "print(readInt())"}]}]}`
	if code, _, errOut := call(t, "", "run", write("read.ristc", src)); code != 1 || !strings.Contains(errOut, "read.ristc: s1:1:") {
		t.Errorf("runtime: %d %q", code, errOut)
	}
}
