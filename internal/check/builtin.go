package check

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// builtin is the signature of a predeclared function.
type builtin struct {
	params []ast.Type
	result ast.Type
	pure   bool // a call statement that drops the value is an error
	reads  bool // reads standard input
}

// builtins are the predeclared functions (ADR 0006 to ADR 0010, ADR 0012,
// ADR 0015). Their names cannot be declared, so the interpreter and the C++
// generator can recognise a call by its name alone.
// The entries without params take several types; arrayCall, mathCall and
// convCall check them. The functions of sets and maps name their types
// through the set or map they take (set.go, map.go).
var builtins = map[string]builtin{
	"len":        {result: ast.Int, pure: true},
	"push":       {},
	"pop":        {},
	"copy":       {pure: true},
	"fill":       {pure: true},
	"top":        {pure: true},
	"add":        {params: setKey},
	"has":        {params: orderedKey, result: ast.Bool, pure: true},
	"delete":     {params: orderedKey},
	"keys":       {params: orderedOnly, result: setKeys, pure: true},
	"first":      {params: orderedOnly, result: setKeyType, pure: true},
	"last":       {params: orderedOnly, result: setKeyType, pure: true},
	"atLeast":    {params: orderedBound, result: setKeyType, pure: true},
	"above":      {params: orderedBound, result: setKeyType, pure: true},
	"atMost":     {params: orderedBound, result: setKeyType, pure: true},
	"below":      {params: orderedBound, result: setKeyType, pure: true},
	"get":        {params: mapGet, result: mapValType, pure: true},
	"readInt":    {result: ast.Int, reads: true},
	"readString": {result: ast.String, reads: true},
	"readLine":   {result: ast.String, reads: true},
	"readFloat":  {result: ast.Float, reads: true},
	"toFloat":    {pure: true},
	"toInt":      {pure: true},
	"toString":   {pure: true},
	"sqrt":       {params: []ast.Type{ast.Float}, result: ast.Float, pure: true},
	"min":        {pure: true},
	"max":        {pure: true},
	"abs":        {pure: true},
	"sort":       {},
	"reverse":    {},
	"write":      {},
	"slice":      {params: []ast.Type{ast.String, ast.Int, ast.Int}, result: ast.String, pure: true},
	"chars":      {params: []ast.Type{ast.String}, result: ast.ArrayOf(ast.String), pure: true},
	"join":       {params: []ast.Type{ast.ArrayOf(ast.String), ast.String}, result: ast.String, pure: true},
	"ord":        {params: []ast.Type{ast.String}, result: ast.Int, pure: true},
	"chr":        {params: []ast.Type{ast.Int}, result: ast.String, pure: true},
	"toFixed":    {params: []ast.Type{ast.Float, ast.Int}, result: ast.String, pure: true},
}

// IsBuiltin reports whether name is a predeclared function.
func IsBuiltin(name string) bool {
	_, ok := builtins[name]
	return ok
}

// predeclared reports names that a program may not declare.
func predeclared(name string) bool { return name == "print" || IsBuiltin(name) }

// builtinCall checks a call of a predeclared function.
func (c *checker) builtinCall(e *ast.Call, b builtin) (ast.Type, error) {
	c.info.Reads = c.info.Reads || b.reads
	switch e.Name {
	case "len", "push", "pop", "top", "copy", "fill":
		return c.arrayCall(e)
	case "min", "max", "abs", "sort", "reverse", "write":
		return c.mathCall(e)
	case "toInt", "toFloat", "toString":
		return c.convCall(e)
	}
	if len(e.Args) != len(b.params) {
		return ast.Invalid, errorf(e.Pos, "%s takes %s argument(s), got %s", e.Name, strconv.Itoa(len(b.params)), strconv.Itoa(len(e.Args)))
	}
	// The key and value types of the set or map that the function takes,
	// if it takes one.
	key, val := ast.Invalid, ast.Invalid
	for i, a := range e.Args {
		want := b.params[i]
		place := ast.Invalid // the default of get is typed by the map, like an argument (exprAs)
		if want == mapValType {
			place = val
		}
		t, err := c.exprAs(a, place)
		if err != nil {
			return ast.Invalid, err
		}
		switch want {
		case anySet, anyOrdered, anyMap:
			if msg := collection(want, t); msg != "" {
				return ast.Invalid, errorf(a.ExprPos(), "argument 1 of %s must be %s, got %s%s", e.Name, msg, c.str(t), orderedHint(e.Name, t))
			}
			want, key, val = t, t.SetElem(), ast.Invalid
			if t.IsMap() {
				key, val = t.MapKey(c.info.Table), t.MapVal(c.info.Table)
			}
		case setKeyType:
			want = key
		case mapValType:
			want = val
		}
		if !c.assignable(t, want) {
			return ast.Invalid, errorf(a.ExprPos(), "argument %s of %s must be %s, got %s%s", strconv.Itoa(i+1), e.Name, c.str(want), c.str(t), c.why(t, want))
		}
	}
	return setResult(b.result, key, val), nil
}

// arrayCall checks the functions whose types depend on their arguments
// (ADR 0006, ADR 0008):
//
//	len(s String) Int     len(a []T) Int
//	push(a []T ᛫ v T)     pop(a []T) T
//	copy(a []T) []T       fill(n Int ᛫ v T) []T
//
// len, push, pop and copy take a heap too, and top takes only a heap
// (heap.go); len and copy take a set (set.go) and a map (map.go).
func (c *checker) arrayCall(e *ast.Call) (ast.Type, error) {
	want := 1
	if e.Name == "push" || e.Name == "fill" {
		want = 2
	}
	if len(e.Args) != want {
		return ast.Invalid, errorf(e.Pos, "%s takes %s argument(s), got %s", e.Name, strconv.Itoa(want), strconv.Itoa(len(e.Args)))
	}
	types := make([]ast.Type, len(e.Args))
	for i, a := range e.Args {
		want := ast.Invalid // push(a ᛫ [NIL]) takes the class from a (ADR 0024)
		if i == 1 && e.Name == "push" && types[0].IsArray() {
			want = types[0].Elem()
		}
		t, err := c.exprAs(a, want)
		if err != nil {
			return ast.Invalid, err
		}
		types[i] = t
	}
	first := e.Args[0].ExprPos()
	switch e.Name {
	case "len":
		if types[0] != ast.String && !types[0].IsRef() {
			return ast.Invalid, errorf(first, "argument 1 of len must be String, an array, a heap, a set or a map, got %s", c.str(types[0]))
		}
		return ast.Int, nil
	case "fill":
		if types[1] == ast.Nil {
			return ast.Invalid, errorf(e.Args[1].ExprPos(), nilNeedsType)
		}
		if types[0] != ast.Int {
			return ast.Invalid, errorf(first, "argument 1 of fill must be Int (the length), got %s", c.str(types[0]))
		}
		if dims(types[1]) >= maxDims {
			return ast.Invalid, errorf(e.Args[1].ExprPos(), "too many array dimensions")
		}
		return ast.ArrayOf(types[1]), nil
	}
	if e.Name == "top" && !types[0].IsHeap() {
		return ast.Invalid, errorf(first, "argument 1 of top must be a heap, got %s%s", c.str(types[0]), orderedHint("top", types[0]))
	}
	if e.Name == "copy" && types[0].IsInterface() {
		return ast.Invalid, errorf(first, "copy cannot copy an object of %s: objects are shared, never copied (ADR 0024)", c.str(types[0]))
	}
	if e.Name == "copy" && types[0].IsClass() {
		return ast.Invalid, errorf(first, "copy cannot copy an object of %s: objects are shared, never copied (ADR 0024); make a new one with %s(...)", c.str(types[0]), c.str(types[0]))
	}
	if !types[0].IsRef() || (types[0].IsSet() || types[0].IsMap()) && e.Name != "copy" {
		what := "an array or a heap"
		if e.Name == "copy" {
			what = "an array, a heap, a set or a map"
		}
		return ast.Invalid, errorf(first, "argument 1 of %s must be %s, got %s%s", e.Name, what, c.str(types[0]), orderedHint(e.Name, types[0]))
	}
	elem := types[0].Elem()
	if types[0].IsHeap() {
		elem = types[0].HeapElem()
	}
	switch e.Name {
	case "push":
		if !c.assignable(types[1], elem) {
			return ast.Invalid, errorf(e.Args[1].ExprPos(), "cannot push a %s value onto %s%s", c.str(types[1]), c.str(types[0]), c.why(types[1], elem))
		}
		return ast.Invalid, nil
	case "pop", "top":
		return elem, nil
	}
	return types[0], nil // copy
}

// maxDims matches the parser's limit on []...[]T.
const maxDims = 8

func dims(t ast.Type) int {
	n := 0
	for ; t.IsArray(); t = t.Elem() {
		n++
	}
	return n
}
