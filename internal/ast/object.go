package ast

// A class (ADR 0024, 段階 1; CLASS) is a reference to an object with named
// fields that change in place. Its Type is keyed (keyed.go) with the kind
// keyedObject, which no heap, set or map uses, and from bit kindShift on a
// number whose bit 0 is 0 for a class (1 is kept for the interfaces of
// 段階 4) and whose other bits are the class's number in a table that
// every program shares. Such a Type stays below 1<<23, so []Node,
// Map[Int]Node and the value of any map can hold a class.
//
// The table is keyed by the name alone: a class may name itself and other
// classes in its fields, so its number must exist before its fields are
// read (the parser registers every CLASS of a program before it reads the
// first statement). The fields are not in the table. They belong to one
// program (ClassDecl, and check.Info.Classes), so two programs, or two runs
// of a page, may declare classes of one name with different fields; a
// program has one class of each name, so within it a Type names one
// declaration.

const keyedObject = 3

// MaxClasses is the number of class names the table can hold.
const MaxClasses = 1<<(23-kindShift-1) - 1

// Nil is the type of the literal NIL, which has no class of its own: it is
// assignable to every class type (Assignable) and is no type a value can
// be declared with. It is negative, like the placeholders of package
// check, so no test of the bits takes it for an array, a map or a class.
const Nil Type = -100

// ClassOf returns the type of the class called name, adding the name to
// the table if it is new, or Invalid when the table is full.
func ClassOf(name string) Type {
	t := Invalid
	records.lock.lock()
	n, ok := records.classes[name]
	switch {
	case ok:
		t = keyed(keyedObject, n<<1)
	case len(records.classNames) < MaxClasses:
		if records.classes == nil {
			records.classes = map[string]Type{}
		}
		records.classNames = append(records.classNames, name)
		n = Type(len(records.classNames))
		records.classes[name] = n
		t = keyed(keyedObject, n<<1)
	}
	records.lock.unlock()
	return t
}

// IsClass reports whether t is a class type. An array of objects is an
// array.
func (t Type) IsClass() bool { return t.isKeyed(keyedObject) && t>>kindShift&1 == 0 }

// ClassName returns the name of a class type.
func (t Type) ClassName() string {
	records.lock.lock()
	name := records.classNames[t>>(kindShift+1)-1]
	records.lock.unlock()
	return name
}

// Assignable reports whether a value of type from can be stored where a
// value of type to is wanted: the same type, or NIL where an object is.
func Assignable(from, to Type) bool { return from == to || from == Nil && to.IsClass() }

// ClassDecl is `CLASS Name { f T ᛬ g U }` (ADR 0024, 段階 1: fields only).
// It may appear only among the top-level statements; a class is visible in
// the whole program, before and after its declaration. Type is the class
// type, which the parser makes.
type ClassDecl struct {
	Pos     Pos
	Name    string
	NamePos Pos
	Fields  []FieldDecl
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
