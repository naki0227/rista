package cppgen

import (
	"strconv"

	"github.com/naki0227/rista/internal/ast"
	"github.com/naki0227/rista/internal/floats"
)

// Float (ADR 0009) is double. Literals are written in hexadecimal, so the
// C++ compiler reads exactly the value that the checker read. Every + - * /
// is its own statement through a helper that stops at a result that is not
// finite, as package floats does; separate statements also keep the C++
// compiler from fusing a multiply and an add.

// floatHelper is emitted once, before the array helpers, when the program
// has Float values. rista_fmt prints like floats.Format.
const floatHelper = `[[noreturn]] void rista_float_error(const char* pos, const char* msg) {
    std::cout.flush();
    std::cerr << pos << ": " << msg << "\n";
    std::exit(1);
}

std::string rista_fmt(double x) {
    if (x == 0) {
        return "0";
    }
    const double a = std::fabs(x);
    const std::chars_format f = a >= 1e-4 && a < 1e15 ? std::chars_format::fixed : std::chars_format::scientific;
    char buf[64];
    const std::to_chars_result r = std::to_chars(buf, buf + sizeof buf, x, f);
    return std::string(buf, r.ptr);
}

[[maybe_unused]] void rista_put(double v) { std::cout << rista_fmt(v); }

[[maybe_unused]] double rista_ffin(double v, const char* pos) {
    if (!std::isfinite(v)) {
        rista_float_error(pos, "` + floats.OverflowMessage + `");
    }
    return v;
}

[[maybe_unused]] double rista_fdiv(double x, double y, const char* pos) {
    if (y == 0) {
        rista_float_error(pos, "` + floats.DivByZeroMessage + `");
    }
    return rista_ffin(x / y, pos);
}

[[maybe_unused]] std::int64_t rista_ftoi(double x, const char* pos) {
    if (!(x >= -9223372036854775808.0 && x < 9223372036854775808.0)) {
        rista_float_error(pos, "` + floats.IntRangeMessage + `");
    }
    return static_cast<std::int64_t>(x);
}

[[maybe_unused]] double rista_sqrt(double x, const char* pos) {
    if (x < 0) {
        rista_float_error(pos, "` + floats.SqrtMessage + `");
    }
    return std::sqrt(x);
}

`

// scanFloatHelper follows floats.Scan: the grammar is checked first, then
// std::from_chars reads the number and reports a value too large or too
// small to tell from zero. It returns 0 for a number, 1 for a word that is
// not one and 2 for one outside the Float range; readFloat and toFloat of
// a String share it.
const scanFloatHelper = `int rista_scan_float(std::string_view w, double& out) {
    std::size_t i = 0;
    const auto digits = [&]() {
        const std::size_t start = i;
        while (i < w.size() && w[i] >= '0' && w[i] <= '9') {
            ++i;
        }
        return i > start;
    };
    if (i < w.size() && (w[i] == '+' || w[i] == '-')) {
        ++i;
    }
    bool ok = digits();
    if (ok && i < w.size() && w[i] == '.') {
        ++i;
        ok = digits();
    }
    if (ok && i < w.size() && (w[i] == 'e' || w[i] == 'E')) {
        ++i;
        if (i < w.size() && (w[i] == '+' || w[i] == '-')) {
            ++i;
        }
        ok = digits();
    }
    if (!ok || i != w.size()) {
        return 1;
    }
    const std::size_t from = w[0] == '+' ? 1 : 0;
    const std::from_chars_result r = std::from_chars(w.data() + from, w.data() + w.size(), out, std::chars_format::general);
    return r.ec != std::errc() || r.ptr != w.data() + w.size() ? 2 : 0;
}

`

const readFloatHelper = `double rista_read_float(const char* pos) {
    const std::string_view w = rista_read_word(pos, "readFloat");
    double v = 0;
    const int fault = rista_scan_float(w, v);
    if (fault != 0) {
        rista_input_error(pos, fault == 1 ? "` + floats.NotFloatMessage + `" : "` + floats.RangeMessage + `");
    }
    return v;
}

`

func init() {
	readers["readFloat"] = "rista_read_float"
	helpers["rista_read_float"] = readFloatHelper
	helpers["rista_scan_float"] = scanFloatHelper
}

// floatLit returns the literal's value as a C++ hexadecimal literal.
func (g *gen) floatLit(e *ast.FloatLit) string {
	return strconv.FormatFloat(g.info.Floats[e], 'x', -1, 64)
}

// floatBinary emits an operator on two Floats.
func (g *gen) floatBinary(b *block, e *ast.Binary, x, y string) string {
	pos := cString(e.Pos.String())
	t := g.temp()
	switch e.Op {
	case "+", "-", "*":
		b.add("const double %s = rista_ffin(%s %s %s, %s);", t, x, e.Op, y, pos)
	case "/":
		b.add("const double %s = rista_fdiv(%s, %s, %s);", t, x, y, pos)
	default:
		return "(" + x + " " + e.Op + " " + y + ")"
	}
	return t
}

// floatCall returns the C++ call of toFloat, toInt or sqrt.
func floatCall(e *ast.Call, args []string) string {
	switch e.Name {
	case "toFloat":
		return "static_cast<double>(" + args[0] + ")"
	case "toInt":
		return "rista_ftoi(" + args[0] + ", " + cString(e.Pos.String()) + ")"
	}
	return "rista_sqrt(" + args[0] + ", " + cString(e.Pos.String()) + ")"
}

// usesFloat reports whether any expression of the program has a Float in
// its type, so that the Float helpers are needed.
func (g *gen) usesFloat() bool {
	for _, t := range g.info.Types {
		if floatIn(t, g.info.Table) {
			return true
		}
	}
	return false
}
