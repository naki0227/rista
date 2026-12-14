package cppgen

import (
	"strconv"
	"strings"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// The functions and bit operators of ADR 0010. min and max pick x unless
// y is smaller (max: unless y is larger or equal), as package interp does;
// their operands have no side effects, so a conditional expression is
// enough. & | ^ and ~ are the C++ operators on std::int64_t (two's
// complement since C++20, and in every compiler before); << and >> go
// through helpers because C++ leaves a bad count undefined.

const shiftHelpers = `[[noreturn]] void rista_shift_error(const char* pos) {
    std::cout.flush();
    std::cerr << pos << ": ` + intops.ShiftMessage + `\n";
    std::exit(1);
}

`

func init() {
	helpers["rista_abs"] = `std::int64_t rista_abs(std::int64_t x, const char* pos) {
    if (x == std::numeric_limits<std::int64_t>::min()) {
        rista_overflow(pos);
    }
    return x < 0 ? -x : x;
}

`
	// The shift is done on unsigned values; shifting the result back
	// detects a value that left the Int range.
	helpers["rista_shl"] = `std::int64_t rista_shl(std::int64_t x, std::int64_t n, const char* pos) {
    if (n < 0 || n > 63) {
        rista_shift_error(pos);
    }
    const std::int64_t v = static_cast<std::int64_t>(static_cast<std::uint64_t>(x) << n);
    if ((v >> n) != x) {
        rista_overflow(pos);
    }
    return v;
}

`
	helpers["rista_shr"] = `std::int64_t rista_shr(std::int64_t x, std::int64_t n, const char* pos) {
    if (n < 0 || n > 63) {
        rista_shift_error(pos);
    }
    return x >> n;
}

`
}

// xor returns the C++ text of x ^ y. GCC and Clang take a decimal `2 ^ n`
// or `10 ^ n` for a mistaken power and warn (-Wxor-used-as-pow), so when
// both operands are written as literals the value is written out instead.
// The test is on the C++ text, not on the Rista operands: an operand that
// is itself a xor of literals, such as (0 ^ 2) in 2 ^ (0 ^ 2), is a literal
// in C++ too (found by TestCPPClassDifferential). Every other operand is a
// variable or a temporary.
func (g *gen) xor(x, y string) string {
	if l, ok := intLitText(x); ok {
		if r, ok := intLitText(y); ok {
			return strconv.FormatInt(l^r, 10) + "LL"
		}
	}
	return "(" + x + " ^ " + y + ")"
}

// intLitText returns the value of a C++ Int literal as expr writes it
// (decimal digits and LL).
func intLitText(s string) (int64, bool) {
	digits, ok := strings.CutSuffix(s, "LL")
	if !ok || digits == "" || digits[0] < '0' || digits[0] > '9' {
		return 0, false
	}
	v, err := strconv.ParseInt(digits, 10, 64)
	return v, err == nil
}

// mathCall returns the C++ text of a call of min, max, abs, sort or write;
// args are already evaluated.
func (g *gen) mathCall(e *ast.Call, args []string) string {
	pos := cString(e.Pos.String())
	switch e.Name {
	case "min":
		return "(" + args[0] + " <= " + args[1] + " ? " + args[0] + " : " + args[1] + ")"
	case "max":
		return "(" + args[0] + " <= " + args[1] + " ? " + args[1] + " : " + args[0] + ")"
	case "abs":
		if g.info.Types[e] == ast.Float {
			return "std::fabs(" + args[0] + ")"
		}
		g.helpers["rista_abs"] = true
		return "rista_abs(" + args[0] + ", " + pos + ")"
	case "sort":
		g.algorithm = true
		return "std::sort(" + args[0] + "->begin(), " + args[0] + "->end())"
	case "write":
		t := g.info.Types[e.Args[0]]
		switch {
		case t.IsArray():
			g.arrays = true
			if t.Elem() == ast.String {
				g.need("rista_put_string")
			}
			return "rista_write<" + g.cppType(t.Elem()) + ">(" + args[0] + ")"
		case t == ast.Bool:
			return "std::cout << (" + args[0] + " ? \"true\" : \"false\")"
		case t == ast.Float:
			return "std::cout << rista_fmt(" + args[0] + ")"
		case t == ast.String:
			return "std::cout << " + g.utf8(e.Args[0], args[0])
		}
		return "std::cout << " + args[0]
	}
	panic("cppgen: unknown function " + e.Name)
}
