package compiler

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// mapRefProgram runs one command for every group of input lines on maps
// whose values are references or Bools (ADR 0015): an array per key that
// m[k][j] = v and push change, a set per key, Bools, an array of maps from
// fill, copies of them and aliases through get. Every key is a small Int.
const mapRefProgram = `FUNC dump(m Map[Int][]Int) {
    ks := keys(m)᛬
    VAR i Int᛬
    FOR i < len(ks) { write(ks[i])᛬ write(᚛:᚜)᛬ print(m[ks[i]])᛬ i = i + 1 }
}᛬
VAR ma Map[Int][]Int᛬
VAR mb Map[Int]Bool᛬
VAR mz Map[Int]Set[Int]᛬
VAR one Map[Int]Int᛬
ms := fill(2 ᛫ one)᛬
FOR {
    op := readInt()᛬
    k := readInt()᛬
    v := readInt()᛬
    IF op == 0 { ma[k] = fill(v % 4 + 1 ᛫ k) }᛬
    IF op == 1 { delete(ma ᛫ k) }᛬
    IF op == 2 { push(ma[k] ᛫ v) }᛬
    IF op == 3 { ma[k][v % len(ma[k])] = v }᛬
    IF op == 4 { c := copy(ma)᛬ IF has(c ᛫ k) { push(c[k] ᛫ 99) }᛬ dump(ma)᛬ dump(c) }᛬
    IF op == 5 { VAR e []Int᛬ x := get(ma ᛫ k ᛫ e)᛬ ma[v] = x᛬ push(x ᛫ 7)᛬ dump(ma) }᛬
    IF op == 6 { mb[k] = v % 2 == 0᛬ print(get(mb ᛫ v ᛫ FALSE))᛬ delete(mb ᛫ v) }᛬
    IF op == 7 { IF !has(mz ᛫ k) { VAR s Set[Int]᛬ mz[k] = s }᛬ add(mz[k] ᛫ v)᛬ print(keys(mz[k])) }᛬
    IF op == 8 { delete(mz ᛫ k)᛬ print(len(mz)) }᛬
    IF op == 9 { ms[k % 2][v] = k᛬ c := fill(2 ᛫ ms[0])᛬ c[0][v] = 0᛬ print([len(ms[0]) ᛫ len(ms[1]) ᛫ len(c[0]) ᛫ get(ms[k % 2] ᛫ v ᛫ -1)]) }᛬
    IF op == 10 { print(len(ma[k])) }
}`

// TestCPPMapRefDifferential checks the generated C++ against the
// interpreter for maps whose values are arrays, sets and Bools: stores into
// an array value, deep copies, aliases through get, a freed slot reused by
// a new key, and the missing-key error of ma[k] in the middle of a store.
// Like TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPMapRefDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	seed := int64(11)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed += s
	}
	c, binPath := buildCPP(t, mapRefProgram)
	rng := rand.New(rand.NewSource(seed))
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*5, ends) }()
	for i := 0; i < n*5; i++ {
		var in strings.Builder
		in2 := map[int]bool{} // the keys of ma, as far as the generator follows them
		for k := rng.Intn(30); k >= 0; k-- {
			op, key, v := rng.Intn(11), rng.Intn(6)-1, rng.Intn(6)-1
			// A read of a missing key of ma ends the run: mostly use a
			// key that is there.
			if (op == 2 || op == 3 || op == 10) && !in2[key] && rng.Intn(8) != 0 {
				op = 0
			}
			switch op {
			case 0:
				in2[key] = true
			case 1:
				delete(in2, key)
			case 5:
				in2[v] = true
			}
			in.WriteString(strconv.Itoa(op) + "\n" + strconv.Itoa(key) + "\n" + strconv.Itoa(v) + "\n")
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
