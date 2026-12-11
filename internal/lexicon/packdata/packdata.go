// Package packdata reads and checks the reviewed language-pack data in
// packs/*.tsv (docs/adr/0016-language-packs.md, 決定 2 and 7) and writes
// the spelling tables of package lexicon from it. It runs on the host only,
// from tools/packgen and the tests; the WASM build never imports it.
package packdata

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/naki0227/rista/internal/lexicon"
)

// PackColumns and RowColumns are the headers of packs.tsv and <id>.tsv.
var (
	PackColumns = []string{"id", "script", "status", "title_ja", "title_en"}
	RowColumns  = []string{"meaning", "form", "translit", "modern_is", "historical", "original_meaning",
		"period", "phonetic", "rune_spelling", "attestation", "source", "adoption", "note"}
)

// Pack is one line of packs.tsv with the rows of its own file.
type Pack struct {
	ID, Script, Status, TitleJa, TitleEn string
	Rows                                 []Row
}

// Row is one line of a pack file, keyed by column name. Line is its line
// number, for messages.
type Row struct {
	Line   int
	Fields map[string]string
}

// Get returns the value of a column.
func (r Row) Get(col string) string { return r.Fields[col] }

// Load reads packs.tsv and every pack file it names from dir and checks
// them with Check.
func Load(dir string) ([]Pack, error) {
	heads, err := readTSV(filepath.Join(dir, "packs.tsv"), PackColumns)
	if err != nil {
		return nil, err
	}
	var packs []Pack
	for _, h := range heads {
		p := Pack{ID: h.Get("id"), Script: h.Get("script"), Status: h.Get("status"),
			TitleJa: h.Get("title_ja"), TitleEn: h.Get("title_en")}
		if !validID(p.ID) {
			return nil, fmt.Errorf("packs.tsv:%d: pack id %q must be lower-case letters, digits and -", h.Line, p.ID)
		}
		if p.Rows, err = readTSV(filepath.Join(dir, p.ID+".tsv"), RowColumns); err != nil {
			return nil, err
		}
		packs = append(packs, p)
	}
	if err := Check(packs); err != nil {
		return nil, err
	}
	return packs, nil
}

func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, c := range id {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

// readTSV reads a tab-separated file whose first line that is not a comment
// (#) or blank is exactly the header cols.
func readTSV(path string, cols []string) ([]Row, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	name := filepath.Base(path)
	var rows []Row
	header := false
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if !header {
			if strings.Join(fields, "\t") != strings.Join(cols, "\t") {
				return nil, fmt.Errorf("%s:%d: header must be %s", name, n, strings.Join(cols, ", "))
			}
			header = true
			continue
		}
		if len(fields) != len(cols) {
			return nil, fmt.Errorf("%s:%d: %d columns, want %d", name, n, len(fields), len(cols))
		}
		r := Row{Line: n, Fields: map[string]string{}}
		for i, c := range cols {
			if strings.TrimSpace(fields[i]) != fields[i] {
				return nil, fmt.Errorf("%s:%d: column %s has spaces around it", name, n, c)
			}
			r.Fields[c] = fields[i]
		}
		rows = append(rows, r)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if !header {
		return nil, fmt.Errorf("%s: no header", name)
	}
	return rows, nil
}

// Included reports whether a row's spelling goes into the generated table:
// adopted rows, and candidate rows of a draft pack.
func (p Pack) Included(r Row) bool {
	a := r.Get("adoption")
	return a == "adopted" || a == "candidate" && p.Status == "draft"
}

// Forms returns the spelling of every meaning in p from its included rows.
func (p Pack) Forms() [lexicon.NumMeanings]string {
	var forms [lexicon.NumMeanings]string
	for _, r := range p.Rows {
		if m, ok := lexicon.ParseMeaning(r.Get("meaning")); ok && p.Included(r) {
			forms[m] = r.Get("form")
		}
	}
	return forms
}

// ScriptOf returns the lexicon script with the given name in packs.tsv.
func ScriptOf(name string) (lexicon.Script, bool) {
	switch name {
	case "latin":
		return lexicon.ScriptLatin, true
	case "elder":
		return lexicon.ScriptElder, true
	case "younger":
		return lexicon.ScriptYounger, true
	}
	return 0, false
}
