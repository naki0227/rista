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
	p, ok := lexicon.Get("younger")
	if !ok || p != all[1] || p.Draft || p.Script != lexicon.ScriptYounger || !p.Runic() {
		t.Errorf("Get(younger) = %+v, %v", p, ok)
	}
	for _, id := range []string{"", "elder", "younger-draft", "Younger", "Latin", "latin "} {
		if _, ok := lexicon.Get(id); ok {
			t.Errorf("Get(%q) found a pack", id)
		}
	}
}

func TestFormLookupRoundTrip(t *testing.T) {
	for _, p := range lexicon.All() {
		for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
			if p.Missing(m) { // no spelling yet: nothing to look up (a pending row)
				if p.Form(m) != "" || p == lexicon.Latin() {
					t.Errorf("%s: %s is missing but spelled %q", p.ID, m.Name(), p.Form(m))
				}
				continue
			}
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

// TestYoungerSpellings pins the adopted spellings and their keys to the
// table of ADR 0016, 段階 4, type names included.
func TestYoungerSpellings(t *testing.T) {
	p, _ := lexicon.Get("younger")
	want := []struct {
		m         lexicon.Meaning
		form, key string
	}{
		{lexicon.MVar, "ᛒᚱᛅᚢᛏᛅ", "brauta"}, {lexicon.MIf, "ᛁᚠ", "if"}, {lexicon.MElse, "ᛅᚾᛅᚱᛋ", "anars"},
		{lexicon.MFor, "ᛘᛁᚦᛅᚾ", "miþan"}, {lexicon.MBreak, "ᛋᛚᛁᛏᛅ", "slita"}, {lexicon.MContinue, "ᚠᚱᛅᛘ", "fram"},
		{lexicon.MFunc, "ᚢᛁᚱᚴ", "uirk"}, {lexicon.MReturn, "ᛋᚴᛁᛚᛅ", "skila"}, {lexicon.MStruct, "ᛋᛘᛁᚦ", "smiþ"},
		{lexicon.MClass, "ᚴᚢᚾ", "kun"}, {lexicon.MNil, "ᛁᚴᛁ", "iki"}, {lexicon.MSelf, "ᛋᛁᛅᛚᚠᛦ", "sialfʀ"}, {lexicon.MInterface, "ᚢᛁᚦᛘᚢᛏ", "uiþmut"}, // spelled 2026-12-14 (D0024-13)
		{lexicon.MTrue, "ᛋᛅᛏ", "sat"},
		{lexicon.MFalse, "ᚢᛋᛅᛏ", "usat"}, {lexicon.MTypeInt, "ᚼᛅᛁᛚᛏᛅᛚᛅ", "hailtala"},
		{lexicon.MTypeBool, "ᚱᚬᚴᛁᛚᛏᛁ", "rąkilti"}, {lexicon.MTypeString, "ᛋᛏᚱᛁᚾᚴᛦ", "strinkʀ"},
		{lexicon.MTypeFloat, "ᚠᛚᛅᚢᛏᛁᛏᛅᛚᛅ", "flautitala"}, {lexicon.MTypeHeap, "ᚼᚱᚢᚴᛅ", "hruka"},
		{lexicon.MTypeSet, "ᛘᛁᚾᚴᛁ", "minki"}, {lexicon.MTypeMap, "ᚢᚬᚱᛒᚢᚾ", "uąrbun"},
	}
	if len(want) != int(lexicon.NumMeanings) {
		t.Fatalf("the test lists %d meanings of %d", len(want), lexicon.NumMeanings)
	}
	for _, w := range want {
		if got := p.Form(w.m); got != w.form || lexicon.Translit(got) != w.key {
			t.Errorf("%s = %q (key %q), want %q (key %q)", w.m.Name(), got, lexicon.Translit(got), w.form, w.key)
		}
	}
}
