package cppgen

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/ast"
)

// A class (ADR 0024, 段階 1; CLASS) is a C++ struct of its fields, and an
// object is a raw pointer to one, held in a std::deque of its class
// (D0024-7): the deque never moves an object, owns them all, and frees
// them when the program ends, so a cycle of objects never leaks (LeakSanitizer
// stays quiet) and a long chain is freed without recursion. NIL is nullptr.
// Every object made counts 8 + the number of its fields against the
// budget, in the same counter as arrays (budget.go), so the program stops
// where the interpreter does (D0024-17 (b)).

// classHelper is emitted once when the program has a class, after the
// helpers of arrays and of the budget, whose rista_array_error and
// rista_charge it uses.
const classHelper = `template <class T, class... A>
T* rista_new_object(std::int64_t cost, const char* pos, A&&... fields) {
    rista_charge(cost, pos);
    static std::deque<T> arena;
    return &arena.emplace_back(T{std::forward<A>(fields)...});
}

template <class T>
T* rista_obj(T* p, const char* pos) {
    if (p == nullptr) {
        rista_array_error(pos, "` + arrays.NilMessage + `");
    }
    return p;
}

`

// ClassName mangles the name of a CLASS like Name, with the prefix c_.
func ClassName(name string) string { return "c_" + strings.ReplaceAll(name, "_", "u_") }

// ObjectType is the C++ type of an object of the class called name: an
// alias of the pointer, so that const before it, as the generator writes
// every temporary, makes the pointer const and not the object.
func ObjectType(name string) string { return "o_" + strings.ReplaceAll(name, "_", "u_") }

// classes returns the forward declarations of every class of prog, which
// go before the records (a record holds no object), and the definitions,
// which go after them: a class may hold records, and arrays and maps of
// any class.
func (g *gen) classes(prog *ast.Program) (decls, defs string) {
	var d, b strings.Builder
	idecls, idefs := g.interfaces(prog) // the bases of the classes (iface.go)
	d.WriteString(idecls)
	b.WriteString(idefs)
	for _, s := range prog.Stmts {
		c, ok := s.(*ast.ClassDecl)
		if !ok {
			continue
		}
		g.arrays, g.objects = true, true
		d.WriteString("struct " + ClassName(c.Name) + ";\nusing " + ObjectType(c.Name) + " = " + ClassName(c.Name) + "*;\n")
		bases := g.bases(c)
		b.WriteString("struct " + ClassName(c.Name) + bases + " {\n")
		for _, f := range c.Fields {
			g.uses(f.Type)
			b.WriteString("    " + g.cppType(f.Type) + " " + fieldName(f.Name) + ";\n")
		}
		if bases != "" { // no aggregate
			b.WriteString(g.constructor(c))
		}
		for _, m := range c.Methods { // member functions keep the struct an aggregate (without a base)
			b.WriteString("    " + g.methodSignature(m, "", false) + ";\n")
		}
		b.WriteString("};\n\n")
	}
	if d.Len() > 0 {
		d.WriteString("\n")
	}
	return d.String(), b.String()
}

// objectPath returns the C++ text of the field x.f... of an object, and
// the expression of the object and the selector where a NIL object is
// reported, when the chain of fields from e reaches one; obj is nil when
// e is a field of a record that no object holds.
func (g *gen) objectPath(e *ast.Selector) (path string, x ast.Expr, obj *ast.Selector) {
	x = e
	for {
		sel, ok := x.(*ast.Selector)
		if !ok {
			return "", nil, nil
		}
		if g.info.Types[sel.X].IsClass() {
			return "->" + fieldName(sel.Name) + path, sel.X, sel
		}
		path = "." + fieldName(sel.Name) + path
		x = sel.X
	}
}

// objectField emits a read of a field of an object: the object, its check
// of NIL, and a copy of the field, so a later change of the object does
// not change the value read (the interpreter reads it at once too).
func (g *gen) objectField(b *block, e *ast.Selector, path string, x ast.Expr, obj *ast.Selector) string {
	o := g.checkedObject(b, x, obj.Pos)
	t := g.temp()
	b.add("const %s %s = %s%s;", g.cppType(g.info.Types[e]), t, o, path)
	return t
}

// fieldRef emits the object of e, a field of an object holding an array,
// and returns C++ text that names the field in place, without copying
// the shared_ptr (G-3, ref.go). It does so only when none of later, the
// expressions evaluated before the text is used, has a call: nothing else
// can replace the field in between. The object is checked for NIL at once
// and kept in a temporary, so the order of the checks stays that of the
// interpreter (the object, its check, then later). ok is false otherwise.
func (g *gen) fieldRef(b *block, e ast.Expr, later ...ast.Expr) (text string, ok bool) {
	sel, isSel := e.(*ast.Selector)
	if !isSel || !g.info.Types[sel].IsArray() || g.hasCall(later...) {
		return "", false
	}
	path, x, obj := g.objectPath(sel)
	if obj == nil {
		return "", false
	}
	o := g.checkedObject(b, x, obj.Pos)
	if _, self := x.(*ast.SelfExpr); !self {
		p := g.temp()
		b.add("%s const %s = %s;", g.cppType(g.info.Types[x]), p, o)
		o = p
	}
	return o + path, true
}

// checkedObject emits the object x and returns it checked for NIL at pos;
// SELF is never NIL and is not checked (ADR 0024, 7.6).
func (g *gen) checkedObject(b *block, x ast.Expr, pos ast.Pos) string {
	o := g.expr(b, x)
	if _, self := x.(*ast.SelfExpr); self {
		return o
	}
	return "rista_obj(" + o + ", " + cString(pos.String()) + ")"
}

// setObjectField emits x.f... = v on an object: the object, the value,
// then the check of NIL, as the interpreter does.
func (g *gen) setObjectField(b *block, s *ast.SetField, path string, x ast.Expr, obj *ast.Selector) {
	o := g.expr(b, x)
	v := g.expr(b, s.Value)
	if _, self := x.(*ast.SelfExpr); self {
		b.add("%s%s = %s;", o, path, v)
		return
	}
	b.add("rista_obj(%s, %s)%s = %s;", o, cString(obj.Pos.String()), path, v)
}

// constructObject emits C(a ᛫ b ...) as its own statement: it may stop the
// program when the budget is spent.
func (g *gen) constructObject(b *block, e *ast.Call, d *ast.ClassDecl) string {
	args := []string{strconv.Itoa(arrays.ArrayCost+len(d.Fields)) + "LL", cString(e.Pos.String())}
	for i, a := range e.Args {
		v := g.expr(b, a)
		if g.info.Types[a] == ast.Nil { // a pointer, not std::nullptr_t, for T{...}
			v = "static_cast<" + g.cppType(d.Fields[i].Type) + ">(nullptr)"
		}
		args = append(args, v)
	}
	t := g.temp()
	b.add("const %s %s = rista_new_object<%s>(%s);", g.cppType(d.Type), t, ClassName(d.Name), strings.Join(args, ", "))
	return t
}
