package cppgen

import (
	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/intops"
)

// The functions of ADR 0010. min and max pick x unless y is smaller
// (max: unless y is larger or equal), as package interp does; their
// operands have no side effects, so a conditional expression is enough.

const shiftHelpers = `[[noreturn]] void rista_shift_error(const char* pos, const char* fn) {
    std::cout.flush();
    std::cerr << pos << ": " << fn << ": ` + intops.ShiftMessage + `\n";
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
        rista_shift_error(pos, "shl");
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
        rista_shift_error(pos, "shr");
    }
    return x >> n;
}

`
}

// mathCall returns the C++ text of a call of min, max, abs, sort, write or
// a bit function; args are already evaluated.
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
			return "rista_write<" + cppType(t.Elem()) + ">(" + args[0] + ")"
		case t == ast.Bool:
			return "std::cout << (" + args[0] + " ? \"true\" : \"false\")"
		case t == ast.Float:
			return "std::cout << rista_fmt(" + args[0] + ")"
		}
		return "std::cout << " + args[0]
	case "bitAnd":
		return "(" + args[0] + " & " + args[1] + ")"
	case "bitOr":
		return "(" + args[0] + " | " + args[1] + ")"
	case "bitXor":
		return "(" + args[0] + " ^ " + args[1] + ")"
	}
	name := "rista_" + e.Name // shl, shr
	g.helpers[name] = true
	return name + "(" + args[0] + ", " + args[1] + ", " + pos + ")"
}
