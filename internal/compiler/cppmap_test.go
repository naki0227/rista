package compiler

import (
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// mapProgram runs one command for every group of input lines on three maps
// (ADR 0015): a number that selects the command and the map (1 + its
// number mod 3: Int to Int, Float to Float, String to String) and the keys
// and values the command reads. A String is on a line of its own, read by
// readLine. Command 7 pins the order of evaluation of m[k] = v: the key is
// read before the value, and the value, len(m) or a read of m, before the
// key is added.
const mapProgram = `FUNC vi(m Map[Int]Int) []Int {
    ks := keys(m)᛬
    VAR v []Int᛬
    VAR i Int᛬
    FOR i < len(ks) { push(v ᛫ m[ks[i]])᛬ i = i + 1 }᛬
    RETURN v
}᛬
FUNC vf(m Map[Float]Float) []Float {
    ks := keys(m)᛬
    VAR v []Float᛬
    VAR i Int᛬
    FOR i < len(ks) { push(v ᛫ m[ks[i]])᛬ i = i + 1 }᛬
    RETURN v
}᛬
FUNC vs(m Map[String]String) String {
    ks := keys(m)᛬
    VAR v []String᛬
    VAR i Int᛬
    FOR i < len(ks) { push(v ᛫ ks[i] + ᚛=᚜ + m[ks[i]])᛬ i = i + 1 }᛬
    RETURN ᚛[᚜ + join(v ᛫ ᚛|᚜) + ᚛]᚜
}᛬
VAR mi Map[Int]Int᛬
VAR mf Map[Float]Float᛬
VAR ms Map[String]String᛬
FOR {
    op := readInt()᛬
    which := op % 3᛬
    op = op / 3᛬
    IF which == 0 {
        IF op == 0 { k := readInt()᛬ mi[k] = readInt() }᛬
        IF op == 1 { delete(mi ᛫ readInt()) }᛬
        IF op == 2 { print(mi[readInt()]) }᛬
        IF op == 3 { k := readInt()᛬ print(get(mi ᛫ k ᛫ readInt()))᛬ print(has(mi ᛫ k)) }᛬
        IF op == 4 {
            k := readInt()᛬
            none := readInt()᛬
            print([atLeast(mi ᛫ k ᛫ none) ᛫ above(mi ᛫ k ᛫ none) ᛫ atMost(mi ᛫ k ᛫ none) ᛫ below(mi ᛫ k ᛫ none)])
        }᛬
        IF op == 5 { print([first(mi) ᛫ last(mi)]) }᛬
        IF op == 6 { print(keys(mi))᛬ print(vi(mi))᛬ c := copy(mi)᛬ c[0] = 1᛬ print([len(mi) ᛫ len(c)]) }᛬
        IF op == 7 { mi[readInt()] = len(mi)᛬ k := readInt()᛬ mi[k] = mi[readInt()] }
    }᛬
    IF which == 1 {
        IF op == 0 { k := readFloat()᛬ mf[k] = readFloat() }᛬
        IF op == 1 { delete(mf ᛫ readFloat()) }᛬
        IF op == 2 { print(mf[readFloat()]) }᛬
        IF op == 3 { k := readFloat()᛬ print(get(mf ᛫ k ᛫ readFloat()))᛬ print(has(mf ᛫ k)) }᛬
        IF op == 4 {
            k := readFloat()᛬
            none := readFloat()᛬
            print([atLeast(mf ᛫ k ᛫ none) ᛫ above(mf ᛫ k ᛫ none) ᛫ atMost(mf ᛫ k ᛫ none) ᛫ below(mf ᛫ k ᛫ none)])
        }᛬
        IF op == 5 { print([first(mf) ᛫ last(mf)]) }᛬
        IF op == 6 { print(keys(mf))᛬ print(vf(mf))᛬ c := copy(mf)᛬ c[0.0] = 1.0᛬ print([len(mf) ᛫ len(c)]) }᛬
        IF op == 7 { mf[readFloat()] = toFloat(len(mf))᛬ k := readFloat()᛬ mf[k] = mf[readFloat()] }
    }᛬
    IF which == 2 {
        IF op == 0 { k := readLine()᛬ ms[k] = readLine() }᛬
        IF op == 1 { delete(ms ᛫ readLine()) }᛬
        IF op == 2 { print(᚛<᚜ + ms[readLine()] + ᚛>᚜) }᛬
        IF op == 3 { k := readLine()᛬ print(᚛<᚜ + get(ms ᛫ k ᛫ readLine()) + ᚛>᚜)᛬ print(has(ms ᛫ k)) }᛬
        IF op == 4 {
            k := readLine()᛬
            none := readLine()᛬
            print(᚛[᚜ + join([atLeast(ms ᛫ k ᛫ none) ᛫ above(ms ᛫ k ᛫ none) ᛫ atMost(ms ᛫ k ᛫ none) ᛫ below(ms ᛫ k ᛫ none)] ᛫ ᚛|᚜) + ᚛]᚜)
        }᛬
        IF op == 5 { print(᚛[᚜ + first(ms) + ᚛|᚜ + last(ms) + ᚛]᚜) }᛬
        IF op == 6 { print(vs(ms))᛬ c := copy(ms)᛬ c[᚛᚜] = ᚛x᚜᛬ print([len(ms) ᛫ len(c)]) }᛬
        IF op == 7 { ms[readLine()] = toString(len(ms))᛬ k := readLine()᛬ ms[k] = ms[readLine()] }
    }
}`

// TestCPPMapDifferential feeds random stores, deletes, reads, gets, bounds,
// ends, keys, values and copies to one compiled program and checks that the
// C++ maps (std::map) agree with the interpreter: the order of the keys as
// for sets (TestCPPSetDifferential), -0 and 0 as one key, a read that adds
// nothing, the order of evaluation of m[k] = v, and the diagnostics of a
// missing Int, Float or String key and of first or last of an empty map.
// Like TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPMapDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	seed := int64(7)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed += s
	}
	c, binPath := buildCPP(t, mapProgram)
	rng := rand.New(rand.NewSource(seed))
	pick := func(list []string) string { return list[rng.Intn(len(list))] }
	ints := []int64{0, 1, -1, 2, math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1}
	floats := []string{"0", "-0", "-0.0", "0.5", "-0.5", "1e308", "-1e308", "1.7976931348623157e308",
		"-1.7976931348623157e308", "4.9e-324", "-4.9e-324", "2.2250738585072014e-308", "2.5", "-2.5", "1", "-1", "1e-5", "123456789012345680"}
	pieces := []string{"a", "b", "B", "z", "0", " ", "ᚠ", "ᚢ", "ᚱ", "日", "😀", "\u0080", "\U0010ffff", "ab", ""}
	// A key from a small range, so that keys repeat.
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
	// How many keys and values each command reads.
	reads := []int{2, 1, 1, 2, 2, 0, 0, 3}
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*10, ends) }()
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		var sizes [3]int // the stores to each map, a bound of its size
		for k := rng.Intn(40); k >= 0; k-- {
			which := rng.Intn(3)
			// Stores come most often, so the maps grow; the commands that
			// can end the run on an empty map are rare then.
			op := rng.Intn(8)
			if rng.Intn(2) == 0 {
				op = 0
			}
			if (op == 2 || op == 5 || op == 7) && sizes[which] == 0 && rng.Intn(10) != 0 {
				op = 0
			}
			// A read of a key that is not there ends the run too, and is
			// likely: m[k] stays rarer than get.
			if (op == 2 || op == 7) && rng.Intn(3) != 0 {
				op = 3
			}
			if op == 0 || op == 7 {
				sizes[which]++
			}
			in.WriteString(strconv.Itoa(op*3+which) + "\n")
			for r := 0; r < reads[op]; r++ {
				in.WriteString(key(which) + "\n")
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
