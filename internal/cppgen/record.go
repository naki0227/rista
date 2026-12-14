package cppgen

import (
	"strings"

	"github.com/naki0227/rista/internal/ast"
)

// A record (ADR 0015, 4; STRUCT) is a C++ struct of its fields, held by
// value: assignment, arguments and elements copy it, as the interpreter's
// records that never change behave. == compares the fields in order, as
// the interpreter does; -0 is never stored in a Float (float.go), so the
// double comparison agrees with it.

func init() {
	// The value of a key, to change a field of it in place; emitted after
	// the helpers of maps, whose names it uses.
	helpers["rista_map_ref"] = `template <class K, class V>
V& rista_map_ref(const rista_map_ptr<K, V>& m, const K& k, const char* pos) {
    const auto it = m->find(k);
    if (it == m->end()) {
        rista_array_error(pos, rista_map_missing(k));
    }
    return it->second;
}

`
}

// RecordName mangles the name of a STRUCT like Name, with the prefix r_.
func RecordName(name string) string { return "r_" + strings.ReplaceAll(name, "_", "u_") }

// fieldName mangles the name of a field.
func fieldName(name string) string { return "m_" + strings.ReplaceAll(name, "_", "u_") }

// structs returns the definitions of the records of prog, in source order,
// which is an order in which every field's type is defined before it.
func (g *gen) structs(prog *ast.Program) string {
	var b strings.Builder
	for _, s := range prog.Stmts {
		d, ok := s.(*ast.StructDecl)
		if !ok {
			continue
		}
		b.WriteString("struct " + RecordName(d.Name) + " {\n")
		for _, f := range d.Fields {
			b.WriteString("    " + g.cppType(f.Type) + " " + fieldName(f.Name) + "{};\n")
		}
		// The defaulted <=> compares the fields in order, as the
		// interpreter orders records (ADR 0015, stage 3), and gives ==.
		b.WriteString("    auto operator<=>(const " + RecordName(d.Name) + "&) const = default;\n};\n\n")
	}
	return b.String()
}

// selector emits x.f. The field is copied at once into a temporary when
// the record is an element read in place (ref.go), so the reference is
// not used after anything that may change the array.
func (g *gen) selector(b *block, e *ast.Selector) string {
	if path, x, obj := g.objectPath(e); obj != nil {
		return g.objectField(b, e, path, x, obj)
	}
	x, ref := g.elem(b, e.X)
	text := x + "." + fieldName(e.Name)
	if !ref {
		return text
	}
	t := g.temp()
	b.add("const %s %s = %s;", g.cppType(g.info.Types[e]), t, text)
	return t
}

// construct emits R(a ᛫ b ...).
func (g *gen) construct(b *block, e *ast.Call) string {
	args := make([]string, len(e.Args))
	for i, a := range e.Args {
		args[i] = g.expr(b, a)
	}
	return g.cppType(g.info.Types[e]) + "{" + strings.Join(args, ", ") + "}"
}

// setField emits x.f = v: the record below the fields is reached, in the
// variable, the element or the map value, its index or key checked after
// the value is evaluated, as the interpreter does.
func (g *gen) setField(b *block, s *ast.SetField) {
	if path, x, obj := g.objectPath(s.Target); obj != nil {
		g.setObjectField(b, s, path, x, obj)
		return
	}
	var names []string
	var x ast.Expr = s.Target
	for {
		sel, ok := x.(*ast.Selector)
		if !ok {
			break
		}
		names = append([]string{fieldName(sel.Name)}, names...)
		x = sel.X
	}
	path := "." + strings.Join(names, ".")
	switch x := x.(type) {
	case *ast.Ident:
		b.add("%s%s = %s;", Name(x.Name), path, g.expr(b, s.Value))
	case *ast.Index:
		g.arrays = true
		a := g.expr(b, x.X)
		i := g.expr(b, x.Index)
		v := g.expr(b, s.Value)
		if m := g.info.Types[x.X]; m.IsMap() {
			g.maps = true
			g.helpers["rista_map_ref"] = true
			b.add("rista_map_ref%s(%s, %s, %s)%s = %s;", g.mapArgs(m), a, i, cString(x.Pos.String()), path, v)
			return
		}
		k := g.temp()
		b.add("const std::size_t %s = rista_index<%s>(%s, %s, %s);", k, g.cppType(g.info.Types[x]), a, i, cString(x.Pos.String()))
		b.add("(*%s)[%s]%s = %s;", a, k, path, v)
	default:
		panic("cppgen: a field of a value that is not stored")
	}
}

// rootName returns the variable whose record s changes, or "" when it
// changes an element.
func rootName(s *ast.SetField) string {
	var x ast.Expr = s.Target
	for {
		switch e := x.(type) {
		case *ast.Selector:
			x = e.X
		case *ast.Ident:
			return e.Name
		default:
			return ""
		}
	}
}
