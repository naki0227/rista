package compiler

import (
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// heapProgram runs one command for every group of input lines on three
// heaps (ADR 0015): a number that selects the command and, for a push, the
// value (a String on a line of its own, read by readLine).
const heapProgram = `VAR hi Heap[Int]᛬
VAR hf Heap[Float]᛬
VAR hs Heap[String]᛬
FOR {
    op := readInt()᛬
    IF op == 1 { push(hi ᛫ readInt()) }᛬
    IF op == 2 { push(hf ᛫ readFloat()) }᛬
    IF op == 3 { push(hs ᛫ readLine()) }᛬
    IF op == 4 { print(pop(hi)) }᛬
    IF op == 5 { print(pop(hf)) }᛬
    IF op == 6 { print(᚛[᚜ + pop(hs) + ᚛]᚜) }᛬
    IF op == 7 { print(top(hi)) }᛬
    IF op == 8 { print(top(hf)) }᛬
    IF op == 9 { print(᚛[᚜ + top(hs) + ᚛]᚜) }᛬
    IF op == 10 { print([len(hi) ᛫ len(hf) ᛫ len(hs)]) }᛬
    IF op == 11 {
        ci := copy(hi)᛬
        cs := copy(hs)᛬
        FOR len(ci) > 0 { write(pop(ci))᛬ write(᚛ ᚜) }᛬
        FOR len(cs) > 0 { write(᚛[᚜ + pop(cs) + ᚛]᚜) }᛬
        print(len(hi) + len(hs))
    }
}`

// TestCPPHeapDifferential feeds random pushes, pops and reads of the top to
// one compiled program and checks that the C++ heaps (std::push_heap and
// std::pop_heap) agree with those of the interpreter: the order of Ints at
// the ends of the range, of Floats with both zeros, of Strings by code
// point, and the diagnostic of an empty heap. Like TestCPPDifferential it
// runs only when RISTA_CPP_DIFF is set.
func TestCPPHeapDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	c, binPath := buildCPP(t, heapProgram)
	rng := rand.New(rand.NewSource(4))
	pick := func(list []string) string { return list[rng.Intn(len(list))] }
	ints := []int64{0, 1, -1, 2, math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1}
	floats := []string{"0", "-0", "-0.0", "0.5", "-0.5", "1e308", "-1e308", "1.7976931348623157e308",
		"-1.7976931348623157e308", "4.9e-324", "-4.9e-324", "2.5", "-2.5", "1", "-1"}
	pieces := []string{"a", "b", "B", "z", "0", " ", "ᚠ", "ᚢ", "ᚱ", "日", "😀", "\u0080", "\U0010ffff", "ab", ""}
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*10, ends) }()
	for i := 0; i < n*10; i++ {
		var in strings.Builder
		var sizes [4]int // the values in each heap, by the op that pushes onto it
		for k := rng.Intn(30); k >= 0; k-- {
			// Pushes come more often, so the heaps grow, and a pop or top
			// of an empty heap, which ends the run, is rare.
			op := 1 + rng.Intn(11)
			if rng.Intn(2) == 0 {
				op = 1 + rng.Intn(3)
			}
			if op >= 4 && op <= 9 {
				h := 1 + (op-1)%3
				if sizes[h] == 0 && rng.Intn(10) != 0 {
					op = h
				} else if op <= 6 {
					sizes[h]--
				}
			}
			if op <= 3 {
				sizes[op]++
			}
			in.WriteString(strconv.Itoa(op) + "\n")
			switch op {
			case 1:
				v := int64(rng.Intn(9) - 4)
				switch rng.Intn(3) {
				case 0:
					v = ints[rng.Intn(len(ints))]
				case 1:
					v = int64(rng.Uint64())
				}
				in.WriteString(strconv.FormatInt(v, 10) + "\n")
			case 2:
				w := pick(floats)
				if rng.Intn(2) == 0 {
					w = strconv.FormatFloat(rng.NormFloat64()*math.Pow(10, float64(rng.Intn(20)-10)), 'g', -1, 64)
				}
				in.WriteString(w + "\n")
			case 3:
				var b strings.Builder
				for k := rng.Intn(4); k > 0; k-- {
					b.WriteString(pick(pieces))
				}
				in.WriteString(b.String() + "\n")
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
