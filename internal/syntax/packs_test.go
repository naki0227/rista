package syntax

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
)

var updatePacks = flag.Bool("update", false, "rewrite testdata/packs/<pack>/*.rist")

func draft(t *testing.T) *lexicon.Pack {
	t.Helper()
	p, ok := lexicon.Get("younger")
	if !ok {
		t.Fatal("no pack younger")
	}
	return p
}

// programs returns the example programs and the compiler's golden
// programs, all in the latin pack.
func programs(t *testing.T) map[string]string {
	t.Helper()
	srcs := map[string]string{}
	for _, pattern := range []string{"../../examples/*.rist", "../compiler/testdata/*.rist"} {
		paths, err := filepath.Glob(pattern)
		if err != nil || len(paths) == 0 {
			t.Fatalf("no programs for %s: %v", pattern, err)
		}
		for _, path := range paths {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			srcs[path] = string(b)
		}
	}
	return srcs
}

func TestDraftTokens(t *testing.T) {
	l := NewLexerIn("", "ᛒᚱᛅᚢᛏᛅ ᛒᛁᚾᛏ ᚼᛅᛁᛚᛏᛅᛚᛅ ᛁᚠ ᛋᛅᛏ ᛫ ᚢᛋᛅᛏ᛬ x1 ᛒ_2 VAR Int", draft(t))
	want := []struct {
		kind Kind
		text string
	}{
		{KwVar, "ᛒᚱᛅᚢᛏᛅ"}, {Ident, "ᛒᛁᚾᛏ"}, {TypeName, "ᚼᛅᛁᛚᛏᛅᛚᛅ"}, {KwIf, "ᛁᚠ"}, {KwTrue, "ᛋᛅᛏ"}, {ItemSep, "᛫"},
		{KwFalse, "ᚢᛋᛅᛏ"}, {StmtEnd, "᛬"}, {Ident, "x1"}, {Ident, "ᛒ_2"}, {Ident, "VAR"}, {Ident, "Int"}, {EOF, ""},
	}
	for i, w := range want {
		tok := l.Next()
		if tok.Kind != w.kind || tok.Text != w.text {
			t.Errorf("token %d = %v %q, want %v %q", i, tok.Kind, tok.Text, w.kind, w.text)
		}
	}
}

func TestPackErrors(t *testing.T) {
	d := draft(t)
	tests := []struct {
		name string
		pack *lexicon.Pack
		src  string
		want string
	}{
		{"latin keyword in the draft", d, "VAR x Int", `1:5: unexpected "x"`},
		{"latin IF in the draft", d, "IF x {}", `1:4: unexpected "x"`},
		{"draft keyword in latin", lexicon.Latin(), "ᛒᚱᛅᚢᛏᛅ x Int", "1:1: unexpected character U+16D2"},
		{"rune outside the alphabet", d, "ᚨᛚ := 1", "1:1: the rune ᚨ (U+16A8) is not in the alphabet of pack younger"},
		{"later rune outside the alphabet", d, "x := ᛒᛪ", "1:6: the rune ᛪ (U+16EA) is not in the alphabet"},
		{"reserved rune", d, "x := ᛮ", "1:6: the rune ᛮ (U+16EE) is reserved"},
		{"reserved rune in a word", d, "ᛒᛰ := 1", "1:1: the rune ᛰ (U+16F0) is reserved"},
		{"mixed scripts", d, "ᛒa := 1", `1:1: the word "ᛒa" mixes runes and Latin letters`},
		{"mixed scripts, Latin first", d, "print(aᛒ)", `1:7: the word "aᛒ" mixes runes and Latin letters`},
		{"separator after a word", d, "ᛒ᛭ := 1", "1:2: unexpected character U+16ED"},
		{"draft ELSE without IF", d, "ᛅᚾᛅᚱᛋ {}", `unexpected "ᛅᚾᛅᚱᛋ"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseIn(tt.src, tt.pack)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("ParseIn(%q) error = %v, want %q", tt.src, err, tt.want)
			}
		})
	}
}

// TestFormatTypesInPack writes every kind of type with the pack's names.
func TestFormatTypesInPack(t *testing.T) {
	src := "VAR a []Int᛬VAR h Heap[Float]᛬VAR s Set[String]᛬VAR m Map[String][]Bool᛬" +
		"FUNC f(x Map[Int]Heap[Int]᛫ y [][]Float) Bool { RETURN TRUE }᛬" +
		"FOR { IF a[0] > 1 { BREAK } ELSE IF FALSE { CONTINUE } ELSE {} }"
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	want := "ᛒᚱᛅᚢᛏᛅ a []ᚼᛅᛁᛚᛏᛅᛚᛅ᛬\nᛒᚱᛅᚢᛏᛅ h ᚼᚱᚢᚴᛅ[ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ]᛬\nᛒᚱᛅᚢᛏᛅ s ᛘᛁᚾᚴᛁ[ᛋᛏᚱᛁᚾᚴᛦ]᛬\nᛒᚱᛅᚢᛏᛅ m ᚢᚬᚱᛒᚢᚾ[ᛋᛏᚱᛁᚾᚴᛦ][]ᚱᚬᚴᛁᛚᛏᛁ᛬\n" +
		"ᚢᛁᚱᚴ f(x ᚢᚬᚱᛒᚢᚾ[ᚼᛅᛁᛚᛏᛅᛚᛅ]ᚼᚱᚢᚴᛅ[ᚼᛅᛁᛚᛏᛅᛚᛅ]᛫ y [][]ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ) ᚱᚬᚴᛁᛚᛏᛁ {\n    ᛋᚴᛁᛚᛅ ᛋᛅᛏ᛬\n}\n" +
		"ᛘᛁᚦᛅᚾ {\n    ᛁᚠ a[0] > 1 {\n        ᛋᛚᛁᛏᛅ᛬\n    } ᛅᚾᛅᚱᛋ ᛁᚠ ᚢᛋᛅᛏ {\n        ᚠᚱᛅᛘ᛬\n    } ᛅᚾᛅᚱᛋ {}\n}\n"
	if got := FormatIn(prog, draft(t)); got != want {
		t.Errorf("FormatIn:\n%s\nwant:\n%s", got, want)
	}
	if got := FormatIn(prog, lexicon.Latin()); got != Format(prog) {
		t.Errorf("FormatIn(latin) differs from Format:\n%s", got)
	}
}

// TestPackFixedPoint: in every pack, formatting a parsed program and
// parsing it again gives the same text.
func TestPackFixedPoint(t *testing.T) {
	for path, src := range programs(t) {
		for _, p := range lexicon.All() {
			text, err := Convert(src, lexicon.Latin(), p)
			if err != nil {
				t.Errorf("%s to %s: %v", path, p.ID, err)
				continue
			}
			prog, err := ParseIn(text, p)
			if err != nil {
				t.Errorf("%s in %s: %v", path, p.ID, err)
				continue
			}
			if again := FormatIn(prog, p); again != text {
				t.Errorf("%s in %s is not a fixed point:\n%s\nthen:\n%s", path, p.ID, text, again)
			}
		}
	}
}

// TestConvertRoundTrip: latin to the draft and back gives the formatted
// latin text, and the draft text has no Latin reserved word left.
func TestConvertRoundTrip(t *testing.T) {
	d := draft(t)
	for path, src := range programs(t) {
		prog, err := Parse(src)
		if err != nil {
			t.Fatal(err)
		}
		text, err := Convert(src, lexicon.Latin(), d)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		back, err := Convert(text, d, lexicon.Latin())
		if err != nil {
			t.Fatalf("%s back: %v", path, err)
		}
		if back != Format(prog) {
			t.Errorf("%s: round trip changed the program:\n%s", path, back)
		}
		l := NewLexerIn("", text, lexicon.Latin())
		for tok := l.Next(); tok.Kind != EOF; tok = l.Next() {
			if tok.Kind != Ident && tok.Kind != TypeName && tok.Kind >= KwVar && tok.Kind <= KwReturn {
				t.Errorf("%s: the draft text still has %q", path, tok.Text)
				break
			}
		}
	}
}

func TestConvertRefuses(t *testing.T) {
	d := draft(t)
	tests := []struct {
		name     string
		src      string
		from, to *lexicon.Pack
		want     string
	}{
		{"same key as a draft word", "sat := 1᛬print(sat)", lexicon.Latin(), d,
			`1:1: cannot convert to pack younger: the identifier "sat" transliterates like the reserved word "ᛋᛅᛏ"`},
		{"same key, later", "x := 1᛬if := x", lexicon.Latin(), d, `1:8: cannot convert to pack younger: the identifier "if"`},
		{"latin reserved word", "VAR := 1᛬print(VAR)", d, lexicon.Latin(),
			`1:1: cannot convert to pack latin: the identifier "VAR" is a reserved word there`},
		{"runes in latin", "ᛒᛁᚾᛏ := 1", d, lexicon.Latin(), "has characters that the pack does not allow"},
		{"parse error first", "VAR x Int", d, lexicon.Latin(), `1:5: unexpected "x"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Convert(tt.src, tt.from, tt.to)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Convert error = %v, want %q", err, tt.want)
			}
		})
	}
	// Into the same pack, an identifier that the lexer accepts stays, even
	// one that transliterates like a reserved word.
	if got, err := Convert("sat := 1᛬ᛁᚠ ᛋᛅᛏ { print(sat) }", d, d); err != nil || got != "sat := 1᛬\nᛁᚠ ᛋᛅᛏ {\n    print(sat)᛬\n}\n" {
		t.Errorf("Convert into the same pack = %q, %v", got, err)
	}
	// Identifiers that are only like a reserved word in another case pass.
	if got, err := Convert("IF2 := 1᛬print(IF2)", lexicon.Latin(), d); err != nil || got != "IF2 := 1᛬\nprint(IF2)᛬\n" {
		t.Errorf("Convert = %q, %v", got, err)
	}
}

func TestParseStmtAndHeaderIn(t *testing.T) {
	d := draft(t)
	s, err := ParseStmtIn("seg", "ᛒᚱᛅᚢᛏᛅ x ᚼᛅᛁᛚᛏᛅᛚᛅ = 2᛬", d)
	if err != nil || FormatStmt(s) != "VAR x Int = 2" {
		t.Errorf("ParseStmtIn = %v, %v", s, err)
	}
	for text, kind := range map[string]HeaderKind{
		"ᛁᚠ x > 1": HeaderIf, "ᛅᚾᛅᚱᛋ": HeaderElse, "ᛅᚾᛅᚱᛋ ᛁᚠ ᛋᛅᛏ": HeaderElseIf, "ᛘᛁᚦᛅᚾ": HeaderFor,
		"ᚢᛁᚱᚴ f(x ᚼᛅᛁᛚᛏᛅᛚᛅ) ᚱᚬᚴᛁᛚᛏᛁ": HeaderFunc,
	} {
		h, ok, err := ParseHeaderIn("seg", text, d)
		if err != nil || !ok || h.Kind != kind {
			t.Errorf("ParseHeaderIn(%q) = %+v, %v, %v", text, h, ok, err)
		}
	}
	if _, ok, err := ParseHeaderIn("seg", "IF x > 1", d); ok || err != nil {
		t.Errorf("a Latin IF is a header in the draft: %v, %v", ok, err)
	}
}

// TestPackGolden compares each example, converted to each pack, with
// testdata/packs/<pack>/<name>.rist (go test -update rewrites them). The
// programs of testdata/pack-sources are converted too: a CLASS cannot be
// drawn in a magic circle yet, so a class program is not one of the
// examples, which the circle tests also read.
func TestPackGolden(t *testing.T) {
	paths, err := filepath.Glob("../../examples/*.rist")
	if err != nil || len(paths) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	more, err := filepath.Glob(filepath.Join("testdata", "pack-sources", "*.rist"))
	if err != nil || len(more) == 0 {
		t.Fatalf("no pack sources: %v", err)
	}
	paths = append(paths, more...)
	for _, p := range lexicon.All() {
		for _, path := range paths {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Convert(string(b), lexicon.Latin(), p)
			if err != nil {
				t.Fatalf("%s: %v", path, err)
			}
			golden := filepath.Join("testdata", "packs", p.ID, filepath.Base(path))
			if *updatePacks {
				if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if got != string(want) {
				t.Errorf("%s differs from %s (run go test -update)", path, golden)
			}
			if prog, err := ParseIn(string(want), p); err != nil || FormatIn(prog, p) != string(want) {
				t.Errorf("%s does not read back: %v", golden, err)
			}
		}
	}
}

// TestRunicTypeNames: a pack that spells the type names too (none does
// yet; ADR 0016 leaves it to the owner) formats and parses every kind of
// type, nested and in a signature, back to the same program.
func TestRunicTypeNames(t *testing.T) {
	var forms [lexicon.NumMeanings]string
	d := draft(t)
	typeForms := map[string]string{"Int": "ᛏᛅᛚᛅ", "Bool": "ᛒᚢᛚ", "String": "ᛋᛏᚱᛁᚾᚴᛦ", "Float": "ᚠᛚᛅᚢᛏᛅ", "Heap": "ᚼᛁᛅᛒ", "Set": "ᛋᛁᛏ", "Map": "ᛘᛅᛒ"}
	for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
		forms[m] = d.Form(m)
		if m.IsType() {
			forms[m] = typeForms[lexicon.Latin().Form(m)]
			if forms[m] == "" {
				t.Fatalf("no test form for %s", lexicon.Latin().Form(m))
			}
		}
	}
	p := lexicon.NewPack("types", lexicon.ScriptYounger, true, forms)
	src := "VAR a [][]Map[Float]Set[Int]᛬VAR h Map[Int]Heap[Int]᛬VAR s String᛬VAR b Bool᛬" +
		"FUNC f(x Map[String][]Float᛫ y Heap[String]) Set[Float] { VAR r Set[Float]᛬ RETURN r }"
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	text := FormatIn(prog, p)
	for latin, rune := range typeForms {
		if !strings.Contains(text, rune) {
			t.Errorf("%s is not spelled %s:\n%s", latin, rune, text)
		}
	}
	if strings.ContainsAny(text, "IFMSH") {
		t.Errorf("a latin type name is left:\n%s", text)
	}
	back, err := ParseIn(text, p)
	if err != nil {
		t.Fatalf("%v\n%s", err, text)
	}
	if Format(back) != Format(prog) {
		t.Errorf("round trip:\n%s\nwant:\n%s", Format(back), Format(prog))
	}
}
