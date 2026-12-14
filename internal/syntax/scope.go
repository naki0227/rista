package syntax

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/lexicon"
)

// Scope is what the fragments of one program share when each is parsed on
// its own, as a magic circle parses each segment, rectangle and circle
// centre: the program's table (ast.Program.Table), so that every fragment
// numbers its records and keyed maps alike, the STRUCTs declared so far, by
// name, and every CLASS and INTERFACE of the program (DeclareObjects).
type Scope struct {
	Table    *ast.Table
	Records  map[string]ast.Type
	classes  map[string]ast.Type // as parser.classes, for the whole program
	over     map[string]Kind     // as parser.over
	declared map[string]bool     // as parser.declared: the fragments that declared a CLASS or an INTERFACE share it
}

// NewScope returns an empty Scope.
func NewScope() *Scope { return &Scope{Table: &ast.Table{}, Records: map[string]ast.Type{}} }

// DeclareObjects numbers the CLASSes and INTERFACEs that text declares at
// its top level, after those already in sc, as the linear parser numbers
// those of a whole program before it reads it (class.go, findClasses). A
// magic circle calls it with the centre text of each circle directly
// inside the outermost one, in reading order, before it parses any
// fragment, so that a fragment may use a class declared after it and the
// numbers are those of the linear program. A name already in sc is not
// numbered again; the parse of its second declaration reports it.
func (sc *Scope) DeclareObjects(unit, text string, pk *lexicon.Pack) {
	if sc.classes == nil {
		sc.classes = map[string]ast.Type{}
	}
	p := &parser{classes: sc.classes, table: sc.Table, over: sc.over}
	p.findClasses(unit, text, pk)
	sc.over = p.over
}

// Trial returns a scope for parses whose declarations are not kept, such as
// those that find which part of a fragment that did not parse is wrong: it
// knows what sc knows, and its declarations of a CLASS or an INTERFACE stay
// in it. It shares the table of sc, so its records and keyed maps go there.
func (sc *Scope) Trial() *Scope {
	t := *sc
	t.declared = map[string]bool{}
	for name := range sc.declared {
		t.declared[name] = true
	}
	return &t
}
