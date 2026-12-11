package cppgen

import "github.com/naki0227/rista/internal/stdin"

// Standard input helpers (ADR 0007). They follow package interp's reader
// byte for byte: the whole input is read and checked for UTF-8 at the
// first read, words are runs of bytes other than space, tab, CR and LF,
// and readLine skips the rest of a line that a word read left blank.

// readers maps each predeclared read function to its helper.
var readers = map[string]string{
	"readInt":    "rista_read_int",
	"readString": "rista_read_string",
	"readLine":   "rista_read_line",
}

// inputHelper is emitted once before any read helper.
const inputHelper = `[[noreturn]] void rista_input_error(const char* pos, const std::string& msg) {
    std::cout.flush();
    std::cerr << pos << ": " << msg << "\n";
    std::exit(1);
}

// rista_valid_utf8 accepts exactly what Go's utf8.ValidString accepts.
bool rista_valid_utf8(const std::string& s) {
    std::size_t i = 0;
    const std::size_t n = s.size();
    while (i < n) {
        const unsigned char c = static_cast<unsigned char>(s[i]);
        std::size_t len = 0;
        unsigned char lo = 0x80, hi = 0xBF;
        if (c < 0x80) {
            ++i;
            continue;
        } else if (c >= 0xC2 && c <= 0xDF) {
            len = 2;
        } else if (c >= 0xE0 && c <= 0xEF) {
            len = 3;
            if (c == 0xE0) lo = 0xA0;
            if (c == 0xED) hi = 0x9F;
        } else if (c >= 0xF0 && c <= 0xF4) {
            len = 4;
            if (c == 0xF0) lo = 0x90;
            if (c == 0xF4) hi = 0x8F;
        } else {
            return false;
        }
        if (n - i < len) {
            return false;
        }
        const unsigned char c1 = static_cast<unsigned char>(s[i + 1]);
        if (c1 < lo || c1 > hi) {
            return false;
        }
        for (std::size_t k = 2; k < len; ++k) {
            const unsigned char ck = static_cast<unsigned char>(s[i + k]);
            if (ck < 0x80 || ck > 0xBF) {
                return false;
            }
        }
        i += len;
    }
    return true;
}

struct rista_input {
    std::string src;
    std::size_t off = 0;
    bool after_word = false;
    bool loaded = false;
};

rista_input& rista_in(const char* pos) {
    static rista_input in;
    if (!in.loaded) {
        in.src.assign(std::istreambuf_iterator<char>(std::cin), std::istreambuf_iterator<char>());
        in.loaded = true;
        if (!rista_valid_utf8(in.src)) {
            rista_input_error(pos, "` + stdin.NotUTF8Message + `");
        }
    }
    return in;
}

bool rista_input_space(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r';
}

`

var readerHelpers = map[string]string{
	// rista_read_word is shared by the reads of one word; a program that
	// only reads lines has no use for it.
	// The word is a view into the input, which never changes once read,
	// so readInt and readFloat copy nothing.
	"rista_read_word": `std::string_view rista_read_word(const char* pos, const char* fn) {
    rista_input& in = rista_in(pos);
    while (in.off < in.src.size() && rista_input_space(in.src[in.off])) {
        ++in.off;
    }
    if (in.off == in.src.size()) {
        rista_input_error(pos, std::string(fn) + ": no more input");
    }
    const std::size_t start = in.off;
    while (in.off < in.src.size() && !rista_input_space(in.src[in.off])) {
        ++in.off;
    }
    in.after_word = true;
    return std::string_view(in.src).substr(start, in.off - start);
}

`,
	// rista_scan_int follows stdin.Scan: 0 for an integer, 1 for a word
	// that is not one, 2 for one outside the Int range. readInt and toInt
	// of a String share it.
	"rista_scan_int": `int rista_scan_int(std::string_view w, std::int64_t& out) {
    std::size_t i = 0;
    bool neg = false;
    if (!w.empty() && (w[0] == '+' || w[0] == '-')) {
        neg = w[0] == '-';
        i = 1;
    }
    if (i == w.size()) {
        return 1;
    }
    constexpr std::int64_t min = std::numeric_limits<std::int64_t>::min();
    std::int64_t n = 0;  // accumulated as a negative number
    bool over = false;   // the form of the whole word comes before its range
    for (; i < w.size(); ++i) {
        if (w[i] < '0' || w[i] > '9') {
            return 1;
        }
        const std::int64_t d = w[i] - '0';
        if (over || n < (min + d) / 10) {
            over = true;
            continue;
        }
        n = n * 10 - d;
    }
    if (over) {
        return 2;
    }
    if (!neg) {
        if (n == min) {
            return 2;
        }
        n = -n;
    }
    out = n;
    return 0;
}

`,
	"rista_read_int": `std::int64_t rista_read_int(const char* pos) {
    const std::string_view w = rista_read_word(pos, "readInt");
    std::int64_t n = 0;
    const int fault = rista_scan_int(w, n);
    if (fault != 0) {
        rista_input_error(pos, fault == 1 ? "` + stdin.NotIntMessage + `" : "` + stdin.RangeMessage + `");
    }
    return n;
}

`,
	"rista_read_string": `std::u32string rista_read_string(const char* pos) {
    return rista_utf32(rista_read_word(pos, "readString"));
}

`,
	"rista_read_line": `std::u32string rista_read_line(const char* pos) {
    rista_input& in = rista_in(pos);
    if (in.after_word) {
        in.after_word = false;
        std::size_t i = in.off;
        while (i < in.src.size() && in.src[i] != '\n' && rista_input_space(in.src[i])) {
            ++i;
        }
        if (i < in.src.size() && in.src[i] == '\n') {
            in.off = i + 1;
        } else if (i == in.src.size()) {
            in.off = i;
        }
    }
    if (in.off == in.src.size()) {
        rista_input_error(pos, "readLine: no more input");
    }
    const std::size_t start = in.off;
    while (in.off < in.src.size() && in.src[in.off] != '\n') {
        ++in.off;
    }
    std::string_view line = std::string_view(in.src).substr(start, in.off - start);
    if (in.off < in.src.size()) {
        ++in.off;
    }
    if (!line.empty() && line.back() == '\r') {
        line.remove_suffix(1);
    }
    return rista_utf32(line);
}

`,
}

func init() {
	for name, code := range readerHelpers {
		helpers[name] = code
	}
}
