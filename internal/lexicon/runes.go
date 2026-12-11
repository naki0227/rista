package lexicon

// The runes of each script. The Younger Futhark is the long-branch row with
// the sound values of Wikipedia "Younger Futhark"; the Elder Futhark is the
// standard transliteration of Wikipedia "Elder Futhark" as ADR 0016 lists
// it (ᛇ is not in that list, so it is not in the alphabet yet).
const (
	youngerRunes = "ᚠᚢᚦᚬᚱᚴᚼᚾᛁᛅᛋᛏᛒᛘᛚᛦ"
	elderRunes   = "ᚨᛒᛞᛖᚠᚷᚺᛁᛃᚲᛚᛗᚾᛜᛟᛈᚱᛊᛏᚢᚹᛉᚦ"
)

// translits maps each rune of both rows to its Latin key, the first sound
// value in the tables above. Runes of the two rows that stand for the same
// sound (ᚲ and ᚴ, ᛊ and ᛋ) get the same key, so the collision checks treat
// them as the same letter.
var translits = [...]struct {
	r   rune
	key string
}{
	{'ᚠ', "f"}, {'ᚢ', "u"}, {'ᚦ', "þ"}, {'ᚬ', "ą"}, {'ᚱ', "r"}, {'ᚴ', "k"}, {'ᚼ', "h"}, {'ᚾ', "n"},
	{'ᛁ', "i"}, {'ᛅ', "a"}, {'ᛋ', "s"}, {'ᛏ', "t"}, {'ᛒ', "b"}, {'ᛘ', "m"}, {'ᛚ', "l"}, {'ᛦ', "ʀ"},
	{'ᚨ', "a"}, {'ᛞ', "d"}, {'ᛖ', "e"}, {'ᚷ', "g"}, {'ᚺ', "h"}, {'ᛃ', "j"}, {'ᚲ', "k"}, {'ᛗ', "m"},
	{'ᛜ', "ŋ"}, {'ᛟ', "o"}, {'ᛈ', "p"}, {'ᛊ', "s"}, {'ᚹ', "w"}, {'ᛉ', "z"},
}

// Translit returns the Latin key of s: each rune of either Futhark becomes
// its key and every other character stays as it is (ASCII keeps its case).
// Two words with the same key are too alike to be told apart safely, so the
// collision checks and pack conversion compare keys.
func Translit(s string) string {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		key := ""
		for _, t := range translits {
			if t.r == r {
				key = t.key
				break
			}
		}
		if key == "" {
			out = append(out, string(r)...)
		} else {
			out = append(out, key...)
		}
	}
	return string(out)
}

// IsRuneLetter reports whether r is a letter of the Runic block, U+16A0 to
// U+16EA. The separators ᛫ ᛬ ᛭ (U+16EB to U+16ED) are not letters.
func IsRuneLetter(r rune) bool { return 0x16A0 <= r && r <= 0x16EA }

// IsReservedRune reports whether r is one of the runes kept back for
// numerals and bind-runes, U+16EE to the end of the Runic block. How
// numbers are written in runes is not decided, so these are errors for now.
func IsReservedRune(r rune) bool { return 0x16EE <= r && r <= 0x16FF }

// IsASCIIIdent reports whether r may appear in an identifier of any pack:
// an ASCII letter, digit or underscore.
func IsASCIIIdent(r rune) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '_'
}

// alphabet returns the runes of p's script, "" for the Latin script.
func (p *Pack) alphabet() string {
	switch p.Script {
	case ScriptYounger:
		return youngerRunes
	case ScriptElder:
		return elderRunes
	}
	return ""
}

// IdentRune reports whether r may appear in an identifier of p: an ASCII
// letter, digit or underscore, or, in a runic pack, a rune of its alphabet.
func (p *Pack) IdentRune(r rune) bool {
	if IsASCIIIdent(r) {
		return true
	}
	for _, a := range p.alphabet() {
		if a == r {
			return true
		}
	}
	return false
}

// ValidIdent reports whether s is a well-formed identifier or reserved
// word of p: it does not start with a digit, every character passes
// IdentRune, and it does not mix runes with ASCII letters.
func (p *Pack) ValidIdent(s string) bool {
	if s == "" || '0' <= s[0] && s[0] <= '9' {
		return false
	}
	latin, runes := false, false
	for _, r := range s {
		if !p.IdentRune(r) {
			return false
		}
		switch {
		case IsRuneLetter(r):
			runes = true
		case r != '_' && (r < '0' || r > '9'):
			latin = true
		}
	}
	return !(latin && runes)
}
