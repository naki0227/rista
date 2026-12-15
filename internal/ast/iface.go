package ast

import "strconv"

// An interface (ADR 0024, 段階 4; INTERFACE) declares the signatures of
// methods and nothing else. It is structural (D0024-5): a class satisfies
// it when the class has every one of its methods with exactly the same
// parameter and result types, wherever in the program the class and the
// interface are declared; no class names the interfaces it satisfies. A
// value of an interface type is NIL or refers to an object of a class that
// satisfies it, and a call of a method on it runs the method of that
// object's class. There is no conversion back to the class (D0024-6).
//
// Its Type is keyed like a class (object.go): the kind keyedObject and,
// from bit kindShift on, a number whose bit 0 is 1 and whose other bits are
// the interface's number in the program. The parser numbers the
// interfaces of a program 1, 2, ... in the order of their INTERFACE, apart
// from the classes, so a program has at most MaxInterfaces of them as well
// as MaxClasses classes, and Table.Interfaces keeps their names.

// MaxInterfaces is the number of interfaces one program can declare.
const MaxInterfaces = MaxClasses

// InterfaceType returns the type of interface n of a program, 1 <= n <=
// MaxInterfaces, or Invalid for any other n.
func InterfaceType(n int) Type {
	if n < 1 || n > MaxInterfaces {
		return Invalid
	}
	return keyed(keyedObject, Type(n)<<1|1)
}

// IsInterface reports whether t is an interface type.
func (t Type) IsInterface() bool { return t.isKeyed(keyedObject) && t>>kindShift&1 == 1 }

// IsObject reports whether t is a class or an interface type: a value of
// it is NIL or refers to an object.
func (t Type) IsObject() bool { return t.isKeyed(keyedObject) }

// InterfaceNumber returns n for the interface type InterfaceType(n).
func (t Type) InterfaceNumber() int { return int(t >> (kindShift + 1)) }

// interfaceName is the name of interface type t in tb, or "interface#n"
// when tb does not have it.
func (t Type) interfaceName(tb *Table) string {
	if n := t.InterfaceNumber(); tb != nil && n <= len(tb.Interfaces) {
		return tb.Interfaces[n-1]
	}
	return "interface#" + strconv.Itoa(t.InterfaceNumber())
}

// InterfaceDecl is `INTERFACE Name { FUNC m(p T) R ᛬ ... }` (ADR 0024, 5):
// the signatures of its methods, which are FuncDecls without a Body. Like
// a CLASS it may appear only among the top-level statements and is
// visible in the whole program. Type is the interface type, which the
// parser makes.
type InterfaceDecl struct {
	Pos     Pos
	Name    string
	NamePos Pos
	Methods []*FuncDecl
	Type    Type
}

// Method returns the method of d called name and its index, or nil and -1.
func (d *InterfaceDecl) Method(name string) (*FuncDecl, int) {
	for i, m := range d.Methods {
		if m.Name == name {
			return m, i
		}
	}
	return nil, -1
}

// SameSignature reports whether the methods m and n have the same
// parameter types and the same result type; the names of their parameters
// do not matter.
func SameSignature(m, n *FuncDecl) bool {
	if len(m.Params) != len(n.Params) || m.Result != n.Result {
		return false
	}
	for i, p := range m.Params {
		if p.Type != n.Params[i].Type {
			return false
		}
	}
	return true
}

// Satisfies reports whether the class c has every method of the interface
// i with the same signature (SameSignature).
func Satisfies(c *ClassDecl, i *InterfaceDecl) bool {
	for _, m := range i.Methods {
		if cm := c.Method(m.Name); cm == nil || !SameSignature(cm, m) {
			return false
		}
	}
	return true
}

func (s *InterfaceDecl) StmtPos() Pos { return s.Pos }
func (*InterfaceDecl) stmt()          {}
