//go:build ristadebug

package interp

import (
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// rg generates programs for TestDebugScopes (from the review of stage 1):
// recursion with array parameters, arrays, Strings with control and bidi
// characters, readInt, division at run time, FOR with BREAK and CONTINUE,
// IF with ELSE IF and ELSE. For every line that starts a statement it
// records the function and the names in scope before that statement.
type rg struct {
	r      *rand.Rand
	lines  []string
	scope  map[int][]string // line (1-based) -> names in scope before the statement
	fnOf   map[int]string
	cur    []rv
	fn     string
	names  int
	loops  int
	funcs  []string
	inFunc bool
}

type rv struct{ name, typ string }

func (g *rg) nm(p string) string { g.names++; return p + strconv.Itoa(g.names) }

func (g *rg) emit(depth int, s string) {
	line := len(g.lines) + 1
	var ns []string
	for _, v := range g.cur {
		ns = append(ns, v.name)
	}
	sort.Strings(ns)
	g.scope[line] = ns
	g.fnOf[line] = g.fn
	g.lines = append(g.lines, strings.Repeat("    ", depth)+s)
}

// raw writes a line on which no statement starts (a closing brace).
func (g *rg) raw(depth int, s string) {
	g.lines = append(g.lines, strings.Repeat("    ", depth)+s)
}

func (g *rg) pick(typ string) string {
	var c []string
	for _, v := range g.cur {
		if v.typ == typ {
			c = append(c, v.name)
		}
	}
	if len(c) == 0 {
		return ""
	}
	return c[g.r.Intn(len(c))]
}

func (g *rg) intExpr(d int) string {
	if d <= 0 {
		if v := g.pick("Int"); v != "" && g.r.Intn(3) > 0 {
			return v
		}
		return strconv.Itoa(g.r.Intn(7) - 1)
	}
	switch g.r.Intn(12) {
	case 0:
		if a := g.pick("[]Int"); a != "" {
			return "len(" + a + ")"
		}
	case 1:
		if a := g.pick("[]Int"); a != "" {
			return a + "[" + g.intExpr(0) + "]"
		}
	case 2:
		if len(g.funcs) > 0 && !g.inFunc || len(g.funcs) > 0 && g.r.Intn(3) == 0 {
			if a := g.pick("[]Int"); a != "" {
				return g.funcs[g.r.Intn(len(g.funcs))] + "(" + g.intExpr(0) + "᛫ " + a + ")"
			}
		}
	case 3:
		if g.r.Intn(4) == 0 {
			return "readInt()"
		}
	case 4:
		v := g.intExpr(0)
		return "(" + g.intExpr(d-1) + " / (" + v + " - " + v + " + " + strconv.Itoa(g.r.Intn(2)) + "))"
	case 5:
		return "(" + g.intExpr(d-1) + " * " + g.intExpr(d-1) + ")"
	case 6:
		if s := g.pick("String"); s != "" {
			return "len(" + s + ")"
		}
	}
	return "(" + g.intExpr(d-1) + " + " + g.intExpr(d-1) + ")"
}

func (g *rg) cond() string {
	ops := []string{"<", ">", "==", "!=", "<=", ">="}
	return g.intExpr(1) + " " + ops[g.r.Intn(len(ops))] + " " + g.intExpr(1)
}

func (g *rg) block(depth, n int, pre func()) {
	mark := len(g.cur)
	if pre != nil {
		pre()
	}
	for i := 0; i < n; i++ {
		g.stmt(depth)
	}
	g.cur = g.cur[:mark]
}

func (g *rg) stmt(depth int) {
	k := g.r.Intn(16)
	if depth >= 3 && k >= 10 {
		k = g.r.Intn(10)
	}
	switch k {
	case 0, 1:
		n := g.nm("v")
		g.emit(depth, n+" := "+g.intExpr(2)+"᛬")
		g.cur = append(g.cur, rv{n, "Int"})
	case 2:
		n := g.nm("s")
		g.emit(depth, n+" := ᚛ab᚜ + chr(8238) + chr(10) + chr(27)᛬")
		g.cur = append(g.cur, rv{n, "String"})
	case 3:
		n := g.nm("a")
		if g.r.Intn(2) == 0 {
			g.emit(depth, "VAR "+n+" []Int᛬")
		} else {
			g.emit(depth, n+" := ["+g.intExpr(0)+"᛫ "+g.intExpr(0)+"]᛬")
		}
		g.cur = append(g.cur, rv{n, "[]Int"})
	case 4:
		if v := g.pick("Int"); v != "" {
			g.emit(depth, v+" = "+g.intExpr(2)+"᛬")
			return
		}
		g.emit(depth, "print("+g.intExpr(2)+")᛬")
	case 5:
		if s := g.pick("String"); s != "" {
			if g.r.Intn(2) == 0 {
				g.emit(depth, s+" = "+s+" + "+s+"᛬")
			} else { // appended in place (ADR 0022)
				g.emit(depth, s+" = "+s+" + chr(5792) + toString("+g.intExpr(1)+")᛬")
			}
			return
		}
		g.emit(depth, "print("+g.intExpr(1)+")᛬")
	case 6:
		if a := g.pick("[]Int"); a != "" {
			if g.r.Intn(2) == 0 {
				g.emit(depth, "push("+a+"᛫ "+g.intExpr(1)+")᛬")
			} else {
				g.emit(depth, a+"["+g.intExpr(0)+"] = "+g.intExpr(1)+"᛬")
			}
			return
		}
		g.emit(depth, "print("+g.intExpr(1)+")᛬")
	case 7, 8:
		g.emit(depth, "print("+g.intExpr(2)+")᛬")
	case 9:
		if g.loops > 0 {
			g.emit(depth, "IF "+g.cond()+" { "+[]string{"BREAK", "CONTINUE"}[g.r.Intn(2)]+" }")
			return
		}
		if s := g.pick("String"); s != "" {
			g.emit(depth, "print("+s+")᛬")
			return
		}
		if a := g.pick("[]Int"); a != "" {
			g.emit(depth, "print("+a+")᛬")
			return
		}
		g.emit(depth, "print(1)᛬")
	case 10, 11:
		g.emit(depth, "IF "+g.cond()+" {")
		g.block(depth+1, g.r.Intn(3), nil)
		for g.r.Intn(2) == 0 {
			g.emit(depth, "} ELSE IF "+g.cond()+" {")
			g.block(depth+1, g.r.Intn(3), nil)
		}
		if g.r.Intn(2) == 0 {
			g.raw(depth, "} ELSE {")
			g.block(depth+1, g.r.Intn(3), nil)
		}
		g.raw(depth, "}")
	case 12, 13:
		kn := g.nm("k")
		g.emit(depth, kn+" := 0᛬")
		g.cur = append(g.cur, rv{kn, "Int"})
		bound := g.r.Intn(6)
		g.loops++
		if g.r.Intn(2) == 0 {
			g.emit(depth, "FOR "+kn+" < "+strconv.Itoa(bound)+" {")
		} else {
			g.emit(depth, "FOR {")
		}
		g.block(depth+1, 1+g.r.Intn(3), func() {
			g.emit(depth+1, kn+" = "+kn+" + 1᛬")
			g.emit(depth+1, "IF "+kn+" > "+strconv.Itoa(bound)+" { BREAK }")
		})
		g.loops--
		g.raw(depth, "}")
	default:
		if len(g.funcs) > 0 {
			a := g.pick("[]Int")
			if a == "" {
				a = g.nm("a")
				g.emit(depth, "VAR "+a+" []Int᛬")
				g.cur = append(g.cur, rv{a, "[]Int"})
			}
			n := g.nm("v")
			arg := strconv.Itoa(g.r.Intn(6))
			if g.r.Intn(8) == 0 {
				arg = strconv.Itoa(100 + g.r.Intn(300))
			}
			g.emit(depth, n+" := "+g.funcs[g.r.Intn(len(g.funcs))]+"("+arg+"᛫ "+a+")᛬")
			g.cur = append(g.cur, rv{n, "Int"})
			return
		}
		g.emit(depth, "print(2)᛬")
	}
}

func (g *rg) program() string {
	for i := g.r.Intn(3); i > 0; i-- {
		f := g.nm("f")
		g.fn, g.inFunc = f, true
		g.cur = []rv{{"n", "Int"}, {"a", "[]Int"}}
		g.raw(0, "FUNC "+f+"(n Int᛫ a []Int) Int {")
		g.emit(1, "IF n <= 0 { RETURN len(a) }")
		for j := g.r.Intn(4); j > 0; j-- {
			g.stmt(1)
		}
		g.funcs = append(g.funcs, f)
		g.emit(1, "RETURN "+f+"(n - 1᛫ a) + "+g.intExpr(1)+"᛬")
		g.raw(0, "}")
	}
	g.fn, g.inFunc, g.cur = "", false, nil
	g.block(0, 3+g.r.Intn(10), nil)
	return strings.Join(g.lines, "\n")
}
