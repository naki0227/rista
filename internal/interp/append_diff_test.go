package interp

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

// appendHeader declares what every generated program uses: f and g append
// to their parameter, h builds a String of its own in a loop.
const appendHeader = "FUNC f(p String) String { p = p + ᚛<᚜᛬ RETURN p + ᚛>᚜ }᛬ " +
	"FUNC g(p String) Int { p = p + ᚛g᚜ + p᛬ RETURN len(p) }᛬ " +
	"FUNC h(p String᛫ m Int) String { VAR s String᛬ VAR j Int᛬ FOR j < m { s = s + p + toString(j)᛬ j = j + 1 }᛬ RETURN s }᛬ " +
	"VAR x String᛬ VAR y String᛬ VAR a []String᛬ VAR n Int᛬ " +
	"VAR ms Map[String]String᛬ VAR st Set[String]᛬ VAR hp Heap[String]᛬ "

// appendProgram turns bytes into a program over two String variables, an
// array, a map, a set, a heap and the functions of appendHeader. Every
// byte is a statement: an append of one or more pieces, a copy, a push, a
// part, a prepend, a read of the last character, a comparison, a call, a
// short loop, a block with its own String z that it appends to, blocks
// with an Int, Float or Bool of the same name z (an owner's name, ADR
// 0022), or a String put into or taken out of the map, set or heap.
func appendProgram(data []byte) string {
	var b strings.Builder
	b.WriteString(appendHeader)
	vars := [2]string{"x", "y"}
	for i, c := range data[:min(len(data), 80)] {
		v, w := vars[c&1], vars[c>>1&1]
		n := strconv.Itoa(i)
		var s string
		switch c >> 2 % 22 {
		case 0:
			s = v + " = " + v + " + ᚛ab᚜"
		case 1:
			s = v + " = " + v + " + chr(128512 + " + strconv.Itoa(i%5) + ")"
		case 2:
			s = v + " = " + v + " + toString(" + n + ")"
		case 3:
			s = v + " = " + v + " + " + w
		case 4:
			s = v + " = " + v + " + ᚛-᚜ + " + w + " + chr(233)"
		case 5:
			s = w + " = " + v
		case 6:
			s = "push(a᛫ " + v + ")"
		case 7:
			s = v + " = slice(" + v + "᛫ 0᛫ len(" + v + ") / 2)"
		case 8:
			s = v + " = ᚛^᚜ + " + v
		case 9:
			s = "print(len(" + v + "))᛬ print(" + v + ")"
		case 10:
			s = "IF len(" + v + ") > 0 { print(" + v + "[len(" + v + ") - 1]) }"
		case 11:
			s = "print(" + v + " == " + w + ")᛬ print(" + v + " < " + w + ")"
		case 12:
			s = v + " = f(" + v + ")"
		case 13:
			s = "n = n + g(" + v + ")᛬ " + v + " = " + v + " + h(" + w + "᛫ 3)"
		case 14:
			s = "VAR k" + n + " Int᛬ FOR k" + n + " < 3 { " + v + " = " + v + " + chr(97 + k" + n + ")᛬ push(a᛫ " + w + ")᛬ k" + n + " = k" + n + " + 1 }"
		case 15:
			s = "IF len(a) > 0 { " + v + " = " + v + " + a[len(a) - 1] + a[0] }"
		case 16:
			s = "IF 0 == 0 { VAR z String᛬ z = z + " + v + "᛬ z = z + ᚛q᚜᛬ push(a᛫ z)᛬ " + w + " = z᛬ z = z + ᚛r᚜᛬ print(z) }"
		case 17:
			s = "IF 0 == 0 { z := len(" + v + ") + 1᛬ z2 := z᛬ n = n + z2 * 10 + z }"
		case 18:
			s = "IF 0 == 0 { z := 1.5 + toFloat(len(" + v + "))᛬ z2 := z᛬ print(z2 * 2.0 + z) }"
		case 19:
			s = "IF 0 == 0 { z := len(" + v + ") > 2᛬ z2 := z᛬ print(z2 && z) }"
		case 20:
			s = "ms[" + v + "] = " + w + "᛬ add(st᛫ " + v + ")᛬ push(hp᛫ " + w + ")"
		case 21:
			s = "IF len(hp) > 0 { " + v + " = " + v + " + ms[first(st)] + pop(hp) + last(st) }"
		}
		b.WriteString(s + "᛬ ")
	}
	b.WriteString("print(x)᛬ print(y)᛬ print(a)᛬ print(n)᛬ print(keys(ms))᛬ print(keys(st))᛬ print(len(hp))")
	return b.String()
}

// checkAppendProgram runs a generated program appending in place and with
// + only. The output and the error are the same, except that + may reach
// the string limit where the in-place append, which counts less, does
// not: that run prints more, and may stop later, at a limit or an error
// of its own.
func checkAppendProgram(t *testing.T, data []byte) {
	src := appendProgram(data)
	out, err := runAppend(t, src, "", DefaultLimits, true)
	plus, plusErr := runAppend(t, src, "", DefaultLimits, false)
	if out == plus && err == plusErr {
		return
	}
	if strings.Contains(plusErr, "string limit exceeded") && strings.HasPrefix(out, plus) {
		return
	}
	t.Errorf("%s:\nin place %q, %q\nwith +   %q, %q", src, out, err, plus, plusErr)
}

// TestAppendDifferential runs generated programs (checkAppendProgram).
func TestAppendDifferential(t *testing.T) {
	r := rand.New(rand.NewSource(22))
	for range 400 {
		data := make([]byte, 1+r.Intn(60))
		r.Read(data)
		checkAppendProgram(t, data)
	}
}

// FuzzAppend is TestAppendDifferential for go test -fuzz.
func FuzzAppend(f *testing.F) {
	f.Add([]byte{0, 0, 0, 5 << 2, 0, 4 << 2, 9 << 2})
	f.Add([]byte{14 << 2, 6 << 2, 1 << 2, 13 << 2, 15 << 2, 10 << 2})
	f.Add([]byte{3<<2 | 1, 3 << 2, 12 << 2, 7 << 2, 2 << 2, 11<<2 | 2})
	f.Add([]byte("107077707077070770")) // + reaches the string limit, in place the output limit
	f.Fuzz(func(t *testing.T, data []byte) {
		checkAppendProgram(t, data)
	})
}
