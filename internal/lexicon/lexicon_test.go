package lexicon_test

import (
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
)

func TestPacks(t *testing.T) {
	if p := lexicon.Latin(); p.ID != "latin" || p.Script != lexicon.ScriptLatin || p.Draft || p.Runic() {
		t.Errorf("Latin() = %+v", p)
	}
	all := lexicon.All()
	if len(all) != 2 || all[0] != lexicon.Latin() {
		t.Fatalf("All() = %v, want latin first and two packs", all)
	}
	p, ok := lexicon.Get("younger-draft")
	if !ok || p != all[1] || !p.Draft || p.Script != lexicon.ScriptYounger || !p.Runic() {
		t.Errorf("Get(younger-draft) = %+v, %v", p, ok)
	}
	for _, id := range []string{"", "elder", "younger", "Latin", "latin "} {
		if _, ok := lexicon.Get(id); ok {
			t.Errorf("Get(%q) found a pack", id)
		}
	}
}

func TestFormLookupRoundTrip(t *testing.T) {
	for _, p := range lexicon.All() {
		for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
			got, ok := p.Lookup(p.Form(m))
			if !ok || got != m {
				t.Errorf("%s: Lookup(Form(%s)) = %s, %v", p.ID, m.Name(), got.Name(), ok)
			}
		}
		if p.Form(lexicon.NumMeanings) != "" || p.Form(255) != "" {
			t.Errorf("%s: Form of a value that is not a meaning is not empty", p.ID)
		}
		for _, w := range []string{"", "x", "print", "var", "If", "ᛁ"} {
			if m, ok := p.Lookup(w); ok {
				t.Errorf("%s: Lookup(%q) = %s", p.ID, w, m.Name())
			}
		}
	}
}

func TestMeaningNames(t *testing.T) {
	for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
		if got, ok := lexicon.ParseMeaning(m.Name()); !ok || got != m {
			t.Errorf("ParseMeaning(%q) = %d, %v", m.Name(), got, ok)
		}
		if m.IsType() != (m >= lexicon.MTypeInt) {
			t.Errorf("%s.IsType() = %v", m.Name(), m.IsType())
		}
	}
	for _, name := range []string{"", "var", "Int", "TYPE_BIGINT"} {
		if _, ok := lexicon.ParseMeaning(name); ok {
			t.Errorf("ParseMeaning(%q) succeeded", name)
		}
	}
	if lexicon.NumMeanings.Name() != "" {
		t.Error("NumMeanings has a name")
	}
}

// TestYoungerDraftSpellings pins the provisional spellings and their keys
// to the table of ADR 0016, 段階 1; the type names stay Latin.
func TestYoungerDraftSpellings(t *testing.T) {
	p, _ := lexicon.Get("younger-draft")
	want := []struct {
		m         lexicon.Meaning
		form, key string
	}{
		{lexicon.MVar, "ᛒᚱᛅᚢᛏᛅ", "brauta"}, {lexicon.MIf, "ᛁᚠ", "if"}, {lexicon.MElse, "ᛅᚾᛅᚱᛋ", "anars"},
		{lexicon.MFor, "ᛘᛁᚦᛅᚾ", "miþan"}, {lexicon.MBreak, "ᛋᛚᛁᛏᛅ", "slita"}, {lexicon.MContinue, "ᚠᚱᛅᛘ", "fram"},
		{lexicon.MFunc, "ᚢᛁᚱᚴ", "uirk"}, {lexicon.MReturn, "ᛋᚴᛁᛚᛅ", "skila"}, {lexicon.MTrue, "ᛋᛅᛏ", "sat"},
		{lexicon.MFalse, "ᚱᛅᚾᚴᛏ", "rankt"},
	}
	for _, w := range want {
		if got := p.Form(w.m); got != w.form || lexicon.Translit(got) != w.key {
			t.Errorf("%s = %q (key %q), want %q (key %q)", w.m.Name(), got, lexicon.Translit(got), w.form, w.key)
		}
	}
	for m := lexicon.MTypeInt; m < lexicon.NumMeanings; m++ {
		if p.Form(m) != lexicon.Latin().Form(m) {
			t.Errorf("%s = %q, want the Latin type name", m.Name(), p.Form(m))
		}
	}
}

func TestIdentRuneBoundaries(t *testing.T) {
	younger, _ := lexicon.Get("younger-draft")
	tests := []struct {
		r                                rune
		latin, younger, letter, reserved bool
	}{
		{'a', true, true, false, false}, {'Z', true, true, false, false}, {'0', true, true, false, false},
		{'_', true, true, false, false}, {'-', false, false, false, false}, {'é', false, false, false, false},
		{0x169F, false, false, false, false}, // ᚟, the last rune of Ogham
		{0x16A0, false, true, true, false},   // ᚠ, the first rune
		{0x16A8, false, false, true, false},  // ᚨ, Elder only
		{0x16E6, false, true, true, false},   // ᛦ
		{0x16EA, false, false, true, false},  // ᛪ, the last rune letter, in no alphabet
		{0x16EB, false, false, false, false}, // ᛫, the item separator
		{0x16ED, false, false, false, false}, // ᛭
		{0x16EE, false, false, false, true},  // ᛮ, kept for numerals
		{0x16F0, false, false, false, true},
		{0x16F8, false, false, false, true},
		{0x1700, false, false, false, false},
	}
	for _, tt := range tests {
		if got := lexicon.Latin().IdentRune(tt.r); got != tt.latin {
			t.Errorf("latin IdentRune(%U) = %v", tt.r, got)
		}
		if got := younger.IdentRune(tt.r); got != tt.younger {
			t.Errorf("younger-draft IdentRune(%U) = %v", tt.r, got)
		}
		if got := lexicon.IsRuneLetter(tt.r); got != tt.letter {
			t.Errorf("IsRuneLetter(%U) = %v", tt.r, got)
		}
		if got := lexicon.IsReservedRune(tt.r); got != tt.reserved {
			t.Errorf("IsReservedRune(%U) = %v", tt.r, got)
		}
	}
}

func TestValidIdent(t *testing.T) {
	younger, _ := lexicon.Get("younger-draft")
	tests := []struct {
		s              string
		latin, younger bool
	}{
		{"x", true, true}, {"_x1", true, true}, {"Int", true, true}, {"", false, false}, {"1x", false, false},
		{"ᛒᚱᛅᚢᛏᛅ", false, true}, {"ᛒ1", false, true}, {"ᛒ_ᛏ", false, true}, {"1ᛒ", false, false},
		{"ᛒa", false, false}, {"aᛒ", false, false}, // mixed scripts
		{"ᚨᛚ", false, false}, // Elder runes
		{"ᛒᛮ", false, false}, // a reserved rune
		{"a b", false, false}, {"a-b", false, false}, {"ᛒ᛫ᛏ", false, false},
	}
	for _, tt := range tests {
		if got := lexicon.Latin().ValidIdent(tt.s); got != tt.latin {
			t.Errorf("latin ValidIdent(%q) = %v", tt.s, got)
		}
		if got := younger.ValidIdent(tt.s); got != tt.younger {
			t.Errorf("younger-draft ValidIdent(%q) = %v", tt.s, got)
		}
	}
}

func TestTranslit(t *testing.T) {
	tests := []struct{ in, want string }{
		{"", ""}, {"abc_XY1", "abc_XY1"}, {"ᛒᚱᛅᚢᛏᛅ", "brauta"}, {"ᛘᛁᚦᛅᚾ", "miþan"}, {"ᛋᛏᚱᛁᚾᚴᛦ", "strinkʀ"},
		{"ᚲ", "k"}, {"ᚴ", "k"}, {"ᛊ", "s"}, {"ᛋ", "s"}, {"ᚹᚨᚱᛁᛏᚢ", "waritu"},
		{"ᛪ", "ᛪ"}, {"a᛫b", "a᛫b"},
	}
	for _, tt := range tests {
		if got := lexicon.Translit(tt.in); got != tt.want {
			t.Errorf("Translit(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
