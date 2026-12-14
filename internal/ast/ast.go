// Package ast defines Rista's common semantic syntax tree. Every front end
// (linear text, magic-circle data) lowers to these nodes, and the type
// checker, interpreter and C++ generator consume only them (ADR 0001).
package ast

import "strconv"

// Pos locates a node in its source. Unit names the source fragment (empty for
// a whole linear file, a segment ID for magic-circle data). Line and Col are
// 1-based; Col counts Unicode code points.
type Pos struct {
	Unit      string
	Line, Col int
}

func (p Pos) String() string {
	lc := strconv.Itoa(p.Line) + ":" + strconv.Itoa(p.Col)
	if p.Unit == "" {
		return lc
	}
	return p.Unit + ":" + lc
}

// Type is a Rista value type: a base type, or an array of a type
// (ADR 0008). It is a comparable integer of three fields:
//
//	bits 0-3   the head: Int, Bool, String, Float, the three heap types
//	           (heap.go), the three set types (set.go) and the three map
//	           types (map.go), one for each key type, 14 for a record
//	           (record.go) and 15 for a heap, set or map of records
//	           (keyed.go) or a class (object.go)
//	bits 4-7   the number of array dimensions, 0 to 8 (the parser stops
//	           at 8)
//	bits 8-30  the value type V of a map type, itself a Type (map.go), the
//	           number of a record's definition (record.go), or the kind
//	           and number of a heap, set or map of records (keyed.go) or
//	           of a class (object.go)
//
// So []Heap[Int] works like []Int, and an array of maps like an array of
// any other type: ArrayOf adds one dimension to whatever t is.
type Type int

const (
	Invalid Type = iota
	Int
	Bool
	String // ADR 0006
	Float  // ADR 0009

	// The heaps (ADR 0015) have fixed numbers like the scalars, since
	// their element can only be one of three types. A Type then stays an
	// integer: a pointer to a description of the type was measured at
	// 6 KB more WASM.
	heapInt
	heapFloat
	heapString
	setInt // set.go
	setFloat
	setString
	mapInt // map.go; Map[Int]V, whose V is in the bits from mapShift on
	mapFloat
	mapString
)

// arrayStep is the difference between a type and an array of it.
const arrayStep = 16

// headMask selects the head of a type, and dimsMask its array dimensions.
const (
	headMask = arrayStep - 1
	dimsMask = 15 * arrayStep
)

// ArrayOf returns the type []t.
func ArrayOf(t Type) Type { return t + arrayStep }

// IsArray reports whether t is an array type. The first test keeps out the
// negative types that package check uses as placeholders, whose bits are
// all set.
func (t Type) IsArray() bool { return t >= arrayStep && t&dimsMask != 0 }

// Elem returns the element type of an array type.
func (t Type) Elem() Type { return t - arrayStep }

// Base returns t without its array dimensions; for an array of maps it is
// the whole map type.
func (t Type) Base() Type { return t &^ dimsMask }

var typeNames = [...]string{"invalid", "Int", "Bool", "String", "Float", "Heap[Int]", "Heap[Float]", "Heap[String]",
	"Set[Int]", "Set[Float]", "Set[String]"}

// String writes t in the Latin names. A class or a record, whose name
// only its program knows (Table), is written "class#n" or "record#n", and
// so are the key and value of a map keyed by a record; Name writes them.
func (t Type) String() string { return t.Name(nil) }

// Name is String with the table tb of t's program.
func (t Type) Name(tb *Table) string {
	if t.IsArray() {
		return "[]" + t.Elem().Name(tb)
	}
	if t.IsMap() {
		return "Map[" + t.MapKey(tb).Name(tb) + "]" + t.MapVal(tb).Name(tb)
	}
	if t.IsRecord() {
		return t.recordName(tb)
	}
	if t.IsClass() {
		return t.className(tb)
	}
	if t.IsInterface() {
		return t.interfaceName(tb)
	}
	if t == Nil {
		return "NIL"
	}
	if t.isKeyed(keyedHeap) {
		return "Heap[" + t.HeapElem().Name(tb) + "]"
	}
	if t.isKeyed(keyedSet) {
		return "Set[" + t.SetElem().Name(tb) + "]"
	}
	if t < 0 || int(t) >= len(typeNames) {
		return "invalid"
	}
	return typeNames[t]
}

// Program is a sequence of statements in the top-level scope.
type Program struct {
	Stmts []Stmt
	// Table holds the names of the program's classes, its records and
	// the pairs of its maps keyed by a record, which the parser numbers
	// in the program (record.go, keyed.go, object.go). It is nil for a
	// program without them.
	Table *Table
}

// Stmt is a statement node.
type Stmt interface {
	StmtPos() Pos
	stmt()
}

// VarDecl is `VAR Name Type [= Init]`; Init is nil for the zero value.
type VarDecl struct {
	Pos      Pos
	Name     string
	NamePos  Pos
	Type     Type
	Init     Expr
	Inferred bool // declared with `Name := Init`; Type is set by the checker
}

// Assign is `Name = Value`.
type Assign struct {
	Pos   Pos
	Name  string
	Value Expr
}

// SetIndex is `Target = Value` where Target is an element of an array,
// such as `a[i]` or `grid[y][x]` (ADR 0008).
type SetIndex struct {
	Target *Index
	Value  Expr
}

// Print is `print(Value)`.
type Print struct {
	Pos   Pos
	Value Expr
}

func (s *VarDecl) StmtPos() Pos  { return s.Pos }
func (s *Assign) StmtPos() Pos   { return s.Pos }
func (s *Print) StmtPos() Pos    { return s.Pos }
func (s *SetIndex) StmtPos() Pos { return s.Target.X.ExprPos() }
func (*SetIndex) stmt()          {}
func (*VarDecl) stmt()           {}
func (*Assign) stmt()            {}
func (*Print) stmt()             {}

// Expr is an expression node.
type Expr interface {
	ExprPos() Pos
	expr()
}

// IntLit is a non-negative decimal literal. Digits keeps the source text so
// the checker can report literals outside the Int range (ADR 0004).
type IntLit struct {
	Pos    Pos
	Digits string
}

// FloatLit is a decimal literal with a fraction, such as 2.5 or 1.0e-9
// (ADR 0009). Text keeps the source text.
type FloatLit struct {
	Pos  Pos
	Text string
}

func (e *FloatLit) ExprPos() Pos { return e.Pos }
func (*FloatLit) expr()          {}

// BoolLit is TRUE or FALSE.
type BoolLit struct {
	Pos   Pos
	Value bool
}

// StringLit is a ᚛…᚜ literal; Value has its escapes resolved.
type StringLit struct {
	Pos   Pos
	Value string
}

// Ident refers to a variable.
type Ident struct {
	Pos  Pos
	Name string
}

// Unary is `Op X` for Op in "-", "+", "!".
type Unary struct {
	Pos Pos
	Op  string
	X   Expr
}

// Binary is `X Op Y`. Pos is the operator's position.
type Binary struct {
	Pos  Pos
	Op   string
	X, Y Expr
}

// Index is `X[Index]`. Pos is the position of "[".
type Index struct {
	Pos   Pos
	X     Expr
	Index Expr
}

// ArrayLit is `[E1 ᛫ E2 ...]` with at least one element; Pos is "[".
type ArrayLit struct {
	Pos   Pos
	Elems []Expr
}

func (e *Index) ExprPos() Pos     { return e.Pos }
func (e *ArrayLit) ExprPos() Pos  { return e.Pos }
func (*Index) expr()              {}
func (*ArrayLit) expr()           {}
func (e *IntLit) ExprPos() Pos    { return e.Pos }
func (e *BoolLit) ExprPos() Pos   { return e.Pos }
func (e *StringLit) ExprPos() Pos { return e.Pos }
func (e *Ident) ExprPos() Pos     { return e.Pos }
func (e *Unary) ExprPos() Pos     { return e.Pos }
func (e *Binary) ExprPos() Pos    { return e.Pos }
func (*IntLit) expr()             {}
func (*BoolLit) expr()            {}
func (*StringLit) expr()          {}
func (*Ident) expr()              {}
func (*Unary) expr()              {}
func (*Binary) expr()             {}
