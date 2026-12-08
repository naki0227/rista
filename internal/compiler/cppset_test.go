package compiler

import (
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// setProgram runs one command for every group of input lines on three sets
// (ADR 0015): a number that selects the command and the set (1 + its
// number mod 3: Int, Float, String) and, for most, a key and a value for
// none. A String is on a line of its own, read by readLine.
const setProgram = `VAR si Set[Int]᛬
VAR sf Set[Float]᛬
VAR ss Set[String]᛬
FOR {
    op := readInt()᛬
    which := op % 3᛬
    op = op / 3᛬
    IF which == 0 {
        IF op == 0 { add(si ᛫ readInt()) }᛬
        IF op == 1 { delete(si ᛫ readInt()) }᛬
        IF op == 2 { print(has(si ᛫ readInt())) }᛬
        IF op == 3 {
            k := readInt()᛬
            none := readInt()᛬
            print([atLeast(si ᛫ k ᛫ none) ᛫ above(si ᛫ k ᛫ none) ᛫ atMost(si ᛫ k ᛫ none) ᛫ below(si ᛫ k ᛫ none)])
        }᛬
        IF op == 4 { print([first(si) ᛫ last(si)]) }᛬
        IF op == 5 { print(keys(si))᛬ c := copy(si)᛬ add(c ᛫ 0)᛬ print([len(si) ᛫ len(c)]) }
    }᛬
    IF which == 1 {
        IF op == 0 { add(sf ᛫ readFloat()) }᛬
        IF op == 1 { delete(sf ᛫ readFloat()) }᛬
        IF op == 2 { print(has(sf ᛫ readFloat())) }᛬
        IF op == 3 {
            k := readFloat()᛬
            none := readFloat()᛬
            print([atLeast(sf ᛫ k ᛫ none) ᛫ above(sf ᛫ k ᛫ none) ᛫ atMost(sf ᛫ k ᛫ none) ᛫ below(sf ᛫ k ᛫ none)])
        }᛬
        IF op == 4 { print([first(sf) ᛫ last(sf)]) }᛬
        IF op == 5 { print(keys(sf))᛬ c := copy(sf)᛬ add(c ᛫ 0.0)᛬ print([len(sf) ᛫ len(c)]) }
    }᛬
    IF which == 2 {
        IF op == 0 { add(ss ᛫ readLine()) }᛬
        IF op == 1 { delete(ss ᛫ readLine()) }᛬
        IF op == 2 { print(has(ss ᛫ readLine())) }᛬
        IF op == 3 {
            k := readLine()᛬
            none := readLine()᛬
            print(᚛[᚜ + join([atLeast(ss ᛫ k ᛫ none) ᛫ above(ss ᛫ k ᛫ none) ᛫ atMost(ss ᛫ k ᛫ none) ᛫ below(ss ᛫ k ᛫ none)] ᛫ ᚛|᚜) + ᚛]᚜)
        }᛬
        IF op == 4 { print(᚛[᚜ + first(ss) + ᚛|᚜ + last(ss) + ᚛]᚜) }᛬
        IF op == 5 { print(᚛[᚜ + join(keys(ss) ᛫ ᚛|᚜) + ᚛]᚜)᛬ c := copy(ss)᛬ add(c ᛫ ᚛᚜)᛬ print([len(ss) ᛫ len(c)]) }
    }
}`

// TestCPPSetDifferential feeds random adds, deletes, lookups, bounds, ends,
// keys and copies to one compiled program and checks that the C++ sets
// (std::set) agree with the trees of the interpreter: the order of Ints at
// the ends of the range, of Floats with both zeros, denormals and the
// largest values, of Strings by code point (runes, astral characters, the
// empty String), and the diagnostic of first or last of an empty set. Like
// TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPSetDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	seed := int64(5)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed += s
	}
	c, binPath := buildCPP(t, setProgram)
	rng := rand.New(rand.NewSource(seed))
	pick := func(list []string) string { return list[rng.Intn(len(list))] }
	ints := []int64{0, 1, -1, 2, math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1}
	floats := []string{"0", "-0", "-0.0", "0.5", "-0.5", "1e308", "-1e308", "1.7976931348623157e308",
		"-1.7976931348623157e308", "4.9e-324", "-4.9e-324", "2.2250738585072014e-308", "2.5", "-2.5", "1", "-1"}
	pieces := []string{"a", "b", "B", "z", "0", " ", "ᚠ", "ᚢ", "ᚱ", "日", "😀", "\u0080", "\U0010ffff", "ab", ""}
	key := func(which int) string {
		switch which {
		case 0:
			v := int64(rng.Intn(9) - 4)
			switch rng.Intn(4) {
			case 0:
				v = ints[rng.Intn(len(ints))]
			case 1:
				v = int64(rng.Uint64())
			}
			return strconv.FormatInt(v, 10)
		case 1:
			if rng.Intn(3) == 0 {
				return strconv.FormatFloat(rng.NormFloat64()*math.Pow(10, float64(rng.Intn(20)-10)), 'g', -1, 64)
			}
			return pick(floats)
		}
		var b strings.Builder
		for k := rng.Intn(3); k > 0; k-- {
			b.WriteString(pick(pieces))
		}
		return b.String()
	}
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*10, ends) }()
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		var sizes [3]int // the adds to each set, a bound of its size
		for k := rng.Intn(40); k >= 0; k-- {
			which := rng.Intn(3)
			// Adds come most often, so the sets grow; first or last of an
			// empty set, which ends the run, is rare.
			op := rng.Intn(6)
			if rng.Intn(2) == 0 {
				op = 0
			}
			if op == 4 && sizes[which] == 0 && rng.Intn(10) != 0 {
				op = 0
			}
			if op == 0 {
				sizes[which]++
			}
			in.WriteString(strconv.Itoa(op*3+which) + "\n")
			switch op {
			case 0, 1, 2:
				in.WriteString(key(which) + "\n")
			case 3:
				in.WriteString(key(which) + "\n" + key(which) + "\n")
			}
		}
		sameAsInterp(t, c, binPath, in.String())
		if _, err := c.RunInput(in.String()); err != nil {
			msg := err.Error()
			msg = msg[strings.Index(msg, ": ")+2:]
			if cut := strings.IndexAny(msg, ":(-0123456789"); cut > 0 {
				msg = msg[:cut]
			}
			ends[strings.TrimSpace(msg)]++
		}
	}
}
