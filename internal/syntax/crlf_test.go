package syntax

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCRLFSource: a program saved with Windows line ends (CRLF) reads as
// the same tokens, at the same positions, as the LF original. The
// repository checks sources out with LF (.gitattributes), so this is what
// keeps a file saved by a Windows editor working if that ever slips.
func TestCRLFSource(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "examples", "*.rist"))
	if err != nil {
		t.Fatal(err)
	}
	more, err := filepath.Glob(filepath.Join("..", "..", "examples", "atcoder", "*.rist"))
	if err != nil {
		t.Fatal(err)
	}
	files = append(files, more...)
	if len(files) == 0 {
		t.Fatal("no examples found")
	}
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		lf := strings.ReplaceAll(string(b), "\r\n", "\n")
		crlf := strings.ReplaceAll(lf, "\n", "\r\n")
		a, c := NewLexer("", lf), NewLexer("", crlf)
		for i := 0; ; i++ {
			x, y := a.Next(), c.Next()
			if x != y {
				t.Fatalf("%s: token %d = %+v with CRLF, want %+v", name, i, y, x)
			}
			if x.Kind == EOF || x.Kind == BadToken {
				if x.Kind == BadToken {
					t.Fatalf("%s: example does not lex: %+v", name, x)
				}
				break
			}
		}
	}
}

// TestCRInStringLiteral: a carriage return inside a string literal is an
// error, as a line feed is, so a CRLF line break can never put a CR into
// a string's value.
func TestCRInStringLiteral(t *testing.T) {
	for _, src := range []string{"᚛a\rb᚜", "᚛a\r\nb᚜", "᚛a\r"} {
		tok := NewLexer("", src).Next()
		if tok.Kind != BadToken || !strings.Contains(tok.Text, "line break in string literal") {
			t.Errorf("%q lexes as %v %q, want the line-break error", src, tok.Kind, tok.Text)
		}
	}
}
