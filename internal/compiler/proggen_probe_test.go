package compiler

import (
	"strings"
)

// The end of a random program with classes (ADR 0024, 段階 6). The random
// statements call few methods at run time: objects are often NIL and most
// calls are guarded, so without this end about one program in eight ran
// a method and one in twenty an interface dispatch (review, 2026-12-14).
// probe makes a fresh object of every class that has methods, from
// literals only, holds it in a variable of an interface it satisfies when
// there is one, prints probeMark and calls every method of each variable
// with literal arguments; then, for an interface that two or more of the
// classes satisfy, it calls one method through an array of those objects
// in a loop, printing polyMark before the second call. Random programs
// never print a String, so probeMark in the output means that a method is
// about to run, and polyMark that one call site dispatched to one class
// and is about to dispatch to another.

const (
	probeMark = "probe"
	polyMark  = "poly"
)

// probeHeld is a variable of the probe: its declared type and its class.
type probeHeld struct{ name, typ, class string }

func (g *progGen) probe(b *strings.Builder) {
	var hs []probeHeld
	for k := range g.types.classes {
		c := &g.types.classes[k]
		if len(c.meths) == 0 {
			continue
		}
		t := c.name
		var is []string
		for j := range g.types.ifaces {
			if i := &g.types.ifaces[j]; len(i.meths) > 0 && g.satisfies(c, i) {
				is = append(is, i.name)
			}
		}
		if len(is) > 0 && g.rng.Intn(4) != 0 {
			t = is[g.rng.Intn(len(is))]
		}
		h := probeHeld{name: g.name("z"), typ: t, class: c.name}
		b.WriteString("VAR " + h.name + " " + t + " = " + g.freshObj(c, hs) + "᛬\n")
		hs = append(hs, h)
	}
	if len(hs) == 0 {
		return
	}
	b.WriteString("print(᚛" + probeMark + "᚜)᛬\n")
	for j := range g.types.ifaces {
		i := &g.types.ifaces[j]
		var es []string
		for k := range g.types.classes {
			if c := &g.types.classes[k]; g.satisfies(c, i) {
				es = append(es, g.freshObj(c, hs))
			}
		}
		if len(es) < 2 || len(i.meths) == 0 {
			continue
		}
		a, k := g.name("zs"), g.name("k")
		m := i.meths[g.rng.Intn(len(i.meths))]
		b.WriteString("VAR " + a + " []" + i.name + " = [" + join(es) + "]᛬\n")
		b.WriteString(k + " := 0᛬\n")
		b.WriteString("FOR " + k + " < len(" + a + ") { IF " + k + " == 1 { print(᚛" + polyMark + "᚜) }᛬ print(" + a + "[" + k + "]." + g.litCall(m, hs) + ")᛬ " + k + " = " + k + " + 1 }᛬\n")
		break
	}
	for _, h := range hs {
		for _, m := range g.methods(h.typ) {
			b.WriteString("print(" + h.name + "." + g.litCall(m, hs) + ")᛬\n")
		}
	}
}

// freshObj returns C(...) whose arguments cannot fail: literals, mkM(),
// NIL or a variable of the probe made before.
func (g *progGen) freshObj(c *genClass, hs []probeHeld) string {
	var args []string
	for _, f := range c.fields {
		switch f.typ {
		case "Int":
			args = append(args, g.smallInt())
		case "Bool":
			args = append(args, []string{"TRUE", "FALSE"}[g.rng.Intn(2)])
		case "[]Int":
			args = append(args, []string{"[" + g.smallInt() + "]", "fill(" + g.smallInt() + "᛫ " + g.smallInt() + ")"}[g.rng.Intn(2)])
		case "Map[Int]Int":
			args = append(args, "mkM()")
		default:
			args = append(args, g.heldOrNil(f.typ, hs))
		}
	}
	return c.name + "(" + strings.Join(args, "᛫ ") + ")"
}

// heldOrNil returns a variable of the probe that can be stored as t, or
// NIL (one time in four, or when there is none).
func (g *progGen) heldOrNil(t string, hs []probeHeld) string {
	var cs []string
	for _, h := range hs {
		if g.holds(t, h.typ) {
			cs = append(cs, h.name)
		}
	}
	if len(cs) == 0 || g.rng.Intn(4) == 0 {
		return "NIL"
	}
	return cs[g.rng.Intn(len(cs))]
}

// litCall returns m(...) with literal arguments (and probe variables).
func (g *progGen) litCall(m int, hs []probeHeld) string {
	f := g.types.meths[m]
	var args []string
	for _, isBool := range f.params {
		if isBool {
			args = append(args, []string{"TRUE", "FALSE"}[g.rng.Intn(2)])
		} else {
			args = append(args, g.smallInt())
		}
	}
	for _, t := range f.objs {
		args = append(args, g.heldOrNil(t, hs))
	}
	return f.name + "(" + strings.Join(args, "᛫ ") + ")"
}
