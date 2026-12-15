package cppgen

import (
	"github.com/naki0227/rista/internal/arrays"
	"github.com/naki0227/rista/internal/floats"
	"github.com/naki0227/rista/internal/text"
)

// The C++ sources of the String helpers (text.go says what a String is in
// the generated program). They are one long text, which is why they have a
// file of their own.
//
// Every text here is a constant. TinyGo then fills the table when it
// compiles and drops it from the WASM of the page, which never generates
// C++; one call in an initializer (fmt.Sprint) once kept the table, all the
// helper texts and fmt in the page: 70 KB. tools/check.sh looks for that.

func init() {
	helpers["rista_string_error"] = `[[noreturn]] void rista_string_error(const char* pos, const std::string& msg) {
    std::cout.flush();
    std::cerr << pos << ": " << msg << "\n";
    std::exit(1);
}

`
	// A String holds only Unicode scalar values, so every branch writes
	// well-formed UTF-8. rista_utf8{s} is written to a stream through a
	// small buffer on the stack, so print and write make no std::string.
	helpers["rista_utf8"] = `struct rista_utf8 {
    const std::u32string& s;
};

std::ostream& operator<<(std::ostream& out, const rista_utf8& v) {
    char buf[256];
    std::size_t n = 0;
    for (const char32_t c : v.s) {
        if (n > sizeof buf - 4) {
            out.write(buf, static_cast<std::streamsize>(n));
            n = 0;
        }
        if (c < 0x80) {
            buf[n++] = static_cast<char>(c);
        } else if (c < 0x800) {
            buf[n++] = static_cast<char>(0xC0 | (c >> 6));
            buf[n++] = static_cast<char>(0x80 | (c & 0x3F));
        } else if (c < 0x10000) {
            buf[n++] = static_cast<char>(0xE0 | (c >> 12));
            buf[n++] = static_cast<char>(0x80 | ((c >> 6) & 0x3F));
            buf[n++] = static_cast<char>(0x80 | (c & 0x3F));
        } else {
            buf[n++] = static_cast<char>(0xF0 | (c >> 18));
            buf[n++] = static_cast<char>(0x80 | ((c >> 12) & 0x3F));
            buf[n++] = static_cast<char>(0x80 | ((c >> 6) & 0x3F));
            buf[n++] = static_cast<char>(0x80 | (c & 0x3F));
        }
    }
    out.write(buf, static_cast<std::streamsize>(n));
    return out;
}

`
	helpers["rista_put_string"] = `[[maybe_unused]] void rista_put(const std::u32string& v) { std::cout << rista_utf8{v}; }

`
	// The input is checked by rista_valid_utf8 before any of it is read.
	// The text is a view: a word of the input is not copied first.
	helpers["rista_utf32"] = `std::u32string rista_utf32(std::string_view s) {
    std::u32string out;
    out.reserve(s.size());
    const auto at = [&](std::size_t i) { return static_cast<char32_t>(static_cast<unsigned char>(s[i])); };
    std::size_t i = 0;
    while (i < s.size()) {
        const char32_t c = at(i);
        if (c < 0x80) {
            out += c;
            i += 1;
        } else if (c < 0xE0) {
            out += static_cast<char32_t>(((c & 0x1F) << 6) | (at(i + 1) & 0x3F));
            i += 2;
        } else if (c < 0xF0) {
            out += static_cast<char32_t>(((c & 0x0F) << 12) | ((at(i + 1) & 0x3F) << 6) | (at(i + 2) & 0x3F));
            i += 3;
        } else {
            out += static_cast<char32_t>(((c & 0x07) << 18) | ((at(i + 1) & 0x3F) << 12) | ((at(i + 2) & 0x3F) << 6) | (at(i + 3) & 0x3F));
            i += 4;
        }
    }
    return out;
}

`
	// rista_wide is for the text of a number, which is ASCII.
	helpers["rista_wide"] = `std::u32string rista_wide(const std::string& s) {
    std::u32string out;
    out.reserve(s.size());
    for (const char c : s) {
        out += static_cast<char32_t>(static_cast<unsigned char>(c));
    }
    return out;
}

`
	// rista_narrow copies a String of ASCII characters only; numbers are
	// read from ASCII.
	helpers["rista_narrow"] = `bool rista_narrow(const std::u32string& s, std::string& out) {
    out.reserve(s.size());
    for (const char32_t c : s) {
        if (c >= 0x80) {
            return false;
        }
        out += static_cast<char>(c);
    }
    return true;
}

`
	helpers["rista_char"] = `std::u32string rista_char(const std::u32string& s, std::int64_t i, const char* pos) {
    if (i < 0 || static_cast<std::uint64_t>(i) >= s.size()) {
        rista_string_error(pos, "` + text.IndexPrefix + `" + std::to_string(i) + "` + text.IndexMiddle + `" + std::to_string(s.size()));
    }
    return std::u32string(1, s[static_cast<std::size_t>(i)]);
}

`
	helpers["rista_slice"] = `std::u32string rista_slice(const std::u32string& s, std::int64_t from, std::int64_t to, const char* pos) {
    if (from < 0 || from > to || static_cast<std::uint64_t>(to) > s.size()) {
        rista_string_error(pos, "` + text.SlicePrefix + `" + std::to_string(from) + "` + text.SliceTo + `" + std::to_string(to) + "` + text.SliceMiddle + `" + std::to_string(s.size()));
    }
    return s.substr(static_cast<std::size_t>(from), static_cast<std::size_t>(to - from));
}

`
	helpers["rista_chars"] = `rista_array<std::u32string> rista_chars(const std::u32string& s, const char* pos) {
    rista_charge(static_cast<std::int64_t>(s.size()) + ` + arrays.ArrayCostText + `, pos);
    rista_array<std::u32string> a = rista_new<std::u32string>();
    a->reserve(s.size());
    for (const char32_t c : s) {
        a->push_back(std::u32string(1, c));
    }
    return a;
}

`
	helpers["rista_join"] = `std::u32string rista_join(const rista_array<std::u32string>& a, const std::u32string& sep) {
    std::u32string out;
    for (std::size_t i = 0; i < a->size(); ++i) {
        if (i > 0) {
            out += sep;
        }
        out += (*a)[i];
    }
    return out;
}

`
	helpers["rista_ord"] = `std::int64_t rista_ord(const std::u32string& s, const char* pos) {
    if (s.size() != 1) {
        rista_string_error(pos, "` + text.OrdPrefix + `" + std::to_string(s.size()) + "` + text.OrdSuffix + `");
    }
    return static_cast<std::int64_t>(s[0]);
}

`
	helpers["rista_chr"] = `std::u32string rista_chr(std::int64_t n, const char* pos) {
    if (n < 0 || n > 0x10FFFF || (n >= 0xD800 && n <= 0xDFFF)) {
        rista_string_error(pos, "` + text.ChrPrefix + `" + std::to_string(n) + "` + text.ChrSuffix + `");
    }
    return std::u32string(1, static_cast<char32_t>(n));
}

`
	helpers["rista_to_int"] = `std::int64_t rista_to_int(const std::u32string& s, const char* pos) {
    std::string w;
    std::int64_t n = 0;
    const int fault = rista_narrow(s, w) ? rista_scan_int(w, n) : 1;
    if (fault != 0) {
        rista_string_error(pos, fault == 1 ? "` + text.NotIntMessage + `" : "` + text.IntRangeMessage + `");
    }
    return n;
}

`
	helpers["rista_to_float"] = `double rista_to_float(const std::u32string& s, const char* pos) {
    std::string w;
    double v = 0;
    const int fault = rista_narrow(s, w) ? rista_scan_float(w, v) : 1;
    if (fault != 0) {
        rista_string_error(pos, fault == 1 ? "` + text.NotFloatMessage + `" : "` + text.FloatRangeMessage + `");
    }
    return v;
}

`
	// The longest text is a sign, 309 digits, a point and 100 digits.
	helpers["rista_fixed"] = `std::u32string rista_fixed(double x, std::int64_t digits, const char* pos) {
    if (digits < 0 || digits > ` + floats.MaxFixedDigitsText + `) {
        rista_string_error(pos, "` + floats.FixedPrefix + `" + std::to_string(digits) + "` + floats.FixedSuffix + `");
    }
    if (x == 0) {
        x = 0;  // -0 is 0
    }
    char buf[512];
    const std::to_chars_result r = std::to_chars(buf, buf + sizeof buf, x, std::chars_format::fixed, static_cast<int>(digits));
    return rista_wide(std::string(buf, r.ptr));
}

`
}
