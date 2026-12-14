package check

import (
	"math"
	"strconv"

	"github.com/naki0227/rista/internal/ast"
)

// floatLit records the value of a Float literal (ADR 0009). A literal must
// name a finite number that is not rounded to zero: 1e999 and 1e-999 are
// errors, as readFloat rejects the same words.
func (c *checker) floatLit(e *ast.FloatLit) (ast.Type, error) {
	v, err := strconv.ParseFloat(e.Text, 64)
	if err != nil || math.IsInf(v, 0) {
		return ast.Invalid, errorf(e.Pos, "float literal %s exceeds the Float range (about 1.8e308)", e.Text)
	}
	if v == 0 && nonzeroDigits(e.Text) {
		return ast.Invalid, errorf(e.Pos, "float literal %s is too small for a Float (about 4.9e-324 or more)", e.Text)
	}
	c.info.Floats[e] = v
	return ast.Float, nil
}

// nonzeroDigits reports whether the digits before the exponent are not all
// zero.
func nonzeroDigits(s string) bool {
	for i := 0; i < len(s) && s[i] != 'e' && s[i] != 'E'; i++ {
		if '1' <= s[i] && s[i] <= '9' {
			return true
		}
	}
	return false
}

// numeric reports whether t is Int or Float, the types that - * / and the
// ordering operators take.
func numeric(t ast.Type) bool { return t == ast.Int || t == ast.Float }

// unary checks ! (Bool), ~ (Int) and the signs - and + (Int or Float).
func (c *checker) unary(e *ast.Unary, x ast.Type) (ast.Type, error) {
	switch {
	case e.Op == "!" && x != ast.Bool:
		return ast.Invalid, errorf(e.Pos, "operator ! needs a Bool operand, got %s", c.str(x))
	case e.Op == "~" && x != ast.Int:
		return ast.Invalid, errorf(e.Pos, "operator ~ needs an Int operand, got %s", c.str(x))
	case e.Op != "!" && !numeric(x):
		return ast.Invalid, errorf(e.Pos, "operator %s needs an Int or Float operand, got %s", e.Op, c.str(x))
	}
	return x, nil
}

// arith checks - * / (two Ints or two Floats), the ordering operators
// (also two Strings, by code point, ADR 0012) and %, the bit operators
// and the shifts (two Ints, ADR 0010). Nothing is converted; toFloat(n)
// and toInt(x) convert.
func (c *checker) arith(e *ast.Binary, x, y ast.Type) (ast.Type, error) {
	switch e.Op {
	case "%", "&", "|", "^", "<<", ">>":
		if x == ast.Bool && y == ast.Bool && (e.Op == "&" || e.Op == "|") {
			return ast.Invalid, errorf(e.Pos, "operator %s needs Int operands, got Bool and Bool; use %s for Bool", e.Op, e.Op+e.Op)
		}
		if x != ast.Int || y != ast.Int {
			return ast.Invalid, errorf(e.Pos, "operator %s needs Int operands, got %s and %s", e.Op, c.str(x), c.str(y))
		}
		return ast.Int, nil
	}
	switch e.Op {
	case "<", ">", "<=", ">=":
		// Records compare by their fields in order (ADR 0015, stage 3).
		if x != y || !ast.Ordered(x) {
			return ast.Invalid, errorf(e.Pos, "operator %s needs two Int, two Float, two String or two values of one STRUCT, got %s and %s", e.Op, c.str(x), c.str(y))
		}
		return ast.Bool, nil
	}
	if x != y || !numeric(x) {
		return ast.Invalid, errorf(e.Pos, "operator %s needs two Int or two Float operands, got %s and %s", e.Op, c.str(x), c.str(y))
	}
	return x, nil
}
