// Package lexicon holds Rista's language packs: tables from the meaning of
// a reserved word (VAR, IF, the type name Int, ...) to its spelling in one
// pack (docs/adr/0016-language-packs.md). The parser, the AST, the checker
// and both back ends work with meanings only, so a pack changes how a
// program is written and nothing else.
//
// The tables are generated from the reviewed data in packs/*.tsv by
// tools/packgen. Only the spellings are in this package; the etymology and
// sources stay in the data files, out of the WASM build.
//
// The package has no dependencies and builds no maps: a lookup walks the
// about twenty spellings of one pack, which costs nothing at start-up under
// TinyGo.
package lexicon

//go:generate go run ../../tools/packgen -data ../../packs -out zz_tables.go

// Meaning is what a reserved word means, whatever its spelling.
type Meaning uint8

const (
	MVar Meaning = iota
	MTrue
	MFalse
	MIf
	MElse
	MFor
	MBreak
	MContinue
	MFunc
	MReturn
	MStruct // ADR 0015, 4
	MClass  // ADR 0024, 段階 1a
	MNil
	MSelf      // ADR 0024, 段階 2
	MInterface // ADR 0024, 段階 4
	MTypeInt
	MTypeBool
	MTypeString
	MTypeFloat
	MTypeHeap
	MTypeSet
	MTypeMap
	NumMeanings // the number of meanings, not a meaning
)

// meaningNames are the names of the meanings in the data files.
var meaningNames = [NumMeanings]string{
	MVar: "VAR", MTrue: "TRUE", MFalse: "FALSE", MIf: "IF", MElse: "ELSE", MFor: "FOR",
	MBreak: "BREAK", MContinue: "CONTINUE", MFunc: "FUNC", MReturn: "RETURN", MStruct: "STRUCT",
	MClass: "CLASS", MNil: "NIL", MSelf: "SELF", MInterface: "INTERFACE",
	MTypeInt: "TYPE_INT", MTypeBool: "TYPE_BOOL", MTypeString: "TYPE_STRING", MTypeFloat: "TYPE_FLOAT",
	MTypeHeap: "TYPE_HEAP", MTypeSet: "TYPE_SET", MTypeMap: "TYPE_MAP",
}

// Name returns the name of m in the data files, such as "VAR" or
// "TYPE_INT", or "" for a value that is not a meaning.
func (m Meaning) Name() string {
	if m >= NumMeanings {
		return ""
	}
	return meaningNames[m]
}

// ParseMeaning returns the meaning with the given name in the data files.
func ParseMeaning(name string) (Meaning, bool) {
	for m, n := range meaningNames {
		if n == name {
			return Meaning(m), true
		}
	}
	return 0, false
}

// IsType reports whether m is a type name.
func (m Meaning) IsType() bool { return m >= MTypeInt && m < NumMeanings }

// Script is the writing system of a pack.
type Script uint8

const (
	ScriptLatin   Script = iota // ASCII letters only
	ScriptElder                 // the Elder Futhark
	ScriptYounger               // the Younger Futhark, long-branch runes
)

// String returns the name of s in packs/packs.tsv: latin, elder or younger.
func (s Script) String() string {
	switch s {
	case ScriptLatin:
		return "latin"
	case ScriptElder:
		return "elder"
	case ScriptYounger:
		return "younger"
	}
	return "unknown"
}

// Pack is one spelling of the reserved words.
type Pack struct {
	ID     string
	Script Script
	// Draft marks a pack whose spellings are candidates, not adopted
	// vocabulary; the page and the CLI label it 試案.
	Draft bool
	forms [NumMeanings]string // generated from packs/<id>.tsv
}

// Latin returns the default pack, the English reserved words that Rista has
// always had. tools/packgen keeps it first in the table.
func Latin() *Pack { return &packs[0] }

// Get returns the pack with the given ID.
func Get(id string) (*Pack, bool) {
	for i := range packs {
		if packs[i].ID == id {
			return &packs[i], true
		}
	}
	return nil, false
}

// All returns every pack, the default first.
func All() []*Pack {
	all := make([]*Pack, len(packs))
	for i := range packs {
		all[i] = &packs[i]
	}
	return all
}

// Form returns the spelling of m in p, or "" for a value that is not a
// meaning and for a meaning that p has no spelling of yet (Missing).
func (p *Pack) Form(m Meaning) string {
	if m >= NumMeanings {
		return ""
	}
	return p.forms[m]
}

// Missing reports whether p has no spelling of m yet: its data file marks
// the meaning pending. No pack does now (packs/younger.tsv had CLASS and
// NIL pending until 2026-12-14, D0024-13). A program that needs the word
// cannot be written in p.
func (p *Pack) Missing(m Meaning) bool { return m < NumMeanings && p.forms[m] == "" }

// Lookup returns the meaning that word spells in p.
func (p *Pack) Lookup(word string) (Meaning, bool) {
	if word == "" {
		return 0, false
	}
	for m := range p.forms {
		if p.forms[m] == word {
			return Meaning(m), true
		}
	}
	return 0, false
}

// Runic reports whether p is written in runes.
func (p *Pack) Runic() bool { return p.Script != ScriptLatin }

// NewPack returns a pack that is not in the generated table, for the
// checks of tools/packgen and for tests.
func NewPack(id string, script Script, draft bool, forms [NumMeanings]string) *Pack {
	return &Pack{ID: id, Script: script, Draft: draft, forms: forms}
}
