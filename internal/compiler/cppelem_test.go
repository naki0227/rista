package compiler

import (
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// elemProgram runs one command for every group of input lines on a
// []String a and a [][]Int g. The C++ generator reads an element in place
// when nothing evaluated before the use can call a function (cppgen's
// ref.go), and receives a String or reference parameter that the body
// never assigns as a const reference (G-3, G-4 of docs/atcoder-gaps.md).
// The commands read elements in every place that does that (a character,
// len, an element of an element, print, write, comparisons, slice, ord, the
// argument of a function), and in the same places with a call after the
// element that pushes to, pops from or stores into the same array: the
// interpreter has read the element by then, so the C++ must have copied
// it, or the reference would dangle (AddressSanitizer reports that) or see
// the new value. grow and shrink write a mark first, so the output also
// shows whether an index error comes before or after the call. A
// predeclared function that changes no array (len, min, abs) does not
// count as such a call (op 22), but one whose argument does still makes
// the C++ copy the element (op 23).
const elemProgram = `FUNC grow(a []String᛫ n Int) Int { write(᚛+᚜)᛬ push(a᛫ ᚛grown᚜)᛬ RETURN n }᛬
FUNC shrink(a []String᛫ n Int) Int { write(᚛-᚜)᛬ x := pop(a)᛬ write(x)᛬ RETURN n }᛬
FUNC put(a []String᛫ i Int᛫ s String) Int { write(᚛=᚜)᛬ a[i] = s᛬ RETURN i }᛬
FUNC at(s String᛫ i Int) String { RETURN s[i] }᛬
FUNC both(s String᛫ t String) String { s = s + ᚛/᚜ + t᛬ RETURN s }᛬
FUNC keep(a []String᛫ s String) String { a[0] = ᚛changed᚜᛬ push(a᛫ s)᛬ RETURN s }᛬
FUNC deep(s String᛫ n Int) Int { IF n <= 0 { RETURN len(s) }᛬ RETURN deep(s + s[0]᛫ n - 1) }᛬
FUNC row(g [][]Int᛫ v Int) Int { push(g᛫ [v᛫ v])᛬ push(g[0]᛫ v)᛬ RETURN 1 }᛬
VAR a []String᛬
VAR g [][]Int᛬
FOR {
    op := readInt()᛬
    i := readInt()᛬
    j := readInt()᛬
    IF op == 0 { push(a᛫ readString())᛬ push(g᛫ [i᛫ j]) }᛬
    IF op == 1 { print(a[i][j]) }᛬
    IF op == 2 { print(a[i][grow(a᛫ j)]) }᛬
    IF op == 3 { print(a[i][shrink(a᛫ j)]) }᛬
    IF op == 4 { print(a[i][put(a᛫ i᛫ ᚛zz᚜) * 0 + j]) }᛬
    IF op == 5 { print(len(a[i]))᛬ print(len(g[j])) }᛬
    IF op == 6 { print(at(a[i]᛫ j)) }᛬
    IF op == 7 { print([a[i] == a[j] ᛫ a[i] < a[j] ᛫ a[i] >= a[j]]) }᛬
    IF op == 8 { print(a[i] == at(a[j]᛫ grow(a᛫ 0))) }᛬
    IF op == 9 { print(both(a[i]᛫ a[j]))᛬ print(a[i]) }᛬
    IF op == 10 { print(slice(a[i]᛫ j᛫ len(a[i]))) }᛬
    IF op == 11 { print(ord(a[i][j])) }᛬
    IF op == 12 { print(g[i][row(g᛫ j)]) }᛬
    IF op == 13 { print(g[i][j])᛬ print(g[j][i / j]) }᛬
    IF op == 14 { print(keep(a᛫ a[i]))᛬ print(a) }᛬
    IF op == 15 { write(a[i])᛬ write(᚛|᚜)᛬ print(g[i]) }᛬
    IF op == 16 { h := [a ᛫ a]᛬ print(h[1][i][j])᛬ print(len(h[0][j])) }᛬
    IF op == 17 { print(deep(a[i]᛫ j)) }᛬
    IF op == 18 { print(at(a[i]᛫ shrink(a᛫ j))) }᛬
    IF op == 19 { print(slice(a[i]᛫ 0᛫ grow(a᛫ j))) }᛬
    IF op == 20 { print(a[i] + a[shrink(a᛫ j)]) }᛬
    IF op == 21 { IF a[i][j] == ᚛x᚜ || grow(a᛫ j) > 0 { print(a[i]) } }᛬
    IF op == 22 { print(a[i][min(j᛫ len(a[i]) - 1)])᛬ print(g[i][abs(j) / max(j᛫ 1)]) }᛬
    IF op == 23 { print(a[i][min(put(a᛫ i᛫ ᚛zz᚜) * 0 + j᛫ len(a[i]) - 1)])᛬ print(a[i][max(grow(a᛫ j)᛫ 0)]) }
}`

// TestCPPElemDifferential feeds random commands to elemProgram and checks
// that the generated C++, built with AddressSanitizer, agrees with the
// interpreter on every output, diagnostic and exit status, which also
// fixes the order of the index checks and of the calls. Like
// TestCPPDifferential it runs only when RISTA_CPP_DIFF is set.
func TestCPPElemDifferential(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("RISTA_CPP_DIFF"))
	if n <= 0 {
		t.Skip("set RISTA_CPP_DIFF=<count> to run")
	}
	seed := int64(23)
	if s, err := strconv.ParseInt(os.Getenv("RISTA_CPP_DIFF_SEED"), 10, 64); err == nil {
		seed += s
	}
	c, binPath := buildCPP(t, elemProgram)
	rng := rand.New(rand.NewSource(seed))
	words := []string{"x", "ab", "ᚠᚢᚱ", "abc", "xyz", "日本", "😀a", "q"}
	ends := map[string]int{}
	defer func() { t.Logf("%d inputs; the runs stopped at: %v", n*5, ends) }()
	for k := 0; k < n*5; k++ {
		var in strings.Builder
		size := 0
		for m := rng.Intn(25); m >= 0; m-- {
			op := rng.Intn(24)
			if size < 2 {
				op = 0
			}
			// Mostly indices in range, so that a run goes on: i of an
			// element, j of a character (every word has one).
			i, j := rng.Intn(max(size, 1)), rng.Intn(2)*rng.Intn(2)
			if rng.Intn(30) == 0 {
				i = rng.Intn(7) - 2
			}
			if rng.Intn(30) == 0 {
				j = rng.Intn(7) - 2
			}
			in.WriteString(strconv.Itoa(op) + "\n" + strconv.Itoa(i) + "\n" + strconv.Itoa(j) + "\n")
			switch op {
			case 0:
				in.WriteString(words[rng.Intn(len(words))] + "\n")
				size++
			case 2, 8, 19, 21, 23:
				size++ // grow
			case 3, 18, 20:
				size-- // shrink
			case 14:
				size++ // keep
			}
		}
		sameAsInterp(t, c, binPath, in.String())
		if _, err := c.RunInput(in.String()); err != nil {
			msg := err.Error()
			msg = msg[strings.Index(msg, ": ")+2:]
			if cut := strings.IndexAny(msg, "(-0123456789"); cut > 0 {
				msg = msg[:cut]
			}
			ends[strings.TrimSpace(msg)]++
		}
	}
}
