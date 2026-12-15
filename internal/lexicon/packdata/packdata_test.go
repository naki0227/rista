package packdata

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
)

func TestRepositoryData(t *testing.T) {
	packs, err := Load("../../../packs")
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) != 2 || packs[1].ID != "younger" || packs[1].Status != "stable" {
		t.Fatalf("packs = %+v", packs)
	}
	var pending []string
	for _, r := range packs[1].Rows {
		if r.Get("adoption") == "pending" { // no spelling yet (ADR 0024, D0024-13)
			pending = append(pending, r.Get("meaning"))
			continue
		}
		if r.Get("adoption") != "adopted" || r.Get("source") == "-" {
			t.Errorf("younger.tsv:%d: adoption %q, source %q; every row of the stable pack is adopted with a source", r.Line, r.Get("adoption"), r.Get("source"))
		}
	}
	if strings.Join(pending, " ") != "CLASS NIL" {
		t.Errorf("younger.tsv: pending %v, want CLASS and NIL, whose spelling the owner has not settled (D0024-13)", pending)
	}
}

// TestScriptNames keeps lexicon's Script.String, which the CLI and the WASM
// show, in step with the names in packs.tsv.
func TestScriptNames(t *testing.T) {
	for _, name := range []string{"latin", "elder", "younger"} {
		s, ok := ScriptOf(name)
		if !ok || s.String() != name {
			t.Errorf("ScriptOf(%q) = %v, %v", name, s, ok)
		}
	}
	if s := lexicon.Script(9).String(); s != "unknown" {
		t.Errorf("Script(9) = %q", s)
	}
}

// row returns a filled row for meaning m spelled form.
func row(m lexicon.Meaning, form, adoption string) Row {
	f := map[string]string{}
	for _, c := range RowColumns {
		f[c] = "-"
	}
	f["meaning"], f["form"], f["translit"] = m.Name(), form, lexicon.Translit(form)
	f["attestation"], f["adoption"], f["note"] = "coined", adoption, "test"
	return Row{Line: int(m) + 2, Fields: f}
}

// valid returns a latin pack and a younger draft that pass Check.
func valid() []Pack {
	latin := Pack{ID: "latin", Script: "latin", Status: "stable", TitleJa: "ラテン", TitleEn: "Latin"}
	draft := Pack{ID: "young", Script: "younger", Status: "draft", TitleJa: "試案", TitleEn: "Draft"}
	younger, _ := lexicon.Get("younger")
	for m := lexicon.Meaning(0); m < lexicon.NumMeanings; m++ {
		latin.Rows = append(latin.Rows, row(m, lexicon.Latin().Form(m), "adopted"))
		if younger.Missing(m) {
			draft.Rows = append(draft.Rows, pendingRow(m))
			continue
		}
		draft.Rows = append(draft.Rows, row(m, younger.Form(m), "candidate"))
	}
	return []Pack{latin, draft}
}

// pendingRow returns the row of a meaning without a spelling yet.
func pendingRow(m lexicon.Meaning) Row {
	r := row(m, "", "pending")
	r.Fields["attestation"] = "-"
	return r
}

func TestCheckAcceptsValid(t *testing.T) {
	if err := Check(valid()); err != nil {
		t.Fatal(err)
	}
}

func TestCheckRejects(t *testing.T) {
	set := func(pack int, m lexicon.Meaning, col, v string) func([]Pack) {
		return func(p []Pack) { p[pack].Rows[m].Fields[col] = v }
	}
	spell := func(pack int, m lexicon.Meaning, form string) func([]Pack) {
		return func(p []Pack) {
			p[pack].Rows[m].Fields["form"] = form
			p[pack].Rows[m].Fields["translit"] = lexicon.Translit(form)
		}
	}
	tests := []struct {
		name   string
		mutate func([]Pack)
		want   string
	}{
		{"no packs", func(p []Pack) { p[0].ID = "x" }, "first pack must be latin"},
		{"latin draft", func(p []Pack) { p[0].Status = "draft" }, "first pack must be latin"},
		{"duplicate id", func(p []Pack) { p[1].ID = "latin" }, "listed twice"},
		{"bad script", func(p []Pack) { p[1].Script = "ogham" }, `script "ogham"`},
		{"bad status", func(p []Pack) { p[1].Status = "experimental" }, `status "experimental"`},
		{"no title", func(p []Pack) { p[1].TitleEn = "" }, "needs both titles"},
		{"unknown meaning", set(1, lexicon.MIf, "meaning", "WHILE"), `unknown meaning "WHILE"`},
		{"bad attestation", set(1, lexicon.MIf, "attestation", "ON-att"), `attestation "ON-att"`},
		{"empty attestation", set(1, lexicon.MIf, "attestation", ""), `attestation ""`},
		{"bad adoption", set(1, lexicon.MIf, "adoption", "maybe"), `adoption "maybe"`},
		{"attested without source", func(p []Pack) {
			set(1, lexicon.MIf, "attestation", "attested")(p)
			set(1, lexicon.MIf, "source", "")(p)
		}, "a row marked attested needs a source"},
		{"reconstructed with - as source", func(p []Pack) {
			set(1, lexicon.MIf, "attestation", "reconstructed")(p)
			set(1, lexicon.MIf, "historical", "*jabai")(p)
		}, "a row marked reconstructed needs a source"},
		{"reconstructed without star", func(p []Pack) {
			set(1, lexicon.MIf, "attestation", "reconstructed")(p)
			set(1, lexicon.MIf, "source", "Wiktionary")(p)
			set(1, lexicon.MIf, "historical", "jabai")(p)
		}, "starred form"},
		{"adopted with an empty column", set(0, lexicon.MIf, "phonetic", ""), "phonetic is empty"},
		{"stable with a candidate", set(0, lexicon.MIf, "adoption", "candidate"), "may only have adopted rows"},
		{"empty form", spell(1, lexicon.MIf, ""), "empty form"},
		{"wrong translit", set(1, lexicon.MIf, "translit", "ef"), `translit is "ef"`},
		{"two spellings", set(1, lexicon.MElse, "meaning", "IF"), "IF has a second spelling"},
		{"missing meaning", func(p []Pack) { p[1].Rows[lexicon.MIf].Fields["adoption"] = "rejected" }, "no spelling for IF"},
		{"predeclared", spell(1, lexicon.MIf, "len"), "predeclared"},
		{"print", spell(1, lexicon.MIf, "print"), "predeclared"},
		{"space", spell(1, lexicon.MIf, "ᛁ ᚠ"), "well-formed"},
		{"digit", spell(1, lexicon.MIf, "ᛁᚠ2"), "only have letters"},
		{"underscore", spell(1, lexicon.MIf, "ᛁ_ᚠ"), "only have letters"},
		{"operator", spell(0, lexicon.MIf, "I+F"), "well-formed"},
		{"separator rune", spell(1, lexicon.MIf, "ᛁ᛫ᚠ"), "well-formed"},
		{"reserved rune", spell(1, lexicon.MIf, "ᛁᛮ"), "well-formed"},
		{"rune outside the alphabet", spell(1, lexicon.MIf, "ᛁᚨ"), "well-formed"},
		{"runes in latin", spell(0, lexicon.MIf, "ᛁᚠ"), "well-formed"},
		{"mixed scripts", spell(1, lexicon.MIf, "ᛁf"), "well-formed"},
		{"same spelling", spell(1, lexicon.MElse, "ᛁᚠ"), "the same spelling as IF"},
		{"same key", spell(1, lexicon.MTypeInt, "sat"), `transliterates to "sat" like TRUE`},
		{"same spelling across packs", spell(1, lexicon.MElse, "IF"), "pack latin spells IF the same way"},
		{"pending in latin", func(p []Pack) { p[0].Rows[lexicon.MIf] = pendingRow(lexicon.MIf) }, "cannot mark one pending"},
		{"pending with a form", set(1, lexicon.MClass, "form", "ᚴᚢᚾ"), "no form and no translit"},
		{"pending attested", set(1, lexicon.MClass, "attestation", "attested"), "attestation -"},
		{"pending without a reason", set(1, lexicon.MClass, "note", "-"), "says in note why"},
		{"pending and spelled", func(p []Pack) { p[1].Rows = append(p[1].Rows, row(lexicon.MClass, "ᚴᚢᚾ", "candidate")) }, "CLASS has a spelling and is marked pending"},
		{"pending twice", func(p []Pack) { p[1].Rows = append(p[1].Rows, pendingRow(lexicon.MClass)) }, "pending twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := valid()
			tt.mutate(p)
			err := Check(p)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Check error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestLoadRejects(t *testing.T) {
	header := strings.Join(RowColumns, "\t")
	tests := []struct{ name, packs, latin, want string }{
		{"pack header", "id\tscript\n", "", "packs.tsv:1: header must be"},
		{"pack id", "id\tscript\tstatus\ttitle_ja\ttitle_en\nLatin\tlatin\tstable\ta\tb\n", "", `pack id "Latin"`},
		// The text of a missing file is the OS's ("no such file" on Unix, "cannot find" on Windows);
		// errors.Is checks the kind below.
		{"missing file", "id\tscript\tstatus\ttitle_ja\ttitle_en\nlatin\tlatin\tstable\ta\tb\n", "", "latin.tsv"},
		{"no header", "# only\n", "", "packs.tsv: no header"},
		{"columns", "id\tscript\tstatus\ttitle_ja\ttitle_en\nlatin\tlatin\tstable\ta\tb\n", header + "\nVAR\tVAR\n", "latin.tsv:2: 2 columns, want 13"},
		{"spaces", "id\tscript\tstatus\ttitle_ja\ttitle_en\nlatin\tlatin\tstable\ta \tb\n", "", "column title_ja has spaces"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(name, text string) {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write("packs.tsv", tt.packs)
			if tt.latin != "" {
				write("latin.tsv", tt.latin)
			}
			_, err := Load(dir)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Load error = %v, want %q", err, tt.want)
			}
			if tt.name == "missing file" && !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Load error = %v, want fs.ErrNotExist", err)
			}
		})
	}
}
