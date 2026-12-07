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

// arith checks - * / % and the ordering operators: two Ints, or two Floats
// except for %. Nothing is converted; toFloat(n) and toInt(x) convert.
func arith(e *ast.Binary, x, y ast.Type) (ast.Type, error) {
	if e.Op == "%" {
		if x != ast.Int || y != ast.Int {
			return ast.Invalid, errorf(e.Pos, "operator %s needs Int operands, got %s and %s", e.Op, x.String(), y.String())
		}
		return ast.Int, nil
	}
	if x != y || !numeric(x) {
		return ast.Invalid, errorf(e.Pos, "operator %s needs two Int or two Float operands, got %s and %s", e.Op, x.String(), y.String())
	}
	switch e.Op {
	case "<", ">", "<=", ">=":
		return ast.Bool, nil
	}
	return x, nil
}
