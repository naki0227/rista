package interp

import (
	"math"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
)

// A Float is kept in value.i (ADR 0009), so a value stays 32 bytes and an
// []Float shares the storage of []Int. The IEEE 754 bits of a negative
// number have every bit but the sign flipped, so that comparing the int64
// values orders the numbers, and -0 is stored as 0. Binary therefore
// compares Floats like Ints, and == holds for equal numbers. Nothing can
// tell -0 from 0: both print as 0, compare equal and are no divisor.

const flip = math.MaxInt64

func fval(x float64) value {
	if x == 0 {
		return value{}
	}
	b := int64(math.Float64bits(x))
	if b < 0 {
		b ^= flip
	}
	return value{i: b}
}

func (v value) float() float64 {
	b := v.i
	if b < 0 {
		b ^= flip
	}
	return math.Float64frombits(uint64(b))
}

// floatLit is kept out of eval, whose frame is on the path of every
// recursion (DefaultLimits.Depth).
//
//go:noinline
func (m *machine) floatLit(e *ast.FloatLit) value { return fval(m.info.Floats[e]) }

// negFloat negates a Float as stored in value.i: the stored form of -x is
// the bitwise complement of that of x, and 0 stays 0.
func negFloat(b int64) int64 {
	if b == 0 {
		return 0
	}
	return ^b
}

// floatArith runs + - * / on two Floats, given as stored in value.i.
//
//go:noinline
func floatArith(e *ast.Binary, x, y int64) (value, error) {
	v, msg := floats.Arith(e.Op, value{i: x}.float(), value{i: y}.float())
	if msg != "" {
		return value{}, &RuntimeError{Pos: e.Pos, Msg: msg}
	}
	return fval(v), nil
}

// floatCall runs toFloat, toInt, sqrt and readFloat.
//
//go:noinline
func (m *machine) floatCall(e *ast.Call) (value, error) {
	if e.Name == "readFloat" {
		w, err := m.in.word(e.Pos, "readFloat")
		if err != nil {
			return value{}, err
		}
		v, msg := floats.Parse(w)
		if msg != "" {
			return value{}, &RuntimeError{Pos: e.Pos, Msg: msg}
		}
		return fval(v), nil
	}
	a, err := m.expr(e.Args[0])
	if err != nil {
		return value{}, err
	}
	switch e.Name {
	case "toFloat":
		return fval(float64(a.i)), nil
	case "toInt":
		n, ok := floats.ToInt(a.float())
		if !ok {
			return value{}, &RuntimeError{Pos: e.Pos, Msg: floats.IntRangeMessage}
		}
		return value{i: n}, nil
	}
	x := a.float()
	if x < 0 {
		return value{}, &RuntimeError{Pos: e.Pos, Msg: floats.SqrtMessage}
	}
	return fval(math.Sqrt(x)), nil
}
