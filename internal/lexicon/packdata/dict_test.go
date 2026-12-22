package packdata

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naki0227/rista/internal/lexicon"
)

// readSourceURLCases reads testdata/source-urls.tsv, which
// scripts/check-page.mjs also tests web/packs.mjs sourceLink on.
func readSourceURLCases(t *testing.T) map[string]bool {
	src, err := os.ReadFile(filepath.Join("testdata", "source-urls.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]bool{}
	for i, line := range strings.Split(strings.TrimSuffix(string(src), "\n"), "\n") {
		if strings.HasPrefix(line, "#") {
			continue
		}
		answer, source, ok := strings.Cut(line, "\t")
		if !ok || answer != "link" && answer != "text" {
			t.Fatalf("source-urls.tsv:%d: %q", i+1, line)
		}
		cases[source] = answer == "link"
	}
	if len(cases) < 40 {
		t.Fatalf("source-urls.tsv has only %d cases", len(cases))
	}
	return cases
}

func TestSourceURL(t *testing.T) {
	for in, link := range readSourceURLCases(t) {
		want := ""
		if link {
			want = in
		}
		if got := SourceURL(in); got != want {
			t.Errorf("SourceURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// A source that starts like a URL must be linkable; the others stay text.
func TestCheckSourceURL(t *testing.T) {
	for in, link := range readSourceURLCases(t) {
		p := valid()
		p[1].Rows[0].Fields["source"] = in
		err := Check(p)
		refused := err != nil && strings.Contains(err.Error(), "a source URL must be https")
		if want := !link && looksLikeURL(in); refused != want {
			t.Errorf("source %q: Check error = %v, want refused %v", in, err, want)
		}
	}
}

func TestDictionary(t *testing.T) {
	p := valid()[1]
	p.Rows[0].Fields["source"] = "https://example.com/x"
	p.Rows[1].Fields["source"] = "<img src=x onerror=alert(1)>"
	src, err := Dictionary(p)
	if err != nil {
		t.Fatal(err)
	}
	var d DictPack
	if err := json.Unmarshal(src, &d); err != nil {
		t.Fatal(err)
	}
	if d.ID != p.ID || d.Status != p.Status || len(d.Rows) != len(p.Rows) {
		t.Fatalf("dictionary = %+v", d)
	}
	for i, row := range d.Rows {
		if len(row) != len(RowColumns)+1 {
			t.Errorf("row %d has %d keys", i, len(row))
		}
		for _, c := range RowColumns {
			if row[c] != p.Rows[i].Get(c) {
				t.Errorf("row %d %s = %q, want %q", i, c, row[c], p.Rows[i].Get(c))
			}
		}
	}
	if d.Rows[0]["source_url"] != "https://example.com/x" || d.Rows[1]["source_url"] != "" {
		t.Errorf("source_url = %q, %q", d.Rows[0]["source_url"], d.Rows[1]["source_url"])
	}
	// The markup stays text in the JSON, escaped as <.
	if strings.Contains(string(src), "<img") {
		t.Errorf("dictionary has raw markup:\n%s", src)
	}
}

// The letters of a dictionary are what an identifier of the pack may use
// besides ASCII, each once, with its transliteration; Latin has none.
func TestDictionaryLetters(t *testing.T) {
	for name, count := range map[string]int{"latin": 0, "younger": 16, "elder": 23} {
		src, err := Dictionary(Pack{ID: "x", Script: name})
		if err != nil {
			t.Fatal(err)
		}
		if name == "latin" && !strings.Contains(string(src), `"letters": []`) {
			t.Errorf("latin: letters is not an empty list:\n%s", src)
		}
		var d DictPack
		if err := json.Unmarshal(src, &d); err != nil {
			t.Fatal(err)
		}
		script, ok := ScriptOf(name)
		if !ok {
			t.Fatalf("no script %s", name)
		}
		pack := lexicon.Pack{Script: script}
		seen := map[rune]bool{}
		for _, l := range d.Letters {
			r := []rune(l.Rune)
			if len(r) != 1 || seen[r[0]] || !lexicon.IsRuneLetter(r[0]) || !pack.IdentRune(r[0]) || l.Key == "" || l.Key != lexicon.Translit(l.Rune) {
				t.Errorf("%s: letter %+v", name, l)
				continue
			}
			seen[r[0]] = true
		}
		for r := rune(0x16A0); r <= 0x16FF; r++ {
			if pack.IdentRune(r) != seen[r] {
				t.Errorf("%s: %c (%U) in identifiers %v, in the letters %v", name, r, r, pack.IdentRune(r), seen[r])
			}
		}
		if len(d.Letters) != count {
			t.Errorf("%s has %d letters, want %d", name, len(d.Letters), count)
		}
	}
}
