package packdata

import (
	"fmt"
	"strings"

	"github.com/naki0227/rista/internal/check"
	"github.com/naki0227/rista/internal/lexicon"
)

// Check applies the data rules of ADR 0016 (決定 7) to packs: the values
// and metadata of every row, then the spellings of each pack with
// CheckSpellings.
func Check(packs []Pack) error {
	if len(packs) == 0 || packs[0].ID != "latin" || packs[0].Script != "latin" || packs[0].Status != "stable" {
		return fmt.Errorf("packs.tsv: the first pack must be latin, script latin, status stable (it is the default)")
	}
	var built []*lexicon.Pack
	seen := map[string]bool{}
	for _, p := range packs {
		if seen[p.ID] {
			return fmt.Errorf("packs.tsv: pack %s is listed twice", p.ID)
		}
		seen[p.ID] = true
		script, ok := ScriptOf(p.Script)
		if !ok {
			return fmt.Errorf("packs.tsv: pack %s: script %q is not latin, elder or younger", p.ID, p.Script)
		}
		if p.Status != "stable" && p.Status != "draft" {
			return fmt.Errorf("packs.tsv: pack %s: status %q is not stable or draft", p.ID, p.Status)
		}
		if p.TitleJa == "" || p.TitleEn == "" {
			return fmt.Errorf("packs.tsv: pack %s needs both titles", p.ID)
		}
		if err := checkRows(p); err != nil {
			return err
		}
		built = append(built, lexicon.NewPack(p.ID, script, p.Status == "draft", p.Forms()))
	}
	return CheckSpellings(built)
}

func checkRows(p Pack) error {
	file := p.ID + ".tsv"
	var have, pending [lexicon.NumMeanings]bool
	for _, r := range p.Rows {
		at := fmt.Sprintf("%s:%d", file, r.Line)
		m, ok := lexicon.ParseMeaning(r.Get("meaning"))
		if !ok {
			return fmt.Errorf("%s: unknown meaning %q", at, r.Get("meaning"))
		}
		if r.Get("adoption") == "pending" {
			// No spelling yet (first used for CLASS and NIL, D0024-13): the
			// meaning stays out of the table, and the converter and the
			// formatter say so.
			if err := checkPending(p, r, at); err != nil {
				return err
			}
			if pending[m] {
				return fmt.Errorf("%s: %s is marked pending twice", at, m.Name())
			}
			pending[m] = true
			continue
		}
		switch r.Get("attestation") {
		case "attested", "reconstructed", "coined":
		default:
			return fmt.Errorf("%s: attestation %q is not attested, reconstructed or coined", at, r.Get("attestation"))
		}
		switch r.Get("adoption") {
		case "adopted", "candidate", "rejected":
		default:
			return fmt.Errorf("%s: adoption %q is not adopted, candidate or rejected", at, r.Get("adoption"))
		}
		if a := r.Get("attestation"); a != "coined" && !filled(r.Get("source")) {
			return fmt.Errorf("%s: a row marked %s needs a source", at, a)
		}
		if src := r.Get("source"); looksLikeURL(src) && SourceURL(src) == "" {
			return fmt.Errorf("%s: source %q: a source URL must be https, percent-encoded ASCII, with a lower-case host, no port and a path (at least /)", at, src)
		}
		if r.Get("attestation") == "reconstructed" && !strings.Contains(r.Get("historical"), "*") {
			return fmt.Errorf("%s: a reconstructed row needs the starred form (*...) in historical", at)
		}
		if r.Get("adoption") == "adopted" {
			for _, c := range RowColumns {
				if r.Get(c) == "" {
					return fmt.Errorf("%s: an adopted row needs every column; %s is empty (write - if it does not apply)", at, c)
				}
			}
		}
		if p.Status == "stable" && r.Get("adoption") != "adopted" {
			return fmt.Errorf("%s: the stable pack %s may only have adopted rows", at, p.ID)
		}
		if r.Get("form") == "" {
			return fmt.Errorf("%s: empty form", at)
		}
		if got := lexicon.Translit(r.Get("form")); r.Get("translit") != got {
			return fmt.Errorf("%s: translit is %q, but the form transliterates to %q", at, r.Get("translit"), got)
		}
		if !p.Included(r) {
			continue
		}
		if have[m] {
			return fmt.Errorf("%s: %s has a second spelling in the table; mark one rejected", at, m.Name())
		}
		have[m] = true
	}
	for m, ok := range have {
		switch {
		case ok && pending[m]:
			return fmt.Errorf("%s: %s has a spelling and is marked pending; remove the pending row", file, lexicon.Meaning(m).Name())
		case !ok && !pending[m]:
			return fmt.Errorf("%s: no spelling for %s", file, lexicon.Meaning(m).Name())
		}
	}
	return nil
}

// checkPending checks a row that says a meaning has no spelling in p yet:
// the default pack spells every word, and the row has no form, no
// transliteration and no attestation, so that nothing reads as a
// spelling that nobody chose.
func checkPending(p Pack, r Row, at string) error {
	if p.ID == "latin" {
		return fmt.Errorf("%s: the default pack latin spells every word; it cannot mark one pending", at)
	}
	if r.Get("form") != "" || r.Get("translit") != "" {
		return fmt.Errorf("%s: a pending row has no form and no translit (leave both empty)", at)
	}
	if r.Get("attestation") != "-" {
		return fmt.Errorf("%s: a pending row has attestation -, not %q", at, r.Get("attestation"))
	}
	if r.Get("note") == "" || r.Get("note") == "-" {
		return fmt.Errorf("%s: a pending row says in note why there is no spelling yet", at)
	}
	return nil
}

// filled reports whether a column holds a value: not empty and not "-".
func filled(s string) bool { return s != "" && s != "-" }

// CheckSpellings applies the spelling rules of ADR 0016 (決定 7) to the
// tables of packs: the first pack (the default) spells every meaning;
// inside a pack the spellings differ, also after transliteration, none is
// a predeclared name, and each is a well-formed identifier of its pack
// made of letters only; across packs, one spelling has one meaning.
func CheckSpellings(packs []*lexicon.Pack) error {
	type owner struct {
		pack string
		m    lexicon.Meaning
	}
	across := map[string]owner{}
	for _, p := range packs {
		keys := map[string]lexicon.Meaning{}
		for i := lexicon.Meaning(0); i < lexicon.NumMeanings; i++ {
			f := p.Form(i)
			at := fmt.Sprintf("pack %s, %s %q", p.ID, i.Name(), f)
			if f == "" {
				// Only a pack after the default may lack a word, and only
				// through a pending row of its data file (checkPending).
				if p == packs[0] {
					return fmt.Errorf("pack %s: no spelling for %s", p.ID, i.Name())
				}
				continue
			}
			if f == "print" || check.IsBuiltin(f) {
				return fmt.Errorf("%s: the spelling is a predeclared function", at)
			}
			if !p.ValidIdent(f) {
				return fmt.Errorf("%s: not a well-formed identifier of the pack (wrong script, reserved or separator rune, or mixed scripts)", at)
			}
			for _, r := range f {
				if !(lexicon.IsRuneLetter(r) || 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z') {
					return fmt.Errorf("%s: a spelling may only have letters, not %q", at, r)
				}
			}
			if m, ok := p.Lookup(f); !ok || m != i {
				return fmt.Errorf("%s: the same spelling as %s", at, m.Name())
			}
			key := lexicon.Translit(f)
			if other, ok := keys[key]; ok {
				return fmt.Errorf("%s: transliterates to %q like %s", at, key, other.Name())
			}
			keys[key] = i
			if o, ok := across[f]; ok && o.m != i {
				return fmt.Errorf("%s: pack %s spells %s the same way", at, o.pack, o.m.Name())
			}
			across[f] = owner{p.ID, i}
		}
	}
	return nil
}
