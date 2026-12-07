package cppgen

import "github.com/naki0227/rista/internal/intops"

// Runtime helpers emitted into generated programs, only when used.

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
	// rista_len counts code points: every byte that is not a UTF-8
	// continuation byte. Rista strings are always valid UTF-8.
	"rista_len": `std::int64_t rista_len(const std::string& s) {
    std::int64_t n = 0;
    for (unsigned char c : s) {
        if ((c & 0xC0) != 0x80) {
            ++n;
        }
    }
    return n;
}

`,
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
