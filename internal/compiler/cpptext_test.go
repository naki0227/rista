package compiler

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// textProgram runs one command for every group of input lines: a number
// that selects the command, a String (the next line; readLine skips the
// end of the line that readInt stopped in, ADR 0007) and the other
// arguments. It covers the String operations of ADR 0012 and the appends
// that the C++ generator writes as += (cppgen.appendTo).
const textProgram = `FOR {
    op := readInt()᛬
    s := readLine()᛬
    IF op == 1 {
        i := readInt()᛬
        print(len(s))᛬
        c := s[i]᛬
        print(c)᛬
        print(ord(c))᛬
        print(c == slice(s ᛫ i ᛫ i + 1))
    }᛬
    IF op == 2 {
        from := readInt()᛬
        to := readInt()᛬
        t := slice(s ᛫ from ᛫ to)᛬
        print(t)᛬
        print(len(t))᛬
        print(slice(t ᛫ 0 ᛫ len(t)) == t)
    }᛬
    IF op == 3 {
        c := chars(s)᛬
        print(len(c))᛬
        print(c)᛬
        reverse(c)᛬
        print(join(c ᛫ ᚛᚜))᛬
        sort(c)᛬
        print(join(c ᛫ ᚛|᚜))᛬
        print(join(c ᛫ s))
    }᛬
    IF op == 4 { print(ord(s)) }᛬
    IF op == 5 {
        n := readInt()᛬
        c := chr(n)᛬
        print(c)᛬
        print(ord(c))᛬
        print(s + c + s)
    }᛬
    IF op == 6 { print(toInt(s)) }᛬
    IF op == 7 { print(toFloat(s)) }᛬
    IF op == 8 {
        t := readLine()᛬
        print([s < t ᛫ s <= t ᛫ s > t ᛫ s >= t ᛫ s == t ᛫ s != t])᛬
        a := [s ᛫ t ᛫ s + t ᛫ t + s ᛫ ᚛᚜]᛬
        sort(a)᛬
        print(a)
    }᛬
    IF op == 9 {
        x := toFloat(s)᛬
        d := readInt()᛬
        print(toFixed(x ᛫ d))᛬
        print(toString(x) + ᚛ ᚜ + toString(d) + ᚛ ᚜ + toString(d > 0))
    }᛬
    IF op == 10 {
        t := s᛬
        t = t + s᛬
        t = t + ᚛x᚜ + t᛬
        t = s + t + s᛬
        u := t᛬
        u = u + t + u᛬
        u = u + ᚛ᚠ᚜ + s᛬
        write(u)᛬
        write(᚛ ᚜)᛬
        print(len(u))
    }
}`

// TestCPPTextDifferential feeds random lines and arguments to one compiled
// program and checks that the C++ String helpers agree with the
// interpreter: the conversion from and to UTF-8, characters, parts, order,
// the conversions to and from numbers and every diagnostic. Like
// TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPTextDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	c, binPath := buildCPP(t, textProgram)
	rng := rand.New(rand.NewSource(3))
	pick := func(list []string) string { return list[rng.Intn(len(list))] }
	// Characters at the edges of the UTF-8 lengths and of the surrogates,
	// and the delimiters of the notation.
	pieces := []string{"a", "b", "Z", "0", "9", " ", "\t", "ᚠ", "ᚢ", "日", "😀", "\x00", "\u007f", "\u0080",
		"߿", "ࠀ", "퟿", "", "￿", "\U00010000", "\U0010ffff", "᚛", "᚜", "|", "᛬"}
	integers := []string{"0", "7", "-7", "+7", "12", "007", "-0", "9223372036854775807", "-9223372036854775808", "100"}
	numbers := []string{"0", "7", "-7", "+7", "12", "007", "-0", "9223372036854775807", "-9223372036854775808",
		"1e5", "0.5", "-0.0", "2.5", "1.005", "0.125", "1e21", "1e22", "123456789.987654321",
		"1.7976931348623157e308", "4.9e-324", "-2.5", "0.000001", "999999.9999995", "1E3", "1e-3", "100"}
	notNumbers := []string{"9223372036854775808", "-9223372036854775809", "1e400", "1e-400", ".5", "5.", "1e",
		" 1", "1 ", "", "١٢", "1_0", "0x10", "inf", "nan", "+", "--1", "1.5.2", "１"}
	codes := []int{-1, 0, 65, 0x7f, 0x80, 0x7ff, 0x800, 0x16a0, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xffff, 0x10000,
		0x10ffff, 0x110000, 1 << 40}
	digits := []int{-1, 0, 1, 2, 3, 6, 10, 17, 20, 50, 100, 101}
	line := func() string {
		if rng.Intn(40) == 0 {
			return pick([]string{"\xff", "\xed\xa0\x80", "a\xc3", "\xf4\x90\x80\x80"}) // not UTF-8: the read fails
		}
		var b strings.Builder
		for k := rng.Intn(7); k > 0; k-- {
			b.WriteString(pick(pieces))
		}
		return b.String()
	}
	// index returns a position that is usually inside a String of n characters.
	index := func(n int) int {
		if rng.Intn(8) == 0 {
			return rng.Intn(n+3) - 1
		}
		return rng.Intn(n + 1)
	}
	// ends counts how the runs stop, so that the log shows what the inputs
	// reach: every run stops at a diagnostic or at the end of the input.
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*10, ends) }()
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		for k := rng.Intn(6); k >= 0; k-- {
			op := 1 + rng.Intn(10)
			s := line()
			if op == 6 || op == 7 || op == 9 {
				s = pick(numbers)
				if op == 6 && rng.Intn(4) != 0 {
					s = pick(integers)
				}
				if rng.Intn(8) == 0 {
					s = pick(notNumbers)
				}
			}
			if op == 4 && rng.Intn(8) != 0 {
				s = pick(pieces)
			}
			in.WriteString(strconv.Itoa(op) + "\n" + s + "\n")
			count := utf8.RuneCountInString(s)
			switch op {
			case 1:
				in.WriteString(strconv.Itoa(index(count)) + "\n")
			case 2:
				from, to := index(count), index(count)
				if from > to && rng.Intn(8) != 0 {
					from, to = to, from
				}
				in.WriteString(strconv.Itoa(from) + " " + strconv.Itoa(to) + "\n")
			case 5:
				code := codes[rng.Intn(len(codes))]
				if rng.Intn(2) == 0 {
					code = rng.Intn(0x110000)
				}
				in.WriteString(strconv.Itoa(code) + "\n")
			case 8:
				other := line()
				if rng.Intn(3) == 0 {
					other = s + pick(pieces) // a longer String with the same start
				}
				in.WriteString(other + "\n")
			case 9:
				in.WriteString(strconv.Itoa(digits[rng.Intn(len(digits))]) + "\n")
			}
		}
		sameAsInterp(t, c, binPath, in.String())
		if _, err := c.RunInput(in.String()); err != nil {
			msg := err.Error()
			msg = msg[strings.Index(msg, ": ")+2:]
			if cut := strings.IndexAny(msg, ":(-0123456789"); cut > 0 {
				msg = msg[:cut] // the kind of the diagnostic, without its numbers
			}
			ends[strings.TrimSpace(msg)]++
		}
	}
}
