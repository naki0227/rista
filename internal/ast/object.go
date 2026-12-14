package ast

import "strconv"

// A class (ADR 0024, 段階 1; CLASS) is a reference to an object with named
// fields that change in place. Its Type is keyed (keyed.go) with the kind
// keyedObject, which no heap, set or map uses, and from bit kindShift on a
// number whose bit 0 is 0 for a class (1 is kept for the interfaces of
// 段階 4) and whose other bits are the class's number in the program. Such
// a Type stays below 1<<23, so []Node, Map[Int]Node and the value of any
// map can hold a class.
//
// The number belongs to one program, not to the process: the parser
// numbers the classes of a program 1, 2, ... in the order of their CLASS
// (a class may name itself and other classes in its fields, so every
// number exists before the first field is read), and Program.Classes
// keeps their names. Two programs, or two runs of a page, may give one
// number to different classes and one name different fields; nothing is
// kept between compilations, so a long-lived process (the page while the
// user types N, No, Nod, Node, or a test runner) never runs out of class
// numbers. Only one program is bounded, to MaxClasses classes. A Type
// alone therefore does not know its class's name: Name(classes) writes it
// with the program's table (check.Info.TypeName), and String, which has
// no table, writes "class#n". No table is shared, so there is nothing to
// lock or to release.
//
// The keyed maps of keyed.go share one table of pairs (R, V) between
// programs; a V that holds a class keeps only its number, which each
// program reads with its own table, so two programs whose numbers
// coincide share a pair and nothing more.

const keyedObject = 3

// MaxClasses is the number of classes one program can declare.
const MaxClasses = 1<<(23-kindShift-1) - 1

// Nil is the type of the literal NIL, which has no class of its own: it is
// assignable to every class type (Assignable) and is no type a value can
// be declared with. It is negative, like the placeholders of package
// check, so no test of the bits takes it for an array, a map or a class.
const Nil Type = -100

// ClassType returns the type of class n of a program, 1 <= n <=
// MaxClasses, or Invalid for any other n.
func ClassType(n int) Type {
	if n < 1 || n > MaxClasses {
		return Invalid
	}
	return keyed(keyedObject, Type(n)<<1)
}

// IsClass reports whether t is a class type. An array of objects is an
// array.
func (t Type) IsClass() bool { return t.isKeyed(keyedObject) && t>>kindShift&1 == 0 }

// ClassNumber returns n for the class type ClassType(n).
func (t Type) ClassNumber() int { return int(t >> (kindShift + 1)) }

// className is the name of class type t in classes, the names of a
// program's classes (Program.Classes), or "class#n" when classes does not
// have it.
func (t Type) className(classes []string) string {
	if n := t.ClassNumber(); n <= len(classes) {
		return classes[n-1]
	}
	return "class#" + strconv.Itoa(t.ClassNumber())
}

// Assignable reports whether a value of type from can be stored where a
// value of type to is wanted: the same type, or NIL where an object is.
func Assignable(from, to Type) bool { return from == to || from == Nil && to.IsClass() }

// ClassDecl is `CLASS Name { f T ᛬ g U ᛬ FUNC m(...) R { ... } }` (ADR
// 0024): its fields, then its methods (段階 2; method.go). It may appear
// only among the top-level statements; a class is visible in the whole
// program, before and after its declaration. Type is the class type,
// which the parser makes.
type ClassDecl struct {
	Pos     Pos
	Name    string
	NamePos Pos
	Fields  []FieldDecl
	Methods []*FuncDecl
	Type    Type
}

// Field returns the index of the field called name, or -1.
func (d *ClassDecl) Field(name string) int {
	for i, f := range d.Fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// NilLit is NIL, the zero value of every class.
type NilLit struct {
	Pos Pos
}

func (s *ClassDecl) StmtPos() Pos { return s.Pos }
func (*ClassDecl) stmt()          {}
func (e *NilLit) ExprPos() Pos    { return e.Pos }
func (*NilLit) expr()             {}
