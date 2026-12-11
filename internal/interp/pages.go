package interp

import "github.com/naki0227/rista/internal/text"

// pages hands out the one-character Strings of one run: s[i], chars, chr
// and a part of one character. Each code point has one str, made when it
// is first needed, so a character costs no allocation after that. Its
// bytes are on a page, a small string with the stored forms of 256
// consecutive code points (text.Page), and never in the String it was read
// from: a character must not keep a long String alive, and a reference
// into a long String is what the collector cannot afford (str.go).
//
// In the WASM build a page takes 1.8 KB and a character 16 bytes. A run
// that uses every code point holds 26 MB of them; ordinary text needs a
// page or two.
type pages struct {
	pages []*page // page i is for the code points 256*i to 256*i+255; nil until needed
}

type page struct {
	text  string               // the stored forms of its code points
	chars [text.PageRunes]*str // the Strings handed out so far
}

// char returns the String of the one code point r (0 to text.MaxRune).
func (p *pages) char(r rune) *str {
	if p.pages == nil {
		p.pages = make([]*page, (text.MaxRune+1)/text.PageRunes)
	}
	pg := p.pages[r/text.PageRunes]
	if pg == nil {
		pg = &page{text: text.Page(r - r%text.PageRunes)}
		p.pages[r/text.PageRunes] = pg
	}
	i := int(r % text.PageRunes)
	if pg.chars[i] == nil {
		pg.chars[i] = &str{pg.text[i*text.Width : (i+1)*text.Width]}
	}
	return pg.chars[i]
}
