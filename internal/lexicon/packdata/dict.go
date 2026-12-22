package packdata

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/naki0227/rista/internal/lexicon"
)

// DictPack and DictRow are the shape of the dictionary of the page,
// dist/packs/<id>.json (docs/adr/0016-language-packs.md, 決定 2 and 8).
// A row has every column of the pack file, keyed by its header, and
// source_url: the source when the whole column is one https URL, else "".
// The page links only source_url, so text in the data never becomes a
// link of another scheme. Letters is the alphabet of the pack's script, which
// the page makes its rune palette from (ADR 0017, 段階 7c); [] for Latin.
type DictPack struct {
	ID      string              `json:"id"`
	Script  string              `json:"script"`
	Status  string              `json:"status"`
	TitleJa string              `json:"title_ja"`
	TitleEn string              `json:"title_en"`
	Letters []DictLetter        `json:"letters"`
	Rows    []map[string]string `json:"rows"`
}

// DictLetter is a rune of an alphabet and its Latin key (lexicon.Translit).
type DictLetter struct {
	Rune string `json:"rune"`
	Key  string `json:"key"`
}

// Dictionary returns the JSON dictionary of p, which Load has checked.
// encoding/json runs on the host only (tools/packgen); none of this goes
// into the WASM.
func Dictionary(p Pack) ([]byte, error) {
	d := DictPack{ID: p.ID, Script: p.Script, Status: p.Status, TitleJa: p.TitleJa, TitleEn: p.TitleEn,
		Letters: []DictLetter{}, Rows: make([]map[string]string, 0, len(p.Rows))}
	script, _ := ScriptOf(p.Script)
	for _, r := range (&lexicon.Pack{Script: script}).Alphabet() {
		d.Letters = append(d.Letters, DictLetter{Rune: string(r), Key: lexicon.Translit(string(r))})
	}
	for _, r := range p.Rows {
		row := make(map[string]string, len(RowColumns)+1)
		for _, c := range RowColumns {
			row[c] = r.Get(c)
		}
		row["source_url"] = SourceURL(r.Get("source"))
		d.Rows = append(d.Rows, row)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(true)
	enc.SetIndent("", " ")
	if err := enc.Encode(d); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// sourceURLPattern is the form of a linkable source: https, a lower-case
// DNS name whose last label starts with a letter, no user or port, a path,
// and only ASCII characters that every URL parser keeps as they are, with
// each % starting an escape. web/packs.mjs sourceLink has the same pattern;
// testdata/source-urls.tsv holds the cases both are tested on.
var sourceURLPattern = regexp.MustCompile(`^https://` +
	`(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)*[a-z](?:[a-z0-9-]*[a-z0-9])?` +
	`/(?:[A-Za-z0-9._~!$&()*+,;=:@/-]|%[0-9A-Fa-f]{2})*` +
	`(?:\?(?:[A-Za-z0-9._~!$&()*+,;=:@/?-]|%[0-9A-Fa-f]{2})+)?` +
	`(?:#(?:[A-Za-z0-9._~!$&()*+,;=:@/?-]|%[0-9A-Fa-f]{2})+)?$`)

// dotSegment matches a path segment that URL parsers remove: . or .., also
// written with %2e.
var dotSegment = regexp.MustCompile(`(?i)/(?:\.|%2e){1,2}(?:[/?#]|$)`)

// SourceURL returns s when it is a linkable source: canonical ASCII
// https with a path (sourceURLPattern), the same after url.Parse, and
// without . or .. segments. Otherwise it returns "". Check refuses a
// source that starts like a URL but is not linkable, so a URL in the data
// never silently stays text.
func SourceURL(s string) string {
	if !sourceURLPattern.MatchString(s) || dotSegment.MatchString(s[len("https://"):]) {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.String() != s {
		return ""
	}
	return s
}

// looksLikeURL reports whether a source is meant as a URL.
func looksLikeURL(s string) bool {
	l := strings.ToLower(s)
	return strings.HasPrefix(l, "https://") || strings.HasPrefix(l, "http://")
}
