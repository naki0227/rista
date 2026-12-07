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
