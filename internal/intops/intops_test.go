package intops

import (
	"math"
	"math/big"
	"testing"
)

var edges = []int64{0, 1, -1, 2, -2, 3, -3, 7, -7, 1 << 31, -(1 << 31), 1 << 32, 3037000499, 3037000500, -3037000500,
	math.MaxInt64, math.MaxInt64 - 1, math.MinInt64, math.MinInt64 + 1, math.MaxInt64 / 2, math.MinInt64 / 2}

func inRange(z *big.Int) bool { return z.IsInt64() }

// check compares every operation with math/big on x and y.
func check(t *testing.T, x, y int64) {
	t.Helper()
	bx, by := big.NewInt(x), big.NewInt(y)
	want := func(z *big.Int, got int64, ok bool, op string) {
		t.Helper()
		if ok != inRange(z) || ok && got != z.Int64() {
			t.Fatalf("%d %s %d = %d, %v; want %s", x, op, y, got, ok, z)
		}
	}
	v, ok := Add(x, y)
	want(new(big.Int).Add(bx, by), v, ok, "+")
	v, ok = Sub(x, y)
	want(new(big.Int).Sub(bx, by), v, ok, "-")
	v, ok = Mul(x, y)
	want(new(big.Int).Mul(bx, by), v, ok, "*")
	if y == 0 {
		if _, f := Div(x, y); f != DivByZero {
			t.Fatalf("%d / 0: %v", x, f)
		}
		if _, f := Rem(x, y); f != DivByZero {
			t.Fatalf("%d %% 0: %v", x, f)
		}
		return
	}
	q, r := new(big.Int).QuoRem(bx, by, new(big.Int)) // truncated, like Go and C++
	v, f := Div(x, y)
	want(q, v, f == OK, "/")
	if f != OK && f != Overflow {
		t.Fatalf("%d / %d: %v", x, y, f)
	}
	v, f = Rem(x, y)
	want(r, v, f == OK, "%")
}

func TestEdges(t *testing.T) {
	for _, x := range edges {
		for _, y := range edges {
			check(t, x, y)
		}
	}
}

func FuzzOps(f *testing.F) {
	f.Add(int64(3037000500), int64(3037000500))
	f.Fuzz(check)
}

func TestNegAndMessages(t *testing.T) {
	if _, ok := Neg(math.MinInt64); ok {
		t.Error("Neg(MinInt64) succeeded")
	}
	if v, ok := Neg(math.MaxInt64); !ok || v != -math.MaxInt64 {
		t.Error("Neg(MaxInt64)")
	}
	if DivByZero.Message() != DivByZeroMessage || Overflow.Message() != OverflowMessage {
		t.Error("messages")
	}
}

// TestBits compares & | ^ and the shifts with math/big, which works on
// two's-complement integers of any size like Rista's Int within its range.
func TestBits(t *testing.T) {
	counts := []int64{0, 1, 2, 31, 32, 62, 63}
	for _, x := range edges {
		bx := big.NewInt(x)
		for _, y := range edges {
			by := big.NewInt(y)
			for op, want := range map[string]*big.Int{
				"&": new(big.Int).And(bx, by), "|": new(big.Int).Or(bx, by), "^": new(big.Int).Xor(bx, by),
			} {
				if v, f := Arith(op, x, y); f != OK || v != want.Int64() {
					t.Fatalf("%d %s %d = %d, %v; want %s", x, op, y, v, f, want)
				}
			}
		}
		for _, n := range counts {
			want := new(big.Int).Lsh(bx, uint(n))
			if v, f := Arith("<<", x, n); (f == OK) != inRange(want) || f == OK && v != want.Int64() || f != OK && f != Overflow {
				t.Fatalf("%d << %d = %d, %v; want %s", x, n, v, f, want)
			}
			want = new(big.Int).Rsh(bx, uint(n)) // rounds down, like an arithmetic shift
			if v, f := Arith(">>", x, n); f != OK || v != want.Int64() {
				t.Fatalf("%d >> %d = %d, %v; want %s", x, n, v, f, want)
			}
		}
		for _, n := range []int64{-1, 64, 65, math.MaxInt64, math.MinInt64} {
			for _, op := range []string{"<<", ">>"} {
				if _, f := Arith(op, x, n); f != ShiftCount {
					t.Fatalf("%d %s %d: %v, want ShiftCount", x, op, n, f)
				}
			}
		}
	}
	if ShiftCount.Message() != ShiftMessage {
		t.Error("ShiftCount message")
	}
	for _, op := range []string{"+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>"} {
		if !IsArith(op) {
			t.Errorf("IsArith(%q) = false", op)
		}
	}
	for _, op := range []string{"==", "<", "&&", "~", ""} {
		if IsArith(op) {
			t.Errorf("IsArith(%q) = true", op)
		}
	}
}

func TestAbs(t *testing.T) {
	for _, x := range edges {
		want := new(big.Int).Abs(big.NewInt(x))
		if v, ok := Abs(x); ok != inRange(want) || ok && v != want.Int64() {
			t.Fatalf("Abs(%d) = %d, %v; want %s", x, v, ok, want)
		}
	}
}
