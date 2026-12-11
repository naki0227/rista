package cppgen

import "github.com/naki0227/rista/internal/intops"

// Runtime helpers emitted into generated programs, only when used.

// mainStart opens main. std::cout is not synchronized with C's stdio (the
// program uses no stdio) and std::cin, read once to its end (ADR 0007), is
// not tied to it, so output goes out in large blocks (G-8 of
// docs/atcoder-gaps.md). Every runtime error flushes std::cout before it
// writes to std::cerr, and std::exit and the end of main flush it too, so
// the order of the output stays that of the interpreter.
const mainStart = "int main() {\n    std::ios::sync_with_stdio(false);\n    std::cin.tie(nullptr);\n"

const overflowHelper = `[[noreturn]] void rista_overflow(const char* pos) {
    std::cout.flush();
    std::cerr << pos << ": ` + intops.OverflowMessage + `\n";
    std::exit(1);
}

`

const divByZeroHelper = `[[noreturn]] void rista_div_by_zero(const char* pos) {
    std::cout.flush();
    std::cerr << pos << ": ` + intops.DivByZeroMessage + `\n";
    std::exit(1);
}

`

// helpers mirror package intops; the tests are written without the
// compiler's overflow builtins so that any C++20 compiler can build them.
var helpers = map[string]string{
	"rista_add": `std::int64_t rista_add(std::int64_t x, std::int64_t y, const char* pos) {
    if ((y > 0 && x > std::numeric_limits<std::int64_t>::max() - y) ||
        (y < 0 && x < std::numeric_limits<std::int64_t>::min() - y)) {
        rista_overflow(pos);
    }
    return x + y;
}

`,
	"rista_sub": `std::int64_t rista_sub(std::int64_t x, std::int64_t y, const char* pos) {
    if ((y < 0 && x > std::numeric_limits<std::int64_t>::max() + y) ||
        (y > 0 && x < std::numeric_limits<std::int64_t>::min() + y)) {
        rista_overflow(pos);
    }
    return x - y;
}

`,
	"rista_mul": `std::int64_t rista_mul(std::int64_t x, std::int64_t y, const char* pos) {
    constexpr std::int64_t max = std::numeric_limits<std::int64_t>::max();
    constexpr std::int64_t min = std::numeric_limits<std::int64_t>::min();
    if ((x > 0 && ((y > 0 && x > max / y) || (y < 0 && y < min / x))) ||
        (x < 0 && ((y > 0 && x < min / y) || (y < 0 && y < max / x)))) {
        rista_overflow(pos);
    }
    return x * y;
}

`,
	"rista_div": `std::int64_t rista_div(std::int64_t x, std::int64_t y, const char* pos) {
    if (y == 0) {
        rista_div_by_zero(pos);
    }
    if (x == std::numeric_limits<std::int64_t>::min() && y == -1) {
        rista_overflow(pos);
    }
    return x / y;
}

`,
	"rista_rem": `std::int64_t rista_rem(std::int64_t x, std::int64_t y, const char* pos) {
    if (y == 0) {
        rista_div_by_zero(pos);
    }
    if (y == -1) {
        return 0;
    }
    return x % y;
}

`,
	"rista_neg": `std::int64_t rista_neg(std::int64_t x, const char* pos) {
    if (x == std::numeric_limits<std::int64_t>::min()) {
        rista_overflow(pos);
    }
    return -x;
}

`,
}
