package compiler

import (
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestCPPFloatDifferential feeds random numbers to one compiled program and
// checks that the C++ build agrees with the interpreter on readFloat, the
// Float operators, toInt, sqrt and the printed form (ADR 0009). Like
// TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPFloatDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	src := `FOR {
    x := readFloat()᛬
    y := readFloat()᛬
    print([x ᛫ -y])᛬
    print(x < y)᛬
    print(x == y)᛬
    print(x + y)᛬
    print(x - y)᛬
    print(x * y)᛬
    print(x / y)᛬
    print(toInt(x))᛬
    print(sqrt(x))
}`
	c, binPath := buildCPP(t, src)
	rng := rand.New(rand.NewSource(1))
	edges := []string{"0", "-0", "+0.0", "1", "-1", "0.5", "1e308", "1.7976931348623157e308",
		"1.7976931348623159e308", "1e309", "2.2250738585072014e-308", "4.9e-324", "2.5e-324",
		"2.4e-324", "1e-400", "9223372036854775807", "9223372036854775808", "-9223372036854775808",
		"-9223372036854777856", "0.30000000000000004", "1.", ".5", "e5", "1e+", "--1", "1e5x",
		"inf", "nan", "0x1p3", "00.1", "123456789012345678901234567890"}
	word := func() string {
		switch rng.Intn(4) {
		case 0:
			return edges[rng.Intn(len(edges))]
		case 1:
			x := math.Float64frombits(rng.Uint64())
			if math.IsInf(x, 0) || math.IsNaN(x) {
				return "1"
			}
			return strconv.FormatFloat(x, "eg"[rng.Intn(2)], rng.Intn(20)-1, 64)
		case 2:
			return strconv.FormatFloat(rng.NormFloat64()*math.Pow(10, float64(rng.Intn(40)-20)), 'f', rng.Intn(25)-1, 64)
		}
		return strconv.Itoa(rng.Intn(2001) - 1000)
	}
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		for k := rng.Intn(8); k >= 0; k-- {
			in.WriteString(word() + " ")
		}
		sameAsInterp(t, c, binPath, in.String())
	}
}

// TestCPPBuiltinDifferential compares min, max, abs, the bit operators,
// the shifts and sort (ADR 0010) on random Ints near the edges of the
// range.
func TestCPPBuiltinDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	src := `VAR a []Int᛬
VAR f []Float᛬
FOR {
    x := readInt()᛬
    y := readInt()᛬
    push(a ᛫ x)᛬
    push(f ᛫ toFloat(y) / 7.0)᛬
    write([min(x ᛫ y) ᛫ max(x ᛫ y) ᛫ x & y ᛫ x | y ᛫ x ^ y ᛫ ~x ᛫ x ^ ~y & x | y])᛬
    write(᚛ ᚜)᛬
    sort(a)᛬
    sort(f)᛬
    print(a)᛬
    print(f)᛬
    print(abs(x))᛬
    print(x >> y)᛬
    print(x >> (y & 63) << (x & 7))᛬
    print(x << y)
}`
	c, binPath := buildCPP(t, src)
	rng := rand.New(rand.NewSource(2))
	edges := []int64{0, 1, -1, 2, 62, 63, 64, -64, math.MaxInt64, math.MinInt64, math.MinInt64 + 1, 1 << 40, -(1 << 40)}
	num := func() int64 {
		switch rng.Intn(3) {
		case 0:
			return edges[rng.Intn(len(edges))]
		case 1:
			return int64(rng.Intn(140) - 70)
		}
		return int64(rng.Uint64())
	}
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		for k := rng.Intn(10); k >= 0; k-- {
			in.WriteString(strconv.FormatInt(num(), 10) + " ")
		}
		sameAsInterp(t, c, binPath, in.String())
	}
}
